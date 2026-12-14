package models

import (
	"regexp"
	"time"
)

// IntimacySlug is the shape of a position's or guide's slug in Explore. The content itself lives
// in the frontend; the server only keeps each person's marks against it.
var IntimacySlug = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,79}$`)

// An IntimacyMark is one person's private note on a position or guide: want to try, or loved it.
// A partner only ever learns about a want they share.
type IntimacyMark struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Slug      string    `json:"slug"`
	Want      bool      `json:"want"`
	Loved     bool      `json:"loved"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
