package telemetry_test

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mirza/telesync/internal/channelstore"
	"github.com/mirza/telesync/internal/rpc"
	"github.com/mirza/telesync/internal/telemetry"
)

func TestAggregateEmptyAndUnknownSamplesKeepMetricsUnknown(t *testing.T) {
	from := time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)
	empty := telemetry.Aggregate(nil, from, from.Add(time.Hour), "1h")
	if empty.Summary.UptimePercent != nil || empty.Summary.MeanLatencyMS != nil ||
		empty.Summary.P95LatencyMS != nil || len(empty.Series) != 0 ||
		len(empty.Incidents) != 0 || len(empty.Errors) != 0 {
		t.Fatalf("empty aggregate invented metrics: %+v", empty)
	}

	unknown := telemetry.Aggregate([]channelstore.ConnectionTelemetrySample{
		{AccountID: "private-account-reference", SampledAt: from, State: channelstore.TelemetryStateUnknown},
	}, from, from.Add(time.Minute), "1h")
	if unknown.Summary.UptimePercent != nil || unknown.Summary.MeanLatencyMS != nil ||
		unknown.Summary.P95LatencyMS != nil {
		t.Fatalf("unknown observation became a zero-valued metric: %+v", unknown.Summary)
	}
	if len(unknown.Series) != 1 || unknown.Series[0].UptimePercent != nil {
		t.Fatalf("unknown sample series = %+v, want one unknown bucket", unknown.Series)
	}
}

func TestAggregateComputesKnownIntervalsIncidentsLatencyAndSafeErrors(t *testing.T) {
	from := time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)
	latency := func(value int64) *int64 { return &value }
	samples := []channelstore.ConnectionTelemetrySample{
		{AccountID: "private-account-reference", SampledAt: from, State: channelstore.TelemetryStateConnected, LatencyMS: latency(20)},
		{AccountID: "private-account-reference", SampledAt: from.Add(30 * time.Second), State: channelstore.TelemetryStateDisconnected, LatencyMS: latency(40)},
		{AccountID: "private-account-reference", SampledAt: from.Add(time.Minute), State: channelstore.TelemetryStateConnected, LatencyMS: latency(60)},
		{AccountID: "private-account-reference", SampledAt: from.Add(90 * time.Second), State: channelstore.TelemetryStateUnknown, ErrorCode: channelstore.TelemetryErrorHealthTimeout},
	}
	got := telemetry.Aggregate(samples, from, from.Add(90*time.Second), "1h")

	assertNear(t, valueOf(t, got.Summary.UptimePercent), 100.0*60.0/90.0, 0.01)
	assertNear(t, valueOf(t, got.Summary.MeanLatencyMS), 40, 0.01)
	if got.Summary.P95LatencyMS == nil || *got.Summary.P95LatencyMS != 60 {
		t.Fatalf("p95 latency = %v, want 60", got.Summary.P95LatencyMS)
	}
	if got.Summary.IncidentCount != 1 {
		t.Fatalf("incident count = %d, want one observed disconnect episode", got.Summary.IncidentCount)
	}
	if got.Summary.ErrorCount != 1 || len(got.Errors) != 1 ||
		got.Errors[0].Code != channelstore.TelemetryErrorHealthTimeout || got.Errors[0].Count != 1 {
		t.Fatalf("safe error aggregation = %+v / %+v", got.Summary, got.Errors)
	}
	if len(got.Incidents) != 1 || got.Incidents[0].Count != 1 ||
		got.Incidents[0].ResolvedCount != 1 || got.Incidents[0].UnresolvedCount != 0 {
		t.Fatalf("incident bucket = %+v", got.Incidents)
	}

	wire, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	for _, private := range []string{"private-account-reference", `"account_id"`, `"owner_user_id"`, `"server_key"`, `"endpoint"`, `"last_error"`} {
		if strings.Contains(string(wire), private) {
			t.Errorf("aggregate exposes private field %q: %s", private, wire)
		}
	}
}

func TestAggregateTreatsLongObservationGapsAsUnknownAndDoesNotInventIncidents(t *testing.T) {
	from := time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)
	samples := []channelstore.ConnectionTelemetrySample{
		{AccountID: "account", SampledAt: from, State: channelstore.TelemetryStateConnected},
		// The 120-second gap exceeds two poll intervals. Neither downtime nor
		// an incident may be inferred from the missing 60 seconds.
		{AccountID: "account", SampledAt: from.Add(2 * time.Minute), State: channelstore.TelemetryStateDisconnected},
	}
	got := telemetry.Aggregate(samples, from, from.Add(150*time.Second), "1h")
	assertNear(t, valueOf(t, got.Summary.UptimePercent), 100.0*60.0/90.0, 0.01)
	if got.Summary.IncidentCount != 0 || len(got.Incidents) != 0 {
		t.Fatalf("long unknown gap invented an incident: %+v", got.Incidents)
	}
}

