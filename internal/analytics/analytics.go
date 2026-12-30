// Package analytics provides a thin abstraction over anonymous usage events.
//
// Callers depend only on the Analytics interface, so the rest of the codebase
// never imports a concrete SDK. Three implementations are provided:
//
//   - MixpanelAnalytics  sends events via the official Mixpanel Go SDK.
//   - StdoutAnalytics    writes local diagnostics to a configurable stream.
//   - NoopAnalytics      discards events without logging or sending them.
//
// The factory New() picks between them based on whether a build-time token is
// present and whether the caller asked for debug mode.
package analytics

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"

	mixpanel "github.com/mixpanel/mixpanel-go"
)

// Analytics is the single entry point for emitting a usage event. A nil
// implementation is never returned by New; callers can rely on Send never
// panicking.
type Analytics interface {
	Send(event string, properties map[string]any) error
}

// NoopAnalytics discards events in builds without a Mixpanel token.
type NoopAnalytics struct{}

func (NoopAnalytics) Send(string, map[string]any) error { return nil }

// StdoutAnalytics prints each event to an io.Writer (stdout by default) as a
// single human-readable line. New selects stderr for debug output.
type StdoutAnalytics struct {
	// Writer is where events are printed. Nil means os.Stdout.
	Writer io.Writer
}

// Send formats the event and writes it as a single line. Errors from the
// underlying writer are returned unchanged.
func (s StdoutAnalytics) Send(event string, properties map[string]any) error {
	w := s.Writer
	if w == nil {
		w = os.Stdout
	}
	payload, err := json.Marshal(properties)
	if err != nil {
		return fmt.Errorf("analytics: marshal properties: %w", err)
	}
	if _, err := fmt.Fprintf(w, "[analytics] event=%q properties=%s\n", event, payload); err != nil {
		return fmt.Errorf("analytics: write event: %w", err)
	}
	return nil
}

// MixpanelAnalytics sends events to the Mixpanel HTTP API via the official
// mixpanel/mixpanel-go SDK. It uses a distinctID of "anonymous" because
// reposcan does not have a persistent user identity (that is handled in the
// telemetry layer built on top of this).
type MixpanelAnalytics struct {
	client     *mixpanel.ApiClient
	distinctID string
}

// NewMixpanelAnalytics constructs a live client against the Mixpanel API.
// The token is required; passing an empty token is a caller bug.
func NewMixpanelAnalytics(token string) *MixpanelAnalytics {
	return newMixpanelAnalytics(token)
}

// NewMixpanelAnalyticsWithClient constructs a client with explicit Mixpanel
// SDK options, enabling tests to inject a custom HTTP endpoint and client via
// mixpanel.ProxyApiLocation / mixpanel.HttpClient instead of hitting the real
// Mixpanel API.
func NewMixpanelAnalyticsWithClient(token string, options ...mixpanel.Options) *MixpanelAnalytics {
	return newMixpanelAnalytics(token, options...)
}

func newMixpanelAnalytics(token string, options ...mixpanel.Options) *MixpanelAnalytics {
	return &MixpanelAnalytics{
		client:     mixpanel.NewApiClient(token, options...),
		distinctID: "anonymous",
	}
}

// Send forwards the event to Mixpanel. Failures are returned to the caller
// verbatim - it is the caller's responsibility to decide whether telemetry
// failures should be logged or swallowed.
func (m *MixpanelAnalytics) Send(event string, properties map[string]any) error {
	ev := m.client.NewEvent(event, m.distinctID, properties)
	if err := m.client.Track(context.Background(), []*mixpanel.Event{ev}); err != nil {
		return fmt.Errorf("analytics: mixpanel track: %w", err)
	}
	return nil
}

// compile-time interface checks
var (
	_ Analytics = StdoutAnalytics{}
	_ Analytics = (*MixpanelAnalytics)(nil)
)

// New picks the implementation based on build- and run-time inputs.
//
//   - In debug mode, write locally to stderr so stdout stays usable by scripts.
//   - Without a token, discard events.
//   - Otherwise, return a live MixpanelAnalytics.
func New(token string, debug bool) Analytics {
	if debug {
		return StdoutAnalytics{Writer: os.Stderr}
	}
	if token == "" {
		return NoopAnalytics{}
	}
	return NewMixpanelAnalytics(token)
}
