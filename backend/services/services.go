package services

import (
	"context"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	Monitor  Monitor
	Accounts Accounts
	// ReverbKey is public: the browser needs it to open the WebSocket.
	ReverbKey string
}

type Monitor struct {
	// AllowedHosts are internal "host:port" exceptions, only for development.
	AllowedHosts []string
	Timeout      time.Duration
}

// Accounts limits who can make this server request URLs.
type Accounts struct {
	AllowRegistration bool
	MaxSites          int
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Monitor: Monitor{
			AllowedHosts: strings.FieldsFunc(env.String("MONITOR_ALLOWED_HOSTS", ""), func(r rune) bool {
				return r == ',' || r == ' '
			}),
			Timeout: time.Duration(env.Int("MONITOR_TIMEOUT", 10)) * time.Second,
		},
		Accounts: Accounts{
			AllowRegistration: env.String("ALLOW_REGISTRATION", "false") == "true",
			MaxSites:          env.Int("MAX_SITES_PER_USER", 20),
		},
		ReverbKey: env.String("REVERB_APP_KEY", ""),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
