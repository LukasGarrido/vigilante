package monitor

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
	"time"
)

func TestIsPublic(t *testing.T) {
	cases := map[string]bool{
		"8.8.8.8":              true,
		"2606:4700:4700::1111": true,
		"127.0.0.1":            false,
		"10.0.0.1":             false,
		"172.18.0.2":           false,
		"192.168.1.10":         false,
		"169.254.169.254":      false,
		"100.64.0.1":           false,
		"0.0.0.0":              false,
		"::1":                  false,
		"fd00::1":              false,
		"::ffff:127.0.0.1":     false,
	}

	for ip, want := range cases {
		if got := isPublic(netip.MustParseAddr(ip)); got != want {
			t.Errorf("isPublic(%s) = %v, want %v", ip, got, want)
		}
	}
}

func TestCheckURL(t *testing.T) {
	if err := CheckURL("https://example.com"); err != nil {
		t.Errorf("valid URL rejected: %v", err)
	}

	for _, raw := range []string{"ftp://example.com", "file:///etc/passwd", "http://user:pass@example.com", "example.com"} {
		if CheckURL(raw) == nil {
			t.Errorf("%s should be rejected", raw)
		}
	}
}

func TestClientBlocksInternalAddresses(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer server.Close()

	_, err := NewClient(time.Second).Get(server.URL)
	if !errors.Is(err, ErrBlocked) {
		t.Fatalf("got %v, want ErrBlocked", err)
	}

	res, err := NewClient(time.Second, server.Listener.Addr().String()).Get(server.URL)
	if err != nil {
		t.Fatalf("allowed address failed: %v", err)
	}
	res.Body.Close()
}

func TestClientBlocksRedirectsToInternalAddresses(t *testing.T) {
	internal := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer internal.Close()
	entry := httptest.NewServer(http.RedirectHandler(internal.URL, http.StatusFound))
	defer entry.Close()

	_, err := NewClient(time.Second, entry.Listener.Addr().String()).Get(entry.URL)
	if !errors.Is(err, ErrBlocked) {
		t.Fatalf("got %v, want ErrBlocked", err)
	}
}
