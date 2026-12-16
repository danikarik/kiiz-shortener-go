package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/redis"

	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
)

func TestSyncingMovesPendingClicksIntoTheDatabase(t *testing.T) {
	client := tests.New(t)
	link := client.Create(factories.Link, func(l *models.Link) { l.Clicks = 10 })

	client.Get("/s/" + link.Slug)
	client.Get("/s/" + link.Slug)

	client.Attempt(jobs.SyncClicks{}).AssertSucceeded()

	client.AssertDatabaseHas("links", db.Values{"slug": link.Slug, "clicks": 12})
	client.Get("/links/"+link.Slug).AssertProp("link.clicks", 12)
}

func TestSyncingRetriesClicksLeftByAFailedSync(t *testing.T) {
	client := tests.New(t)
	link := client.Create(factories.Link)
	ctx := client.Context()
	redis.From(ctx).HSet(ctx, "links:syncing-clicks", link.Slug, 3)

	client.Get("/s/" + link.Slug)

	client.Attempt(jobs.SyncClicks{}).AssertSucceeded()
	client.AssertDatabaseHas("links", db.Values{"slug": link.Slug, "clicks": 3})

	client.Attempt(jobs.SyncClicks{}).AssertSucceeded()
	client.AssertDatabaseHas("links", db.Values{"slug": link.Slug, "clicks": 4})
}

func TestSyncingWithNoClicksDoesNothing(t *testing.T) {
	client := tests.New(t)

	client.Attempt(jobs.SyncClicks{}).AssertSucceeded()
}
