package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/history"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/handlers/sites"
)

// Web holds everything that needs the session. These routes live under /api so
// the frontend proxy forwards them, but unlike routes/api.go they check CSRF.
func Web(route *routing.Router, cfg *config.Config) {
	// Answers carry the user's data: no browser or proxy should keep them.
	api := route.Prefix("/api").Middleware(middleware.CacheHeaders{Private: true, NoStore: true})

	api.Get("/session", sessions.Show)
	api.Post("/session", sessions.Store)
	api.Post("/users", registrations.Store)

	api.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Delete("/session", sessions.Destroy)
		route.Get("/history", history.Index)
		route.Get("/sites", sites.Index)
		route.Post("/sites", sites.Store)
		route.Put("/sites/{site}", sites.Update)
		route.Delete("/sites/{site}", sites.Destroy)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
