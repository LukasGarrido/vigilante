package feature_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"go.laravel.com/broadcast"
	"go.laravel.com/broadcasttest"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/events"
	"app/models"
	"app/monitor"
	"app/tests"
)

func TestGuestsCannotReachSites(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/sites").AssertUnauthorized()
	client.PostJSON("/api/sites", map[string]any{"name": "a", "url": "https://example.com"}).AssertUnauthorized()
}

func TestLogin(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.PostJSON("/api/session", map[string]any{"email": user.Email, "password": "wrong"}).AssertUnprocessable().AssertGuest()
	client.PostJSON("/api/session", map[string]any{"email": user.Email, "password": "password"}).AssertNoContent().AssertAuthenticatedAs(&user)
	client.GetJSON("/api/session").AssertOK().AssertJSONPath("user.email", user.Email).AssertJSONMissingPath("user.password")
	client.DeleteJSON("/api/session").AssertNoContent().AssertGuest()
}

func TestRegistrationIsClosedUnlessEnabled(t *testing.T) {
	form := map[string]any{"name": "Ana", "email": "ana@example.com", "password": "password123", "password_confirmation": "password123"}

	closed := tests.New(t, laraveltest.Env(map[string]string{"ALLOW_REGISTRATION": "false"}))
	closed.PostJSON("/api/users", form).AssertForbidden()
	closed.AssertDatabaseCount("users", 0)

	open := tests.New(t, laraveltest.Env(map[string]string{"ALLOW_REGISTRATION": "true"}))
	open.PostJSON("/api/users", form).AssertNoContent().AssertAuthenticated()
}

func TestUsersOnlySeeAndChangeTheirSites(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"MAX_SITES_PER_USER": "1"}))
	owner := client.Create(factories.User)
	other := client.Create(factories.User)

	client.ActingAs(&owner).PostJSON("/api/sites", map[string]any{"name": "Mine", "url": "ftp://example.com"}).AssertUnprocessable()
	client.ActingAs(&owner).PostJSON("/api/sites", map[string]any{"name": "Mine", "url": "https://example.com"}).
		AssertCreated().AssertJSONPath("status", "unknown")
	client.ActingAs(&owner).PostJSON("/api/sites", map[string]any{"name": "Two", "url": "https://example.org"}).AssertUnprocessable()

	site, err := model.Query[models.Site]().Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/api/sites/%d", site.ID)
	change := map[string]any{"name": "Stolen", "url": "https://example.net"}

	client.ActingAs(&other).GetJSON("/api/sites").AssertOK().AssertJSON([]any{})
	client.ActingAs(&other).PutJSON(path, change).AssertNotFound()
	client.ActingAs(&other).DeleteJSON(path).AssertNotFound()
	client.AssertDatabaseHas("sites", db.Values{"id": site.ID, "name": "Mine"})

	client.ActingAs(&owner).PutJSON(path, change).AssertOK()
	client.ActingAs(&owner).DeleteJSON(path).AssertNoContent()
	client.AssertDatabaseCount("sites", 0)
}

func TestChangingTheURLStartsOver(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	user := client.Create(factories.User)
	site := models.Site{UserID: user.ID, Name: "a", URL: "https://example.com"}
	if err := model.Create(ctx, &site); err != nil {
		t.Fatal(err)
	}
	down := monitor.Result{CheckedAt: time.Now()}
	if _, err := monitor.Record(ctx, site.ID, down); err != nil {
		t.Fatal(err)
	}

	if _, err := monitor.Edit(ctx, site.ID, "a", "https://example.org"); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("sites", db.Values{"id": site.ID, "status": "unknown"})
	client.AssertDatabaseMissing("incidents", db.Values{"resolved_at": nil})
	client.AssertDatabaseCount("checks", 0)
	// A second outage must not collide with the old incident.
	if _, err := monitor.Record(ctx, site.ID, down); err != nil {
		t.Fatal(err)
	}
}

func TestEveryCheckIsBroadcastToTheOwner(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	user := client.Create(factories.User)
	site := models.Site{UserID: user.ID, Name: "a", URL: "https://example.com"}
	if err := model.Create(ctx, &site); err != nil {
		t.Fatal(err)
	}
	broadcasts := broadcasttest.New(client)

	if _, err := monitor.Record(ctx, site.ID, monitor.Result{Up: true, CheckedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}

	broadcasts.AssertBroadcasted(func(e events.SiteChecked, b broadcasttest.Broadcast) bool {
		return e.Site.Status == "up" && b.Channels[0] == broadcast.Private(fmt.Sprintf("users.%d", user.ID))
	})
}

func TestUsersCannotSubscribeToOthersChannels(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"BROADCAST_CONNECTION": "reverb",
		"REVERB_APP_ID":        "test", "REVERB_APP_KEY": "key", "REVERB_APP_SECRET": "secret",
	}))
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	subscribe := func(id int64) map[string]any {
		return map[string]any{"socket_id": "123.456", "channel_name": fmt.Sprintf("private-users.%d", id)}
	}

	client.ActingAs(&user).PostJSON("/broadcasting/auth", subscribe(user.ID)).AssertOK()
	client.ActingAs(&user).PostJSON("/broadcasting/auth", subscribe(other.ID)).AssertStatus(http.StatusForbidden)
}
