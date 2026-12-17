package jobs

import (
	"context"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/queue"

	"app/actions"
)

type SyncClicks struct{}

func (j SyncClicks) Middleware() []queue.Middleware {
	return []queue.Middleware{skipWhileSyncing}
}

func (j SyncClicks) Handle(ctx context.Context) error {
	return actions.SyncClicks(ctx)
}

// A second run would treat the clicks the first run is still writing as
// leftovers of a failed sync and add them again. The next minute's run picks
// up whatever a skipped run would have synced.
func skipWhileSyncing(ctx context.Context, next func(ctx context.Context) error) error {
	_, err := cache.Lock("links:sync-clicks", 5*time.Minute).Run(ctx, next)

	return err
}
