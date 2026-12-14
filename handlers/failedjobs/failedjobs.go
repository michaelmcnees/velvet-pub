package failedjobs

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/queue"
	"go.laravel.com/web"
	"net/http"

	"app/models"
)

// Store retries a failed job other than file processing, such as a scan.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageLibraries()); err != nil {
		return web.Fail(err)
	}

	failed := queue.From(r)
	job, found, err := failed.Failed().Find(r, queue.JobID(r.PathValue("job")))
	if err != nil {
		return web.Fail(err)
	}
	if !found {
		return web.Abort(http.StatusNotFound)
	}

	if err := failed.Retry(r, job); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Queued that job again.")

	return web.Back()
}

// Destroy forgets a failed job.
func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageLibraries()); err != nil {
		return web.Fail(err)
	}

	if _, err := queue.From(r).Failed().Forget(r, queue.JobID(r.PathValue("job"))); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Cleared that failure.")

	return web.Back()
}
