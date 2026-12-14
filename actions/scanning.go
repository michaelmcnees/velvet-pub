package actions

import (
	"context"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var mediaKinds = map[string]models.MediaKind{
	".jpg": models.MediaPhoto, ".jpeg": models.MediaPhoto, ".png": models.MediaPhoto, ".webp": models.MediaPhoto,
	".gif": models.MediaPhoto, ".heic": models.MediaPhoto, ".heif": models.MediaPhoto, ".avif": models.MediaPhoto,
	".bmp": models.MediaPhoto,
	".mp4": models.MediaVideo, ".m4v": models.MediaVideo, ".mov": models.MediaVideo, ".webm": models.MediaVideo,
	".mkv": models.MediaVideo, ".avi": models.MediaVideo, ".wmv": models.MediaVideo, ".flv": models.MediaVideo,
	".mpg": models.MediaVideo, ".mpeg": models.MediaVideo, ".ts": models.MediaVideo, ".mqv": models.MediaVideo,
	".3gp": models.MediaVideo, ".3g2": models.MediaVideo,
}

type ScanResult struct {
	Added   int
	Changed int
	Missing int
	// Pending lists the items whose file is new or changed and needs processing.
	Pending []int64
}

// ScanLibrary walks a library's folder, records new and changed files, and marks vanished ones as missing.
func ScanLibrary(ctx context.Context, library *models.Library) (ScanResult, error) {
	var result ScanResult

	started := date.Now(ctx)
	if _, err := db.Table("libraries").WhereEq("id", library.ID).Update(ctx, db.Values{"scan_started_at": started}); err != nil {
		return result, fmt.Errorf("mark scan started: %w", err)
	}
	defer db.Table("libraries").WhereEq("id", library.ID).Update(context.WithoutCancel(ctx), db.Values{"scan_started_at": nil})

	existing, err := model.Query[models.MediaItem]().WhereEq("library_id", library.ID).Get(ctx)
	if err != nil {
		return result, fmt.Errorf("load media items: %w", err)
	}
	known := make(map[string]*models.MediaItem, len(existing))
	for i := range existing {
		known[existing[i].Path] = &existing[i]
	}

	seen := make(map[string]bool, len(existing))
	err = filepath.WalkDir(library.Path, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if isHidden(entry.Name()) && path != library.Path {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if !entry.Type().IsRegular() {
			return nil
		}

		kind, ok := mediaKinds[strings.ToLower(filepath.Ext(path))]
		if !ok {
			return nil
		}

		info, err := entry.Info()
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(library.Path, path)
		if err != nil {
			return err
		}
		seen[relative] = true

		id, changed, err := recordFile(ctx, library, known[relative], relative, kind, info)
		if err != nil {
			return err
		}
		switch {
		case known[relative] == nil:
			result.Added++
		case changed:
			result.Changed++
		}
		if changed {
			result.Pending = append(result.Pending, id)
		}

		return ctx.Err()
	})
	if err != nil {
		return result, fmt.Errorf("walk %s: %w", library.Path, err)
	}

	now := date.Now(ctx)
	for path, item := range known {
		if seen[path] || item.MissingAt != nil || item.TrashedAt != nil {
			continue
		}
		item.MissingAt = &now
		if err := model.Save(ctx, item); err != nil {
			return result, fmt.Errorf("mark %s missing: %w", path, err)
		}
		result.Missing++
	}

	library.ScannedAt, library.ScanStartedAt = &now, nil
	if err := model.Save(ctx, library); err != nil {
		return result, fmt.Errorf("save library: %w", err)
	}

	return result, nil
}

func recordFile(ctx context.Context, library *models.Library, item *models.MediaItem, path string, kind models.MediaKind, info fs.FileInfo) (int64, bool, error) {
	modified := info.ModTime().UTC().Truncate(time.Microsecond)

	if item == nil {
		created := models.MediaItem{LibraryID: library.ID, Path: path, Kind: kind, Size: info.Size(), ModifiedAt: modified}
		if err := model.Create(ctx, &created); err != nil {
			return 0, false, fmt.Errorf("record %s: %w", path, err)
		}

		return created.ID, true, nil
	}

	changed := item.Size != info.Size() || !item.ModifiedAt.Equal(modified)
	if !changed && item.MissingAt == nil {
		return item.ID, false, nil
	}

	item.MissingAt = nil
	if changed {
		item.Size, item.ModifiedAt, item.Kind, item.ProcessedAt, item.FailedAt = info.Size(), modified, kind, nil, nil
	}
	if err := model.Save(ctx, item); err != nil {
		return 0, false, fmt.Errorf("update %s: %w", path, err)
	}

	return item.ID, changed, nil
}

func isHidden(name string) bool {
	return strings.HasPrefix(name, ".") || name == "@eaDir" || name == "#recycle"
}
