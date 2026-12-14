package actions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/net/html"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

// PageDetails is what a bookmarked page says about itself.
type PageDetails struct {
	Title string
	Image string
	Embed string
}

const (
	pageLimit  = 2 << 20
	imageLimit = 15 << 20
)

func checkWebURL(u *url.URL) error {
	if u.Scheme != "http" && u.Scheme != "https" {
		return errors.New("only web links can be bookmarked")
	}
	host := u.Hostname()
	if host == "" || host == "localhost" || strings.HasSuffix(host, ".local") || strings.HasSuffix(host, ".internal") || strings.HasSuffix(host, ".lan") {
		return services.ErrPrivateAddress
	}
	if ip := net.ParseIP(host); ip != nil && !services.PublicIP(ip) {
		return services.ErrPrivateAddress
	}

	return nil
}

// ParseBookmarkURL checks a pasted link and returns it tidied, with the site's name.
func ParseBookmarkURL(raw string) (*url.URL, string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return nil, "", errors.New("that doesn't look like a link")
	}
	if err := checkWebURL(u); err != nil {
		return nil, "", err
	}
	u.Fragment = ""

	return u, strings.TrimPrefix(strings.ToLower(u.Hostname()), "www."), nil
}

func fetch(ctx context.Context, target string, limit int64) ([]byte, string, error) {
	u, err := url.Parse(target)
	if err != nil {
		return nil, "", err
	}
	if err := checkWebURL(u); err != nil {
		return nil, "", err
	}

	res, err := services.From(ctx).Web.CheckRedirect(func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return errors.New("too many redirects")
		}
		return checkWebURL(req.URL)
	}).Header("Accept", "text/html,application/xhtml+xml,image/*;q=0.9,*/*;q=0.8").Stream(ctx, http.MethodGet, target)
	if err != nil {
		return nil, "", err
	}
	defer res.Body.Close()
	if res.StatusCode >= 400 {
		// A little of the refusal goes into the error, which is logged, to tell a shop's bot
		// wall from a missing page.
		snippet, _ := io.ReadAll(io.LimitReader(res.Body, 400))
		return nil, "", fmt.Errorf("%s answered %s: %.160s", u.Host, res.Status, strings.Join(strings.Fields(string(snippet)), " "))
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, limit))

	return body, res.Header.Get("Content-Type"), err
}

// ReadPage fetches a page and picks out its title, preview image and official embed player:
// the oEmbed player a site advertises, its twitter:player card, or an HTML og:video.
func ReadPage(ctx context.Context, page *url.URL) (PageDetails, error) {
	var details PageDetails
	body, _, err := fetch(ctx, page.String(), pageLimit)
	if err != nil {
		return details, err
	}

	meta := map[string]string{}
	var oembed string
	var title strings.Builder
	inTitle := false
	tokens := html.NewTokenizer(strings.NewReader(string(body)))
	for {
		kind := tokens.Next()
		if kind == html.ErrorToken {
			break
		}
		token := tokens.Token()
		switch {
		case kind == html.StartTagToken && token.Data == "title":
			inTitle = true
		case kind == html.EndTagToken && token.Data == "title":
			inTitle = false
		case kind == html.TextToken && inTitle:
			title.WriteString(token.Data)
		case (kind == html.StartTagToken || kind == html.SelfClosingTagToken) && token.Data == "meta":
			key, content := "", ""
			for _, attr := range token.Attr {
				switch attr.Key {
				case "property", "name":
					key = strings.ToLower(attr.Val)
				case "content":
					content = attr.Val
				}
			}
			if key != "" && meta[key] == "" {
				meta[key] = strings.TrimSpace(content)
			}
		case (kind == html.StartTagToken || kind == html.SelfClosingTagToken) && token.Data == "link":
			attrs := map[string]string{}
			for _, attr := range token.Attr {
				attrs[attr.Key] = attr.Val
			}
			if attrs["rel"] == "alternate" && attrs["type"] == "application/json+oembed" && oembed == "" {
				oembed = attrs["href"]
			}
		}
		if kind == html.EndTagToken && token.Data == "head" {
			break
		}
	}

	details.Title = firstOf(meta["og:title"], meta["twitter:title"], strings.TrimSpace(title.String()))
	details.Image = resolve(page, firstOf(meta["og:image:secure_url"], meta["og:image"], meta["twitter:image"]))

	if oembed != "" {
		details.Embed = oembedPlayer(ctx, resolve(page, oembed))
	}
	if details.Embed == "" {
		details.Embed = resolve(page, meta["twitter:player"])
	}
	if details.Embed == "" && strings.Contains(meta["og:video:type"], "html") {
		details.Embed = resolve(page, firstOf(meta["og:video:secure_url"], meta["og:video:url"], meta["og:video"]))
	}
	if !strings.HasPrefix(details.Embed, "https://") {
		details.Embed = ""
	}

	return details, nil
}

