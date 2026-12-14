package duplicates

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Options struct {
	Match string `json:"match"`
	Page  int    `json:"page"`
}

const groupsPerPage = 20

type Group struct {
	Items []models.MediaItem `json:"items"`
	Keep  int64              `json:"keep"`
}

func Index(r *web.Request) *web.Response {
	options, err := r.Query[Options]()
	if err != nil {
		return web.Fail(err)
	}

	distance := actions.SimilarityClose
	switch options.Match {
	case "exact":
		distance = actions.SimilarityExact
	case "loose":
		distance = actions.SimilarityLoose
	default:
		options.Match = "close"
	}

	found, err := actions.FindDuplicates(r, distance)
	if err != nil {
		return web.Fail(err)
	}

	page := max(options.Page, 1)
	start := min((page-1)*groupsPerPage, len(found))
	end := min(start+groupsPerPage, len(found))

	groups := make([]Group, 0, end-start)
	for _, ids := range found[start:end] {
		items, err := model.Query[models.MediaItem]().With("library").WhereIn("id", ids).OrderBy("id").Get(r)
		if err != nil {
			return web.Fail(err)
		}
		groups = append(groups, Group{Items: items, Keep: actions.BestCopy(items)})
	}

	exactGroups, exactCopies, err := actions.ExactDuplicateCounts(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Duplicates/Index", inertia.Props{
		"exact":  map[string]int{"groups": exactGroups, "copies": exactCopies},
		"match":  options.Match,
		"page":   page,
		"total":  len(found),
		"pages":  (len(found) + groupsPerPage - 1) / groupsPerPage,
		"groups": groups,
	})
}
