package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/jobs"
	"app/models"
)

func TestTheIPhoneShortcutUploadsWithAnUploadKey(t *testing.T) {
	client, root := newMediaClient(t)
	queue := queuetest.New(client)
	member := client.Create(factories.User)
	library := createLibrary(t, client, root, models.LibraryHomemade)
	client.TravelTo(time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC))

	client.WithoutRedirects().ActingAs(&member).Post("/uploads/shortcut", url.Values{"name": {"My iPhone"}}).AssertFound()
	client.ActingAs(&member).Get("/uploads/shortcut").AssertOK().AssertInertia("Uploads/Shortcut").
		AssertProp("keys.0.name", "My iPhone").AssertProp("libraries.0.id", library.ID)
	// Upload keys stay off the Connect Claude page.
	client.ActingAs(&member).Get("/account/tokens").AssertOK().AssertPropMissing("tokens.0")

	key := "velvet_shortcut"
	if _, err := db.Exec(client.Context(), "update api_tokens set token_hash = encode(sha256(convert_to(?, 'UTF8')), 'hex') where user_id = ?", key, member.ID); err != nil {
		t.Fatal(err)
	}
	endpoint := fmt.Sprintf("/api/uploads/%d", library.ID)

	client.WithToken(key).Upload(endpoint, nil, webtest.FakeImage("file", "IMG_0100.png", 32, 32)).AssertOK()

	client.AssertDatabaseHas("media_items", db.Values{"library_id": library.ID, "path": "Uploads/2026-12/IMG_0100.png", "kind": "photo"})
	queue.AssertPushedTimes[jobs.ProcessMediaItem](1)
}

func TestUploadKeysAndClaudeKeysStayApart(t *testing.T) {
	client, root := newMediaClient(t)
	queuetest.New(client)
	member := client.Create(factories.User)
	library := createLibrary(t, client, root, models.LibraryGeneral)
	claudeKey := connectClaude(t, client, &member)
	endpoint := fmt.Sprintf("/api/uploads/%d", library.ID)

	client.WithToken(claudeKey).Upload(endpoint, nil, webtest.FakeImage("file", "a.png", 8, 8)).AssertUnauthorized()
	client.Upload(endpoint, nil, webtest.FakeImage("file", "a.png", 8, 8)).AssertUnauthorized()

	client.WithoutRedirects().ActingAs(&member).Post("/uploads/shortcut", url.Values{"name": {"Phone"}}).AssertFound()
	if _, err := db.Exec(client.Context(), "update api_tokens set token_hash = encode(sha256(convert_to('velvet_up', 'UTF8')), 'hex') where scope = 'uploads'"); err != nil {
		t.Fatal(err)
	}
	client.WithToken("velvet_up").PostJSON("/api/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"}).AssertUnauthorized()

	client.AssertDatabaseCount("media_items", 0)
}
