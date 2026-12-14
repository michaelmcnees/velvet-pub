package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

// A List is one person's private shortlist, like "Watch later", kept apart from curated collections.
type List struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	ItemsCount *int       `json:"items_count,omitzero" model:"count"`
	Items      []ListItem `json:"-" model:"has_many"`
}

type ListItem struct {
	ID          int64     `json:"id"`
	ListID      int64     `json:"list_id"`
	MediaItemID int64     `json:"media_item_id"`
	CreatedAt   time.Time `json:"created_at"`
}

func OwnList(list *List) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if list.UserID != user.ID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}
