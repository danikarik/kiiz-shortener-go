package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/jobs"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Job(jobs.SyncClicks{}).EveryMinute().WithoutOverlapping().OnOneRunner()
}
