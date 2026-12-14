package actions

import (
	"context"

	"go.laravel.com/db"
)

// A ShelfCard is one library or folder in the row above the grid, with a recent item as its cover.
type ShelfCard struct {
	Name    string `json:"name"`
	Library int64  `json:"library"`
	Folder  string `json:"folder"`
	Files   int    `json:"files"`
	Cover   *int64 `json:"cover"`
}

const shelfItem = `m.processed_at is not null and m.trashed_at is null and m.missing_at is null`

// Shelf lists what sits one level down from the grid's current place: every library from the top,
// or the folders directly inside the chosen library or folder. With a single library, the top shows
// its folders, since one library card would only lead to the same grid.
func Shelf(ctx context.Context, f MediaFilters) ([]ShelfCard, error) {
	if f.Library == 0 {
		libraries, err := db.Select[ShelfCard](ctx, `select p.name, p.id as library, '' as folder,
				count(m.id) as files, max(m.id) as cover
			from libraries l join libraries p on p.id = coalesce(l.parent_id, l.id)
			join media_items m on m.library_id = l.id and `+shelfItem+`
			group by p.id, p.name order by p.name`)
		if err != nil || len(libraries) != 1 {
			return libraries, err
		}
		f.Library = libraries[0].Library
	}

	prefix := ""
	if folder := cleanFolder(f.Folder); folder != "" {
		prefix = folder + "/"
	}
	folders, err := db.Select[ShelfCard](ctx, `select split_part(substr(m.path, ?), '/', 1) as name,
			0::bigint as library, '' as folder, count(*) as files, max(m.id) as cover
		from media_items m
		where m.library_id in (select id from libraries where id = ? or parent_id = ?) and `+shelfItem+`
			and m.path like ? and position('/' in substr(m.path, ?)) > 0
		group by 1 order by 1 limit 200`,
		len(prefix)+1, f.Library, f.Library, escapeLike(prefix)+"%", len(prefix)+1)
	for i := range folders {
		folders[i].Library = f.Library
		folders[i].Folder = prefix + folders[i].Name
	}

	return folders, err
}
