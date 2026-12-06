package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/agent"
	"app/machines"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	// The agent only sends: the machine is known by its key, and nothing here answers with data.
	route.Middleware(machines.Authenticate{}, middleware.ThrottlePerMinute(30).WithBucket("agent")).
		Post("/agent/metrics", agent.Store)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
