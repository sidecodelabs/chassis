package ctxx

import (
	"context"
	"fmt"
	"log/slog"
)

// redacted replaces a [Token]'s value in every textual representation.
const redacted = "[REDACTED]"

// Token is an auth credential, such as a bearer token. Its value is
// available only through [Token.Reveal]; every other representation
// (fmt verbs, slog, JSON and other text encodings) yields "[REDACTED]".
//
// The zero Token holds the empty string. Tokens must not be compared with
// ==, which compares identity rather than value.
type Token struct {
	// value is a pointer so that a Token held in an unexported struct field,
	// which fmt prints by reflection without calling its methods, shows only
	// an address.
	value *string
}

// NewToken returns a [Token] holding s.
func NewToken(s string) Token {
	return Token{value: &s}
}

// Reveal returns the token's value. Use it only to authenticate a call,
// never to print or log.
func (t Token) Reveal() string {
	if t.value == nil {
		return ""
	}

	return *t.value
}

// String returns "[REDACTED]".
func (Token) String() string {
	return redacted
}

// Format writes "[REDACTED]" for every verb, including %#v and %d, which
// would otherwise print the underlying value.
func (Token) Format(f fmt.State, _ rune) {
	_, _ = f.Write([]byte(redacted)) //nolint:errcheck // fmt.State buffers in memory and Format cannot report errors.
}

// LogValue implements [slog.LogValuer] and returns "[REDACTED]".
func (Token) LogValue() slog.Value {
	return slog.StringValue(redacted)
}

// MarshalText implements [encoding.TextMarshaler] and returns "[REDACTED]".
// encoding/json uses it too.
func (Token) MarshalText() ([]byte, error) {
	return []byte(redacted), nil
}

type tokenKey struct{}

// WithAuthToken returns a copy of ctx carrying t, the caller's credential,
// so that it can be forwarded on calls to downstream services.
func WithAuthToken(ctx context.Context, t Token) context.Context {
	return context.WithValue(ctx, tokenKey{}, t)
}

// AuthTokenFrom returns the [Token] carried by ctx. It reports false if
// there is none.
func AuthTokenFrom(ctx context.Context) (Token, bool) {
	t, ok := ctx.Value(tokenKey{}).(Token)

	return t, ok
}
