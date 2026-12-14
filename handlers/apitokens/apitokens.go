package apitokens

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

const prefix = "velvet_"

// User finds who an MCP request belongs to from its token: a bearer header, or the last part of
// the URL for MCP clients that can't send headers.
func User(r *web.Request) (*models.User, error) {
	token := r.BearerToken()
	if token == "" {
		token = r.PathValue("token")
	}

	return userFor(r, token, models.TokenScopeMCP)
}

// Uploader finds who an upload belongs to from an upload key in the bearer header.
func Uploader(r *web.Request) (*models.User, error) {
	return userFor(r, r.BearerToken(), models.TokenScopeUploads)
}

func userFor(r *web.Request, token, scope string) (*models.User, error) {
	if !strings.HasPrefix(token, prefix) {
		return nil, nil
	}

	found, err := model.Query[models.APIToken]().WhereEq("token_hash", hash(token)).WhereEq("scope", scope).First(r)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if _, err := db.Table("api_tokens").WhereEq("id", found.ID).Update(r, db.Values{"last_used_at": date.Now(r)}); err != nil {
		return nil, err
	}

	user, err := model.Find[models.User](r, found.UserID)

	return auth.Found(&user, err)
}

func hash(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
}

type NewToken struct {
	Name string `json:"name"`
}

func (f *NewToken) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(100)))
}

func Index(r *web.Request) *web.Response {
	tokens, err := model.Query[models.APIToken]().WhereEq("user_id", models.CurrentUser(r).ID).
		WhereEq("scope", models.TokenScopeMCP).Latest("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Tokens/Index", inertia.Props{"tokens": tokens})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewToken]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := Issue(r, models.CurrentUser(r).ID, form.Name, models.TokenScopeMCP); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("tokens.index")
}

// Issue creates a key and flashes it, since Velvet only keeps its fingerprint.
func Issue(r *web.Request, userID int64, name, scope string) (models.APIToken, error) {
	secret := make([]byte, 24)
	if _, err := rand.Read(secret); err != nil {
		return models.APIToken{}, err
	}
	plain := prefix + hex.EncodeToString(secret)

	token := models.APIToken{UserID: userID, Name: name, Scope: scope, TokenHash: hash(plain)}
	if err := model.Create(r, &token); err != nil {
		return token, err
	}
	inertia.Flash(r, "token", plain)

	return token, nil
}

func Destroy(r *web.Request) *web.Response {
	token, err := model.FromRoute[models.APIToken](r, "token")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.OwnAPIToken(&token)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &token); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", token.Name+" can no longer reach Velvet.")

	return web.Back()
}
