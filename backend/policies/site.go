// Package policies decides what each user may do.
package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

func UpdateSite(site *models.Site) auth.Ability[models.User] { return ownsSite(site) }

func DeleteSite(site *models.Site) auth.Ability[models.User] { return ownsSite(site) }

// ownsSite answers 404 to others, so they cannot learn which ids exist.
func ownsSite(site *models.Site) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		if user.ID != site.UserID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}

func ManageSystem(system *models.System) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		if user.ID != system.UserID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}
