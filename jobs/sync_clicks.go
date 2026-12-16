package jobs

import (
	"context"

	"app/actions"
)

type SyncClicks struct{}

func (j SyncClicks) Handle(ctx context.Context) error {
	return actions.SyncClicks(ctx)
}
