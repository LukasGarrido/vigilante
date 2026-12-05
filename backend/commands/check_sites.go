package commands

import (
	"context"

	"go.laravel.com/console"
	"go.laravel.com/model"

	"app/models"
)

type CheckSites struct{}

func (*CheckSites) Name() string        { return "sites:check" }
func (*CheckSites) Description() string { return "Check every registered site" }

func (*CheckSites) Run(ctx context.Context, c *console.Console) error {
	sites, err := model.Query[models.Site]().Get(ctx)
	if err != nil {
		return err
	}

	for _, site := range sites {
		c.Line(site.Name + " " + site.URL + " " + site.Status)
	}

	return nil
}
