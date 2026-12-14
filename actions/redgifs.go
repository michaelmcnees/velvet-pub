package actions

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/httpclient"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

// RedgifsAPI is RedGIFs' public API. Tests point it elsewhere.
var RedgifsAPI = "https://api.redgifs.com/v2"

var (
	ErrRedgifsNoLibrary = errors.New("choose a library for RedGIFs saves in Manage › RedGIFs first")
	ErrRedgifsHomemade  = errors.New("RedGIFs saves can only go into a general library")
	redgifsName         = regexp.MustCompile(`^[A-Za-z0-9_.\- ]{1,100}$`)
	redgifsProfileLink  = regexp.MustCompile(`redgifs\.com/users/([^/?#]+)`)
	redgifsNicheLink    = regexp.MustCompile(`redgifs\.com/niches/([^/?#]+)`)
	redgifsNicheID      = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,99}$`)
)

const (
	redgifsTokenKey = "redgifs:token"
	redgifsKeep     = 300
)

// NormalizeRedgifsFollow accepts a name, an @name or a profile or niche link, and returns the
// name RedGIFs knows it by. A niche's name becomes its id, as in its link: "Big Smiles" is big-smiles.
func NormalizeRedgifsFollow(kind, raw string) (string, bool) {
	name := strings.TrimSpace(raw)
	if kind == models.FollowNiche {
		if match := redgifsNicheLink.FindStringSubmatch(name); match != nil {
			name, _ = url.PathUnescape(match[1])
		}
		name = strings.Join(strings.Fields(strings.ToLower(name)), "-")

		return name, redgifsNicheID.MatchString(name)
	}
	if kind == models.FollowCreator {
		if match := redgifsProfileLink.FindStringSubmatch(name); match != nil {
			name, _ = url.PathUnescape(match[1])
		}
		name = strings.ToLower(strings.TrimPrefix(name, "@"))
	}
	name = strings.Join(strings.Fields(name), " ")

	return name, redgifsName.MatchString(name) && (kind == models.FollowTag || !strings.Contains(name, " "))
}

// redgifs returns a client signed in with a temporary token, which RedGIFs hands to any
// visitor and which lasts a day. Velvet keeps one for most of that day.
func redgifs(ctx context.Context) (*httpclient.Client, error) {
	token, err := cache.Remember(ctx, redgifsTokenKey, 20*time.Hour, func(ctx context.Context) (string, error) {
		answer, err := httpclient.AcceptJSON().Timeout(15 * time.Second).EnsureSuccessful().
			GetJSON[struct {
			Token string `json:"token"`
		}](ctx, RedgifsAPI+"/auth/temporary")
		if err != nil {
			return "", fmt.Errorf("redgifs sign-in: %w", err)
		}
		if answer.Token == "" {
			return "", errors.New("redgifs sign-in returned no token")
		}

		return answer.Token, nil
	})
	if err != nil {
		return nil, err
	}

	return httpclient.BaseURL(RedgifsAPI).
		Header("Authorization", "Bearer "+token).
		AcceptJSON().
		Timeout(20 * time.Second).
		EnsureSuccessful(), nil
}

// redgifsGet reads one API page, signing in again once if the token has lapsed.
func redgifsGet[T any](ctx context.Context, endpoint string) (T, error) {
	var zero T
	for attempt := 0; ; attempt++ {
		client, err := redgifs(ctx)
		if err != nil {
			return zero, err
		}
		answer, err := client.GetJSON[T](ctx, endpoint)
		var status *httpclient.StatusError
		if attempt == 0 && errors.As(err, &status) && status.Response.Status == http.StatusUnauthorized {
			if err := cache.Forget(ctx, redgifsTokenKey); err != nil {
				return zero, err
			}
			continue
		}

		return answer, err
	}
}

type redgifsGif struct {
	ID          string   `json:"id"`
	CreateDate  int64    `json:"createDate"`
	HasAudio    bool     `json:"hasAudio"`
	Width       int      `json:"width"`
	Height      int      `json:"height"`
	Duration    *float64 `json:"duration"`
	Tags        []string `json:"tags"`
	UserName    string   `json:"userName"`
	Description *string  `json:"description"`
	URLs        struct {
		SD        string `json:"sd"`
		HD        string `json:"hd"`
		Poster    string `json:"poster"`
		Thumbnail string `json:"thumbnail"`
	} `json:"urls"`
}

type redgifsPage struct {
	Gifs []redgifsGif `json:"gifs"`
}

func followEndpoint(follow models.RedgifsFollow) string {
	if follow.Kind == models.FollowNiche {
		return "/niches/" + url.PathEscape(follow.Name) + "/gifs?" + url.Values{"order": {"latest"}, "count": {"40"}, "page": {"1"}}.Encode()
	}
	if follow.Kind == models.FollowTag {
		return "/gifs/search?" + url.Values{"type": {"g"}, "order": {"latest"}, "count": {"40"}, "tags": {follow.Name}}.Encode()
	}

	return "/users/" + url.PathEscape(follow.Name) + "/search?" + url.Values{"type": {"g"}, "order": {"latest"}, "count": {"40"}, "page": {"1"}}.Encode()
}

// CheckRedgifsFollow reads the latest posts for a followed profile or tag, records the ones
// Velvet hasn't seen with a small preview, and returns the posts that are new to this follow.
func CheckRedgifsFollow(ctx context.Context, follow *models.RedgifsFollow) ([]int64, error) {
	page, err := redgifsGet[redgifsPage](ctx, followEndpoint(*follow))
	if err != nil {
		return nil, err
	}

	var fresh []int64
	for _, gif := range page.Gifs {
		if gif.ID == "" {
			continue
		}
		post, err := recordRedgifsPost(ctx, gif)
		if err != nil {
			return fresh, err
		}
		added, err := db.Table("redgifs_follow_post").InsertOrIgnore(ctx, db.Values{"follow_id": follow.ID, "post_id": post.ID})
		if err != nil {
			return fresh, err
		}
		if added > 0 {
			fresh = append(fresh, post.ID)
		}
	}

	follow.CheckedAt = new(date.Now(ctx))

	return fresh, model.Save(ctx, follow)
}

func recordRedgifsPost(ctx context.Context, gif redgifsGif) (models.RedgifsPost, error) {
	post, err := model.Query[models.RedgifsPost]().WhereEq("redgifs_id", gif.ID).First(ctx)
	if err == nil {
		return post, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return post, err
	}

	post = models.RedgifsPost{
		RedgifsID:   gif.ID,
		UserName:    gif.UserName,
		Description: trimmedOrNil(deref(gif.Description)),
		Tags:        db.NewJSON(cmpNil(gif.Tags)),
		Width:       gif.Width,
		Height:      gif.Height,
		HasAudio:    gif.HasAudio,
		PostedAt:    time.Unix(gif.CreateDate, 0).UTC(),
	}
	if gif.Duration != nil && *gif.Duration > 0 {
		post.DurationMs = new(int64(*gif.Duration * 1000))
	}
	if err := model.Create(ctx, &post); err != nil {
		return post, err
	}

	if preview := firstOf(gif.URLs.Poster, gif.URLs.Thumbnail); preview != "" {
		// A post without a preview still plays, so a failed preview isn't an error.
		_ = saveRedgifsPreview(ctx, &post, preview)
	}

	return post, nil
}

func saveRedgifsPreview(ctx context.Context, post *models.RedgifsPost, image string) error {
	body, _, err := fetch(ctx, image, imageLimit)
	if err != nil {
		return err
	}
	download, err := os.CreateTemp("", "velvet-redgifs-*")
	if err != nil {
		return err
	}
	defer os.Remove(download.Name())
	if _, err := download.Write(body); err != nil {
		download.Close()
		return err
	}
	download.Close()

	thumbnail := filepath.Join("redgifs", post.RedgifsID+".webp")
	if err := renderThumbnail(ctx, &models.MediaItem{Kind: models.MediaPhoto}, download.Name(), CachePath(ctx, thumbnail)); err != nil {
		return err
	}
	post.ThumbnailPath = &thumbnail

	return model.Save(ctx, post)
}

// LoadRedgifsSettings returns the single settings row, or a fresh one that isn't saved yet.
func LoadRedgifsSettings(ctx context.Context) (models.RedgifsSettings, error) {
	settings, err := model.Query[models.RedgifsSettings]().OrderBy("id").First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return models.RedgifsSettings{Folder: "RedGIFs"}, nil
	}

	return settings, err
}

// SaveRedgifsPost downloads a post's video through RedGIFs' API into the chosen library, as
// <folder>/<creator>/<id>.mp4, and records it with its creator, tags and a link back. It returns
// the item to process, or 0 when the post was already saved.
func SaveRedgifsPost(ctx context.Context, post *models.RedgifsPost) (int64, error) {
	if post.MediaItemID != nil {
		if exists, err := db.Table("media_items").WhereEq("id", *post.MediaItemID).Exists(ctx); err != nil || exists {
			return 0, err
		}
	}

	settings, err := LoadRedgifsSettings(ctx)
	if err != nil {
		return 0, err
	}
	if settings.LibraryID == nil {
		return 0, ErrRedgifsNoLibrary
	}
	library, err := model.Find[models.Library](ctx, *settings.LibraryID)
	if err != nil {
		return 0, err
	}
	if library.Kind != models.LibraryGeneral {
		return 0, ErrRedgifsHomemade
	}

	// Media links are signed and short-lived, so each save asks for fresh ones.
	source, err := redgifsMediaURL(ctx, post)
	if err != nil {
		return 0, err
	}

	relative := filepath.Join(filepath.FromSlash(settings.Folder), safeFolder(post.UserName), post.RedgifsID+".mp4")
	target := filepath.Join(library.Path, relative)
	if err := downloadTo(ctx, source, target); err != nil {
		return 0, err
	}
	info, err := os.Stat(target)
	if err != nil {
		return 0, err
	}

	var existing *models.MediaItem
	if found, err := model.Query[models.MediaItem]().WhereEq("library_id", library.ID).WhereEq("path", relative).First(ctx); err == nil {
		existing = &found
	} else if !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	id, _, err := recordFile(ctx, &library, existing, relative, models.MediaVideo, info)
	if err != nil {
		return 0, err
	}
	if err := describeFromRedgifs(ctx, id, post); err != nil {
		return id, err
	}
	post.MediaItemID = &id

	return id, model.Save(ctx, post)
}

func redgifsMediaURL(ctx context.Context, post *models.RedgifsPost) (string, error) {
	answer, err := redgifsGet[struct {
		Gif redgifsGif `json:"gif"`
	}](ctx, "/gifs/"+url.PathEscape(strings.ToLower(post.RedgifsID)))
	if err != nil {
		return "", err
	}
	source := firstOf(answer.Gif.URLs.HD, answer.Gif.URLs.SD)
	if source == "" {
		return "", errors.New("redgifs offered no file for this post")
	}

	return source, nil
}

// OpenRedgifsVideo starts reading a post's video from RedGIFs, passing on the browser's range so
// the player can seek. The media link is reused for a while, since each one lasts a few hours.
func OpenRedgifsVideo(ctx context.Context, post *models.RedgifsPost, byteRange string) (*http.Response, error) {
	source, err := cache.Remember(ctx, "redgifs:media:"+post.RedgifsID, 30*time.Minute, func(ctx context.Context) (string, error) {
		return redgifsMediaURL(ctx, post)
	})
	if err != nil {
		return nil, err
	}
	client := services.From(ctx).Web.Timeout(0)
	if byteRange != "" {
		client = client.Header("Range", byteRange)
	}
	res, err := client.Stream(ctx, http.MethodGet, source)
	if err == nil && res.StatusCode >= 400 {
		res.Body.Close()
		if err := cache.Forget(ctx, "redgifs:media:"+post.RedgifsID); err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("redgifs media answered %s", res.Status)
	}

	return res, err
}

// SuggestedCreator is a profile that keeps turning up in a person's followed niches and tags.
type SuggestedCreator struct {
	Name  string `json:"name"`
	Posts int    `json:"posts"`
	Cover int64  `json:"cover"`
}

// SuggestCreators finds the profiles posting most in the niches and tags someone follows,
// leaving out the ones they already follow.
func SuggestCreators(ctx context.Context, userID int64) ([]SuggestedCreator, error) {
	return db.Select[SuggestedCreator](ctx, `select p.user_name as name, count(*) as posts, max(p.id) as cover
		from redgifs_posts p
		where exists (select 1 from redgifs_follow_post fp join redgifs_follows f on f.id = fp.follow_id
				where fp.post_id = p.id and f.user_id = ? and f.kind <> 'creator')
			and not exists (select 1 from redgifs_follows c
				where c.user_id = ? and c.kind = 'creator' and lower(c.name) = lower(p.user_name))
		group by p.user_name
		order by count(*) desc, max(p.posted_at) desc
		limit 12`, userID, userID)
}

func describeFromRedgifs(ctx context.Context, id int64, post *models.RedgifsPost) error {
	item, err := model.Find[models.MediaItem](ctx, id)
	if err != nil {
		return err
	}
	item.Title = cmpOr(item.Title, post.Description)
	item.SourceURL = new(post.WatchURL())
	if item.Date == nil {
		item.Date = new(post.PostedAt)
	}
	if err := model.Save(ctx, &item); err != nil {
		return err
	}

	for _, names := range []struct {
		table, pivot, column string
		values               []string
	}{
		{"creators", "creator_media_item", "creator_id", []string{post.UserName}},
		{"tags", "media_item_tag", "tag_id", post.Tags.V},
	} {
		ids, err := namedIDs(ctx, names.table, names.values)
		if err != nil {
			return err
		}
		for _, named := range ids {
			if _, err := db.Table(names.pivot).InsertOrIgnore(ctx, db.Values{"media_item_id": id, names.column: named}); err != nil {
				return err
			}
		}
	}

	return nil
}

// downloadTo streams a file to target through a temporary file beside it, so a half-finished
// download never shows up in the library.
func downloadTo(ctx context.Context, source, target string) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o775); err != nil {
		return err
	}
	res, err := services.From(ctx).Web.Timeout(10*time.Minute).Stream(ctx, http.MethodGet, source)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode >= 400 {
		return fmt.Errorf("redgifs media answered %s", res.Status)
	}

	partial, err := os.CreateTemp(filepath.Dir(target), ".velvet-download-*")
	if err != nil {
		return err
	}
	defer os.Remove(partial.Name())
	if _, err := io.Copy(partial, res.Body); err != nil {
		partial.Close()
		return fmt.Errorf("download: %w", err)
	}
	if err := partial.Chmod(0o664); err != nil {
		partial.Close()
		return err
	}
	if err := partial.Close(); err != nil {
		return err
	}

	return os.Rename(partial.Name(), target)
}

func safeFolder(name string) string {
	name = strings.Map(func(r rune) rune {
		if r == '/' || r == '\\' || r < 32 {
			return -1
		}
		return r
	}, strings.TrimSpace(name))
	name = strings.TrimLeft(name, ".")
	if name == "" {
		return "unknown"
	}

	return name
}

// PruneRedgifsPosts keeps each follow to its newest posts and forgets posts that no follow
// points at any more and that weren't saved.
func PruneRedgifsPosts(ctx context.Context) error {
	_, err := db.Exec(ctx, `delete from redgifs_follow_post where (follow_id, post_id) in (
		select follow_id, post_id from (
			select fp.follow_id, fp.post_id, row_number() over (partition by fp.follow_id order by p.posted_at desc) as position
			from redgifs_follow_post fp join redgifs_posts p on p.id = fp.post_id
		) ranked where position > ?)`, redgifsKeep)
	if err != nil {
		return err
	}

	orphans, err := model.Query[models.RedgifsPost]().
		WhereRaw("not exists (select 1 from redgifs_follow_post fp where fp.post_id = redgifs_posts.id)").
		WhereNull("media_item_id").
		Get(ctx)
	if err != nil {
		return err
	}
	ids := make([]int64, 0, len(orphans))
	for _, post := range orphans {
		if post.ThumbnailPath != nil {
			os.Remove(CachePath(ctx, *post.ThumbnailPath))
		}
		ids = append(ids, post.ID)
	}
	if len(ids) == 0 {
		return nil
	}
	_, err = db.Table("redgifs_posts").WhereIn("id", ids).Delete(ctx)

	return err
}

func cmpNil(tags []string) []string {
	if tags == nil {
		return []string{}
	}

	return tags
}
