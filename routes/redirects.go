package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/redirects"
)

func Redirects(route *routing.Router, cfg *config.Config) {
	route.Get("/s/{link:slug}", redirects.Show).
		Where("link", routing.AlphaNumeric).
		Name("redirects.show")
}
