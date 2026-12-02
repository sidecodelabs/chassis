package ctxx_test

import (
	"context"
	"net/netip"
	"testing"
	"time"

	"github.com/sidecodelabs/chassis/ctxx"
)

func fullMeta() ctxx.Meta {
	return ctxx.Meta{
		RequestID:       "01JDZ8K3M4N5P6Q7R8S9T0V1W2",
		SessionID:       "sess_9f8e7d6c",
		UserID:          "user_42",
		AppVersion:      "3.4.1",
		DeviceOS:        "ios",
		DeviceOSVersion: "18.2",
		DeviceID:        "dev_1a2b3c",
		DeviceModel:     "iPhone15,2",
		ClientIP:        netip.MustParseAddr("2001:db8::1"),
		UserAgent:       "MyApp/3.4.1 (iOS 18.2; iPhone15,2)",
		Referer:         "https://app.example.com/feed",
		Method:          "GET",
		Host:            "api.example.com",
		Path:            "/v1/users/42",
		Route:           "GET /v1/users/{id}",
		Start:           time.Date(2026, time.December, 1, 10, 15, 30, 0, time.UTC),
	}
}

func TestMetaFrom_RoundTrip(t *testing.T) {
	t.Parallel()

	want := fullMeta()
	ctx := ctxx.WithMeta(context.Background(), want)

	got, ok := ctxx.MetaFrom(ctx)
	if !ok {
		t.Fatal("MetaFrom() ok = false, want true")
	}

	if got != want {
		t.Errorf("MetaFrom() = %+v, want %+v", got, want)
	}
}

func TestMetaFrom_Missing(t *testing.T) {
	t.Parallel()

	got, ok := ctxx.MetaFrom(context.Background())
	if ok {
		t.Error("MetaFrom() ok = true, want false")
	}

	if got != (ctxx.Meta{}) {
		t.Errorf("MetaFrom() = %+v, want zero Meta", got)
	}
}

func TestWithMeta_Shadows(t *testing.T) {
	t.Parallel()

	parent := ctxx.WithMeta(context.Background(), ctxx.Meta{RequestID: "parent"})
	child := ctxx.WithMeta(parent, ctxx.Meta{RequestID: "child"})

	if got, _ := ctxx.MetaFrom(child); got.RequestID != "child" {
		t.Errorf("child RequestID = %q, want %q", got.RequestID, "child")
	}

	if got, _ := ctxx.MetaFrom(parent); got.RequestID != "parent" {
		t.Errorf("parent RequestID = %q, want %q", got.RequestID, "parent")
	}
}

func TestMeta_Latency(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		start   time.Time
		wantMin time.Duration
		wantMax time.Duration
	}{
		{name: "zero start", start: time.Time{}, wantMin: 0, wantMax: 0},
		{name: "start an hour ago", start: time.Now().Add(-time.Hour), wantMin: time.Hour, wantMax: 2 * time.Hour},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := ctxx.Meta{Start: tt.start}.Latency()
			if got < tt.wantMin || got > tt.wantMax {
				t.Errorf("Latency() = %v, want in [%v, %v]", got, tt.wantMin, tt.wantMax)
			}
		})
	}
}
