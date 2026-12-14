package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

// A PromptCard is one card in a conversation or dare deck. Starter cards have no author.
type PromptCard struct {
	ID        int64     `json:"id"`
	Deck      string    `json:"deck"`
	Text      string    `json:"text"`
	UserID    *int64    `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

var PromptDecks = []string{"talk", "tease", "dream"}

// A DateNight is a planned evening: when, the plan, what to wear, and which toys and ideas to bring.
type DateNight struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	PlannedOn time.Time `json:"planned_on"`
	Title     string    `json:"title"`
	Plan      string    `json:"plan"`
	Outfit    *string   `json:"outfit"`
	Private   bool      `json:"private"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User   *User  `json:"user,omitzero" model:"belongs_to"`
	Toys   []Toy  `json:"toys,omitzero" model:"belongs_to_many,table=date_night_toy,parent_column=date_night_id,related_column=toy_id"`
	Wishes []Wish `json:"wishes,omitzero" model:"belongs_to_many,table=date_night_wish,parent_column=date_night_id,related_column=wish_id"`
}

func ViewDateNight(night *DateNight) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if night.Private && night.UserID != user.ID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}

func WriteDateNight(night *DateNight) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if err := ViewDateNight(night)(ctx, user); err != nil {
			return err
		}

		return auth.Allow(night.UserID == user.ID)
	}
}
