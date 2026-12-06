package monitor

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// testServer returns a server and a client allowed to reach it.
func testServer(t *testing.T, handler http.HandlerFunc) (*httptest.Server, *http.Client) {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	return server, NewClient(200*time.Millisecond, server.Listener.Addr().String())
}

func TestProbeReportsTheStatus(t *testing.T) {
	cases := map[int]bool{
		http.StatusOK:                  true,
		http.StatusNoContent:           true,
		http.StatusNotFound:            false,
		http.StatusInternalServerError: false,
	}

	for status, up := range cases {
		server, client := testServer(t, func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(status)
		})

		result := Probe(context.Background(), client, server.URL)

		if result.Up != up || result.StatusCode == nil || *result.StatusCode != status || result.Error != nil {
			t.Errorf("status %d: got %+v", status, result)
		}
	}
}

func TestProbeReportsFailures(t *testing.T) {
	slow, client := testServer(t, func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(time.Second):
		}
	})

	closed, closedClient := testServer(t, func(http.ResponseWriter, *http.Request) {})
	closed.Close()

	cases := []struct {
		url    string
		client *http.Client
		want   string
	}{
		{slow.URL, client, "timeout"},
		{closed.URL, closedClient, "connection failed"},
		{"http://127.0.0.1:1", NewClient(time.Second), "blocked address"},
		{"ftp://example.com", client, "invalid url"},
	}

	for _, c := range cases {
		result := Probe(context.Background(), c.client, c.url)

		if result.Up || result.StatusCode != nil || result.Error == nil || *result.Error != c.want {
			t.Errorf("%s: got %+v, want error %q", c.url, result, c.want)
		}
	}
}

func TestProbeConfirmedRetriesAMomentaryFailure(t *testing.T) {
	old := RetryDelay
	RetryDelay = time.Millisecond
	t.Cleanup(func() { RetryDelay = old })

	var calls int
	server, client := testServer(t, func(w http.ResponseWriter, _ *http.Request) {
		calls++
		if calls == 1 {
			w.WriteHeader(http.StatusBadGateway)
		}
	})

	result := ProbeConfirmed(context.Background(), client, server.URL)

	if !result.Up || calls != 2 {
		t.Fatalf("up=%v calls=%d, want up after 2 calls", result.Up, calls)
	}
}

func TestProbeConfirmedRetriesATimeoutAndStaysDownIfItRepeats(t *testing.T) {
	old := RetryDelay
	RetryDelay = time.Millisecond
	t.Cleanup(func() { RetryDelay = old })

	var calls int
	server, client := testServer(t, func(http.ResponseWriter, *http.Request) {
		calls++
		time.Sleep(400 * time.Millisecond)
	})

	result := ProbeConfirmed(context.Background(), client, server.URL)

	if result.Up || calls != 2 || result.Error == nil || *result.Error != "timeout" {
		t.Fatalf("result=%+v calls=%d, want down by timeout after 2 calls", result, calls)
	}
}

func TestProbeConfirmedDoesNotRetryAnswersThatAreNotHiccups(t *testing.T) {
	old := RetryDelay
	RetryDelay = time.Millisecond
	t.Cleanup(func() { RetryDelay = old })

	var calls int
	server, client := testServer(t, func(w http.ResponseWriter, _ *http.Request) {
		calls++
		w.WriteHeader(http.StatusNotFound)
	})
	if result := ProbeConfirmed(context.Background(), client, server.URL); result.Up || calls != 1 {
		t.Fatalf("404: up=%v calls=%d, want down after 1 call", result.Up, calls)
	}

	if result := ProbeConfirmed(context.Background(), client, "http://127.0.0.1:1/"); result.Up || result.Error == nil || *result.Error != "blocked address" {
		t.Fatalf("blocked address: %+v", result)
	}
}
