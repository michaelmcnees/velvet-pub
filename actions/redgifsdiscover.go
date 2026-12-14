package actions

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

// Discover answers change slowly and RedGIFs limits how often a visitor may ask, so each
// answer is kept for a quarter of an hour.
const redgifsDiscoverFor = 15 * time.Minute

var redgifsGifID = regexp.MustCompile(`^[A-Za-z0-9]{1,100}$`)

// DiscoveredNiche is a RedGIFs niche found while browsing.
type DiscoveredNiche struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Posts       int    `json:"posts"`
	Subscribers int    `json:"subscribers"`
	Image       string `json:"image"`
}

// DiscoveredCreator is a RedGIFs profile found while browsing.
type DiscoveredCreator struct {
	Name      string `json:"name"`
	Posts     int    `json:"posts"`
	Followers int    `json:"followers"`
	Verified  bool   `json:"verified"`
	Image     string `json:"image"`
}

// DiscoveredTag is a RedGIFs tag and how many posts carry it.
type DiscoveredTag struct {
	Name  string `json:"name"`
	Posts int    `json:"posts"`
}

// DiscoveredGif is a post seen while browsing. It is only stored once someone saves it.
type DiscoveredGif struct {
	ID          string   `json:"id"`
	UserName    string   `json:"user_name"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
	Width       int      `json:"width"`
	Height      int      `json:"height"`
	DurationMs  int64    `json:"duration_ms"`
	HasAudio    bool     `json:"has_audio"`
	Image       string   `json:"image"`
}

func discovered[T any](ctx context.Context, endpoint string, read func(context.Context, string) (T, error)) (T, error) {
	return cache.Remember(ctx, "redgifs:discover:"+endpoint, redgifsDiscoverFor, func(ctx context.Context) (T, error) {
		return read(ctx, endpoint)
	})
}

// DiscoverNiches finds niches by name, or the most followed ones when there's no query.
func DiscoverNiches(ctx context.Context, query string) ([]DiscoveredNiche, error) {
	order := "subscribers"
	if query != "" {
		order = "best_match"
	}
	endpoint := "/niches/search?" + url.Values{"query": {query}, "order": {order}, "count": {"24"}, "page": {"1"}}.Encode()

	return discovered(ctx, endpoint, func(ctx context.Context, endpoint string) ([]DiscoveredNiche, error) {
		answer, err := redgifsGet[struct {
			Niches []struct {
				ID          string `json:"id"`
				Name        string `json:"name"`
				Gifs        int    `json:"gifs"`
				Subscribers int    `json:"subscribers"`
				Thumbnail   string `json:"thumbnail"`
			} `json:"niches"`
		}](ctx, endpoint)
		niches := []DiscoveredNiche{}
		for _, niche := range answer.Niches {
			if redgifsNicheID.MatchString(niche.ID) {
				niches = append(niches, DiscoveredNiche{niche.ID, niche.Name, niche.Gifs, niche.Subscribers, niche.Thumbnail})
			}
		}

		return niches, err
	})
}

type redgifsUser struct {
	Username        string `json:"username"`
	Gifs            int    `json:"gifs"`
	PublishedGifs   int    `json:"publishedGifs"`
	Followers       int    `json:"followers"`
	Verified        bool   `json:"verified"`
	ProfileImageURL string `json:"profileImageUrl"`
}

func (u redgifsUser) discovered() DiscoveredCreator {
	return DiscoveredCreator{strings.ToLower(u.Username), max(u.PublishedGifs, u.Gifs), u.Followers, u.Verified, u.ProfileImageURL}
}

// DiscoverCreators finds profiles: the one named exactly, if there is one, then the profiles
// trending in the tag of that name. With no query it lists the profiles trending overall.
func DiscoverCreators(ctx context.Context, query string) ([]DiscoveredCreator, error) {
	params := url.Values{"page": {"1"}, "order": {"trending"}}
	if query != "" {
		params.Set("tags", query)
	}
	endpoint := strings.TrimSuffix(RedgifsAPI, "/v2") + "/v1/creators/search?" + params.Encode()

	creators, err := discovered(ctx, endpoint, func(ctx context.Context, endpoint string) ([]DiscoveredCreator, error) {
		answer, err := redgifsGet[struct {
			Items []redgifsUser `json:"items"`
		}](ctx, endpoint)
		creators := []DiscoveredCreator{}
		for _, user := range answer.Items {
			if redgifsName.MatchString(user.Username) && !strings.Contains(user.Username, " ") {
				creators = append(creators, user.discovered())
			}
		}

		return creators, err
	})
	if err != nil || query == "" {
		return creators, err
	}

	name, ok := NormalizeRedgifsFollow(models.FollowCreator, query)
	if !ok {
		return creators, nil
	}
	exact, err := discovered(ctx, strings.TrimSuffix(RedgifsAPI, "/v2")+"/v1/users/"+url.PathEscape(name), func(ctx context.Context, endpoint string) ([]DiscoveredCreator, error) {
		// Most searches aren't anyone's exact username, so a miss is an empty answer.
		user, err := redgifsGet[redgifsUser](ctx, endpoint)
		if err != nil || user.Username == "" || !redgifsName.MatchString(user.Username) {
			return []DiscoveredCreator{}, nil
		}

		return []DiscoveredCreator{user.discovered()}, nil
	})
	if err != nil || len(exact) == 0 {
		return creators, err
	}
	for _, creator := range creators {
		if creator.Name != exact[0].Name {
			exact = append(exact, creator)
		}
	}

	return exact, nil
}

// DiscoverTags suggests tags for what's been typed so far. With nothing typed it lists the tags
// that come up most among this week's top posts, since RedGIFs retired its trending-tags list.
func DiscoverTags(ctx context.Context, query string) ([]DiscoveredTag, error) {
	if query == "" {
		gifs, err := DiscoverGifs(ctx, "")
		if err != nil {
			return nil, err
		}
		counts := map[string]int{}
		var names []string
		for _, gif := range gifs {
			for _, tag := range gif.Tags {
				if counts[tag] == 0 {
					names = append(names, tag)
				}
				counts[tag]++
			}
		}
		slices.SortStableFunc(names, func(a, b string) int { return counts[b] - counts[a] })
		tags := []DiscoveredTag{}
		for _, name := range names[:min(len(names), 30)] {
			tags = append(tags, DiscoveredTag{Name: name})
		}

		return tags, nil
	}

	return discovered(ctx, "/search/suggest?"+url.Values{"query": {query}}.Encode(), func(ctx context.Context, endpoint string) ([]DiscoveredTag, error) {
		answer, err := redgifsGet[[]struct {
			Text string `json:"text"`
			Type string `json:"type"`
			Gifs int    `json:"gifs"`
		}](ctx, endpoint)
		tags := []DiscoveredTag{}
		for _, suggestion := range answer {
			if suggestion.Type == "" || suggestion.Type == "tag" {
				tags = append(tags, DiscoveredTag{suggestion.Text, suggestion.Gifs})
			}
		}

		return tags, err
	})
}

// DiscoverGifs lists the posts trending in a tag, or across RedGIFs when there's no query.
func DiscoverGifs(ctx context.Context, query string) ([]DiscoveredGif, error) {
	// RedGIFs retired its trending-posts list, so the week's top posts stand in for it.
	endpoint := "/gifs/search?" + url.Values{"type": {"g"}, "order": {"top7"}, "count": {"40"}, "page": {"1"}}.Encode()
	if query != "" {
		endpoint = "/gifs/search?" + url.Values{"type": {"g"}, "order": {"trending"}, "count": {"40"}, "tags": {query}}.Encode()
	}

	return discoveredGifs(ctx, endpoint)
}

// PeekRedgifs lists the latest posts of a profile, tag or niche before anyone follows it.
func PeekRedgifs(ctx context.Context, kind, name string) ([]DiscoveredGif, error) {
	return discoveredGifs(ctx, followEndpoint(models.RedgifsFollow{Kind: kind, Name: name}))
}

func discoveredGifs(ctx context.Context, endpoint string) ([]DiscoveredGif, error) {
	return discovered(ctx, endpoint, func(ctx context.Context, endpoint string) ([]DiscoveredGif, error) {
		page, err := redgifsGet[redgifsPage](ctx, endpoint)
		gifs := []DiscoveredGif{}
		for _, gif := range page.Gifs {
			if redgifsGifID.MatchString(gif.ID) {
				gifs = append(gifs, gif.discovered())
			}
		}

		return gifs, err
	})
}

func (g redgifsGif) discovered() DiscoveredGif {
	found := DiscoveredGif{
		ID:          strings.ToLower(g.ID),
		UserName:    g.UserName,
		Description: strings.TrimSpace(deref(g.Description)),
		Tags:        cmpNil(g.Tags),
		Width:       g.Width,
		Height:      g.Height,
		HasAudio:    g.HasAudio,
		Image:       firstOf(g.URLs.Thumbnail, g.URLs.Poster),
	}
	if g.Duration != nil {
		found.DurationMs = int64(*g.Duration * 1000)
	}

	return found
}

// ValidRedgifsID reports whether id looks like a RedGIFs post id.
func ValidRedgifsID(id string) bool {
	return redgifsGifID.MatchString(id)
}

// RecordRedgifsGif stores a post someone found while browsing, so it can be saved like a followed one.
func RecordRedgifsGif(ctx context.Context, id string) (models.RedgifsPost, error) {
	post, err := model.Query[models.RedgifsPost]().WhereEq("redgifs_id", strings.ToLower(id)).First(ctx)
	if !errors.Is(err, sql.ErrNoRows) {
		return post, err
	}
	answer, err := redgifsGet[struct {
		Gif redgifsGif `json:"gif"`
	}](ctx, "/gifs/"+url.PathEscape(strings.ToLower(id)))
	if err != nil {
		return post, err
	}
	answer.Gif.ID = strings.ToLower(answer.Gif.ID)

	return recordRedgifsPost(ctx, answer.Gif)
}

// OpenRedgifsImage reads a thumbnail or avatar from RedGIFs' own image hosts, so browsing
// never sends the browser to RedGIFs.
func OpenRedgifsImage(ctx context.Context, source string) (*http.Response, error) {
	link, err := url.Parse(source)
	if err != nil || link.Scheme != "https" || link.User != nil || link.Port() != "" ||
		(link.Hostname() != "redgifs.com" && !strings.HasSuffix(link.Hostname(), ".redgifs.com")) {
		return nil, errors.New("not a redgifs image")
	}

	return services.From(ctx).Web.Timeout(20*time.Second).Stream(ctx, http.MethodGet, link.String())
}
