package actions

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/gabriel-vasile/mimetype"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// UploadChunkSize keeps each request short enough to finish well inside proxy timeouts,
// even on a slow phone connection.
const UploadChunkSize = 4 << 20

// MaxUploadSize is the largest file the upload page accepts.
const MaxUploadSize = 20 << 30

// PendingUploadKeep is how long a half-finished upload waits to be resumed before it's thrown away.
const PendingUploadKeep = 48 * time.Hour

var (
	ErrUploadOffset   = errors.New("the piece doesn't start where the upload left off")
	ErrUploadTooLarge = errors.New("the upload is larger than announced")
)

var chunkLocks sync.Map

func incomingPath(library *models.Library, upload *models.PendingUpload) string {
	return filepath.Join(library.Path, "Uploads", ".incoming", fmt.Sprintf("%d.part", upload.ID))
}

// StartUpload sets aside room for a file that will arrive in pieces.
func StartUpload(ctx context.Context, library *models.Library, upload *models.PendingUpload) error {
	if err := model.Create(ctx, upload); err != nil {
		return err
	}

	path := incomingPath(library, upload)
	if err := os.MkdirAll(filepath.Dir(path), 0o775); err != nil {
		return fmt.Errorf("create incoming folder: %w", err)
	}

	return os.WriteFile(path, nil, 0o664)
}

// UploadReceived reports how many bytes of a pending upload have arrived.
func UploadReceived(library *models.Library, upload *models.PendingUpload) (int64, error) {
	info, err := os.Stat(incomingPath(library, upload))
	if err != nil {
		return 0, err
	}

	return info.Size(), nil
}

// AppendUploadChunk adds the piece that starts at offset. Once every byte has arrived, the
// file moves into the library and its media item ID is returned. A piece that doesn't start
// where the upload left off returns ErrUploadOffset with the bytes received so far, so a
// retried or repeated piece is never written twice.
func AppendUploadChunk(ctx context.Context, library *models.Library, upload *models.PendingUpload, offset int64, chunk *web.Upload, now time.Time) (int64, int64, error) {
	lock, _ := chunkLocks.LoadOrStore(upload.ID, &sync.Mutex{})
	lock.(*sync.Mutex).Lock()
	defer lock.(*sync.Mutex).Unlock()

	received, err := UploadReceived(library, upload)
	if err != nil {
		return 0, 0, err
	}
	if received != offset {
		return received, 0, ErrUploadOffset
	}
	if offset+chunk.Size > upload.Size {
		return received, 0, ErrUploadTooLarge
	}

	path := incomingPath(library, upload)
	if err := appendChunk(path, chunk); err != nil {
		os.Truncate(path, received)
		return received, 0, err
	}
	received += chunk.Size
	if _, err := db.Table("pending_uploads").WhereEq("id", upload.ID).Update(ctx, db.Values{"updated_at": now}); err != nil {
		return received, 0, err
	}
	if received < upload.Size {
		return received, 0, nil
	}

	id, err := finishUpload(ctx, library, upload, now)

	return received, id, err
}

func appendChunk(path string, chunk *web.Upload) error {
	destination, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		return err
	}

	return copyUpload(destination, chunk)
}

func finishUpload(ctx context.Context, library *models.Library, upload *models.PendingUpload, now time.Time) (int64, error) {
	path := incomingPath(library, upload)
	defer chunkLocks.Delete(upload.ID)
	defer model.Delete(context.WithoutCancel(ctx), upload)

	detected, err := mimetype.DetectFile(path)
	if err != nil {
		os.Remove(path)
		return 0, err
	}
	reserved, target, err := reserveUpload(library, upload.Name, detected.Extension(), now)
	if err != nil {
		os.Remove(path)
		return 0, err
	}
	reserved.Close()
	if err := os.Rename(path, target); err != nil {
		os.Remove(target)
		os.Remove(path)
		return 0, fmt.Errorf("move upload into place: %w", err)
	}

	return recordUpload(ctx, library, target)
}

// ForgetStaleUploads throws away uploads nobody has added to since before.
func ForgetStaleUploads(ctx context.Context, before time.Time) error {
	stale, err := model.Query[models.PendingUpload]().Where("updated_at", "<", before).Get(ctx)
	if err != nil {
		return err
	}

	for _, upload := range stale {
		library, err := model.Find[models.Library](ctx, upload.LibraryID)
		if err == nil {
			os.Remove(incomingPath(&library, &upload))
		}
		if err := model.Delete(ctx, &upload); err != nil {
			return err
		}
	}

	return nil
}
