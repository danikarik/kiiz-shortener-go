package feature_test

import (
	"testing"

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
