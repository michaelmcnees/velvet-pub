package actions

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

// ProcessJob is how the queue names the job that makes a file's thumbnails and details.
const ProcessJob = "app/jobs.ProcessMediaItem"

// lostAfter gives a scan time to queue the files it just found before they count as lost.
const lostAfter = 15 * time.Minute

type JobCount struct {
	Job     string `json:"job"`
	Waiting int    `json:"waiting"`
	Running int    `json:"running"`
}

type RunningJob struct {
	ID          int64     `json:"id"`
	Job         string    `json:"job"`
	Attempts    int       `json:"attempts"`
	ReservedAt  time.Time `json:"reserved_at"`
	MediaItemID *int64    `json:"media_item_id"`
	Path        *string   `json:"path"`
}

type FailedItem struct {
	ID       int64      `json:"id"`
	Path     string     `json:"path"`
	Library  string     `json:"library"`
	Kind     string     `json:"kind"`
	FailedAt time.Time  `json:"failed_at"`
	Error    *string    `json:"error"`
	ErrorAt  *time.Time `json:"error_at"`
}

type FailedJob struct {
	JobID    string    `json:"job_id"`
	Job      string    `json:"job"`
	Error    string    `json:"error"`
	FailedAt time.Time `json:"failed_at"`
}

type Processing struct {
	Queues     []JobCount   `json:"queues"`
	Running    []RunningJob `json:"running"`
	Lost       int          `json:"lost"`
	Failed     []FailedItem `json:"failed"`
	FailedJobs []FailedJob  `json:"failed_jobs"`
}

// ProcessingOverview is what the queue is doing right now and what went wrong, for admins to act on.
func ProcessingOverview(ctx context.Context) (Processing, error) {
	var overview Processing
	var err error

	if overview.Queues, err = db.Select[JobCount](ctx, `select payload::jsonb->>'job' as job,
			count(*) filter (where reserved_at is null) as waiting,
			count(*) filter (where reserved_at is not null) as running
		from jobs group by 1 order by 1`); err != nil {
		return overview, err
	}

	if overview.Running, err = db.Select[RunningJob](ctx, `select j.id, j.payload::jsonb->>'job' as job, j.attempts, j.reserved_at,
			m.id as media_item_id, m.path
		from jobs j left join media_items m on m.id = `+itemOf("j")+`
		where j.reserved_at is not null order by j.reserved_at limit 50`); err != nil {
		return overview, err
	}

	lost, err := LostItems(ctx)
	if err != nil {
		return overview, err
	}
	overview.Lost = len(lost)

	if overview.Failed, err = db.Select[FailedItem](ctx, `select m.id, m.path, l.name as library, m.kind, m.failed_at, f.error, f.failed_at as error_at
		from media_items m
		join libraries l on l.id = m.library_id
		left join lateral (
			select error, failed_at from failed_jobs
			where payload::jsonb->>'job' = ? and `+itemOf("failed_jobs")+` = m.id
			order by id desc limit 1
		) f on true
		where m.failed_at is not null and m.processed_at is null and m.missing_at is null and m.trashed_at is null
		order by m.failed_at desc, m.id desc limit 200`, ProcessJob); err != nil {
		return overview, err
	}

	overview.FailedJobs, err = db.Select[FailedJob](ctx, `select job_id, payload::jsonb->>'job' as job, error, failed_at
		from failed_jobs where payload::jsonb->>'job' <> ? order by id desc limit 50`, ProcessJob)

	return overview, err
}

// itemOf reads the media item a queued or failed job is about, straight from its payload.
func itemOf(table string) string {
	return `nullif(` + table + `.payload::jsonb->'data'->>'media_item_id', '')::bigint`
}

// LostItems are files still waiting for processing with no job left to do it, usually because a
// worker died mid-job. Libraries being scanned are left alone: their scan queues the jobs at the end.
func LostItems(ctx context.Context) ([]int64, error) {
	return db.Select[int64](ctx, `select m.id from media_items m
		where m.processed_at is null and m.failed_at is null and m.missing_at is null and m.trashed_at is null
			and m.updated_at < ?
			and not exists (select 1 from jobs where `+itemOf("jobs")+` = m.id)
			and not exists (select 1 from libraries l where l.id = m.library_id and l.scan_started_at is not null)
		order by m.id`, date.Now(ctx).Add(-lostAfter))
}

// ResetFailedItems lets failed files be processed again and drops their old failures.
func ResetFailedItems(ctx context.Context, ids []int64) ([]int64, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	reset, err := db.Select[int64](ctx, `update media_items set failed_at = null
		where id in (?) and failed_at is not null and processed_at is null returning id`, db.In(ids))
	if err != nil || len(reset) == 0 {
		return reset, err
	}

	_, err = db.Exec(ctx, `delete from failed_jobs where payload::jsonb->>'job' = ? and `+itemOf("failed_jobs")+` in (?)`, ProcessJob, db.In(reset))

	return reset, err
}

// StopJob removes a queued or hung job. A file it was processing is marked failed so it stops
// counting as waiting and shows up to retry.
func StopJob(ctx context.Context, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, `update media_items set failed_at = ?
			where processed_at is null and id = (select `+itemOf("jobs")+` from jobs where id = ? and payload::jsonb->>'job' = ?)`,
			date.Now(ctx), id, ProcessJob); err != nil {
			return err
		}
		_, err := db.Exec(ctx, "delete from jobs where id = ?", id)

		return err
	})
}
