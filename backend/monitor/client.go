package monitor

import (
	"context"
	"errors"
	"net/http"

	"go.laravel.com/config"

	"app/services"
)

// ClientFor builds the guarded client from the application's settings.
func ClientFor(ctx context.Context) (*http.Client, error) {
	settings := services.From(ctx).Monitor
	if len(settings.AllowedHosts) > 0 && config.From(ctx).App.Env == config.Production {
		return nil, errors.New("MONITOR_ALLOWED_HOSTS is not allowed in production")
	}

	return NewClient(settings.Timeout, settings.AllowedHosts...), nil
}
