package models

import "time"

const (
	WishYes   = "yes"
	WishMaybe = "maybe"
	WishNo    = "no"
)

// A Wish is one idea on the yes, no, maybe list. Starter ideas have no author.
type Wish struct {
	ID        int64     `json:"id"`
	Category  string    `json:"category"`
	Text      string    `json:"text"`
	UserID    *int64    `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// A WishAnswer is one person's private answer. Partners only ever see where their answers meet.
type WishAnswer struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	WishID    int64     `json:"wish_id"`
	Answer    string    `json:"answer"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
