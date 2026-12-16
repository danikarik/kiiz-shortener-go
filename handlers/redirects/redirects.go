package redirects

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	link, err := model.FromRoute[models.Link](r, "link")
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.RecordClick(r, link.Slug); err != nil {
		r.Report(err)
	}

	return web.Redirect(link.URL)
}
