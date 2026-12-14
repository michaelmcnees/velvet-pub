package jobs

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/queue"

	"app/actions"
)

// IdentifyMedia looks a batch of videos up on StashDB by fingerprint.
type IdentifyMedia struct {
	IDs []int64 `json:"ids"`
}

func (j IdentifyMedia) Handle(ctx context.Context) error {
	key := actions.StashDBKey(ctx)
	if key == "" {
		return nil
	}

	return actions.IdentifyItems(ctx, key, j.IDs)
}

// IdentifyNewMedia queues general-library videos that haven't been looked up yet, a few hundred
// per run, once the earlier batches have finished.
type IdentifyNewMedia struct{}

func (IdentifyNewMedia) Handle(ctx context.Context) error {
	if actions.StashDBKey(ctx) == "" {
		return nil
	}
	ids, err := db.Select[int64](ctx, `select m.id from media_items m
		join libraries l on l.id = m.library_id and l.kind = 'general'
		where not exists (select 1 from jobs where payload::jsonb->>'job' = 'app/jobs.IdentifyMedia')
		and m.kind = 'video' and m.identified_at is null and m.processed_at is not null
		and m.trashed_at is null and m.missing_at is null
		order by m.id desc limit 200`)
	if err != nil {
		return err
	}
	for start := 0; start < len(ids); start += 40 {
		if _, err := queue.Dispatch(ctx, IdentifyMedia{IDs: ids[start:min(start+40, len(ids))]}); err != nil {
			return err
		}
	}

	return nil
}
