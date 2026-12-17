package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/tests"
)

var onKiiz = laraveltest.Env(map[string]string{"KIIZ_CLOUD": "true"})

func TestOnKiizShortURLsUseTheVisitorsScheme(t *testing.T) {
	client := tests.New(t, onKiiz)
	client.Create(factories.Link)

	client.WithHeader("X-Forwarded-Proto", "https").
		GetJSON("/api/links").
		AssertJSONPathWhere("0.short_url", func(shortURL string) bool {
			return strings.HasPrefix(shortURL, "https://")
		})
}

func TestOnKiizEachVisitorHasTheirOwnCreationLimit(t *testing.T) {
	client := tests.New(t, onKiiz)
	form := url.Values{"url": {"https://laravel.com"}}

	for range 10 {
		client.WithHeader("X-Forwarded-For", "203.0.113.7").Post("/links", form).AssertRedirect("/")
	}

	client.WithHeader("X-Forwarded-For", "203.0.113.7").Post("/links", form).AssertTooManyRequests()
	client.WithHeader("X-Forwarded-For", "203.0.113.8").Post("/links", form).AssertRedirect("/")
}
