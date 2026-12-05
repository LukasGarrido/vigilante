package services

import (
	"context"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	Monitor Monitor
}

type Monitor struct {
	// AllowedHosts are internal "host:port" exceptions, only for development.
	AllowedHosts []string
	Timeout      time.Duration
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Monitor: Monitor{
			AllowedHosts: strings.FieldsFunc(env.String("MONITOR_ALLOWED_HOSTS", ""), func(r rune) bool {
				return r == ',' || r == ' '
			}),
			Timeout: time.Duration(env.Int("MONITOR_TIMEOUT", 10)) * time.Second,
		},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
