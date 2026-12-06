// Package computerkeys replaces the key of the user's computer.
package computerkeys

import (
	"go.laravel.com/web"

	"app/machines"
	"app/models"
)

// Store makes a new key and cancels the old one at once.
func Store(r *web.Request) *web.Response {
	machine, err := machines.Computer(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	if machine == nil {
		return web.Abort(404)
	}

	key, err := machines.Rotate(r, machine)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"machine": machine, "key": key})
}
