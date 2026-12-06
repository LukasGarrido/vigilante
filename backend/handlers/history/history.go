// Package history reports what happened lately to the logged-in user's sites.
package history

import (
	"time"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/monitor"
)

func Index(r *web.Request) *web.Response {
	sites, err := model.Query[models.Site]().WhereEq("user_id", models.CurrentUser(r).ID).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	histories, err := monitor.History(r, sites, time.Now())
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(histories)
}
