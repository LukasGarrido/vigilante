// Package systems is the JSON CRUD of the logged-in user's systems.
package systems

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/systems"
)

type Form struct {
	Name      string  `json:"name"`
	MachineID *int64  `json:"machine_id"`
	SiteIDs   []int64 `json:"site_ids"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.SiteIDs, rule.Max(100)),
	)
}

// Answer is a system with the ids of its sites.
type Answer struct {
	models.System
	SiteIDs []int64 `json:"site_ids"`
}

func Index(r *web.Request) *web.Response {
	all, err := model.Query[models.System]().WhereEq("user_id", models.CurrentUser(r).ID).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	grouped, err := systems.SiteIDs(r, all)
	if err != nil {
		return web.Fail(err)
	}

	answers := make([]Answer, len(all))
	for i, system := range all {
		answers[i] = answer(system, grouped[system.ID])
	}

	return web.JSON(answers)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	var system models.System
	if response := save(r, &system, form); response != nil {
		return response
	}

	return web.Created(answer(system, form.SiteIDs))
}

func Update(r *web.Request) *web.Response {
	system, err := model.FromRoute[models.System](r, "system")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ManageSystem(&system)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if response := save(r, &system, form); response != nil {
		return response
	}

	return web.JSON(answer(system, form.SiteIDs))
}

func Destroy(r *web.Request) *web.Response {
	system, err := model.FromRoute[models.System](r, "system")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ManageSystem(&system)); err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &system); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func save(r *web.Request, system *models.System, form Form) *web.Response {
	err := systems.Save(r, models.CurrentUser(r).ID, system, systems.Input{Name: form.Name, MachineID: form.MachineID, SiteIDs: form.SiteIDs})
	switch {
	case errors.Is(err, systems.ErrForeignMachine):
		return web.Invalid("machine_id", "Esa máquina no existe.")
	case errors.Is(err, systems.ErrForeignSites):
		return web.Invalid("site_ids", "Alguno de esos sitios no existe.")
	case errors.Is(err, systems.ErrTooMany):
		return web.Invalid("name", "Llegaste al máximo de sistemas.")
	case err != nil:
		return web.Fail(err)
	}

	return nil
}

func answer(system models.System, siteIDs []int64) Answer {
	if siteIDs == nil {
		siteIDs = []int64{}
	}

	return Answer{System: system, SiteIDs: siteIDs}
}
