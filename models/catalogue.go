package models

import "time"

type Studio struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	URL       *string   `json:"url"`
	Details   *string   `json:"details"`
	ParentID  *int64    `json:"parent_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Tag struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Creator struct {
	ID             int64      `json:"id"`
	Name           string     `json:"name"`
	Disambiguation *string    `json:"disambiguation"`
	Details        *string    `json:"details"`
	Gender         *string    `json:"gender"`
	Birthdate      *time.Time `json:"birthdate"`
	Country        *string    `json:"country"`
	Favorite       bool       `json:"favorite" db:",default"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`

	Aliases []CreatorAlias `json:"aliases,omitzero" model:"has_many"`
	Links   []CreatorLink  `json:"links,omitzero" model:"has_many"`
}

type CreatorAlias struct {
	ID        int64  `json:"id"`
	CreatorID int64  `json:"creator_id"`
	Alias     string `json:"alias"`
}

type CreatorLink struct {
	ID        int64  `json:"id"`
	CreatorID int64  `json:"creator_id"`
	URL       string `json:"url"`
}
