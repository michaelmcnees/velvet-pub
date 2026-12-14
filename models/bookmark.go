package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

// A Bookmark remembers a video somewhere else on the web that can't live in the library.
type Bookmark struct {
	ID            int64     `json:"id"`
	UserID        int64     `json:"user_id"`
	URL           string    `json:"url"`
	Site          string    `json:"site"`
	Title         string    `json:"title"`
	Notes         *string   `json:"notes"`
	EmbedURL      *string   `json:"embed_url"`
	ThumbnailPath *string   `json:"-"`
	Private       bool      `json:"private"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	User     *User     `json:"user,omitzero" model:"belongs_to"`
	Tags     []Tag     `json:"tags,omitzero" model:"belongs_to_many"`
	Creators []Creator `json:"creators,omitzero" model:"belongs_to_many"`
}

// Bookmarks stay with their owner until they choose to share them.
func ViewBookmark(bookmark *Bookmark) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if bookmark.Private && bookmark.UserID != user.ID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}

func EditBookmark(bookmark *Bookmark) auth.Ability[User] {
	return ViewBookmark(bookmark)
}

func DeleteBookmark(bookmark *Bookmark) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(bookmark.UserID == user.ID || user.IsAdmin())
	}
}
