// Package sharedhttp provides the one tuned Transport shared by the
// favicon and icon-colour fetchers. http.DefaultTransport keeps only 2
// idle connections per host, so parallel candidate probes to the same
// icon CDN kept re-handshaking TLS; a fresh Transport per request was
// worse (idle connections leaked until GC).
package sharedhttp

import (
	"net"
	"net/http"
	"time"
)

var transport = &http.Transport{
	Proxy: http.ProxyFromEnvironment,
	DialContext: (&net.Dialer{
		Timeout:   5 * time.Second,
		KeepAlive: 30 * time.Second,
	}).DialContext,
	TLSHandshakeTimeout:   10 * time.Second,
	ResponseHeaderTimeout: 10 * time.Second,
	ExpectContinueTimeout: 1 * time.Second,
	MaxIdleConns:          64,
	MaxIdleConnsPerHost:   8,
	IdleConnTimeout:       90 * time.Second,
}

// Transport returns the shared transport (safe for concurrent use).
func Transport() *http.Transport { return transport }

// Client returns a client on the shared transport with the given
// whole-request timeout. Callers also pass a context deadline.
func Client(timeout time.Duration) *http.Client {
	return &http.Client{Timeout: timeout, Transport: transport}
}
