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

	for url, name := range map[string]string{
		"https://example.com": "Example",
		"http://target":       "Target",
	} {
		_, _, err = model.UpdateOrCreate[models.Site](ctx,
			db.Values{"user_id": user.ID, "url": url},
			db.Values{"name": name},
		)
		if err != nil {
			return err
		}
	}

	return nil
}
