package commands

import (
	"context"
	"fmt"

	"go.laravel.com/console"
	"go.laravel.com/model"

	"app/models"
	"app/monitor"
)

type CheckSites struct{}

func (*CheckSites) Name() string        { return "sites:check" }
func (*CheckSites) Description() string { return "Check every registered site" }

func (*CheckSites) Run(ctx context.Context, c *console.Console) error {
	client, err := monitor.ClientFor(ctx)
	if err != nil {
		return err
	}

	sites, err := model.Query[models.Site]().OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}

	checked, err := monitor.CheckAll(ctx, client, sites)
	for _, check := range checked {
		c.Line(fmt.Sprintf("%s %s %s %dms", check.Site.Name, check.Site.URL, check.Site.Status, check.Result.ResponseMs))
	}

	return err
}
