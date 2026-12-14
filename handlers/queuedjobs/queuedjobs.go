package queuedjobs

import (
	"net/http"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Destroy stops a queued or hung job.
func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageLibraries()); err != nil {
		return web.Fail(err)
	}

	id, err := strconv.ParseInt(r.PathValue("job"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	if err := actions.StopJob(r, id); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Stopped that job.")

	return web.Back()
}
