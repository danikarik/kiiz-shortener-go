package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheAPIListsLinks(t *testing.T) {
	client := tests.New(t)
	link := client.Create(factories.Link)

	client.GetJSON("/api/links").
		AssertOK().
		AssertJSONCount("", 1).
		AssertJSONPath("0.slug", link.Slug).
		AssertJSONPathWhere("0.short_url", func(shortURL string) bool {
			return strings.HasSuffix(shortURL, "/s/"+link.Slug)
		})
}

func TestTheAPIShowsALinkWithItsClicks(t *testing.T) {
	client := tests.New(t)
	link := client.Create(factories.Link, func(l *models.Link) { l.Clicks = 10 })

	client.Get("/s/" + link.Slug)

	client.GetJSON("/api/links/"+link.Slug).
		AssertOK().
		AssertJSONPath("url", link.URL).
		AssertJSONPath("clicks", 11)
}

func TestTheAPIReturns404ForAnUnknownLink(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/links/missing1").AssertNotFound()
}

func TestTheAPIShortensAURL(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/links", map[string]any{"url": "https://laravel.com/go/docs"}).
		AssertCreated().
		AssertJSONPath("url", "https://laravel.com/go/docs")

	client.AssertDatabaseHas("links", db.Values{"url": "https://laravel.com/go/docs"})
}

func TestTheAPIRejectsANonHTTPURL(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/links", map[string]any{"url": "javascript:alert(1)"}).
		AssertUnprocessable().
		AssertInvalid("url")

	client.AssertDatabaseCount("links", 0)
}

func TestTheAPISharesTheFormsCreationLimit(t *testing.T) {
	client := tests.New(t)

	for range 10 {
		client.PostJSON("/api/links", map[string]any{"url": "https://laravel.com"}).AssertCreated()
	}

	client.Post("/links", url.Values{"url": {"https://laravel.com"}}).AssertTooManyRequests()
}
