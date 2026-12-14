package actions

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

// A scan that hasn't finished after this long died with its worker, so it no longer counts.
const staleScan = 3 * time.Hour

// Activity is the background work people can see progress for: folders being scanned and
// files waiting for their thumbnails.
type Activity struct {
	Scanning []string `json:"scanning"`
	Waiting  int      `json:"waiting"`
	Ready    int      `json:"ready"`
	Failed   int      `json:"failed"`
}

func CurrentActivity(ctx context.Context) (Activity, error) {
	activity := Activity{Scanning: []string{}}

	scanning, err := model.Query[models.Library]().
		Where("scan_started_at", ">", date.Now(ctx).Add(-staleScan)).
		OrderBy("name").
		Get(ctx)
	if err != nil {
		return activity, err
	}
	for _, library := range scanning {
		activity.Scanning = append(activity.Scanning, library.Name)
	}

	present := func() *model.Builder[models.MediaItem] {
		return model.Query[models.MediaItem]().WhereNull("missing_at").WhereNull("trashed_at")
	}
	if activity.Ready, err = present().WhereNotNull("processed_at").Count(ctx); err != nil {
		return activity, err
	}
	if activity.Waiting, err = present().WhereNull("processed_at").WhereNull("failed_at").Count(ctx); err != nil {
		return activity, err
	}
	activity.Failed, err = present().WhereNull("processed_at").WhereNotNull("failed_at").Count(ctx)

	return activity, err
}
