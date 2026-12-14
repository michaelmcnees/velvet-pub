package models

import "time"

// Self-checks Velvet guides people through.
const (
	SelfCheckBreast     = "breast"
	SelfCheckTesticular = "testicular"
)

var SelfCheckKinds = []string{SelfCheckBreast, SelfCheckTesticular}

// A SelfCheck is one person noting they did a self-check. Only they ever see it.
type SelfCheck struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Kind      string    `json:"kind"`
	CheckedOn time.Time `json:"checked_on"`
	Note      *string   `json:"note"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// A SelfCheckReminder asks Velvet to nudge someone monthly about one kind of self-check.
type SelfCheckReminder struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Kind      string    `json:"kind"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
