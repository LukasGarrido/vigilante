// Package fleet lists every machine of the logged-in user with its health.
package fleet

import (
	"time"

	"go.laravel.com/web"

	"app/machines"
	"app/models"
)

// Index answers the computer and the servers, each with its summary.
func Index(r *web.Request) *web.Response {
	all, err := machines.All(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}

	now := time.Now()
	overviews := make([]machines.Overview, 0, len(all))
	for _, machine := range all {
		overview, err := machines.Summarize(r, machine, now)
		if err != nil {
			return web.Fail(err)
		}
		overviews = append(overviews, overview)
	}

	return web.JSON(overviews)
}
