package suggestions

import (
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/models"
)

type Search struct {
	Kind string `json:"kind"`
	Q    string `json:"q"`
}

var tables = map[string]string{"tags": "tags", "creators": "creators", "studios": "studios", "lists": "lists", "collections": "collections"}

// Index suggests existing names while someone types a tag, creator or studio, most used first.
func Index(r *web.Request) *web.Response {
	search, err := r.Query[Search]()
	if err != nil {
		return web.Fail(err)
	}

	table, ok := tables[search.Kind]
	if !ok {
		return web.JSON([]string{})
	}

	query := db.Table(table)
	switch table {
	case "lists":
		query = query.WhereEq("user_id", models.CurrentUser(r).ID)
	case "collections":
		query = query.WhereEq("user_id", models.CurrentUser(r).ID).WhereNull("smart_filters")
	}

	names, err := query.
		WhereLike("name", search.Q+"%", false).
		OrderByRaw("length(name)").
		OrderBy("name").
		Limit(8).
		Pluck[string](r, "name")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(names)
}
