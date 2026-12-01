package ctxx

import (
	"context"
	"net/netip"
	"time"
)

// Meta is the metadata of a single request.
//
// Fields fall into two groups. The correlation and client fields describe
// the original caller and should be forwarded on calls to downstream
// services. The remaining fields describe only the current hop and must not
// be forwarded.
//
// Meta is stored by value: [MetaFrom] returns a copy, so modifying it has no
// effect until it is attached again with [WithMeta]. A zero field means the
// value is unknown.
type Meta struct {
	// Correlation, forwarded downstream.

	// RequestID identifies a single request across every service it touches.
	RequestID string
	// SessionID groups the requests of one client session.
	SessionID string
	// UserID identifies the authenticated user. It is set only after the
	// caller's token has been verified.
	UserID string

	// Client app and device, forwarded downstream.

	// AppVersion is the version of the calling app, e.g. "3.4.1".
	AppVersion string
	// DeviceOS is the device's operating system, e.g. "ios".
	DeviceOS string
	// DeviceOSVersion is the version of DeviceOS, e.g. "18.2".
	DeviceOSVersion string
	// DeviceID is a stable identifier of the app installation. It is personal
	// data in many jurisdictions.
	DeviceID string
	// DeviceModel is the device's model identifier, e.g. "iPhone15,2".
	DeviceModel string

	// Current hop only, never forwarded.

	// ClientIP is the address of the end user, as resolved by the server.
	ClientIP netip.Addr
	// UserAgent is the client-supplied User-Agent header.
	UserAgent string
	// Referer is the client-supplied Referer header.
	Referer string
	// Method is the HTTP method, e.g. "GET".
	Method string
	// Host is the host the client addressed, e.g. "api.example.com".
	Host string
	// Path is the request's URL path, without the query, e.g. "/v1/users/42".
	Path string
	// Route is the pattern that matched the request, e.g.
	// "GET /v1/users/{id}". It is empty when no pattern matched.
	Route string
	// Start is when the server received the request.
	Start time.Time
}

// Latency reports the time elapsed since m.Start, or zero if Start is unset.
func (m Meta) Latency() time.Duration {
	if m.Start.IsZero() {
		return 0
	}

	return time.Since(m.Start)
}

type metaKey struct{}

// WithMeta returns a copy of ctx carrying m.
func WithMeta(ctx context.Context, m Meta) context.Context {
	return context.WithValue(ctx, metaKey{}, m)
}

// MetaFrom returns the [Meta] carried by ctx. It reports false if there is
// none, as in background work that did not start from a request.
func MetaFrom(ctx context.Context) (Meta, bool) {
	m, ok := ctx.Value(metaKey{}).(Meta)

	return m, ok
}