func TestOperationalDashboardUsesSafeTelegramIdentityInsteadOfGenericConnectionLabel(t *testing.T) {
	from := time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)
	dashboard := telemetry.OperationalDashboard(
		[]channelstore.Account{{
			ID:                "private-account-reference",
			RemoteUserID:      123456,
			RemoteFirstName:   "نام",
			RemoteLastName:    "خانوادگی",
			RemoteDisplayName: "نام نمایشی تلگرام",
			RemoteUsername:    "safe_username",
			PhoneNumberMasked: "+98••••۱۲۳۴",
			ProfileUpdatedAt:  from,
			CreatedAt:         from,
			Status:            channelstore.AccountStatusConnected,
		}},
		nil,
		from,
		from.Add(time.Hour),
		"1h",
		nil,
	)
	wire, err := json.Marshal(dashboard)
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	if err := json.Unmarshal(wire, &body); err != nil {
		t.Fatal(err)
	}
	connections := body["connections"].([]any)
	connection := connections[0].(map[string]any)
	for key, want := range map[string]any{
		"display_name":     "نام نمایشی تلگرام",
		"telegram_user_id": float64(123456),
		"first_name":       "نام",
		"last_name":        "خانوادگی",
		"username":         "safe_username",
		"phone_masked":     "+98••••۱۲۳۴",
	} {
		if got := connection[key]; got != want {
			t.Errorf("connection %s = %v, want %v", key, got, want)
		}
	}
	if _, ok := connection["created_at"]; !ok {
		t.Error("connection has no account creation time")
	}
	if _, ok := connection["profile_updated_at"]; !ok {
		t.Error("connection has no profile synchronization time")
	}
	for _, forbidden := range []string{
		"private-account-reference",
		"remote_user_id",
		"server_key",
		"endpoint",
	} {
		if strings.Contains(string(wire), forbidden) {
			t.Errorf("statistics identity exposed %q: %s", forbidden, wire)
		}
	}
}

func TestOperationalDashboardUsesDistinctConnectionFallbackWhenIdentityIsMissing(t *testing.T) {
	from := time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)
	dashboard := telemetry.OperationalDashboard(
		[]channelstore.Account{{
			ID:     "private-account-reference",
			Status: channelstore.AccountStatusDisconnected,
		}},
		nil,
		from,
		from.Add(time.Hour),
		"1h",
		nil,
	)
	if len(dashboard.Connections) != 1 {
		t.Fatalf("connections = %d, want 1", len(dashboard.Connections))
	}

	connection := dashboard.Connections[0]
	want := "Connection: " + connection.ConnectionID
	if connection.DisplayName != want || connection.Label != want {
		t.Errorf("identity fallback = %q / %q, want distinct connection label %q",
			connection.DisplayName, connection.Label, want)
	}
}

