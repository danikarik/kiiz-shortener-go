package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/links"
)

// limitLinkCreation is shared by the form and the API, so neither is a way
// around the other's limit.
var limitLinkCreation = middleware.ThrottlePerMinute(10).WithBucket("links.create")

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", links.Index).Name("links.index")
	route.Post("/links", links.Store).
		Middleware(limitLinkCreation).
		Name("links.store")
	route.Get("/links/{link:slug}", links.Show).
		Where("link", routing.AlphaNumeric).
		Name("links.show")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
