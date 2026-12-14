package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/jobs"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Job(jobs.ScanAllLibraries{}).DailyAt("03:00")
	s.Job(jobs.EmptyExpiredTrash{}).DailyAt("04:00")
	s.Job(jobs.ForgetStaleUploads{}).DailyAt("04:30")
	s.Job(jobs.CheckWishlistPrices{}).DailyAt("09:00")
	s.Job(jobs.RequeueLostItems{}).EveryFifteenMinutes()
	s.Job(jobs.CorrectOrientation{}).EveryTenMinutes().WithoutOverlapping()
	s.Job(jobs.SyncWhisparrImports{}).EveryFiveMinutes().WithoutOverlapping()
	s.Job(jobs.CheckRedgifs{}).EveryThirtyMinutes().WithoutOverlapping()
	s.Job(jobs.ClassifyNewMedia{}).EveryThirtyMinutes().WithoutOverlapping()
	s.Job(jobs.IdentifyNewMedia{}).EveryThirtyMinutes().WithoutOverlapping()
}
