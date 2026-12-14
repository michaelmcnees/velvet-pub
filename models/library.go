package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type LibraryKind string

const (
	LibraryGeneral  LibraryKind = "general"
	LibraryHomemade LibraryKind = "homemade"
)

// A FolderRule says what a library's folders mean, so scans can file items without any tagging.
type FolderRule string

const (
	FolderRuleNone FolderRule = "none"
	// FolderRuleCreator treats each top-level folder as a creator.
	FolderRuleCreator FolderRule = "creator"
	// FolderRuleCreatorShoot also turns deeper folders into a collection per shoot.
	FolderRuleCreatorShoot FolderRule = "creator_shoot"
)

type Library struct {
	ID            int64       `json:"id"`
	Name          string      `json:"name"`
	Path          string      `json:"path"`
	Kind          LibraryKind `json:"kind" db:",default"`
	ScannedAt     *time.Time  `json:"scanned_at"`
	ScanStartedAt *time.Time  `json:"scan_started_at"`
	FolderRule    FolderRule  `json:"folder_rule" db:",default"`
	// OrganizerID owns the shoot collections a folder rule creates.
	OrganizerID *int64 `json:"organizer_id"`
	// ParentID makes this library one of another library's extra folders. It shares the
	// parent's name, kind and folder rule, and browsing the parent includes it.
	ParentID  *int64    `json:"parent_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Items      []MediaItem `json:"items,omitzero" model:"has_many"`
	Folders    []Library   `json:"folders,omitzero" model:"has_many,foreign_key=parent_id"`
	ItemsCount *int        `json:"items_count,omitzero" model:"count"`
}

func ManageLibraries() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsAdmin())
	}
}

// Anyone signed in may add photos and videos to any library until per-library sharing arrives.
func UploadTo(_ *Library) auth.Ability[User] {
	return func(_ context.Context, _ *User) error {
		return nil
	}
}
