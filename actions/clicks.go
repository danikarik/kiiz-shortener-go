package actions

import (
	"context"
	"fmt"
	"strconv"

	"go.laravel.com/db"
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

// syncingClicksKey holds the clicks a sync has claimed. It outlives a failed
// sync, so the next run retries those clicks before claiming new ones.
const syncingClicksKey = "links:syncing-clicks"

func SyncClicks(ctx context.Context) error {
	client := redis.From(ctx)

	leftover, err := client.Exists(ctx, syncingClicksKey).Result()
	if err != nil {
		return fmt.Errorf("check for unsynced clicks: %w", err)
	}
	if leftover == 0 {
		pending, err := client.Exists(ctx, pendingClicksKey).Result()
		if err != nil {
			return fmt.Errorf("check for pending clicks: %w", err)
		}
		if pending == 0 {
			return nil
		}
		if err := client.Rename(ctx, pendingClicksKey, syncingClicksKey).Err(); err != nil {
			return fmt.Errorf("claim pending clicks: %w", err)
		}
	}

	counts, err := client.HGetAll(ctx, syncingClicksKey).Result()
	if err != nil {
		return fmt.Errorf("read claimed clicks: %w", err)
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		for slug, count := range counts {
			clicks, err := strconv.ParseInt(count, 10, 64)
			if err != nil {
				return fmt.Errorf("parse clicks for %s: %w", slug, err)
			}
			if _, err := db.Exec(ctx, "update links set clicks = clicks + ? where slug = ?", clicks, slug); err != nil {
				return fmt.Errorf("add clicks to %s: %w", slug, err)
			}
		}

		return nil
	})
	if err != nil {
		return err
	}

	return client.Del(ctx, syncingClicksKey).Err()
}
