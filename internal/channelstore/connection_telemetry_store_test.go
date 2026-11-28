package channelstore

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

func TestConnectionTelemetrySamplesAreOrderedAndIncludePreviousAccountState(t *testing.T) {
	ctx := context.Background()
	store, err := Open(filepath.Join(t.TempDir(), "telemetry.db"), Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	from := time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)
	to := from.Add(time.Hour)
	for _, sample := range []ConnectionTelemetrySample{
		{AccountID: "account-a", SampledAt: from.Add(-time.Minute), State: TelemetryStateConnected},
		{AccountID: "account-a", SampledAt: from.Add(20 * time.Minute), State: TelemetryStateDisconnected},
		{AccountID: "account-a", SampledAt: from.Add(40 * time.Minute), State: TelemetryStateConnected},
		{AccountID: "account-a", SampledAt: to.Add(time.Minute), State: TelemetryStateError},
		{AccountID: "account-b", SampledAt: from.Add(10 * time.Minute), State: TelemetryStateUnknown, ErrorCode: TelemetryErrorHealthTimeout},
	} {
		if err := store.RecordConnectionTelemetrySample(ctx, sample); err != nil {
			t.Fatalf("record sample: %v", err)
		}
	}

	got, err := store.ConnectionTelemetrySamples(ctx, from, to)
	if err != nil {
		t.Fatalf("read samples: %v", err)
	}
	want := []struct {
		account string
		at      time.Time
		state   string
	}{
		{"account-a", from.Add(-time.Minute), TelemetryStateConnected},
		{"account-a", from.Add(20 * time.Minute), TelemetryStateDisconnected},
		{"account-a", from.Add(40 * time.Minute), TelemetryStateConnected},
		{"account-b", from.Add(10 * time.Minute), TelemetryStateUnknown},
	}
	if len(got) != len(want) {
		t.Fatalf("read %d samples, want %d: %+v", len(got), len(want), got)
	}
	for i, sample := range got {
		if sample.AccountID != want[i].account || !sample.SampledAt.Equal(want[i].at) ||
			sample.State != want[i].state {
			t.Errorf("sample %d = (%q, %s, %q), want (%q, %s, %q)",
				i, sample.AccountID, sample.SampledAt, sample.State,
				want[i].account, want[i].at, want[i].state)
		}
	}
}

func TestConnectionTelemetryRejectsUnsafeSamplesAndPrunesByRetentionCutoff(t *testing.T) {
	ctx := context.Background()
	store, err := Open(filepath.Join(t.TempDir(), "telemetry.db"), Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	now := time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)
	valid := ConnectionTelemetrySample{
		AccountID: "opaque-account-reference",
		SampledAt: now,
		State:     TelemetryStateConnected,
	}
	invalid := []ConnectionTelemetrySample{
		{SampledAt: now, State: TelemetryStateConnected},
		{AccountID: "account", SampledAt: now, State: "raw-worker-state"},
		{AccountID: "account", SampledAt: now, State: TelemetryStateUnknown, ErrorCode: "raw error text"},
		{AccountID: "account", SampledAt: now, State: TelemetryStateConnected, LatencyMS: int64Pointer(-1)},
	}
	for _, sample := range invalid {
		if err := store.RecordConnectionTelemetrySample(ctx, sample); err == nil {
			t.Errorf("accepted invalid sample %+v", sample)
		}
	}

	old := valid
	old.SampledAt = now.Add(-90 * 24 * time.Hour)
	current := valid
	current.AccountID = "another-reference"
	for _, sample := range []ConnectionTelemetrySample{old, valid, current} {
		if err := store.RecordConnectionTelemetrySample(ctx, sample); err != nil {
			t.Fatalf("record valid sample: %v", err)
		}
	}
	removed, err := store.PruneConnectionTelemetrySamples(ctx, now.Add(-90*24*time.Hour))
	if err != nil {
		t.Fatalf("prune expired samples: %v", err)
	}
	if removed != 0 {
		t.Fatalf("prune removed %d samples exactly at the retention cutoff, want 0", removed)
	}
	removed, err = store.PruneConnectionTelemetrySamples(ctx, now.Add(-90*24*time.Hour+time.Nanosecond))
	if err != nil {
		t.Fatalf("prune expired samples: %v", err)
	}
	if removed != 1 {
		t.Fatalf("prune removed %d samples, want the one older than the cutoff", removed)
	}
}

func int64Pointer(value int64) *int64 { return &value }
