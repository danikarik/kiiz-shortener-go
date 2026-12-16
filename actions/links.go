package actions

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/models"
)

const slugLength = 7

func ShortenURL(ctx context.Context, url string) (models.Link, error) {
	for range 5 {
		link := models.Link{Slug: str.Random(slugLength), URL: url}

		err := model.Create(ctx, &link)
		if err == nil {
			return link, nil
		}
		if !db.IsUniqueViolation(err) {
			return models.Link{}, fmt.Errorf("create link: %w", err)
		}
	}

	return models.Link{}, errors.New("create link: no free slug after 5 attempts")
}
