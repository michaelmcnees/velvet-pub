package jobs

import (
	"context"
	"fmt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/actions"
	"app/models"
)

var All = []any{
	ScanLibrary{},
	ScanAllLibraries{},
	EmptyExpiredTrash{},
	ForgetStaleUploads{},
	ApplyFolderRule{},
	RequeueLostItems{},
	CorrectOrientation{},
	ProcessMediaItem{},
	ImportWhisparrDownload{},
	RenameWhisparrFiles{},
	SyncWhisparrImports{},
	IdentifyMedia{},
	IdentifyNewMedia{},
	CheckWishlistPrices{},
	CheckToyPrice{},
	ClassifyMedia{},
	ClassifyNewMedia{},
	CheckRedgifs{},
	CheckRedgifsFollow{},
	SaveRedgifsPost{},
}

// QueueScan queues a scan and marks the library as scanning straight away, so the progress
// indicator shows it while the scan waits for a worker.
func QueueScan(ctx context.Context, library *models.Library) error {
	if _, err := db.Table("libraries").WhereEq("id", library.ID).Update(ctx, db.Values{"scan_started_at": date.Now(ctx)}); err != nil {
		return err
	}

	_, err := queue.Dispatch(ctx, ScanLibrary{LibraryID: library.ID})

	return err
}

type ScanLibrary struct {
	LibraryID int64 `json:"library_id"`
}

func (j ScanLibrary) Handle(ctx context.Context) error {
	library, err := model.Find[models.Library](ctx, j.LibraryID)
	if err != nil {
		return err
	}

	result, err := actions.ScanLibrary(ctx, &library)
	if err != nil {
		return err
	}

	if err := actions.ApplyFolderRule(ctx, &library, result.Pending); err != nil {
		return fmt.Errorf("file folders: %w", err)
	}

	return QueueProcessing(ctx, result.Pending)
}

func (ScanLibrary) JobOptions() queue.Options {
	return queue.Options{Timeout: 2 * time.Hour}
}

// ApplyFolderRule files a whole library by its folders after its rule changes.
type ApplyFolderRule struct {
	LibraryID int64 `json:"library_id"`
}

func (j ApplyFolderRule) Handle(ctx context.Context) error {
	library, err := model.Find[models.Library](ctx, j.LibraryID)
	if err != nil {
		return err
	}

	return actions.ApplyFolderRule(ctx, &library, nil)
}

func (ApplyFolderRule) JobOptions() queue.Options {
	return queue.Options{Timeout: time.Hour}
}

type ScanAllLibraries struct{}

func (ScanAllLibraries) Handle(ctx context.Context) error {
	libraries, err := model.Query[models.Library]().OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}

	for i := range libraries {
		library := &libraries[i]
		if err := QueueScan(ctx, library); err != nil {
			return fmt.Errorf("queue scan of %s: %w", library.Name, err)
		}
	}

	return nil
}

type ProcessMediaItem struct {
	MediaItemID int64 `json:"media_item_id"`
}

func (j ProcessMediaItem) Handle(ctx context.Context) error {
	item, err := model.Query[models.MediaItem]().With("library").Find(ctx, j.MediaItemID)
	if err != nil {
		return err
	}

	return actions.ProcessMediaItem(ctx, &item)
}

// Failed marks the file so progress stops counting it as waiting; a later change to the file retries it.
func (j ProcessMediaItem) Failed(ctx context.Context, _ error) error {
	_, err := db.Table("media_items").WhereEq("id", j.MediaItemID).Update(ctx, db.Values{"failed_at": date.Now(ctx)})

	return err
}

func (ProcessMediaItem) JobOptions() queue.Options {
	return queue.Options{Tries: 2, Backoff: []time.Duration{time.Minute}, Timeout: 5 * time.Minute}
}

// QueueProcessing queues the processing job for each file.
func QueueProcessing(ctx context.Context, ids []int64) error {
	for _, id := range ids {
		if _, err := queue.Dispatch(ctx, ProcessMediaItem{MediaItemID: id}); err != nil {
			return fmt.Errorf("queue processing: %w", err)
		}
	}

	return nil
}

// RequeueLostItems gives files whose job vanished, usually with a worker that died, another go.
type RequeueLostItems struct{}

func (RequeueLostItems) Handle(ctx context.Context) error {
	lost, err := actions.LostItems(ctx)
	if err != nil {
		return err
	}

	return QueueProcessing(ctx, lost)
}

// CorrectOrientation fixes the dimensions of older files a batch at a time until none are left.
type CorrectOrientation struct{}

func (CorrectOrientation) Handle(ctx context.Context) error {
	_, err := actions.CorrectOrientation(ctx, 500)

	return err
}

func (CorrectOrientation) JobOptions() queue.Options {
	return queue.Options{Timeout: 30 * time.Minute}
}
