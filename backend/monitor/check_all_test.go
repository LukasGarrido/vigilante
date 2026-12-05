package monitor_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/monitor"
	"app/tests"
)

// createSites saves one site per URL, owned by a new user.
func createSites(t *testing.T, ctx context.Context, urls ...string) []models.Site {
	t.Helper()
	user, err := factories.User.Create(ctx)
	if err != nil {
		t.Fatal(err)
	}

	sites := make([]models.Site, len(urls))
	for i, url := range urls {
		sites[i] = models.Site{UserID: user.ID, Name: "site", URL: url}
		if err := model.Create(ctx, &sites[i]); err != nil {
			t.Fatal(err)
		}
	}

	return sites
}

func TestCheckAllRunsAtMostTenAtOnce(t *testing.T) {
	var running, peak atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		now := running.Add(1)
		defer running.Add(-1)
		for old := peak.Load(); now > old && !peak.CompareAndSwap(old, now); old = peak.Load() {
		}
		time.Sleep(100 * time.Millisecond)
	}))
	t.Cleanup(server.Close)

	client := tests.New(t)
	ctx := client.Context()
	urls := make([]string, 35)
	for i := range urls {
		urls[i] = server.URL
	}
	sites := createSites(t, ctx, urls...)

	checked, err := monitor.CheckAll(ctx, monitor.NewClient(5*time.Second, server.Listener.Addr().String()), sites)
	if err != nil {
		t.Fatal(err)
	}

	if got := peak.Load(); got != monitor.Concurrency {
		t.Errorf("peak concurrency = %d, want %d", got, monitor.Concurrency)
	}
	if len(checked) != len(sites) {
		t.Errorf("checked %d sites, want %d", len(checked), len(sites))
	}
	client.AssertDatabaseCount("checks", len(sites))
}

func TestCheckAllKeepsGoingWhenSitesFail(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/broken":
			w.WriteHeader(http.StatusInternalServerError)
		case "/slow":
			select {
			case <-r.Context().Done():
			case <-time.After(2 * time.Second):
			}
		default:
			// Still in flight while the others fail.
			time.Sleep(100 * time.Millisecond)
		}
	}))
	t.Cleanup(server.Close)

	client := tests.New(t)
	ctx := client.Context()
	sites := createSites(t, ctx, "http://10.0.0.1", server.URL+"/broken", server.URL+"/slow", server.URL)
	// A site deleted while the run is in progress cannot be saved.
	sites = append([]models.Site{{ID: 999999, URL: server.URL + "/broken"}}, sites...)

	checked, err := monitor.CheckAll(ctx, monitor.NewClient(500*time.Millisecond, server.Listener.Addr().String()), sites)
	if err == nil {
		t.Error("expected the missing site to be reported")
	}

	if len(checked) != 4 {
		t.Fatalf("checked %d sites, want 4", len(checked))
	}
	for i, want := range []string{"down", "down", "down", "up"} {
		if checked[i].Site.ID != sites[i+1].ID || checked[i].Site.Status != want {
			t.Errorf("result %d: got site %d %s, want site %d %s",
				i, checked[i].Site.ID, checked[i].Site.Status, sites[i+1].ID, want)
		}
	}
	client.AssertDatabaseCount("checks", 4)
}
