package exactduplicateresolutions

import (
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Store resolves every group of byte-for-byte copies at once, keeping the best of each.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.EditMediaItems()); err != nil {
		return web.Fail(err)
	}

	trashed, err := actions.ResolveExactDuplicates(r)
	if err != nil {
		return web.Fail(err)
	}

	switch trashed {
	case 0:
		inertia.Flash(r, "status", "No exact copies left to resolve.")
	case 1:
		inertia.Flash(r, "status", "Moved 1 exact copy to the trash. You can restore it from Trash.")
	default:
		inertia.Flash(r, "status", fmt.Sprintf("Moved %d exact copies to the trash. You can restore them from Trash.", trashed))
	}

	return web.Back()
}
