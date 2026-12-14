package feature_test

import (
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/actions"
	"app/database/factories"
	"app/jobs"
	"app/models"
)

func redgifsGif(id, user string, created int64, width, height int) map[string]any {
	return map[string]any{
		"id": id, "createDate": created, "hasAudio": true, "width": width, "height": height, "duration": 12.5,
		"tags": []string{"Outdoor", "Solo"}, "userName": user, "description": "Sunset " + id,
		"urls": map[string]any{
			"poster": "https://media.redgifs.com/" + id + "-poster.jpg",
			"hd":     "https://media.redgifs.com/" + id + ".mp4",
		},
	}
}

func fakeRedgifs(t *testing.T, client *laraveltest.Client, root string, gifs ...map[string]any) *httpclienttest.Fake {
	return fakeRedgifsFeed(t, client, root, &gifs)
}

func fakeRedgifsFeed(t *testing.T, client *laraveltest.Client, root string, feed *[]map[string]any) *httpclienttest.Fake {
	t.Helper()
	writePhoto(t, filepath.Join(root, "poster.jpg"), 90)
	poster, err := os.ReadFile(filepath.Join(root, "poster.jpg"))
	if err != nil {
		t.Fatal(err)
	}

	return httpclienttest.New(client).
		Respond("api.redgifs.com/v2/auth/temporary", httpclienttest.JSON(map[string]string{"token": "temp"})).
		Respond("api.redgifs.com/v2/niches/*", httpclienttest.AnswerFunc(func(*httpclienttest.Request) httpclienttest.Answer {
			return httpclienttest.JSON(map[string]any{"gifs": *feed})
		})).
		Respond("api.redgifs.com/v2/users/*", httpclienttest.AnswerFunc(func(*httpclienttest.Request) httpclienttest.Answer {
			return httpclienttest.JSON(map[string]any{"gifs": *feed})
		})).
		Respond("api.redgifs.com/v2/gifs/*", httpclienttest.AnswerFunc(func(*httpclienttest.Request) httpclienttest.Answer {
			return httpclienttest.JSON(map[string]any{"gif": (*feed)[0]})
		})).
		Respond("media.redgifs.com/*-poster.jpg", httpclienttest.Text("").WithBody(poster).WithHeader("Content-Type", "image/jpeg")).
		Respond("media.redgifs.com/*.mp4", httpclienttest.AnswerFunc(func(req *httpclienttest.Request) httpclienttest.Answer {
			if req.Header.Get("Range") == "bytes=0-4" {
				return httpclienttest.Text("video").WithStatus(http.StatusPartialContent).
					WithHeader("Content-Range", "bytes 0-4/11").WithHeader("Content-Length", "5")
			}
			return httpclienttest.Text("video bytes").WithHeader("Content-Type", "video/mp4")
		})).
		PreventStrayRequests()
}

