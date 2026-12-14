package jobs

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/queue"

	"app/actions"
)

// ImportWhisparrDownload brings in a file Whisparr finished downloading.
type ImportWhisparrDownload struct {
	Path     string   `json:"path"`
	SceneID  int      `json:"scene_id"`
	Replaced []string `json:"replaced"`
}

func (j ImportWhisparrDownload) Handle(ctx context.Context) error {
	settings, err := actions.LoadWhisparr(ctx)
	if err != nil {
		return err
	}

	id, err := actions.ImportWhisparrDownload(ctx, settings, j.Path, j.SceneID, j.Replaced)
	if id > 0 {
		if queueErr := QueueProcessing(ctx, []int64{id}); queueErr != nil && err == nil {
			err = queueErr
		}
	}

	return err
}

// RenameWhisparrFiles follows files Whisparr renamed or moved.
type RenameWhisparrFiles struct {
	Moves map[string]string `json:"moves"`
}

func (j RenameWhisparrFiles) Handle(ctx context.Context) error {
	settings, err := actions.LoadWhisparr(ctx)
	if err != nil {
		return err
	}

	return actions.RenameWhisparrFiles(ctx, settings, j.Moves)
}

// SyncWhisparrImports picks up downloads Whisparr finished, by reading its history, so new
// scenes arrive even when Whisparr's webhook can't reach Velvet.
type SyncWhisparrImports struct{}

func (SyncWhisparrImports) Handle(ctx context.Context) error {
	settings, err := actions.LoadWhisparr(ctx)
	if errors.Is(err, actions.ErrWhisparrNotSet) {
		return nil
	}
	if err != nil {
		return err
	}
	if settings.LibraryID == nil || settings.RootFolder == "" {
		return nil
	}

	since := date.Now(ctx).Add(-7 * 24 * time.Hour)
	if settings.ImportsCheckedAt != nil {
		since = *settings.ImportsCheckedAt
	}
	imports, err := actions.WhisparrImportsSince(ctx, settings, since)
	if err != nil {
		return err
	}

	checked := since
	for _, found := range imports {
		checked = found.At
		_, relative, err := actions.WhisparrPath(ctx, settings, found.Path)
		if err != nil {
			continue
		}
		known, err := db.Table("media_items").WhereEq("library_id", *settings.LibraryID).WhereEq("path", relative).Exists(ctx)
		if err != nil {
			return err
		}
		if known {
			continue
		}
		if _, err := queue.Dispatch(ctx, ImportWhisparrDownload{Path: found.Path, SceneID: found.SceneID}); err != nil {
			return err
		}
	}
	if checked.After(since) {
		_, err = db.Table("whisparr_settings").WhereEq("id", settings.ID).Update(ctx, db.Values{"imports_checked_at": checked})
	}

	return err
}
