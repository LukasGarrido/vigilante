package machines

import (
	"context"
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type contextKey struct{}

// Authenticate lets in the agent that holds a machine's key, and hands the machine to the handler.
type Authenticate struct{}

func (Authenticate) Handle(r *web.Request, next web.Next) *web.Response {
	key := r.BearerToken()
	if key == "" {
		return web.Abort(http.StatusUnauthorized)
	}

	found, err := model.Query[models.Machine]().WhereEq("key_hash", hashKey(key)).Limit(1).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(found) == 0 {
		return web.Abort(http.StatusUnauthorized)
	}

	return next(r.WithContext(context.WithValue(r.Context(), contextKey{}, found[0])))
}

// FromContext returns the machine that Authenticate let in.
func FromContext(ctx context.Context) (models.Machine, bool) {
	machine, ok := ctx.Value(contextKey{}).(models.Machine)

	return machine, ok
}