func TestFollowingAProfileFillsTheFeed(t *testing.T) {
	client, root := newMediaClient(t)
	alex := client.Create(factories.User)
	sam := client.Create(factories.User)
	queued := queuetest.New(client)
	fake := fakeRedgifs(t, client, root,
		redgifsGif("tallsunset", "golden", 1765000000, 1080, 1920),
		redgifsGif("widesunset", "golden", 1764000000, 1920, 1080),
	)

	client.WithoutRedirects().ActingAs(&alex).Post("/following/follows", url.Values{"kind": {"creator"}, "name": {"https://www.redgifs.com/users/Golden"}}).AssertFound()
	client.WithoutRedirects().ActingAs(&alex).Post("/following/follows", url.Values{"kind": {"creator"}, "name": {"@golden"}}).AssertInvalid("name")
	client.WithoutRedirects().ActingAs(&alex).Post("/following/follows", url.Values{"kind": {"creator"}, "name": {"../etc"}}).AssertInvalid("name")

	pushed := queued.Pushed[jobs.CheckRedgifsFollow]()
	if len(pushed) != 1 {
		t.Fatalf("pushed = %+v", pushed)
	}
	if err := pushed[0].Job.Handle(client.Context()); err != nil {
		t.Fatal(err)
	}
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.Contains(req.URL, "/v2/users/golden/search") && req.Header.Get("Authorization") == "Bearer temp"
	})
	client.AssertDatabaseCount("redgifs_posts", 2)

	client.ActingAs(&alex).Get("/following").AssertOK().AssertInertia("Following/Index").
		AssertProp("posts.data.0.redgifs_id", "tallsunset").
		AssertProp("posts.data.0.tags.0", "Outdoor").
		AssertProp("posts.data.1.redgifs_id", "widesunset")
	client.ActingAs(&alex).Get("/following?shape=horizontal").AssertProp("posts.data.0.redgifs_id", "widesunset").AssertPropMissing("posts.data.1")

	post, err := model.Query[models.RedgifsPost]().WhereEq("redgifs_id", "tallsunset").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&alex).Get("/following/posts/" + fmtInt(post.ID) + "/thumbnail").AssertOK()
	wide, err := model.Query[models.RedgifsPost]().WhereEq("redgifs_id", "widesunset").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&alex).Get("/following/reel").AssertInertia("Following/Reel").AssertProp("posts.data.1.id", wide.ID)

	// A post opens like a library file, with the newer and older posts either side of it.
	client.ActingAs(&alex).Get("/following/posts/"+fmtInt(wide.ID)).AssertOK().AssertInertia("Following/Show").
		AssertProp("previous", post.ID).AssertProp("next", nil).AssertProp("following", true)
	client.ActingAs(&alex).Get("/following/posts/"+fmtInt(post.ID)).AssertProp("previous", nil).AssertProp("next", wide.ID)

	// Follows are personal: Sam's feed is empty and Alex's posts aren't hers to open.
	client.ActingAs(&sam).Get("/following").AssertOK().AssertPropMissing("posts.data.0")
	client.ActingAs(&sam).Get("/following/posts/" + fmtInt(post.ID) + "/thumbnail").AssertNotFound()
	follow, err := model.Query[models.RedgifsFollow]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.WithoutRedirects().ActingAs(&sam).Delete("/following/follows/" + fmtInt(follow.ID)).AssertNotFound()

	client.WithoutRedirects().ActingAs(&alex).Delete("/following/follows/" + fmtInt(follow.ID)).AssertFound()
	client.AssertDatabaseCount("redgifs_posts", 0)
}

