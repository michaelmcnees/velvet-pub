package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

// What a key may do. Claude's keys reach the organizer; upload keys only add files.
const (
	TokenScopeMCP     = "mcp"
	TokenScopeUploads = "uploads"
)

// An APIToken lets a tool such as Claude or an iPhone Shortcut reach Velvet on someone's behalf.
type APIToken struct {
	ID         int64      `json:"id"`
	UserID     int64      `json:"user_id"`
	Name       string     `json:"name"`
	Scope      string     `json:"scope"`
	TokenHash  string     `json:"-"`
	LastUsedAt *time.Time `json:"last_used_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

func (APIToken) TableName() string { return "api_tokens" }

func OwnAPIToken(token *APIToken) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(token.UserID == user.ID)
	}
}
