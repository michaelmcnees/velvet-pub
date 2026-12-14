package feature_test

import (
	"fmt"
	"net/url"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/jobs"
	"app/models"
)

func waitingItem(t *testing.T, c catalogue, path string, failed bool) models.MediaItem {
	t.Helper()
	item := models.MediaItem{LibraryID: c.library.ID, Path: path, Kind: models.MediaPhoto, ModifiedAt: time.Now()}
	if failed {
		now := time.Now()
		item.FailedAt = &now
	}
	if err := model.Create(c.client.Context(), &item); err != nil {
		t.Fatal(err)
	}

	return item
}

func processPayload(id int64) string {
	return fmt.Sprintf(`{"version":1,"id":"x%d","job":"app/jobs.ProcessMediaItem","data":{"media_item_id":%d}}`, id, id)
}

func TestAdminsSeeWhatIsQueuedRunningAndFailed(t *testing.T) {
	c := newCatalogue(t)
	admin := c.client.Create(factories.Admin)
	ctx := c.client.Context()
	broken := waitingItem(t, c, "broken.jpg", true)
	busy := waitingItem(t, c, "busy.jpg", false)

	if _, err := db.Exec(ctx, `insert into failed_jobs (job_id, connection, queue, payload, error, failed_at)
		values ('f1', 'database', 'default', ?, 'MJPEG packet too big', now()), ('f2', 'database', 'default', '{"job":"app/jobs.ScanLibrary","data":{"library_id":1}}', 'disk gone', now())`,
		processPayload(broken.ID)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `insert into jobs (queue, payload, attempts, reserved_at, available_at, created_at)
		values ('default', ?, 1, now(), now(), now())`, processPayload(busy.ID)); err != nil {
		t.Fatal(err)
	}

	c.client.ActingAs(&c.user).Get("/processing").AssertForbidden()
	c.client.ActingAs(&admin).Get("/processing").AssertOK().
		AssertInertia("Processing/Index").
		AssertProp("processing.queues.0.running", 1).
		AssertProp("processing.running.0.path", "busy.jpg").
		AssertProp("processing.failed.0.path", "broken.jpg").
		AssertProp("processing.failed.0.error", "MJPEG packet too big").
		AssertProp("processing.failed_jobs.0.error", "disk gone")
}

func TestFailedFilesCanBeRetried(t *testing.T) {
	c := newCatalogue(t)
	queued := queuetest.New(c.client)
	admin := c.client.Create(factories.Admin)
	broken := waitingItem(t, c, "broken.jpg", true)
	if _, err := db.Exec(c.client.Context(), `insert into failed_jobs (job_id, connection, queue, payload, error, failed_at)
		values ('f1', 'database', 'default', ?, 'boom', now())`, processPayload(broken.ID)); err != nil {
		t.Fatal(err)
	}

	c.client.WithoutRedirects().ActingAs(&admin).Post("/processing/retries", url.Values{"media_item_ids[]": {strconv.FormatInt(broken.ID, 10)}}).AssertFound()

	c.client.AssertDatabaseHas("media_items", db.Values{"id": broken.ID, "failed_at": nil})
	c.client.AssertDatabaseCount("failed_jobs", 0)
	queued.AssertPushed(func(job queuetest.Job[jobs.ProcessMediaItem]) bool { return job.Job.MediaItemID == broken.ID })
}

func TestLostFilesAreRequeued(t *testing.T) {
	c := newCatalogue(t)
	queued := queuetest.New(c.client)
	lost := waitingItem(t, c, "lost.jpg", false)
	held := waitingItem(t, c, "held.jpg", false)
	if _, err := db.Exec(c.client.Context(), `insert into jobs (queue, payload, attempts, available_at, created_at)
		values ('default', ?, 0, now(), now())`, processPayload(held.ID)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(c.client.Context(), "update media_items set updated_at = now() - interval '1 hour'"); err != nil {
		t.Fatal(err)
	}

	if err := (jobs.RequeueLostItems{}).Handle(c.client.Context()); err != nil {
		t.Fatal(err)
	}

	// The catalogue's own unprocessed item is lost too; the held one already has a job.
	queued.AssertPushed(func(job queuetest.Job[jobs.ProcessMediaItem]) bool { return job.Job.MediaItemID == lost.ID })
	queued.AssertNotPushed(func(job queuetest.Job[jobs.ProcessMediaItem]) bool { return job.Job.MediaItemID == held.ID })
}

func TestStoppingAHungJobMarksItsFileFailed(t *testing.T) {
	c := newCatalogue(t)
	admin := c.client.Create(factories.Admin)
	hung := waitingItem(t, c, "hung.jpg", false)
	id, err := db.SelectOne[int64](c.client.Context(), `insert into jobs (queue, payload, attempts, reserved_at, available_at, created_at)
		values ('default', ?, 1, now(), now(), now()) returning id`, processPayload(hung.ID))
	if err != nil {
		t.Fatal(err)
	}

	c.client.WithoutRedirects().ActingAs(&admin).Delete("/processing/jobs/" + strconv.FormatInt(id, 10)).AssertFound()

	c.client.AssertDatabaseCount("jobs", 0)
	c.client.AssertDatabaseMissing("media_items", db.Values{"id": hung.ID, "failed_at": nil})
}

func TestManageGathersTheUpkeepTools(t *testing.T) {
	c := newCatalogue(t)
	c.client.ActingAs(&c.user).Get("/manage").AssertOK().AssertInertia("Manage/Index").AssertProp("trashed", 0)
}
