package actions

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

// TrashFolder sits inside each library and starts with a dot, so scans pass over it.
const TrashFolder = ".velvet-trash"

// TrashKeep is how long trashed files wait before they're deleted for good.
const TrashKeep = 30 * 24 * time.Hour

var ErrRestoreTaken = errors.New("another file now sits where this one used to be")

func trashFilePath(item *models.MediaItem) string {
	return filepath.Join(item.Library.Path, TrashFolder, strconv.FormatInt(item.ID, 10), filepath.Base(item.Path))
}

// TrashItems moves files into their library's trash folder and hides them everywhere.
func TrashItems(ctx context.Context, ids []int64) (int, error) {
	items, err := model.Query[models.MediaItem]().With("library").WhereIn("id", ids).WhereNull("trashed_at").Get(ctx)
	if err != nil {
		return 0, err
	}

	now := date.Now(ctx)
	for i := range items {
		item := &items[i]
		// A file already gone from disk still leaves the grid; there's just nothing to move.
		if item.MissingAt == nil {
			err := moveFile(MediaFilePath(item), trashFilePath(item))
			if err != nil && !errors.Is(err, fs.ErrNotExist) {
				return i, fmt.Errorf("trash %s: %w", item.Path, err)
			}
		}
		item.TrashedAt = &now
		if err := model.Save(ctx, item); err != nil {
			return i, err
		}
	}

	return len(items), nil
}

// RestoreItems puts trashed files back where they came from.
func RestoreItems(ctx context.Context, ids []int64) (int, error) {
	items, err := model.Query[models.MediaItem]().With("library").WhereIn("id", ids).WhereNotNull("trashed_at").Get(ctx)
	if err != nil {
		return 0, err
	}

	for i := range items {
		item := &items[i]
		from := MediaFilePath(item)
		item.TrashedAt = nil
		to := MediaFilePath(item)

		if _, err := os.Stat(to); err == nil {
			return i, fmt.Errorf("restore %s: %w", item.Path, ErrRestoreTaken)
		}
		if err := moveFile(from, to); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return i, fmt.Errorf("restore %s: %w", item.Path, err)
		}
		_ = os.Remove(filepath.Dir(from))
		if err := model.Save(ctx, item); err != nil {
			return i, err
		}
	}

	return len(items), nil
}

// DeleteForever removes trashed files, their thumbnails and their records. Only trashed items qualify,
// so nothing is ever deleted without passing through the trash first.
func DeleteForever(ctx context.Context, ids []int64) (int, error) {
	items, err := model.Query[models.MediaItem]().With("library").WhereIn("id", ids).WhereNotNull("trashed_at").Get(ctx)
	if err != nil {
		return 0, err
	}

	for i := range items {
		item := &items[i]
		if err := os.Remove(trashFilePath(item)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return i, fmt.Errorf("delete %s: %w", item.Path, err)
		}
		_ = os.Remove(filepath.Dir(trashFilePath(item)))
		if item.ThumbnailPath != nil {
			_ = os.Remove(CachePath(ctx, *item.ThumbnailPath))
		}
		if err := model.Delete(ctx, item); err != nil {
			return i, err
		}
	}

	return len(items), nil
}

// ExpiredTrash lists items that have sat in the trash longer than TrashKeep.
func ExpiredTrash(ctx context.Context) ([]int64, error) {
	items, err := model.Query[models.MediaItem]().Where("trashed_at", "<", date.Now(ctx).Add(-TrashKeep)).Get(ctx)
	if err != nil {
		return nil, err
	}

	ids := make([]int64, len(items))
	for i, item := range items {
		ids[i] = item.ID
	}

	return ids, nil
}

func moveFile(from, to string) error {
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}

	return os.Rename(from, to)
}
