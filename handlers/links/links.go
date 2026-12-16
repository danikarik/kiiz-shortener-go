package links

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type NewLink struct {
	URL string `json:"url"`
}

func (f *NewLink) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.URL, rule.Required, rule.URL, rule.Max(2048)),
	)
}

func Index(r *web.Request) *web.Response {
	links, err := model.Query[models.Link]().Latest("created_at").Limit(50).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	pending := make([]*models.Link, len(links))
	for i := range links {
		pending[i] = &links[i]
	}
	if err := actions.AddPendingClicks(r, pending...); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Links/Index", inertia.Props{"links": links})
}

func Show(r *web.Request) *web.Response {
	link, err := model.FromRoute[models.Link](r, "link")
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.AddPendingClicks(r, &link); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Links/Show", inertia.Props{"link": link})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewLink]()
	if err != nil {
		return web.Fail(err)
	}

	link, err := actions.ShortenURL(r, form.URL)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Short link created: /s/"+link.Slug)

	return web.RedirectRoute("links.index")
}
