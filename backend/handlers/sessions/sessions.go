// Package sessions logs users in and out of the JSON API.
package sessions

import (
	"errors"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

// Show tells the frontend who is logged in. It always answers 200, so a guest
// also receives the CSRF cookie.
func Show(r *web.Request) *web.Response {
	settings := services.From(r)

	return web.JSON(map[string]any{
		"user":         r.User[models.User](),
		"registration": settings.Accounts.AllowRegistration,
		"reverb_key":   settings.ReverbKey,
	})
}

type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	// Only failed attempts count.
	limit := rate.PerMinute(5)
	key := "login:" + strings.ToLower(form.Email) + "|" + r.IP()
	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", "Demasiados intentos. Espera un minuto."))
		}

		return web.Fail(err)
	}

	if err := auth.Attempt(r, form.Email, form.Password, false); err != nil {
		_ = rate.Hit(r, key, limit)

		return web.Fail(err)
	}
	_ = rate.Clear(r, key)

	return web.NoContent()
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
