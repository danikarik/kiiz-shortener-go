package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestTheHomePageListsLinks(t *testing.T) {
	client := tests.New(t)
	link := client.Create(factories.Link)

	client.Get("/").
		AssertOK().
		AssertInertia("Links/Index").
		AssertProp("links.0.slug", link.Slug)
}

func TestTheHomePageRendersWithNoLinks(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertProp("links", []any{})
}

func TestAVisitorCanShortenAURL(t *testing.T) {
	client := tests.New(t)

	client.Post("/links", url.Values{"url": {"https://laravel.com/go/docs"}}).
		AssertRedirect("/")

	client.AssertDatabaseHas("links", db.Values{"url": "https://laravel.com/go/docs"})
}

func TestShorteningRequiresAnHTTPURL(t *testing.T) {
	client := tests.New(t)

	client.Post("/links", url.Values{"url": {"javascript:alert(1)"}}).AssertInvalid("url")

	client.AssertDatabaseCount("links", 0)
}

func TestALinkHasAStatsPage(t *testing.T) {
	client := tests.New(t)
	link := client.Create(factories.Link)

	client.Get("/links/"+link.Slug).
		AssertOK().
		AssertInertia("Links/Show").
		AssertProp("link.url", link.URL).
		AssertProp("link.clicks", 0)
}

func TestAnUnknownLinkHasNoStatsPage(t *testing.T) {
	client := tests.New(t)

	client.Get("/links/missing1").AssertNotFound()
}
