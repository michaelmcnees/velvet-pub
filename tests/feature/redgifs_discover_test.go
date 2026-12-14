package feature_test

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/actions"
	"app/database/factories"
	"app/jobs"
	"app/models"
)

func TestDiscoverSearchesRedgifsNichesCreatorsTagsAndPosts(t *testing.T) {
	client, root := newMediaClient(t)
	user := client.Create(factories.User)
	writePhoto(t, filepath.Join(root, "poster.jpg"), 90)
	poster, err := os.ReadFile(filepath.Join(root, "poster.jpg"))
	if err != nil {
		t.Fatal(err)
	}
	fake := httpclienttest.New(client).
		Respond("api.redgifs.com/v2/auth/temporary", httpclienttest.JSON(map[string]string{"token": "temp"})).
		Respond("api.redgifs.com/v2/niches/search*", httpclienttest.JSON(map[string]any{"niches": []map[string]any{
			{"id": "golden-hour", "name": "Golden Hour", "gifs": 1200, "subscribers": 5400, "thumbnail": "https://media.redgifs.com/golden.jpg"},
			{"id": "../bad", "name": "Bad"},
		}})).
		Respond("api.redgifs.com/v1/creators/search*", httpclienttest.JSON(map[string]any{"items": []map[string]any{
			{"username": "Sunny", "gifs": 40, "followers": 900, "verified": true, "profileImageUrl": "https://userpic.redgifs.com/sunny.png"},
		}})).
		Respond("api.redgifs.com/v1/users/*", httpclienttest.Text("not found").WithStatus(http.StatusNotFound)).
		Respond("api.redgifs.com/v2/search/suggest*", httpclienttest.JSON([]map[string]any{
			{"text": "golden", "type": "tag", "gifs": 300},
		})).
		Respond("api.redgifs.com/v2/gifs/search*", httpclienttest.JSON(map[string]any{"gifs": []map[string]any{
			redgifsGif("glowingdawn", "sunny", 1765000000, 1080, 1920),
		}})).
		Respond("api.redgifs.com/v2/users/*", httpclienttest.JSON(map[string]any{"gifs": []map[string]any{
			redgifsGif("glowingdawn", "sunny", 1765000000, 1080, 1920),
		}})).
		Respond("media.redgifs.com/*", httpclienttest.Text("").WithBody(poster).WithHeader("Content-Type", "image/jpeg")).
		PreventStrayRequests()

	page := client.ActingAs(&user).Get("/following/discover?q=golden").AssertOK().
		AssertInertia("Following/Discover").
		AssertProp("query", "golden").
		AssertDeferred("niches").AssertPropMissing("niches")
	page.LoadDeferredProps().
		AssertProp("niches.items.0.id", "golden-hour").
		AssertPropMissing("niches.items.1").
		AssertProp("creators.items.0.name", "sunny").
		AssertProp("tags.items.0.name", "golden").
		AssertProp("gifs.items.0.id", "glowingdawn").
		AssertProp("gifs.failed", false)

	// With nothing searched, the week's top posts fill both the posts and the tags.
	client.ActingAs(&user).Get("/following/discover").AssertOK().LoadDeferredProps().
		AssertProp("gifs.items.0.id", "glowingdawn").
		AssertProp("tags.items.0.name", "Outdoor").
		AssertProp("tags.failed", false)
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.Contains(req.URL, "/v2/gifs/search") && strings.Contains(req.URL, "order=top7")
	})

	client.ActingAs(&user).Get("/following/discover/creator/Sunny").AssertOK().
		AssertInertia("Following/Peek").AssertProp("name", "sunny").
		LoadDeferredProps().AssertProp("gifs.items.0.user_name", "sunny")
	client.ActingAs(&user).Get("/following/discover/creator/..%2Fetc").AssertNotFound()

	client.ActingAs(&user).Get("/following/discover/images?src=https://media.redgifs.com/golden.jpg").AssertOK().
		AssertHeader("Content-Type", "image/jpeg")
	client.ActingAs(&user).Get("/following/discover/images?src=https://evil.example/x.jpg").AssertNotFound()
	client.ActingAs(&user).Get("/following/discover/images?src=http://media.redgifs.com/x.jpg").AssertNotFound()

	fake.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.Contains(req.URL, "/v1/creators/search") && strings.Contains(req.URL, "tags=golden")
	})
}

func TestDiscoverSaysSoWhenRedgifsIsDown(t *testing.T) {
	client, _ := newMediaClient(t)
	user := client.Create(factories.User)
	httpclienttest.New(client).
		Respond("api.redgifs.com/*", httpclienttest.Text("down").WithStatus(http.StatusServiceUnavailable)).
		PreventStrayRequests()

	client.ActingAs(&user).Get("/following/discover").AssertOK().
		LoadDeferredProps().
		AssertProp("niches.failed", true).
		AssertProp("gifs.failed", true)
}

func TestSavingADiscoveredPostQueuesItsDownload(t *testing.T) {
	client, root := newMediaClient(t)
	user := client.Create(factories.User)
	queued := queuetest.New(client)
	fakeRedgifs(t, client, root, redgifsGif("glowingdawn", "sunny", 1765000000, 1080, 1920))

	client.WithoutRedirects().ActingAs(&user).Post("/following/discover/gifs/glowingdawn/save", nil).AssertFound()
	if pushed := queued.Pushed[jobs.SaveRedgifsPost](); len(pushed) != 0 {
		t.Fatalf("saved without a library chosen: %v", pushed)
	}

	library := createLibrary(t, client, root, models.LibraryGeneral)
	if err := model.Create(client.Context(), &models.RedgifsSettings{LibraryID: &library.ID, Folder: "RedGIFs"}); err != nil {
		t.Fatal(err)
	}
	client.WithoutRedirects().ActingAs(&user).Post("/following/discover/gifs/glowingdawn/save", nil).AssertFound()
	client.WithoutRedirects().ActingAs(&user).Post("/following/discover/gifs/..%2Fx/save", nil).AssertNotFound()

	post, err := model.Query[models.RedgifsPost]().WhereEq("redgifs_id", "glowingdawn").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if pushed := queued.Pushed[jobs.SaveRedgifsPost](); len(pushed) != 1 || pushed[0].Job.PostID != post.ID {
		t.Fatalf("pushed %v", pushed)
	}

	// Nothing follows a post saved from Discover, so it may be tidied away before its download runs.
	if err := actions.PruneRedgifsPosts(client.Context()); err != nil {
		t.Fatal(err)
	}
	if err := queued.Pushed[jobs.SaveRedgifsPost]()[0].Job.Handle(client.Context()); err != nil {
		t.Fatal(err)
	}
	if body, err := os.ReadFile(filepath.Join(library.Path, "RedGIFs", "sunny", "glowingdawn.mp4")); err != nil || string(body) != "video bytes" {
		t.Fatalf("file = %q, %v", body, err)
	}

	client.ActingAs(&user).Get("/following/discover/gifs/glowingdawn/video").AssertOK().AssertSee("video bytes")
}
