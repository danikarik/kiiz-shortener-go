package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/links"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", links.Index).Name("links.index")
	route.Post("/links", links.Store).Name("links.store")
	route.Get("/links/{link:slug}", links.Show).
		Where("link", routing.AlphaNumeric).
		Name("links.show")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
