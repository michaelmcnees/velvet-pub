package feature_test

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

// connectClaude creates a key through the Account page. Velvet shows a key only once, in the
// flash, so the test swaps in a key it knows.
func connectClaude(t *testing.T, client *laraveltest.Client, user *models.User) string {
	t.Helper()
	client.WithoutRedirects().ActingAs(user).Post("/account/tokens", url.Values{"name": {"Claude"}}).AssertFound()
	client.ActingAs(user).Get("/account/tokens").AssertOK().AssertInertia("Tokens/Index").AssertProp("tokens.0.name", "Claude")

	token := "velvet_test" + strconv.FormatInt(user.ID, 10)
	if _, err := db.Exec(client.Context(), "update api_tokens set token_hash = encode(sha256(convert_to(?, 'UTF8')), 'hex') where user_id = ?", token, user.ID); err != nil {
		t.Fatal(err)
	}

	return token
}

type toolCall struct {
	Result struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
		IsError bool `json:"isError"`
	} `json:"result"`
}

func callTool(t *testing.T, client *laraveltest.Client, token, name string, args map[string]any) (map[string]any, bool) {
	t.Helper()
	res := client.WithToken(token).PostJSON("/api/mcp", map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": name, "arguments": args},
	}).AssertOK()
	call := res.JSON[toolCall]()
	if len(call.Result.Content) == 0 {
		t.Fatalf("%s returned no content", name)
	}
	var out map[string]any
	if err := json.Unmarshal([]byte(call.Result.Content[0].Text), &out); err != nil {
		var list []any
		if json.Unmarshal([]byte(call.Result.Content[0].Text), &list) == nil {
			return map[string]any{"list": list}, call.Result.IsError
		}
		t.Fatal(err)
	}

	return out, call.Result.IsError
}

func TestClaudeNeedsAKeyToReachTheOrganizer(t *testing.T) {
	c := newCatalogue(t)
	token := connectClaude(t, c.client, &c.user)

	c.client.PostJSON("/api/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"}).AssertUnauthorized()
	c.client.WithToken("velvet_wrong").PostJSON("/api/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"}).AssertUnauthorized()

	c.client.WithToken(token).PostJSON("/api/mcp", map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": "initialize",
		"params": map[string]any{"protocolVersion": "2025-06-18", "capabilities": map[string]any{}, "clientInfo": map[string]any{"name": "test", "version": "1"}},
	}).AssertOK().AssertJSONPath("result.protocolVersion", "2025-06-18").AssertJSONPath("result.serverInfo.name", "velvet")

	c.client.WithToken(token).PostJSON("/api/mcp", map[string]any{"jsonrpc": "2.0", "method": "notifications/initialized"}).AssertStatus(202)
	c.client.WithToken(token).PostJSON("/api/mcp", map[string]any{"jsonrpc": "2.0", "id": 2, "method": "tools/list"}).
		AssertOK().AssertJSONPath("result.tools.0.name", "list_libraries")
	c.client.PostJSON("/api/mcp/"+token, map[string]any{"jsonrpc": "2.0", "id": 3, "method": "ping"}).AssertOK()
	c.client.AssertDatabaseMissing("api_tokens", db.Values{"last_used_at": nil})
}

func TestHomemadeFilesNeverReachTheOrganizer(t *testing.T) {
	c := newCatalogue(t)
	token := connectClaude(t, c.client, &c.user)
	homemade := models.Library{Name: "Ours", Path: t.TempDir(), Kind: models.LibraryHomemade}
	if err := model.Create(c.client.Context(), &homemade); err != nil {
		t.Fatal(err)
	}
	private := models.MediaItem{LibraryID: homemade.ID, Path: "Ana Rose/us.jpg", Kind: models.MediaPhoto}
	if err := model.Create(c.client.Context(), &private); err != nil {
		t.Fatal(err)
	}

	libraries, _ := callTool(t, c.client, token, "list_libraries", nil)
	if len(libraries["list"].([]any)) != 1 {
		t.Fatalf("only the general library should show, got %v", libraries)
	}
	found, _ := callTool(t, c.client, token, "find_files", map[string]any{"ids": []int64{private.ID}})
	if found["total"].(float64) != 0 {
		t.Fatalf("homemade file leaked: %v", found)
	}
	callTool(t, c.client, token, "update_files", map[string]any{"ids": []int64{private.ID}, "add_tags": []string{"leak"}})
	callTool(t, c.client, token, "trash_files", map[string]any{"ids": []int64{private.ID}})
	c.client.AssertDatabaseCount("media_item_tag", 1)
	c.client.AssertDatabaseHas("media_items", db.Values{"id": private.ID, "trashed_at": nil})
}