var iframeSrc = regexp.MustCompile(`(?i)<iframe[^>]+src=["']([^"']+)["']`)

func oembedPlayer(ctx context.Context, endpoint string) string {
	body, _, err := fetch(ctx, endpoint, pageLimit)
	if err != nil {
		return ""
	}
	var parsed struct {
		HTML string `json:"html"`
	}
	if json.Unmarshal(body, &parsed) != nil {
		return ""
	}
	if match := iframeSrc.FindStringSubmatch(parsed.HTML); match != nil {
		return html.UnescapeString(match[1])
	}

	return ""
}

func resolve(base *url.URL, ref string) string {
	if ref == "" {
		return ""
	}
	u, err := base.Parse(ref)
	if err != nil || checkWebURL(u) != nil {
		return ""
	}

	return u.String()
}

func firstOf(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}

	return ""
}

// SaveBookmarkThumbnail downloads a page's preview image and keeps a small copy in the cache.
func SaveBookmarkThumbnail(ctx context.Context, bookmark *models.Bookmark, image string) error {
	if image == "" {
		return nil
	}
	body, contentType, err := fetch(ctx, image, imageLimit)
	if err != nil {
		return err
	}
	if !strings.HasPrefix(contentType, "image/") {
		return fmt.Errorf("the preview is %s, not an image", contentType)
	}

	download, err := os.CreateTemp("", "velvet-bookmark-*")
	if err != nil {
		return err
	}
	defer os.Remove(download.Name())
	if _, err := download.Write(body); err != nil {
		download.Close()
		return err
	}
	download.Close()

	thumbnail := filepath.Join("bookmarks", strconv.FormatInt(bookmark.ID, 10)+".webp")
	if err := renderThumbnail(ctx, &models.MediaItem{Kind: models.MediaPhoto}, download.Name(), CachePath(ctx, thumbnail)); err != nil {
		return err
	}
	bookmark.ThumbnailPath = &thumbnail

	return model.Save(ctx, bookmark)
}

// SetBookmarkNames replaces a bookmark's tags and creators, creating names that are new.
func SetBookmarkNames(ctx context.Context, bookmark *models.Bookmark, tags, creators []string) error {
	for _, names := range []struct {
		table, pivot, column string
		values               []string
	}{
		{"tags", "bookmark_tag", "tag_id", tags},
		{"creators", "bookmark_creator", "creator_id", creators},
	} {
		ids, err := namedIDs(ctx, names.table, names.values)
		if err != nil {
			return err
		}
		if _, err := db.Table(names.pivot).WhereEq("bookmark_id", bookmark.ID).Delete(ctx); err != nil {
			return err
		}
		rows := make([]db.Values, len(ids))
		for i, id := range ids {
			rows[i] = db.Values{"bookmark_id": bookmark.ID, names.column: id}
		}
		if len(rows) > 0 {
			if _, err := db.Table(names.pivot).InsertOrIgnore(ctx, rows...); err != nil {
				return err
			}
		}
	}

	return nil
}
