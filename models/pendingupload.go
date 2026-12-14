package models

import "time"

// A PendingUpload is a file arriving in pieces. Its bytes so far sit in the library's
// Uploads/.incoming folder until the last piece lands.
type PendingUpload struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	LibraryID int64     `json:"library_id"`
	Name      string    `json:"name"`
	Size      int64     `json:"size"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
