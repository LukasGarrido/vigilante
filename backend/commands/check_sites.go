package commands

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/model"

	"app/models"
	"app/monitor"
	"app/services"
)

type CheckSites struct{}

func (*CheckSites) Name() string        { return "sites:check" }
func (*CheckSites) Description() string { return "Check every registered site" }

func (*CheckSites) Run(ctx context.Context, c *console.Console) error {
	settings := services.From(ctx).Monitor
	if len(settings.AllowedHosts) > 0 && config.From(ctx).App.Env == config.Production {
		return errors.New("MONITOR_ALLOWED_HOSTS is not allowed in production")
	}
	client := monitor.NewClient(settings.Timeout, settings.AllowedHosts...)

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
