package links

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/actions"
	weblinks "app/handlers/links"
	"app/models"
)

type shortLink struct {
	models.Link
	ShortURL string `json:"short_url"`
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

	body := make([]shortLink, len(links))
	for i, link := range links {
		if body[i], err = present(r, link); err != nil {
			return web.Fail(err)
		}
	}

	return web.JSON(body)
}

func Show(r *web.Request) *web.Response {
	link, err := model.FromRoute[models.Link](r, "link")
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.AddPendingClicks(r, &link); err != nil {
		return web.Fail(err)
	}

	body, err := present(r, link)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(body)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[weblinks.NewLink]()
	if err != nil {
		return web.Fail(err)
	}

	link, err := actions.ShortenURL(r, form.URL)
	if err != nil {
		return web.Fail(err)
	}

	body, err := present(r, link)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(body)
}

func present(ctx context.Context, link models.Link) (shortLink, error) {
	shortURL, err := urls.Route(ctx, "redirects.show", "slug", link.Slug)

	return shortLink{Link: link, ShortURL: shortURL}, err
}
