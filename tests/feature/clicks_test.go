package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestEachRedirectCountsAClick(t *testing.T) {
	client := tests.New(t)
	link := client.Create(factories.Link)

	client.Get("/s/" + link.Slug)
	client.Get("/s/" + link.Slug)

	client.Get("/links/"+link.Slug).AssertProp("link.clicks", 2)
	client.Get("/").AssertProp("links.0.clicks", 2)
}

func TestPendingClicksAddToTheSyncedTotal(t *testing.T) {
	client := tests.New(t)
	link := client.Create(factories.Link, func(l *models.Link) { l.Clicks = 10 })

	client.Get("/s/" + link.Slug)

	client.Get("/links/"+link.Slug).AssertProp("link.clicks", 11)
}
