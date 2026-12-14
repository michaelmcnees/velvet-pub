package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

var (
	ToyKinds     = []string{"vibrator", "wand", "dildo", "plug", "ring", "stroker", "restraints", "impact", "lingerie", "other"}
	ToyMaterials = []string{"silicone", "glass", "steel", "abs", "tpe", "leather", "fabric", "other"}
)

// A Toy is something in the couple's toy box, or on the wishlist for it.
type Toy struct {
	ID         int64      `json:"id"`
	UserID     int64      `json:"user_id"`
	Name       string     `json:"name"`
	Kind       string     `json:"kind"`
	Brand      *string    `json:"brand"`
	Material   *string    `json:"material"`
	CareNotes  string     `json:"care_notes"`
	URL        *string    `json:"url"`
	Wishlist   bool       `json:"wishlist"`
	Private    bool       `json:"private"`
	LastUsedOn *time.Time `json:"last_used_on"`
	PhotoPath  *string    `json:"photo_path"`
	// Prices are read from the shop's product page each day, for wishlist items with a link.
	PriceCents         *int       `json:"price_cents"`
	PreviousPriceCents *int       `json:"previous_price_cents"`
	Currency           *string    `json:"currency"`
	PriceCheckedAt     *time.Time `json:"price_checked_at"`
	PriceDroppedAt     *time.Time `json:"price_dropped_at"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func ViewToy(toy *Toy) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if toy.Private && toy.UserID != user.ID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}

// Shared toys can be marked as used by either partner, but only the person who added one edits it.
func WriteToy(toy *Toy) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if err := ViewToy(toy)(ctx, user); err != nil {
			return err
		}

		return auth.Allow(toy.UserID == user.ID)
	}
}
