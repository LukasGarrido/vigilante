// Package monitor checks sites without letting users reach internal addresses.
package monitor

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"syscall"
	"time"
)

var ErrBlocked = errors.New("blocked address")

// Ranges that netip does not report as private but must not be reachable.
var reserved = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("64:ff9b::/96"),
	netip.MustParsePrefix("64:ff9b:1::/48"),
	netip.MustParsePrefix("2002::/16"),
}

func isPublic(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() {
		return false
	}

	return !slices.ContainsFunc(reserved, func(p netip.Prefix) bool { return p.Contains(ip) })
}

// CheckURL accepts only http and https URLs without credentials.
func CheckURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return err
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("unsupported scheme %q", u.Scheme)
	}
	if u.Hostname() == "" || u.User != nil {
		return errors.New("invalid host")
	}

	return nil
}

// control runs after DNS resolution, right before connecting.
func control(_, address string, _ syscall.RawConn) error {
	addr, err := netip.ParseAddrPort(address)
	if err != nil {
		return err
	}
	if !isPublic(addr.Addr()) {
		return fmt.Errorf("%w: %s", ErrBlocked, addr.Addr())
	}

	return nil
}

// NewClient returns an HTTP client that only connects to public addresses.
// allowed lists "host:port" exceptions, meant for development.
func NewClient(timeout time.Duration, allowed ...string) *http.Client {
	guarded := &net.Dialer{Control: control}
	open := &net.Dialer{}

	return &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			Proxy:             nil, // a proxy would bypass the check
			DisableKeepAlives: true,
			DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
				if slices.Contains(allowed, address) {
					return open.DialContext(ctx, network, address)
				}

				return guarded.DialContext(ctx, network, address)
			},
		},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("too many redirects")
			}

			return CheckURL(req.URL.String())
		},
	}
}
