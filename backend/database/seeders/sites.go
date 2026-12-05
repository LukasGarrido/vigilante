package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func sites(ctx context.Context) error {
	user, err := model.Query[models.User]().WhereEq("email", "test@example.com").Sole(ctx)
	if err != nil {
		return err
	}

	_, _, err = model.UpdateOrCreate[models.Site](ctx,
		db.Values{"user_id": user.ID, "url": "https://example.com"},
		db.Values{"name": "Example"},
	)

	return err
}
