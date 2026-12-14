package jobs

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/actions"
	"app/models"
)

// CheckRedgifs looks for new posts from every followed RedGIFs profile and tag.
type CheckRedgifs struct{}

func (CheckRedgifs) Handle(ctx context.Context) error {
	follows, err := model.Query[models.RedgifsFollow]().OrderByRaw("checked_at nulls first").Get(ctx)
	if err != nil {
		return err
	}
	for i := range follows {
		if err := checkFollow(ctx, &follows[i]); err != nil {
			slog.WarnContext(ctx, "redgifs check failed", "follow", follows[i].Name, "error", err)
		}
	}

	return actions.PruneRedgifsPosts(ctx)
}

func (CheckRedgifs) JobOptions() queue.Options {
	return queue.Options{Timeout: 20 * time.Minute}
}

// CheckRedgifsFollow fills in a follow straight after it's added.
type CheckRedgifsFollow struct {
	FollowID int64 `json:"follow_id"`
}

func (j CheckRedgifsFollow) Handle(ctx context.Context) error {
	follow, err := model.Find[models.RedgifsFollow](ctx, j.FollowID)
	if err != nil {
		return err
	}

	return checkFollow(ctx, &follow)
}

// checkFollow records new posts and, for a follow set to save automatically, saves the ones
// that arrived since the last check. The first check only fills the feed.
func checkFollow(ctx context.Context, follow *models.RedgifsFollow) error {
	firstCheck := follow.CheckedAt == nil
	fresh, err := actions.CheckRedgifsFollow(ctx, follow)
	if err != nil || firstCheck || !follow.AutoSave {
		return err
	}
	for _, id := range fresh {
		if _, err := queue.Dispatch(ctx, SaveRedgifsPost{PostID: id}); err != nil {
			return err
		}
	}

	return nil
}

// SaveRedgifsPost downloads a post into the library chosen for RedGIFs.
type SaveRedgifsPost struct {
	PostID int64 `json:"post_id"`
	// RedgifsID is set for a post saved from Discover, which no follow keeps, so it can be
	// recorded again if it's tidied away before the download runs.
	RedgifsID string `json:"redgifs_id,omitempty"`
}

func (j SaveRedgifsPost) Handle(ctx context.Context) error {
	post, err := model.Find[models.RedgifsPost](ctx, j.PostID)
	if errors.Is(err, sql.ErrNoRows) && j.RedgifsID != "" {
		post, err = actions.RecordRedgifsGif(ctx, j.RedgifsID)
	}
	if err != nil {
		return err
	}
	id, err := actions.SaveRedgifsPost(ctx, &post)
	if id > 0 {
		if queueErr := QueueProcessing(ctx, []int64{id}); queueErr != nil && err == nil {
			err = queueErr
		}
	}

	return err
}

func (SaveRedgifsPost) JobOptions() queue.Options {
	return queue.Options{Tries: 3, Backoff: []time.Duration{time.Minute, 10 * time.Minute}, Timeout: 15 * time.Minute}
}
