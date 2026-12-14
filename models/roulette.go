package models

import "time"

// A RouletteChoice is the last set of roulette options someone spun with, so the V button can
// spin again straight away.
type RouletteChoice struct {
	ID        int64     `json:"-"`
	UserID    int64     `json:"-"`
	Show      string    `json:"show"`
	Length    string    `json:"length"`
	Shape     string    `json:"shape"`
	Heat      string    `json:"heat"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"-"`
}

// LongForm is the shortest video that counts as long form; roulette serves those one at a time.
const LongForm = 10 * time.Minute
