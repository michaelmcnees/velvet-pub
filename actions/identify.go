package actions

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/httpclient"
	"go.laravel.com/model"

	"app/models"
)

// stashScenesPerQuery is StashDB's limit for one fingerprint lookup.
const stashScenesPerQuery = 40

type stashScene struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Details     string `json:"details"`
	ReleaseDate string `json:"release_date"`
	Studio      *struct {
		Name string `json:"name"`
	} `json:"studio"`
	Performers []struct {
		Performer struct {
			Name string `json:"name"`
		} `json:"performer"`
	} `json:"performers"`
}

type fingerprint struct {
	Hash      string `json:"hash"`
	Algorithm string `json:"algorithm"`
}

// IdentifyItems matches general-library videos to StashDB scenes by their fingerprints and fills
// in what's still empty: title, details, date, studio, and performers as creators. Nothing a
// person typed is replaced. Homemade libraries are never looked up, and only hashes are sent.
func IdentifyItems(ctx context.Context, key string, ids []int64) error {
	if key == "" {
		return ErrNoStashDBKey
	}
	items, err := model.Query[models.MediaItem]().With("library").WhereIn("id", ids).
		WhereEq("kind", models.MediaVideo).WhereNull("trashed_at").
		WhereRaw("exists (select 1 from libraries l where l.id = media_items.library_id and l.kind = 'general')").
		Get(ctx)
	if err != nil {
		return err
	}

	for start := 0; start < len(items); start += stashScenesPerQuery {
		batch := items[start:min(start+stashScenesPerQuery, len(items))]
		queries := make([][]fingerprint, len(batch))
		for i := range batch {
			item := &batch[i]
			if item.VideoPhash == nil {
				if phash, err := VideoPhash(ctx, item); err == nil {
					item.VideoPhash = &phash
					if _, err := db.Table("media_items").WhereEq("id", item.ID).Update(ctx, db.Values{"video_phash": phash}); err != nil {
						return err
					}
				}
			}
			queries[i] = []fingerprint{}
			if item.Oshash != nil {
				queries[i] = append(queries[i], fingerprint{Hash: *item.Oshash, Algorithm: "OSHASH"})
			}
			if item.VideoPhash != nil {
				queries[i] = append(queries[i], fingerprint{Hash: *item.VideoPhash, Algorithm: "PHASH"})
			}
		}

		found, err := findStashScenes(ctx, key, queries)
		if err != nil {
			return err
		}
		for i, item := range batch {
			if i < len(found) && len(found[i]) > 0 && found[i][0] != nil {
				if err := describeFromStash(ctx, item.ID, *found[i][0]); err != nil {
					return err
				}
			}
			if _, err := db.Table("media_items").WhereEq("id", item.ID).Update(ctx, db.Values{"identified_at": date.Now(ctx)}); err != nil {
				return err
			}
		}
	}

	return nil
}

func findStashScenes(ctx context.Context, key string, queries [][]fingerprint) ([][]*stashScene, error) {
	type answer struct {
		Data struct {
			Scenes [][]*stashScene `json:"findScenesBySceneFingerprints"`
		} `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	query := map[string]any{
		"query": `query($fingerprints: [[FingerprintQueryInput!]!]!) {
			findScenesBySceneFingerprints(fingerprints: $fingerprints) {
				id title details release_date studio { name } performers { performer { name } }
			}
		}`,
		"variables": map[string]any{"fingerprints": queries},
	}
	found, err := httpclient.Header("ApiKey", key).AcceptJSON().Timeout(30 * time.Second).EnsureSuccessful().
		JSON(query).PostJSON[answer](ctx, StashDBURL)
	if err != nil {
		return nil, err
	}
	if len(found.Errors) > 0 {
		return nil, &stashError{found.Errors[0].Message}
	}

	return found.Data.Scenes, nil
}

type stashError struct{ message string }

func (e *stashError) Error() string { return "stashdb: " + e.message }

func describeFromStash(ctx context.Context, id int64, scene stashScene) error {
	var performers []string
	for _, appearance := range scene.Performers {
		performers = append(performers, appearance.Performer.Name)
	}
	studio := ""
	if scene.Studio != nil {
		studio = scene.Studio.Name
	}
	if err := describeFromWhisparr(ctx, id, whisparrScene{
		Title: scene.Title, Overview: scene.Details, ReleaseDate: scene.ReleaseDate, StudioTitle: studio,
		Credits: creditsFor(performers),
	}); err != nil {
		return err
	}
	_, err := db.Table("media_items").WhereEq("id", id).Update(ctx, db.Values{"stash_id": strings.TrimSpace(scene.ID)})

	return err
}

func creditsFor(names []string) []whisparrCredit {
	credits := make([]whisparrCredit, len(names))
	for i, name := range names {
		credits[i].Type = "cast"
		credits[i].Performer.Name = name
	}

	return credits
}

// StashDBKey is the StashDB API key saved with the Whisparr connection, or "" when there is none.
func StashDBKey(ctx context.Context) string {
	settings, err := LoadWhisparr(ctx)
	if err != nil || settings.StashDBKey == nil {
		return ""
	}

	return settings.StashDBKey.Value
}