func TestCollectorRecordsAnonymousSamplesImmediatelyAndOnThirtySecondTicks(t *testing.T) {
	start := time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)
	clock := &testClock{now: start}
	ticker := &testTicker{ch: make(chan time.Time, 1)}
	intervals := make(chan time.Duration, 1)
	store := &memorySamples{}
	accounts := accountLister{accounts: []channelstore.Account{
		{ID: "acc-connected"},
		{ID: "acc-needs-auth"},
		{ID: "acc-failure"},
		{ID: "acc-missing"},
		{ID: "acc-mismatch"},
	}}
	workers := map[string]telemetry.HealthWorker{
		"acc-connected": healthWorkerFunc(func(context.Context) (rpc.Health, error) {
			return rpc.Health{AccountID: "acc-connected", State: rpc.StateConnected, Authorized: true}, nil
		}),
		"acc-needs-auth": healthWorkerFunc(func(context.Context) (rpc.Health, error) {
			return rpc.Health{AccountID: "acc-needs-auth", State: rpc.StateNeedsAuth}, nil
		}),
		"acc-failure": healthWorkerFunc(func(context.Context) (rpc.Health, error) {
			return rpc.Health{}, errors.New("private endpoint and raw worker error")
		}),
		"acc-mismatch": healthWorkerFunc(func(context.Context) (rpc.Health, error) {
			return rpc.Health{AccountID: "some-other-account", State: rpc.StateConnected, Authorized: true}, nil
		}),
	}
	collector, err := telemetry.New(telemetry.Config{
		Accounts: accounts,
		Worker: func(id string) (telemetry.HealthWorker, bool) {
			w, ok := workers[id]
			return w, ok
		},
		Samples: store,
		Now:     clock.Now,
		NewTicker: func(interval time.Duration) telemetry.Ticker {
			intervals <- interval
			return ticker
		},
	})
	if err != nil {
		t.Fatalf("new collector: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- collector.Run(ctx) }()
	waitSampleCount(t, store, 5)
	if got := <-intervals; got != 30*time.Second {
		t.Fatalf("sampling interval = %s, want 30s", got)
	}

	clock.Set(start.Add(30 * time.Second))
	ticker.ch <- clock.Now()
	waitSampleCount(t, store, 10)
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("collector Run: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("collector did not stop after cancellation")
	}

	got := store.snapshot()
	states := map[string]channelstore.ConnectionTelemetrySample{}
	for _, sample := range got {
		if sample.SampledAt.Equal(start) {
			states[sample.AccountID] = sample
		}
	}
	if states["acc-connected"].State != channelstore.TelemetryStateConnected ||
		states["acc-connected"].LatencyMS == nil {
		t.Errorf("connected worker sample = %+v", states["acc-connected"])
	}
	if states["acc-needs-auth"].State != channelstore.TelemetryStateNeedsAuth ||
		states["acc-needs-auth"].LatencyMS == nil {
		t.Errorf("needs-auth worker sample = %+v", states["acc-needs-auth"])
	}
	if states["acc-failure"].State != channelstore.TelemetryStateUnknown ||
		states["acc-failure"].ErrorCode != channelstore.TelemetryErrorHealthRPCFailed {
		t.Errorf("failed Health RPC sample = %+v", states["acc-failure"])
	}
	if states["acc-missing"].State != channelstore.TelemetryStateUnknown ||
		states["acc-missing"].ErrorCode != channelstore.TelemetryErrorWorkerUnavailable {
		t.Errorf("missing worker sample = %+v", states["acc-missing"])
	}
	if states["acc-mismatch"].State != channelstore.TelemetryStateUnknown ||
		states["acc-mismatch"].ErrorCode != channelstore.TelemetryErrorIdentityMismatch {
		t.Errorf("mismatched worker sample = %+v", states["acc-mismatch"])
	}
	for _, sample := range got {
		if sample.ErrorCode == "private endpoint and raw worker error" {
			t.Fatal("collector persisted raw worker error text")
		}
	}
	if removed := store.lastPruneCutoff(); !removed.Equal(clock.Now().Add(-90 * 24 * time.Hour)) {
		t.Fatalf("prune cutoff = %s, want 90 days before the last collection", removed)
	}
}

func valueOf(t *testing.T, value *float64) float64 {
	t.Helper()
	if value == nil || math.IsNaN(*value) {
		t.Fatalf("metric is unknown: %v", value)
	}
	return *value
}

func assertNear(t *testing.T, got, want, delta float64) {
	t.Helper()
	if math.Abs(got-want) > delta {
		t.Fatalf("got %.3f, want %.3f ± %.3f", got, want, delta)
	}
}

func waitSampleCount(t *testing.T, store *memorySamples, count int) {
	t.Helper()
	deadline := time.After(2 * time.Second)
	for {
		if len(store.snapshot()) >= count {
			return
		}
		select {
		case <-deadline:
			t.Fatalf("collector stored %d samples, want at least %d", len(store.snapshot()), count)
		case <-time.After(time.Millisecond):
		}
	}
}

type accountLister struct{ accounts []channelstore.Account }

func (a accountLister) ListRunnerAccounts(context.Context) ([]channelstore.Account, error) {
	return a.accounts, nil
}

type healthWorkerFunc func(context.Context) (rpc.Health, error)

func (f healthWorkerFunc) Health(ctx context.Context) (rpc.Health, error) { return f(ctx) }

type testClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *testClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *testClock) Set(value time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = value
}

type testTicker struct {
	ch   chan time.Time
	once sync.Once
}

func (t *testTicker) C() <-chan time.Time { return t.ch }
func (t *testTicker) Stop()               { t.once.Do(func() {}) }

type memorySamples struct {
	mu     sync.Mutex
	rows   []channelstore.ConnectionTelemetrySample
	pruned time.Time
}

func (s *memorySamples) RecordConnectionTelemetrySample(_ context.Context, sample channelstore.ConnectionTelemetrySample) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rows = append(s.rows, sample)
	return nil
}

func (s *memorySamples) PruneConnectionTelemetrySamples(_ context.Context, before time.Time) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pruned = before
	return 0, nil
}

func (s *memorySamples) snapshot() []channelstore.ConnectionTelemetrySample {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]channelstore.ConnectionTelemetrySample(nil), s.rows...)
}

func (s *memorySamples) lastPruneCutoff() time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.pruned
}