func TestClaudeCanMoveFilesAndUndoTheMove(t *testing.T) {
	c := newCatalogue(t)
	token := connectClaude(t, c.client, &c.user)
	writePhoto(t, filepath.Join(c.library.Path, "loose.jpg"), 4)
	loose := models.MediaItem{LibraryID: c.library.ID, Path: "loose.jpg", Kind: models.MediaPhoto}
	if err := model.Create(c.client.Context(), &loose); err != nil {
		t.Fatal(err)
	}

	moved, failed := callTool(t, c.client, token, "move_files", map[string]any{"ids": []int64{loose.ID}, "folder": "Ana Rose/../../Beach"})
	if failed || moved["moved"].(float64) != 1 {
		t.Fatalf("move failed: %v", moved)
	}
	c.client.AssertDatabaseHas("media_items", db.Values{"id": loose.ID, "path": "Beach/loose.jpg"})
	if _, err := os.Stat(filepath.Join(c.library.Path, "Beach", "loose.jpg")); err != nil {
		t.Fatal(err)
	}

	if undone, failed := callTool(t, c.client, token, "undo_move", map[string]any{"batch": moved["batch"]}); failed || undone["moved"].(float64) != 1 {
		t.Fatalf("undo failed: %v", undone)
	}
	c.client.AssertDatabaseHas("media_items", db.Values{"id": loose.ID, "path": "loose.jpg"})
	if _, err := os.Stat(filepath.Join(c.library.Path, "loose.jpg")); err != nil {
		t.Fatal(err)
	}
}

func TestClaudeCanMergeCreatorsKeepingTheOldNameAsAnAlias(t *testing.T) {
	c := newCatalogue(t)
	token := connectClaude(t, c.client, &c.user)
	callTool(t, c.client, token, "update_files", map[string]any{"ids": []int64{c.studio.ID}, "add_creators": []string{"ana_rose"}})

	merged, failed := callTool(t, c.client, token, "merge_names", map[string]any{"kind": "creators", "from": []string{"ana_rose"}, "into": "Ana Rose"})
	if failed || merged["merged"].(float64) != 1 {
		t.Fatalf("merge failed: %v", merged)
	}
	c.client.AssertDatabaseCount("creators", 1)
	c.client.AssertDatabaseHas("creator_aliases", db.Values{"creator_id": c.ana.ID, "alias": "ana_rose"})
	c.client.AssertDatabaseHas("creator_media_item", db.Values{"creator_id": c.ana.ID, "media_item_id": c.studio.ID})
}

func TestKeysCanOnlyBeDisconnectedByTheirOwner(t *testing.T) {
	c := newCatalogue(t)
	other := c.client.Create(factories.User)
	connectClaude(t, c.client, &c.user)
	key, err := model.Query[models.APIToken]().First(c.client.Context())
	if err != nil {
		t.Fatal(err)
	}

	c.client.ActingAs(&other).Delete("/account/tokens/" + strconv.FormatInt(key.ID, 10)).AssertForbidden()
	c.client.WithoutRedirects().ActingAs(&c.user).Delete("/account/tokens/" + strconv.FormatInt(key.ID, 10)).AssertFound()
	c.client.AssertDatabaseCount("api_tokens", 0)
}
