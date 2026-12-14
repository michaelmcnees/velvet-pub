package actions

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Details is everything a person can edit about one photo or video. Creators, studio and tags
// are given by name, and any that don't exist yet are created.
type Details struct {
	Title    string
	Details  string
	Date     *time.Time
	Rating   int
	Studio   string
	Creators []string
	Tags     []string
	// Explicitness is "auto", a level to pin by hand, or empty to leave it as it is.
	Explicitness string
}

func UpdateDetails(ctx context.Context, item *models.MediaItem, details Details) error {
	studio, err := studioID(ctx, details.Studio)
	if err != nil {
		return err
	}
	creators, err := namedIDs(ctx, "creators", details.Creators)
	if err != nil {
		return err
	}
	tags, err := namedIDs(ctx, "tags", details.Tags)
	if err != nil {
		return err
	}

	item.Title = trimmedOrNil(details.Title)
	item.Details = trimmedOrNil(details.Details)
	item.Date = details.Date
	item.Rating = ratingFromStars(details.Rating)
	item.StudioID = studio
	switch details.Explicitness {
	case "":
	case "auto":
		if item.ExplicitnessManual {
			item.Explicitness, item.ExplicitnessManual, item.ClassifiedAt = nil, false, nil
		}
	default:
		item.Explicitness, item.ExplicitnessManual = &details.Explicitness, true
	}
	if err := model.Save(ctx, item); err != nil {
		return err
	}
	if _, err := model.Sync(ctx, item, "creators", creators); err != nil {
		return err
	}
	_, err = model.Sync(ctx, item, "tags", tags)

	return err
}

// BatchChanges edits many items at once. Additions and removals leave each item's other tags and
// creators alone; a nil studio or rating leaves that field as it was.
type BatchChanges struct {
	AddTags     []string
	RemoveTags  []string
	AddCreators []string
	Studio      *string
	Rating      *int
	// Explicitness pins a level by hand so the classifier leaves it alone; "auto" hands it back.
	Explicitness *string
}

func ApplyBatch(ctx context.Context, ids []int64, changes BatchChanges) error {
	addTags, err := namedIDs(ctx, "tags", changes.AddTags)
	if err != nil {
		return err
	}
	addCreators, err := namedIDs(ctx, "creators", changes.AddCreators)
	if err != nil {
		return err
	}

	pivot := func(table, column string, related []int64) error {
		var rows []db.Values
		for _, item := range ids {
			for _, id := range related {
				rows = append(rows, db.Values{"media_item_id": item, column: id})
			}
		}
		if len(rows) == 0 {
			return nil
		}
		_, err := db.Table(table).InsertOrIgnore(ctx, rows...)
		return err
	}
	if err := pivot("media_item_tag", "tag_id", addTags); err != nil {
		return err
	}
	if err := pivot("creator_media_item", "creator_id", addCreators); err != nil {
		return err
	}

	if len(changes.RemoveTags) > 0 {
		lowered := make([]any, len(changes.RemoveTags))
		for i, name := range changes.RemoveTags {
			lowered[i] = strings.ToLower(strings.TrimSpace(name))
		}
		_, err := db.Table("media_item_tag").
			WhereIn("media_item_id", ids).
			WhereRaw("tag_id in (select id from tags where lower(name) in (?))", db.In(lowered)).
			Delete(ctx)
		if err != nil {
			return err
		}
	}

	values := db.Values{}
	if changes.Studio != nil {
		studio, err := studioID(ctx, *changes.Studio)
		if err != nil {
			return err
		}
		values["studio_id"] = studio
	}
	if changes.Rating != nil {
		values["rating"] = ratingFromStars(*changes.Rating)
	}
	if changes.Explicitness != nil {
		if *changes.Explicitness == "auto" {
			values["explicitness"] = nil
			values["explicitness_manual"] = false
			values["classified_at"] = nil
		} else {
			values["explicitness"] = *changes.Explicitness
			values["explicitness_manual"] = true
		}
	}
	if len(values) == 0 {
		return nil
	}
	_, err = db.Table("media_items").WhereIn("id", ids).Update(ctx, values)

	return err
}

func studioID(ctx context.Context, name string) (*int64, error) {
	ids, err := namedIDs(ctx, "studios", []string{name})
	if err != nil || len(ids) == 0 {
		return nil, err
	}

	return &ids[0], nil
}

// namedIDs finds each name case-insensitively, creating the ones that are new.
func namedIDs(ctx context.Context, table string, names []string) ([]int64, error) {
	seen := map[string]bool{}
	var ids []int64
	for _, name := range names {
		name = strings.Join(strings.Fields(name), " ")
		if name == "" || seen[strings.ToLower(name)] {
			continue
		}
		seen[strings.ToLower(name)] = true

		id, err := db.Table(table).WhereRaw("lower(name) = lower(?)", name).OrderBy("id").Value[int64](ctx, "id")
		if err == nil {
			ids = append(ids, id)
			continue
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}

		id, err = db.Table(table).InsertGetID(ctx, db.Values{"name": name, "created_at": db.Raw("now()"), "updated_at": db.Raw("now()")})
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}

	return ids, nil
}

func ratingFromStars(stars int) *int {
	if stars <= 0 {
		return nil
	}
	rating := min(stars, 5) * 20

	return &rating
}

func trimmedOrNil(text string) *string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}

	return &text
}
