package models

import (
	"time"

	"go.laravel.com/db"
)

// RedgifsSettings says where posts saved from RedGIFs land. There is at most one row.
type RedgifsSettings struct {
	ID        int64     `json:"id"`
	LibraryID *int64    `json:"library_id"`
	Folder    string    `json:"folder"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (RedgifsSettings) TableName() string { return "redgifs_settings" }

const (
	FollowCreator = "creator"
	FollowTag     = "tag"
	FollowNiche   = "niche"
)

// A RedgifsFollow is a RedGIFs profile or tag that one person keeps up with.
type RedgifsFollow struct {
	ID        int64      `json:"id"`
	UserID    int64      `json:"user_id"`
	Kind      string     `json:"kind"`
	Name      string     `json:"name"`
	AutoSave  bool       `json:"auto_save"`
	CheckedAt *time.Time `json:"checked_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// A RedgifsPost is a post seen on RedGIFs, kept as its details and a small preview. It plays
// through RedGIFs' own player until someone saves it into a library.
type RedgifsPost struct {
	ID            int64             `json:"id"`
	RedgifsID     string            `json:"redgifs_id" db:"redgifs_id"`
	UserName      string            `json:"user_name"`
	Description   *string           `json:"description"`
	Tags          db.JSON[[]string] `json:"tags"`
	Width         int               `json:"width"`
	Height        int               `json:"height"`
	DurationMs    *int64            `json:"duration_ms"`
	HasAudio      bool              `json:"has_audio"`
	PostedAt      time.Time         `json:"posted_at"`
	ThumbnailPath *string           `json:"-"`
	MediaItemID   *int64            `json:"media_item_id"`
	CreatedAt     time.Time         `json:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at"`
}

func (p RedgifsPost) WatchURL() string { return "https://www.redgifs.com/watch/" + p.RedgifsID }

func (p RedgifsPost) EmbedURL() string { return "https://www.redgifs.com/ifr/" + p.RedgifsID }
