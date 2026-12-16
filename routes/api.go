package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/api/links"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Get("/links", links.Index).Name("api.links.index")
	route.Post("/links", links.Store).Middleware(limitLinkCreation).Name("api.links.store")
	route.Get("/links/{link:slug}", links.Show).
		Where("link", routing.AlphaNumeric).
		Name("api.links.show")
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
