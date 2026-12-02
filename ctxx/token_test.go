package ctxx_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/sidecodelabs/chassis/ctxx"
)

const secret = "s3cr3t-token-value"

type exportedHolder struct {
	Token ctxx.Token
}

type unexportedHolder struct {
	token ctxx.Token
}

func marshalJSON(v any) (string, error) {
	b, err := json.Marshal(v)

	return string(b), err
}

func logText(v any) (string, error) {
	var buf bytes.Buffer
	slog.New(slog.NewTextHandler(&buf, nil)).Info("test", slog.Any("value", v))

	return buf.String(), nil
}

func logJSON(v any) (string, error) {
	var buf bytes.Buffer
	slog.New(slog.NewJSONHandler(&buf, nil)).Info("test", slog.Any("value", v))

	return buf.String(), nil
}

func TestToken_Redacted(t *testing.T) {
	t.Parallel()

	tok := ctxx.NewToken(secret)
	exported := exportedHolder{Token: tok}
	unexported := unexportedHolder{token: tok}

	tests := []struct {
		name   string
		render func() (string, error)
		// wantRedacted is false where the token's methods cannot run (an
		// unexported field), so the output can only omit the value.
		wantRedacted bool
	}{
		{name: "%v", render: func() (string, error) { return fmt.Sprintf("token=%v", tok), nil }, wantRedacted: true},
		{name: "%+v", render: func() (string, error) { return fmt.Sprintf("token=%+v", tok), nil }, wantRedacted: true},
		{name: "%#v", render: func() (string, error) { return fmt.Sprintf("token=%#v", tok), nil }, wantRedacted: true},
		{name: "%s", render: func() (string, error) { return fmt.Sprintf("token=%s", tok), nil }, wantRedacted: true},
		{name: "%q", render: func() (string, error) { return fmt.Sprintf("token=%q", tok), nil }, wantRedacted: true},
		{name: "%x", render: func() (string, error) { return fmt.Sprintf("token=%x", tok), nil }, wantRedacted: true},
		{name: "%d", render: func() (string, error) { return fmt.Sprintf("token=%d", tok), nil }, wantRedacted: true},
		{name: "Sprint", render: func() (string, error) { return fmt.Sprint("token=", tok), nil }, wantRedacted: true},
		{name: "Errorf", render: func() (string, error) { return fmt.Errorf("auth: %v", tok).Error(), nil }, wantRedacted: true},
		{name: "pointer %v", render: func() (string, error) { return fmt.Sprintf("token=%v", &tok), nil }, wantRedacted: true},
		{name: "String", render: func() (string, error) { return tok.String(), nil }, wantRedacted: true},
		{name: "exported field %+v", render: func() (string, error) { return fmt.Sprintf("token=%+v", exported), nil }, wantRedacted: true},
		{name: "exported field %#v", render: func() (string, error) { return fmt.Sprintf("token=%#v", exported), nil }, wantRedacted: true},
		{name: "unexported field %v", render: func() (string, error) { return fmt.Sprintf("token=%v", unexported), nil }},
		{name: "unexported field %+v", render: func() (string, error) { return fmt.Sprintf("token=%+v", unexported), nil }},
		{name: "unexported field %#v", render: func() (string, error) { return fmt.Sprintf("token=%#v", unexported), nil }},
		{name: "json", render: func() (string, error) { return marshalJSON(tok) }, wantRedacted: true},
		{name: "json exported field", render: func() (string, error) { return marshalJSON(exported) }, wantRedacted: true},
		{name: "slog text", render: func() (string, error) { return logText(tok) }, wantRedacted: true},
		{name: "slog text exported field", render: func() (string, error) { return logText(exported) }, wantRedacted: true},
		{name: "slog text unexported field", render: func() (string, error) { return logText(unexported) }},
		{name: "slog json", render: func() (string, error) { return logJSON(tok) }, wantRedacted: true},
		{name: "slog json exported field", render: func() (string, error) { return logJSON(exported) }, wantRedacted: true},
		{name: "slog json unexported field", render: func() (string, error) { return logJSON(unexported) }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := tt.render()
			if err != nil {
				t.Fatalf("render() error = %v", err)
			}

			if strings.Contains(got, secret) {
				t.Errorf("output %q contains the secret", got)
			}

			if tt.wantRedacted && !strings.Contains(got, "[REDACTED]") {
				t.Errorf("output %q does not contain [REDACTED]", got)
			}
		})
	}
}

func TestToken_Reveal(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		tok  ctxx.Token
		want string
	}{
		{name: "value", tok: ctxx.NewToken(secret), want: secret},
		{name: "empty", tok: ctxx.NewToken(""), want: ""},
		{name: "zero", tok: ctxx.Token{}, want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.tok.Reveal(); got != tt.want {
				t.Errorf("Reveal() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestAuthTokenFrom_RoundTrip(t *testing.T) {
	t.Parallel()

	ctx := ctxx.WithAuthToken(context.Background(), ctxx.NewToken(secret))

	got, ok := ctxx.AuthTokenFrom(ctx)
	if !ok {
		t.Fatal("AuthTokenFrom() ok = false, want true")
	}

	if got.Reveal() != secret {
		t.Errorf("AuthTokenFrom().Reveal() = %q, want %q", got.Reveal(), secret)
	}
}

func TestAuthTokenFrom_Missing(t *testing.T) {
	t.Parallel()

	// A context carrying Meta must not yield a token: the keys are distinct.
	ctx := ctxx.WithMeta(context.Background(), ctxx.Meta{RequestID: "req"})

	got, ok := ctxx.AuthTokenFrom(ctx)
	if ok {
		t.Error("AuthTokenFrom() ok = true, want false")
	}

	if got.Reveal() != "" {
		t.Errorf("AuthTokenFrom().Reveal() = %q, want empty", got.Reveal())
	}
}
