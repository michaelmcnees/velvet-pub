package jobs

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/queue"

	"app/actions"
	"app/services"
)

// ClassifyMedia scores a batch of items. Batches keep the model loaded across many images.
type ClassifyMedia struct {
	IDs []int64 `json:"ids"`
}

func (j ClassifyMedia) Handle(ctx context.Context) error {
	return actions.ClassifyItems(ctx, j.IDs)
}

const classifyBatch = 50

// ClassifyNewMedia finds processed items that haven't been scored yet and queues them, a few
// hundred at a time, so a large backfill trickles through without crowding out other work.
type ClassifyNewMedia struct{}

func (ClassifyNewMedia) Handle(ctx context.Context) error {
	if services.From(ctx).Media.Classifier == "" {
		return nil
	}
	// A batch that's still waiting would be picked again, so let the queue drain first.
	ids, err := db.Select[int64](ctx, `select id from media_items
		where not exists (select 1 from jobs where payload::jsonb->>'job' = 'app/jobs.ClassifyMedia')
		and classified_at is null and processed_at is not null and trashed_at is null and missing_at is null
		and not explicitness_manual
		order by id desc limit 400`)
	if err != nil {
		return err
	}
	for start := 0; start < len(ids); start += classifyBatch {
		batch := ids[start:min(start+classifyBatch, len(ids))]
		if _, err := queue.Dispatch(ctx, ClassifyMedia{IDs: batch}); err != nil {
			return err
		}
	}

	return nil
}
