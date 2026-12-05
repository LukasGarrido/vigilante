package seeders

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

func sites(ctx context.Context) error {
	user, err := model.Query[models.User]().WhereEq("email", "test@example.com").Sole(ctx)
	if err != nil {
		return err
	}

	return model.Create(ctx, &models.Site{
		UserID: user.ID,
		Name:   "Example",
		URL:    "https://example.com",
	})
}