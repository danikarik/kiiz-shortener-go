package feature_test

import (
	"testing"

	"go.laravel.com/cache"
	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestAShortLinkRedirectsToItsURL(t *testing.T) {
	client := tests.New(t)
	link := client.Create(factories.Link)

	client.Get("/s/" + link.Slug).AssertRedirect(link.URL)
}

func TestAnUnknownShortLinkIsNotFound(t *testing.T) {
	client := tests.New(t)

	client.Get("/s/missing1").AssertNotFound()
}

func TestARedirectStartsNoSession(t *testing.T) {
	client := tests.New(t)
	link := client.Create(factories.Link)

	client.Get("/s/" + link.Slug).AssertHeaderMissing("Set-Cookie")
}

func TestARedirectCachesTheURL(t *testing.T) {
	client := tests.New(t)
	link := client.Create(factories.Link)

	client.Get("/s/" + link.Slug).AssertRedirect(link.URL)

	if _, err := db.Exec(client.Context(), "delete from links where id = ?", link.ID); err != nil {
		t.Fatal(err)
	}

	client.Get("/s/" + link.Slug).AssertRedirect(link.URL)
}

func TestAnUnknownSlugIsNotCached(t *testing.T) {
	client := tests.New(t)

	client.Get("/s/missing1").AssertNotFound()

	cached, err := cache.Has(client.Context(), "links:url:missing1")
	if err != nil || cached {
		t.Errorf("an unknown slug was cached (%v)", err)
	}
}
