// Package fleet lists every machine of the logged-in user with its health.
package fleet

import (
	"strconv"
	"time"

	"go.laravel.com/web"

	"app/machines"
	"app/models"
)

// Show answers one machine over the range of the query (?range=1h|6h|24h|7d, the day by default).
// A machine that is not the user's answers 404.
func Show(r *web.Request) *web.Response {
	span, ok := machines.ParseRange(r.URL.Query().Get("range"))
	if !ok {
		return web.Invalid("range", "Usa 1h, 6h, 24h o 7d.")
	}
	id, err := strconv.ParseInt(r.PathValue("machine"), 10, 64)
	if err != nil {
		return web.Abort(404)
	}
	machine, err := machines.Owned(r, models.CurrentUser(r).ID, id)
	if err != nil {
		return web.Fail(err)
	}
	if machine == nil {
		return web.Abort(404)
	}

	overview, err := machines.SummarizeRange(r, *machine, time.Now(), span)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(overview)
}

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
