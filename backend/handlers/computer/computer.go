// Package computer is the logged-in user's own computer: its health and its connection.
package computer

import (
	"errors"
	"time"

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

// Show answers {"computer": null} until one is connected.
func Show(r *web.Request) *web.Response {
	machine, err := machines.Computer(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	if machine == nil {
		return web.JSON(map[string]any{"computer": nil})
	}

	overview, err := machines.Summarize(r, *machine, time.Now())
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"computer": overview})
}

// Store connects the computer. The key goes out in this answer and never again.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	machine, key, err := machines.ConnectComputer(r, models.CurrentUser(r).ID, form.Name)
	if errors.Is(err, machines.ErrAlreadyConnected) {
		return web.Invalid("name", "Ya conectaste tu equipo.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(map[string]any{"machine": machine, "key": key})
}

// Destroy disconnects the computer and deletes what it reported.
func Destroy(r *web.Request) *web.Response {
	machine, err := machines.Computer(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	if machine == nil {
		return web.Abort(404)
	}
	if err := model.Delete(r, machine); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
