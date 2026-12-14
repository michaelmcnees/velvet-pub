package jobs

import (
	"context"

	"go.laravel.com/date"

	"app/actions"
)

// EmptyExpiredTrash deletes files that have sat in the trash for longer than actions.TrashKeep.
type EmptyExpiredTrash struct{}

func (EmptyExpiredTrash) Handle(ctx context.Context) error {
	ids, err := actions.ExpiredTrash(ctx)
	if err != nil || len(ids) == 0 {
		return err
	}

	_, err = actions.DeleteForever(ctx, ids)

	return err
}

// ForgetStaleUploads clears out uploads that stopped partway and were never resumed.
type ForgetStaleUploads struct{}

func (ForgetStaleUploads) Handle(ctx context.Context) error {
	return actions.ForgetStaleUploads(ctx, date.Now(ctx).Add(-actions.PendingUploadKeep))
}
