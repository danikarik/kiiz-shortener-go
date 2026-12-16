package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/redirects"
)

func Redirects(route *routing.Router, cfg *config.Config) {
	route.Get("/s/{slug}", redirects.Show).
		Where("slug", routing.AlphaNumeric).
		Name("redirects.show")
}
