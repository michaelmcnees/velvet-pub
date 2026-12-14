package actions

import (
	"context"
	"path"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// FolderMeaning is what a file's folders say about it under a library's folder rule.
type FolderMeaning struct {
	Creator string
	Shoot   string
}

// ReadFolders interprets a file's path inside its library. Velvet's own Uploads folder never counts.
func ReadFolders(rule models.FolderRule, relative string) FolderMeaning {
	if rule == models.FolderRuleNone || rule == "" {
		return FolderMeaning{}
	}

	folders := strings.Split(path.Dir(strings.ReplaceAll(relative, "\\", "/")), "/")
	if len(folders) == 0 || folders[0] == "." || folders[0] == "" || strings.EqualFold(folders[0], "Uploads") {
		return FolderMeaning{}
	}

	meaning := FolderMeaning{Creator: tidyName(folders[0])}
	if rule == models.FolderRuleCreatorShoot && len(folders) > 1 {
		shoot := make([]string, 0, len(folders)-1)
		for _, folder := range folders[1:] {
			shoot = append(shoot, tidyName(folder))
		}
		meaning.Shoot = meaning.Creator + " · " + strings.Join(shoot, " / ")
	}

	return meaning
}

// ApplyFolderRule files items under the creators and shoot collections their folders name. It only
// ever adds, so creators and collections people set by hand are kept. With no ids it covers the
// whole library.
func ApplyFolderRule(ctx context.Context, library *models.Library, ids []int64) error {
	if library.FolderRule == models.FolderRuleNone || library.FolderRule == "" {
		return nil
	}

	query := model.Query[models.MediaItem]().WhereEq("library_id", library.ID).WhereNull("trashed_at")
	if ids != nil {
		if len(ids) == 0 {
			return nil
		}
		query = query.WhereIn("id", ids)
	}
	items, err := query.Get(ctx)
	if err != nil {
		return err
	}

	creators := map[string]int64{}
	shoots := map[string]*models.Collection{}
	var links []db.Values
	shootItems := map[*models.Collection][]int64{}

	for _, item := range items {
		meaning := ReadFolders(library.FolderRule, item.Path)
		if meaning.Creator == "" {
			continue
		}

		creatorID, ok := creators[meaning.Creator]
		if !ok {
			found, err := namedIDs(ctx, "creators", []string{meaning.Creator})
			if err != nil {
				return err
			}
			creatorID = found[0]
			creators[meaning.Creator] = creatorID
		}
		links = append(links, db.Values{"creator_id": creatorID, "media_item_id": item.ID})

		if meaning.Shoot == "" || library.OrganizerID == nil {
			continue
		}
		shoot, ok := shoots[meaning.Shoot]
		if !ok {
			shoot, err = shootCollection(ctx, *library.OrganizerID, meaning.Shoot)
			if err != nil {
				return err
			}
			shoots[meaning.Shoot] = shoot
		}
		shootItems[shoot] = append(shootItems[shoot], item.ID)
	}

	for start := 0; start < len(links); start += 1000 {
		if _, err := db.Table("creator_media_item").InsertOrIgnore(ctx, links[start:min(start+1000, len(links))]...); err != nil {
			return err
		}
	}
	for shoot, ids := range shootItems {
		if err := AddToCollection(ctx, shoot, ids); err != nil {
			return err
		}
	}

	return nil
}

func shootCollection(ctx context.Context, owner int64, name string) (*models.Collection, error) {
	collection, _, err := model.FirstOrCreate[models.Collection](ctx,
		db.Values{"user_id": owner, "name": name},
		db.Values{},
	)

	return &collection, err
}

// tidyName turns folder names like "ana_rose" or "Ana.Rose" into "ana rose" / "Ana Rose".
func tidyName(folder string) string {
	folder = strings.NewReplacer("_", " ", ".", " ").Replace(folder)

	return strings.Join(strings.Fields(folder), " ")
}
