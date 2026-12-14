package models

import (
	"time"

	"go.laravel.com/crypt"
)

// WhisparrSettings connects Velvet to one Whisparr server. There is at most one row.
type WhisparrSettings struct {
	ID     int64                   `json:"id"`
	URL    string                  `json:"url"`
	APIKey crypt.Encrypted[string] `json:"-"`
	// LibraryID is the general library that Whisparr's root folder sits in.
	LibraryID *int64 `json:"library_id"`
	// RootFolder is where Whisparr saves scenes, as Whisparr sees it.
	RootFolder string `json:"root_folder"`
	// LibraryFolder is the same folder inside the library, relative to its root.
	LibraryFolder    string `json:"library_folder"`
	QualityProfileID *int   `json:"quality_profile_id"`
	WebhookSecret    string `json:"-"`
	// StashDBKey lets Whisparr follow StashDB tags; Velvet only uses it to look tags up.
	StashDBKey *crypt.Encrypted[string] `json:"-" db:"stash_db_key"`
	// ImportsCheckedAt is how far Velvet has read Whisparr's import history.
	ImportsCheckedAt *time.Time `json:"-"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

func (WhisparrSettings) TableName() string { return "whisparr_settings" }