func TestSavingAPostDownloadsItIntoTheChosenLibrary(t *testing.T) {
	client, root := newMediaClient(t)
	user := client.Create(factories.User)
	queued := queuetest.New(client)
	fakeRedgifs(t, client, root, redgifsGif("tallsunset", "golden", 1765000000, 1080, 1920))
	library := createLibrary(t, client, root, models.LibraryGeneral)
	homemade := createLibrary(t, client, root, models.LibraryHomemade)

	follow := models.RedgifsFollow{UserID: user.ID, Kind: models.FollowCreator, Name: "golden"}
	if err := model.Create(client.Context(), &follow); err != nil {
		t.Fatal(err)
	}
	if err := (jobs.CheckRedgifsFollow{FollowID: follow.ID}).Handle(client.Context()); err != nil {
		t.Fatal(err)
	}
	post, err := model.Query[models.RedgifsPost]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.WithoutRedirects().ActingAs(&user).Post("/following/posts/"+fmtInt(post.ID)+"/save", nil).AssertFound()
	queued.AssertNothingPushed()

	client.WithoutRedirects().ActingAs(&user).Put("/redgifs", url.Values{"library_id": {fmtInt(homemade.ID)}, "folder": {"Clips"}}).AssertForbidden()
	user.Role = models.RoleAdmin
	if err := model.Save(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	client.WithoutRedirects().ActingAs(&user).Put("/redgifs", url.Values{"library_id": {fmtInt(homemade.ID)}, "folder": {"Clips"}}).AssertInvalid("library_id")
	client.WithoutRedirects().ActingAs(&user).Put("/redgifs", url.Values{"library_id": {fmtInt(library.ID)}, "folder": {"../outside"}}).AssertInvalid("folder")
	client.WithoutRedirects().ActingAs(&user).Put("/redgifs", url.Values{"library_id": {fmtInt(library.ID)}, "folder": {"Clips"}}).AssertFound()

	client.WithoutRedirects().ActingAs(&user).Post("/following/posts/"+fmtInt(post.ID)+"/save", nil).AssertFound()
	saves := queued.Pushed[jobs.SaveRedgifsPost]()
	if len(saves) != 1 {
		t.Fatalf("saves = %+v", saves)
	}
	if err := saves[0].Job.Handle(client.Context()); err != nil {
		t.Fatal(err)
	}

	relative := filepath.Join("Clips", "golden", "tallsunset.mp4")
	if body, err := os.ReadFile(filepath.Join(library.Path, relative)); err != nil || string(body) != "video bytes" {
		t.Fatalf("file = %q, %v", body, err)
	}
	item, err := model.Query[models.MediaItem]().WhereEq("path", relative).With("creators", "tags").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if item.SourceURL == nil || *item.SourceURL != "https://www.redgifs.com/watch/tallsunset" || item.Title == nil || *item.Title != "Sunset tallsunset" {
		t.Fatalf("item = %+v", item)
	}
	if len(item.Creators) != 1 || item.Creators[0].Name != "golden" || len(item.Tags) != 2 {
		t.Fatalf("creators = %+v tags = %+v", item.Creators, item.Tags)
	}
	client.AssertDatabaseHas("redgifs_posts", db.Values{"id": post.ID, "media_item_id": item.ID})
	queued.AssertPushed(func(job queuetest.Job[jobs.ProcessMediaItem]) bool { return job.Job.MediaItemID == item.ID })
}

func TestAutoSaveOnlyTakesPostsAfterTheFirstCheck(t *testing.T) {
	client, root := newMediaClient(t)
	user := client.Create(factories.User)
	queued := queuetest.New(client)
	gifs := []map[string]any{redgifsGif("first", "golden", 1764000000, 1080, 1920)}
	fakeRedgifsFeed(t, client, root, &gifs)

	follow := models.RedgifsFollow{UserID: user.ID, Kind: models.FollowCreator, Name: "golden", AutoSave: true}
	if err := model.Create(client.Context(), &follow); err != nil {
		t.Fatal(err)
	}
	if err := (jobs.CheckRedgifs{}).Handle(client.Context()); err != nil {
		t.Fatal(err)
	}
	queued.AssertNothingPushed()

	gifs = append([]map[string]any{redgifsGif("second", "golden", 1765000000, 1080, 1920)}, gifs...)
	if err := (jobs.CheckRedgifs{}).Handle(client.Context()); err != nil {
		t.Fatal(err)
	}
	saves := queued.Pushed[jobs.SaveRedgifsPost]()
	if len(saves) != 1 {
		t.Fatalf("saves = %+v", saves)
	}
	second, err := model.Query[models.RedgifsPost]().WhereEq("redgifs_id", "second").First(client.Context())
	if err != nil || saves[0].Job.PostID != second.ID {
		t.Fatalf("saved %+v, want %v (%v)", saves[0].Job, second.ID, err)
	}
}

func TestNichesSuggestCreatorsAndPostsPlayInVelvet(t *testing.T) {
	client, root := newMediaClient(t)
	user := client.Create(factories.User)
	queued := queuetest.New(client)
	fake := fakeRedgifs(t, client, root,
		redgifsGif("first", "golden", 1765000000, 1080, 1920),
		redgifsGif("second", "golden", 1764000000, 1080, 1920),
		redgifsGif("third", "dusk", 1763000000, 1080, 1920),
	)

	client.WithoutRedirects().ActingAs(&user).Post("/following/follows", url.Values{"kind": {"niche"}, "name": {"https://www.redgifs.com/niches/golden-hour?x=1"}}).AssertFound()
	client.WithoutRedirects().ActingAs(&user).Post("/following/follows", url.Values{"kind": {"niche"}, "name": {"Golden Hour"}}).AssertInvalid("name")
	pushed := queued.Pushed[jobs.CheckRedgifsFollow]()
	if len(pushed) != 1 {
		t.Fatalf("pushed = %+v", pushed)
	}
	if err := pushed[0].Job.Handle(client.Context()); err != nil {
		t.Fatal(err)
	}
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.Contains(req.URL, "/v2/niches/golden-hour/gifs")
	})

	client.ActingAs(&user).Get("/following").AssertOK().AssertInertia("Following/Index")
	client.ActingAs(&user).Get("/following?only=suggestions").AssertOK()
	follow := models.RedgifsFollow{UserID: user.ID, Kind: models.FollowCreator, Name: "dusk"}
	if err := model.Create(client.Context(), &follow); err != nil {
		t.Fatal(err)
	}
	suggested, err := actions.SuggestCreators(client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(suggested) != 1 || suggested[0].Name != "golden" || suggested[0].Posts != 2 {
		t.Fatalf("suggested = %+v", suggested)
	}

	post, err := model.Query[models.RedgifsPost]().WhereEq("redgifs_id", "first").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	video := "/following/posts/" + fmtInt(post.ID) + "/video"
	client.ActingAs(&user).Get(video).AssertOK().AssertHeader("Content-Type", "video/mp4").AssertSee("video bytes")
	client.ActingAs(&user).WithHeader("Range", "bytes=0-4").Get(video).
		AssertStatus(http.StatusPartialContent).AssertHeader("Content-Range", "bytes 0-4/11")

	stranger := client.Create(factories.User)
	client.ActingAs(&stranger).Get(video).AssertNotFound()
}
