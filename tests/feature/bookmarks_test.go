package feature_test

import (
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

const bookmarkedPage = `<!doctype html><html><head>
<title>Fallback title</title>
<meta property="og:title" content="Golden hour on the pier">
<meta property="og:image" content="/previews/pier.jpg">
<link rel="alternate" type="application/json+oembed" href="https://videos.example.com/oembed?url=x">
</head><body></body></html>`

func TestSavingALinkReadsItsTitlePreviewAndOfficialPlayer(t *testing.T) {
	client, root := newMediaClient(t)
	user := client.Create(factories.User)
	writePhoto(t, filepath.Join(root, "preview.jpg"), 40)
	preview, err := os.ReadFile(filepath.Join(root, "preview.jpg"))
	if err != nil {
		t.Fatal(err)
	}
	httpclienttest.New(client).
		Respond("videos.example.com/watch/*", httpclienttest.Text(bookmarkedPage).WithHeader("Content-Type", "text/html")).
		Respond("videos.example.com/oembed*", httpclienttest.JSON(map[string]string{
			"html": `<iframe src="https://videos.example.com/embed/42" allowfullscreen></iframe>`,
		})).
		Respond("videos.example.com/previews/*", httpclienttest.Text("").WithBody(preview).WithHeader("Content-Type", "image/jpeg")).
		PreventStrayRequests()

	client.WithoutRedirects().ActingAs(&user).Post("/bookmarks", url.Values{"url": {"https://www.videos.example.com/watch/42#t=10"}}).AssertFound()

	bookmark, err := model.Query[models.Bookmark]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if bookmark.Title != "Golden hour on the pier" || bookmark.Site != "videos.example.com" || bookmark.URL != "https://www.videos.example.com/watch/42" {
		t.Fatalf("unexpected bookmark %+v", bookmark)
	}
	if bookmark.EmbedURL == nil || *bookmark.EmbedURL != "https://videos.example.com/embed/42" {
		t.Fatalf("expected the oEmbed player, got %v", bookmark.EmbedURL)
	}
	client.ActingAs(&user).Get("/bookmarks/" + strconv.FormatInt(bookmark.ID, 10) + "/thumbnail").AssertOK()
}

func TestAnUnreadablePageStillSavesAsALink(t *testing.T) {
	client, _ := newMediaClient(t)
	user := client.Create(factories.User)
	httpclienttest.New(client).Respond("*", httpclienttest.Status(403))

	client.WithoutRedirects().ActingAs(&user).Post("/bookmarks", url.Values{"url": {"https://shy.example.org/v/1"}}).AssertFound()

	client.AssertDatabaseHas("bookmarks", db.Values{"title": "shy.example.org", "embed_url": nil, "private": true})
}

func TestBookmarksCannotReachTheHomeNetwork(t *testing.T) {
	client, _ := newMediaClient(t)
	user := client.Create(factories.User)
	fake := httpclienttest.New(client)

	for _, link := range []string{"http://localhost:8080/", "http://192.168.1.10/admin", "http://[::1]/", "file:///etc/passwd", "http://nas.local/"} {
		client.ActingAs(&user).Post("/bookmarks", url.Values{"url": {link}}).AssertInvalid("url")
	}

	fake.AssertNothingSent()
	client.AssertDatabaseCount("bookmarks", 0)
}

func TestPrivateBookmarksStayWithTheirOwner(t *testing.T) {
	client, _ := newMediaClient(t)
	owner := client.Create(factories.User)
	partner := client.Create(factories.User)
	shared := models.Bookmark{UserID: owner.ID, URL: "https://a.example/1", Site: "a.example", Title: "Shared"}
	hidden := models.Bookmark{UserID: owner.ID, URL: "https://a.example/2", Site: "a.example", Title: "Hidden", Private: true}
	for _, b := range []*models.Bookmark{&shared, &hidden} {
		if err := model.Create(client.Context(), b); err != nil {
			t.Fatal(err)
		}
	}

	client.ActingAs(&partner).Get("/bookmarks").AssertOK().AssertProp("bookmarks.data.0.title", "Shared").AssertPropMissing("bookmarks.data.1")
	client.ActingAs(&partner).Get("/bookmarks/" + strconv.FormatInt(hidden.ID, 10)).AssertNotFound()
	client.ActingAs(&partner).Delete("/bookmarks/" + strconv.FormatInt(shared.ID, 10)).AssertForbidden()
	client.ActingAs(&owner).Get("/bookmarks").AssertProp("bookmarks.data.0.title", "Hidden")
}

func TestBookmarksCanBeDescribedAndSearched(t *testing.T) {
	client, _ := newMediaClient(t)
	user := client.Create(factories.User)
	bookmark := models.Bookmark{UserID: user.ID, URL: "https://a.example/1", Site: "a.example", Title: "Untitled", Private: true}
	if err := model.Create(client.Context(), &bookmark); err != nil {
		t.Fatal(err)
	}
	id := strconv.FormatInt(bookmark.ID, 10)

	client.WithoutRedirects().ActingAs(&user).Put("/bookmarks/"+id, url.Values{
		"title":      {"Rooftop at dusk"},
		"notes":      {"Sam's favourite"},
		"tags[]":     {"outdoors", "dusk"},
		"creators[]": {"Ana Rose"},
		"private":    {"false"},
	}).AssertFound()

	client.AssertDatabaseHas("bookmarks", db.Values{"id": bookmark.ID, "title": "Rooftop at dusk", "private": false})
	client.AssertDatabaseCount("bookmark_tag", 2)
	client.ActingAs(&user).Get("/bookmarks?q=ana").AssertProp("bookmarks.data.0.id", bookmark.ID)
	client.ActingAs(&user).Get("/bookmarks?q=favourite").AssertProp("bookmarks.data.0.id", bookmark.ID)
	client.ActingAs(&user).Get("/bookmarks?q=nothing").AssertPropMissing("bookmarks.data.0")
}
