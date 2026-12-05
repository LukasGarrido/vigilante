package feature_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestSitesCheckRecordsEverySite(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/broken" {
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	t.Cleanup(server.Close)

	client := tests.New(t, laraveltest.Env(map[string]string{
		"MONITOR_ALLOWED_HOSTS": server.Listener.Addr().String(),
	}))
	ctx := client.Context()

	user, err := factories.User.Create(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, url := range []string{server.URL, server.URL + "/broken", "http://10.0.0.1"} {
		if err := model.Create(ctx, &models.Site{UserID: user.ID, Name: "site", URL: url}); err != nil {
			t.Fatal(err)
		}
	}

	client.Command("sites:check").AssertSuccessful()

	client.AssertDatabaseHas("sites", db.Values{"url": server.URL, "status": "up", "last_status_code": 200})
	client.AssertDatabaseHas("sites", db.Values{"url": server.URL + "/broken", "status": "down", "last_status_code": 500})
	client.AssertDatabaseHas("sites", db.Values{"url": "http://10.0.0.1", "status": "down", "last_status_code": nil})
	client.AssertDatabaseHas("checks", db.Values{"error": "blocked address"})
	client.AssertDatabaseCount("checks", 3)
}
