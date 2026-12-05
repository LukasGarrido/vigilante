// Package sites is the JSON CRUD of the logged-in user's sites.
package sites

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/monitor"
	"app/policies"
	"app/services"
)

type Form struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.URL, rule.Required, rule.Max(255)),
	)
}

func Index(r *web.Request) *web.Response {
	sites, err := model.Query[models.Site]().WhereEq("user_id", models.CurrentUser(r).ID).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if sites == nil {
		sites = []models.Site{}
	}

	return web.JSON(sites)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	// A friendly early answer. The real block happens when connecting.
	if err := monitor.CheckURL(form.URL); err != nil {
		return web.Invalid("url", "Usa una dirección http o https, sin credenciales.")
	}

	user := models.CurrentUser(r)
	count, err := model.Query[models.Site]().WhereEq("user_id", user.ID).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if count >= services.From(r).Accounts.MaxSites {
		return web.Invalid("url", "Llegaste al máximo de sitios.")
	}

	site := models.Site{UserID: user.ID, Name: form.Name, URL: form.URL, Status: monitor.StatusUnknown}
	if err := model.Create(r, &site); err != nil {
		return web.Fail(err)
	}

	return web.Created(site)
}

func Update(r *web.Request) *web.Response {
	site, err := model.FromRoute[models.Site](r, "site")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateSite(&site)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if err := monitor.CheckURL(form.URL); err != nil {
		return web.Invalid("url", "Usa una dirección http o https, sin credenciales.")
	}

	updated, err := monitor.Edit(r, site.ID, form.Name, form.URL)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(updated)
}

func Destroy(r *web.Request) *web.Response {
	site, err := model.FromRoute[models.Site](r, "site")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.DeleteSite(&site)); err != nil {
		return web.Fail(err)
	}
	if err := monitor.Delete(r, &site); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
