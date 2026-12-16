package actions

import (
	"context"
	"fmt"
	"strconv"

	"go.laravel.com/redis"

	"app/models"
)

// Pending clicks live in one hash, so the sync job can claim all of them at
// once by renaming it.
const pendingClicksKey = "links:pending-clicks"

func RecordClick(ctx context.Context, slug string) error {
	return redis.From(ctx).HIncrBy(ctx, pendingClicksKey, slug, 1).Err()
}

func AddPendingClicks(ctx context.Context, links ...*models.Link) error {
	if len(links) == 0 {
		return nil
	}

	slugs := make([]string, len(links))
	for i, link := range links {
		slugs[i] = link.Slug
	}

	counts, err := redis.From(ctx).HMGet(ctx, pendingClicksKey, slugs...).Result()
	if err != nil {
		return fmt.Errorf("read pending clicks: %w", err)
	}

	for i, count := range counts {
		if count, ok := count.(string); ok {
			pending, _ := strconv.ParseInt(count, 10, 64)
			links[i].Clicks += pending
		}
	}

	return nil
}
