package monitor

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"time"
)

const maxBodyBytes = 64 << 10

// Result is the outcome of one check. A site being down is a result, not an error.
type Result struct { // un tipo nuevo, solo con datos
	Up         bool      // ¿está arriba?
	StatusCode *int      // código HTTP, o nil
	ResponseMs int       // cuánto tardó
	Error      *string   // motivo del fallo, o nil
	CheckedAt  time.Time // cuándo se revisó
}

// Probe requests rawURL once. Use a client from NewClient.
func Probe(ctx context.Context, client *http.Client, rawURL string) Result {
	start := time.Now()
	result := Result{CheckedAt: start}

	status, err := fetch(ctx, client, rawURL)
	result.ResponseMs = int(time.Since(start).Milliseconds())

	if err != nil {
		reason := describe(err)
		result.Error = &reason

		return result
	}

	result.StatusCode = &status
	result.Up = status >= 200 && status < 400

	return result
}

// RetryDelay is how long to wait before the second try of a failed check.
var RetryDelay = 2 * time.Second

// ProbeConfirmed is Probe with one more try when the first one failed in a way that is often
// momentary: a timeout, a lost connection, a DNS hiccup or a 5xx answer. The second result is
// the one that counts, so a site is only down if it failed twice in a row. A 4xx answer, a blocked
// address or an invalid URL are answers, not hiccups, and are not retried.
func ProbeConfirmed(ctx context.Context, client *http.Client, rawURL string) Result {
	result := Probe(ctx, client, rawURL)
	if result.Up || !transient(result) {
		return result
	}

	select {
	case <-ctx.Done():
		return result
	case <-time.After(RetryDelay):
	}

	return Probe(ctx, client, rawURL)
}

func transient(result Result) bool {
	if result.StatusCode != nil {
		return *result.StatusCode >= 500
	}

	return result.Error != nil && (*result.Error == "timeout" || *result.Error == "connection failed" || *result.Error == "dns error")
}

func fetch(ctx context.Context, client *http.Client, rawURL string) (int, error) {
	if err := CheckURL(rawURL); err != nil {
		return 0, errInvalidURL
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return 0, errInvalidURL
	}
	req.Header.Set("User-Agent", "vigilante")

	res, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()

	// Only the status matters: never download an unbounded body.
	_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, maxBodyBytes))

	return res.StatusCode, nil
}

var errInvalidURL = errors.New("invalid url")

// describe keeps internal details, such as resolved IPs, out of what users see.
func describe(err error) string {
	var dnsError *net.DNSError
	var netError net.Error

	switch {
	case errors.Is(err, errInvalidURL):
		return "invalid url"
	case errors.Is(err, ErrBlocked):
		return "blocked address"
	case errors.As(err, &dnsError):
		return "dns error"
	case errors.As(err, &netError) && netError.Timeout():
		return "timeout"
	default:
		return "connection failed"
	}
}
