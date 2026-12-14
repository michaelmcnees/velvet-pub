package wellbeing

import (
	"slices"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Index lists the guided self-checks with where the person stands on each. None of it is shared.
func Index(r *web.Request) *web.Response {
	statuses, err := actions.SelfCheckStatuses(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Wellbeing/Index", inertia.Props{"checks": statuses})
}

// Show walks through one self-check, step by step, with the person's own recent checks.
func Show(r *web.Request) *web.Response {
	kind := r.PathValue("kind")
	if !slices.Contains(models.SelfCheckKinds, kind) {
		return web.Abort(404)
	}
	me := models.CurrentUser(r).ID
	statuses, err := actions.SelfCheckStatuses(r, me)
	if err != nil {
		return web.Fail(err)
	}
	history, err := model.Query[models.SelfCheck]().WhereEq("user_id", me).WhereEq("kind", kind).
		Latest("checked_on").Latest("id").Limit(12).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	var status actions.SelfCheckStatus
	for _, candidate := range statuses {
		if candidate.Kind == kind {
			status = candidate
		}
	}

	return inertia.Render("Wellbeing/Show", inertia.Props{"kind": kind, "status": status, "history": history})
}
