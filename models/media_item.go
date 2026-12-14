package models

import (
	"context"
	"path/filepath"
	"time"

	"go.laravel.com/auth"
)

type MediaKind string

const (
	MediaPhoto MediaKind = "photo"
	MediaVideo MediaKind = "video"
)

type MediaItem struct {
	ID         int64     `json:"id"`
	LibraryID  int64     `json:"library_id"`
	Path       string    `json:"path"`
	Kind       MediaKind `json:"kind"`
	Size       int64     `json:"size"`
	ModifiedAt time.Time `json:"modified_at"`
	Oshash     *string   `json:"-"`
	Phash      *int64    `json:"-"`
	// VideoPhash is Stash's perceptual hash of a video, used to match it on StashDB.
	VideoPhash    *string    `json:"-"`
	StashID       *string    `json:"stash_id"`
	IdentifiedAt  *time.Time `json:"-"`
	Width         *int       `json:"width"`
	Height        *int       `json:"height"`
	DurationMs    *int64     `json:"duration_ms"`
	Rotation      *int       `json:"-"`
	ThumbnailPath *string    `json:"-"`
	Title         *string    `json:"title"`
	Details       *string    `json:"details"`
	Date          *time.Time `json:"date"`
	Rating        *int       `json:"rating"`
	// SourceURL is where a file saved from the web came from.
	SourceURL *string `json:"source_url"`
	// Explicitness is how much a photo or video shows, scored on this machine or set by hand.
	Explicitness       *string    `json:"explicitness"`
	ExplicitnessManual bool       `json:"explicitness_manual"`
	ClassifiedAt       *time.Time `json:"-"`
	StudioID           *int64     `json:"studio_id"`
	ProcessedAt        *time.Time `json:"processed_at"`
	MissingAt          *time.Time `json:"missing_at"`
	FailedAt           *time.Time `json:"failed_at"`
	TrashedAt          *time.Time `json:"trashed_at"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`

	Library  *Library  `json:"library,omitzero" model:"belongs_to"`
	Studio   *Studio   `json:"studio,omitzero" model:"belongs_to"`
	Tags     []Tag     `json:"tags,omitzero" model:"belongs_to_many"`
	Creators []Creator `json:"creators,omitzero" model:"belongs_to_many"`
}

func (m MediaItem) DisplayTitle() string {
	if m.Title != nil && *m.Title != "" {
		return *m.Title
	}

	return filepath.Base(m.Path)
}

// Anyone signed in may edit details or move files to the trash, since the trash can be undone.
func EditMediaItems() auth.Ability[User] {
	return func(_ context.Context, _ *User) error {
		return nil
	}
}

// Deleting a file for good can't be undone, so only admins may do it.
func DeleteMediaForever() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if !user.IsAdmin() {
			return auth.Deny("Only admins can delete files for good.")
		}

		return nil
	}
}

// Every signed-in person may see every library for now; per-library sharing arrives with collections.
func ViewMediaItem(_ *MediaItem) auth.Ability[User] {
	return func(_ context.Context, _ *User) error {
		return nil
	}
}

// Explicitness levels, from least to most shown.
const (
	Clothed    = "clothed"
	Suggestive = "suggestive"
	Nude       = "nude"
	Explicit   = "explicit"
)

var ExplicitnessLevels = []string{Clothed, Suggestive, Nude, Explicit}

func ExplicitnessRank(level string) int {
	for i, l := range ExplicitnessLevels {
		if l == level {
			return i
		}
	}

	return -1
}
