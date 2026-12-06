// Package servers connects and disconnects the user's servers.
package servers

import (
	"errors"
	"strconv"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/machines"
	"app/models"
)

type Form struct {
	Name string `json:"name"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(255)))
}

// Store connects a server. The key goes out in this answer and never again.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	machine, key, err := machines.ConnectServer(r, models.CurrentUser(r).ID, form.Name)
	if errors.Is(err, machines.ErrTooManyServers) {
		return web.Invalid("name", "Llegaste al máximo de servidores.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(map[string]any{"machine": machine, "key": key})
}

// Destroy disconnects a server and deletes what it reported. One that is not the user's answers 404.
func Destroy(r *web.Request) *web.Response {
	machine, response := Owned(r)
	if response != nil {
		return response
	}
	if err := model.Delete(r, machine); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// Owned finds the server of the route among the logged-in user's.
func Owned(r *web.Request) (*models.Machine, *web.Response) {
	id, err := strconv.ParseInt(r.PathValue("server"), 10, 64)
	if err != nil {
		return nil, web.Abort(404)
	}
	machine, err := machines.Server(r, models.CurrentUser(r).ID, id)
	if err != nil {
		return nil, web.Fail(err)
	}
	if machine == nil {
		return nil, web.Abort(404)
	}

	return machine, nil
}
