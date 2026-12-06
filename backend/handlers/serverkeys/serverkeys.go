// Package serverkeys replaces the key of one of the user's servers.
package serverkeys

import (
	"go.laravel.com/web"

	"app/handlers/servers"
	"app/machines"
)

// Store makes a new key and cancels the old one at once.
func Store(r *web.Request) *web.Response {
	machine, response := servers.Owned(r)
	if response != nil {
		return response
	}

	key, err := machines.Rotate(r, machine)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"machine": machine, "key": key})
}
