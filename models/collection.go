package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
)

type SharePermission string

const (
	ShareView       SharePermission = "view"
	ShareContribute SharePermission = "contribute"
	ShareManage     SharePermission = "manage"
)

// A Collection is a curated set of photos and videos that its owner can share. A smart collection
// keeps a saved grid filter instead of a hand-picked list, so it fills itself.
type Collection struct {
	ID           int64     `json:"id"`
	UserID       int64     `json:"user_id"`
	Name         string    `json:"name"`
	Description  *string   `json:"description"`
	CoverID      *int64    `json:"cover_id"`
	SmartFilters *string   `json:"smart_filters"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	Owner  *User             `json:"owner,omitzero" model:"belongs_to,foreign_key=user_id"`
	Shares []CollectionShare `json:"shares,omitzero" model:"has_many"`
}

type CollectionShare struct {
	ID           int64           `json:"id"`
	CollectionID int64           `json:"collection_id"`
	UserID       int64           `json:"user_id"`
	Permission   SharePermission `json:"permission"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
}

func (c Collection) IsSmart() bool {
	return c.SmartFilters != nil
}

// permissionFor is what a person may do with a collection: the owner may do everything.
func permissionFor(ctx context.Context, collection *Collection, user *User) (SharePermission, bool, error) {
	if collection.UserID == user.ID {
		return ShareManage, true, nil
	}

	permission, err := db.Table("collection_shares").
		WhereEq("collection_id", collection.ID).
		WhereEq("user_id", user.ID).
		Value[SharePermission](ctx, "permission")
	if db.IsNotFound(err) {
		return "", false, nil
	}

	return permission, err == nil, err
}

func ViewCollection(collection *Collection) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		_, ok, err := permissionFor(ctx, collection, user)
		if err != nil {
			return err
		}
		if !ok {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}

func ContributeToCollection(collection *Collection) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		permission, ok, err := permissionFor(ctx, collection, user)
		if err != nil {
			return err
		}
		if !ok {
			return auth.DenyAsNotFound()
		}
		if collection.IsSmart() {
			return auth.Deny("Smart collections fill themselves from their filters.")
		}

		return auth.Allow(permission == ShareContribute || permission == ShareManage)
	}
}

func ManageCollection(collection *Collection) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		permission, ok, err := permissionFor(ctx, collection, user)
		if err != nil {
			return err
		}
		if !ok {
			return auth.DenyAsNotFound()
		}

		return auth.Allow(permission == ShareManage)
	}
}

// Only the owner may delete a collection or change who it's shared with.
func OwnCollection(collection *Collection) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if collection.UserID == user.ID {
			return nil
		}
		if _, ok, err := permissionFor(ctx, collection, user); err != nil || !ok {
			return auth.DenyAsNotFound()
		}

		return auth.Deny("Only the owner can do that.")
	}
}
