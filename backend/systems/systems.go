// Package systems groups what the user runs: a name, the machine it runs on and the sites that show how it answers.
package systems

import (
	"context"
	"errors"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/machines"
	"app/models"
)

// Max is how many systems a user may have.
const Max = 20

var (
	ErrForeignMachine = errors.New("machine is not the user's")
	ErrForeignSites   = errors.New("some sites are not the user's")
	ErrTooMany        = errors.New("too many systems")
)

// Input is what the user chooses for a system.
type Input struct {
	Name      string
	MachineID *int64
	SiteIDs   []int64
}

// Save creates the system, or updates it when it already has an id. The sites listed become its sites
// and the ones it had before are released. A site that was in another system moves here.
func Save(ctx context.Context, userID int64, system *models.System, in Input) error {
	if in.MachineID != nil {
		machine, err := machines.Owned(ctx, userID, *in.MachineID)
		if err != nil {
			return err
		}
		if machine == nil {
			return ErrForeignMachine
		}
	}

	ids := slices.Clone(in.SiteIDs)
	slices.Sort(ids)
	ids = slices.Compact(ids)
	if len(ids) > 0 {
		owned, err := model.Query[models.Site]().WhereEq("user_id", userID).WhereIn("id", ids).Count(ctx)
		if err != nil {
			return err
		}
		if int(owned) != len(ids) {
			return ErrForeignSites
		}
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if system.ID == 0 {
			count, err := model.Query[models.System]().WhereEq("user_id", userID).Count(ctx)
			if err != nil {
				return err
			}
			if count >= Max {
				return ErrTooMany
			}
			system.UserID, system.Name, system.MachineID = userID, in.Name, in.MachineID
			if err := model.Create(ctx, system); err != nil {
				return err
			}
		} else {
			system.Name, system.MachineID = in.Name, in.MachineID
			if err := model.Save(ctx, system); err != nil {
				return err
			}
			if _, err := db.Table("sites").WhereEq("system_id", system.ID).Update(ctx, db.Values{"system_id": nil}); err != nil {
				return err
			}
		}
		if len(ids) == 0 {
			return nil
		}
		_, err := db.Table("sites").WhereEq("user_id", userID).WhereIn("id", ids).Update(ctx, db.Values{"system_id": system.ID})

		return err
	})
}

// SiteIDs returns, for each of the systems, the ids of its sites.
func SiteIDs(ctx context.Context, all []models.System) (map[int64][]int64, error) {
	ids := make([]int64, len(all))
	for i, system := range all {
		ids[i] = system.ID
	}
	grouped := map[int64][]int64{}
	if len(ids) == 0 {
		return grouped, nil
	}

	sites, err := model.Query[models.Site]().WhereIn("system_id", ids).OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, site := range sites {
		grouped[*site.SystemID] = append(grouped[*site.SystemID], site.ID)
	}

	return grouped, nil
}
