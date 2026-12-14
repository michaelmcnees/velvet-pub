package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

// Moods a diary entry can carry.
var DiaryMoods = []string{"tender", "playful", "passionate", "adventurous", "lazy", "wild"}

// A DiaryEntry is one person's note about a day, kept to themselves unless they share it.
type DiaryEntry struct {
	ID         int64     `json:"id"`
	UserID     int64     `json:"user_id"`
	HappenedOn time.Time `json:"happened_on"`
	Title      *string   `json:"title"`
	Body       string    `json:"body"`
	Mood       *string   `json:"mood"`
	Private    bool      `json:"private"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	User  *User       `json:"user,omitzero" model:"belongs_to"`
	Media []MediaItem `json:"media,omitzero" model:"belongs_to_many,table=diary_entry_media,parent_column=diary_entry_id,related_column=media_item_id"`
	Toys  []Toy       `json:"toys,omitzero" model:"belongs_to_many,table=diary_entry_toy,parent_column=diary_entry_id,related_column=toy_id"`
}

func ViewDiaryEntry(entry *DiaryEntry) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if entry.Private && entry.UserID != user.ID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}

// Only the writer edits or deletes an entry, even a shared one.
func WriteDiaryEntry(entry *DiaryEntry) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if entry.Private && entry.UserID != user.ID {
			return auth.DenyAsNotFound()
		}

		return auth.Allow(entry.UserID == user.ID)
	}
}
