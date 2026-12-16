package redirects

import (
	"go.laravel.com/web"

	"app/actions"
)

func Show(r *web.Request) *web.Response {
	slug := r.PathValue("slug")

	url, err := actions.FindURL(r, slug)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.RecordClick(r, slug); err != nil {
		r.Report(err)
	}

	return web.Redirect(url)
}
