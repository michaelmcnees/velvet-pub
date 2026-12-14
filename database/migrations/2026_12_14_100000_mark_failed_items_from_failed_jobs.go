package migrations

import (
	"context"

	"go.laravel.com/db"
)

// Files whose processing failed before failed_at existed still counted as waiting forever.
func markFailedItemsFromFailedJobs(ctx context.Context) error {
	_, err := db.Exec(ctx, `update media_items m set failed_at = f.failed_at
		from failed_jobs f
		where f.payload::jsonb->>'job' = 'app/jobs.ProcessMediaItem'
			and nullif(f.payload::jsonb->'data'->>'media_item_id', '')::bigint = m.id
			and m.processed_at is null and m.failed_at is null`)

	return err
}
