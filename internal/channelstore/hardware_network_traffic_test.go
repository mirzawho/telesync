package channelstore_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/mirza/telesync/internal/channelstore"
)

func TestHardwareNetworkTrafficTotalsPersistAcrossRestartAndRetention(t *testing.T) {
	path := t.TempDir() + "/hardware-traffic.db"
	ctx := context.Background()
	started := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)
	store, err := channelstore.Open(path, channelstore.Options{})
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	recordNetworkSnapshot(t, store, started, "netns-1", "boot-1",
		networkInterface("eth0", 2, 100, 200))
	recordNetworkSnapshot(t, store, started.Add(time.Minute), "netns-1", "boot-1",
		networkInterface("eth0", 2, 150, 230))

	totals, err := store.HardwareNetworkTraffic(ctx)
	if err != nil {
		t.Fatalf("read lifetime network totals: %v", err)
	}
	assertNetworkTotals(t, totals, 50, 30, started, started.Add(time.Minute))
	if err := store.Close(); err != nil {
		t.Fatalf("close store: %v", err)
	}

	reopened, err := channelstore.Open(path, channelstore.Options{})
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	defer reopened.Close()

	// A newly visible interface establishes its own baseline; its preexisting
	// counters must not be added to the lifetime total.
	recordNetworkSnapshot(t, reopened, started.Add(2*time.Minute), "netns-1", "boot-1",
		networkInterface("eth0", 2, 180, 250),
		networkInterface("eth1", 3, 9_000, 8_000))
	// A reset contributes no negative or guessed delta. Other interfaces
	// continue contributing their valid deltas.
	recordNetworkSnapshot(t, reopened, started.Add(3*time.Minute), "netns-1", "boot-1",
		networkInterface("eth0", 2, 10, 5),
		networkInterface("eth1", 3, 9_025, 8_012))

	// Pruning chart history must not alter the independent cumulative record.
	if _, err := reopened.PruneHardwareResourceSamples(ctx, started.Add(4*time.Minute)); err != nil {
		t.Fatalf("prune history: %v", err)
	}
	totals, err = reopened.HardwareNetworkTraffic(ctx)
	if err != nil {
		t.Fatalf("read totals after prune: %v", err)
	}
	assertNetworkTotals(t, totals, 75, 42, started, started.Add(3*time.Minute))

	// Repeating the same collector observation is idempotent.
	recordNetworkSnapshot(t, reopened, started.Add(3*time.Minute), "netns-1", "boot-1",
		networkInterface("eth0", 2, 10, 5),
		networkInterface("eth1", 3, 9_025, 8_012))
	totals, err = reopened.HardwareNetworkTraffic(ctx)
	if err != nil {
		t.Fatalf("read totals after duplicate observation: %v", err)
	}
	assertNetworkTotals(t, totals, 75, 42, started, started.Add(3*time.Minute))
}

func TestHardwareNetworkTrafficRebaselinesAfterScopeAndInterfaceChanges(t *testing.T) {
	store := open(t)
	ctx := context.Background()
	started := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	recordNetworkSnapshot(t, store, started, "netns-before", "boot-before",
		networkInterface("eth0", 2, 500, 700))
	recordNetworkSnapshot(t, store, started.Add(time.Minute), "netns-after", "boot-after",
		networkInterface("eth0", 2, 20, 30))
	// The new namespace/boot is a baseline, not a negative delta or a restart
	// of the lifetime tracking period.
	recordNetworkSnapshot(t, store, started.Add(2*time.Minute), "netns-after", "boot-after",
		networkInterface("eth0", 2, 35, 42))

	totals, err := store.HardwareNetworkTraffic(ctx)
	if err != nil {
		t.Fatalf("read totals: %v", err)
	}
	assertNetworkTotals(t, totals, 15, 12, started, started.Add(2*time.Minute))
}

func TestHardwareNetworkTrafficConcurrentDuplicateSamplesAreCountedOnce(t *testing.T) {
	store := open(t)
	ctx := context.Background()
	started := time.Date(2026, 11, 28, 13, 0, 0, 0, time.UTC)
	recordNetworkSnapshot(t, store, started, "netns-concurrent", "boot-concurrent",
		networkInterface("eth0", 1, 1_000, 2_000))

	sample := channelstore.HardwareResourceSample{
		SampledAt: started.Add(time.Minute),
		NetworkCounters: &channelstore.NetworkCounterSnapshot{
			NamespaceID: "netns-concurrent",
			BootID:      "boot-concurrent",
			Interfaces: []channelstore.NetworkInterfaceCounter{
				networkInterface("eth0", 1, 1_100, 2_200),
			},
		},
	}
	const writers = 8
	var wg sync.WaitGroup
	errs := make(chan error, writers)
	for range writers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs <- store.RecordHardwareResourceSample(ctx, sample)
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("record concurrent duplicate sample: %v", err)
		}
	}

	totals, err := store.HardwareNetworkTraffic(ctx)
	if err != nil {
		t.Fatalf("read concurrent totals: %v", err)
	}
	assertNetworkTotals(t, totals, 100, 200, started, sample.SampledAt)
}

func recordNetworkSnapshot(
	t *testing.T,
	store *channelstore.Store,
	at time.Time,
	namespaceID, bootID string,
	interfaces ...channelstore.NetworkInterfaceCounter,
) {
	t.Helper()
	if err := store.RecordHardwareResourceSample(context.Background(), channelstore.HardwareResourceSample{
		SampledAt: at,
		NetworkCounters: &channelstore.NetworkCounterSnapshot{
			NamespaceID: namespaceID,
			BootID:      bootID,
			Interfaces:  interfaces,
		},
	}); err != nil {
		t.Fatalf("record network counter snapshot: %v", err)
	}
}

func networkInterface(
	name string,
	index uint32,
	rxBytes, txBytes uint64,
) channelstore.NetworkInterfaceCounter {
	return channelstore.NetworkInterfaceCounter{
		Name: name, Index: index, RXBytes: rxBytes, TXBytes: txBytes,
	}
}

func assertNetworkTotals(
	t *testing.T,
	got channelstore.NetworkTrafficTotals,
	rx, tx int64,
	startedAt, updatedAt time.Time,
) {
	t.Helper()
	if got.TotalRXBytes != rx || got.TotalTXBytes != tx {
		t.Fatalf("totals RX=%d TX=%d, want RX=%d TX=%d", got.TotalRXBytes, got.TotalTXBytes, rx, tx)
	}
	if got.TrackingStartedAt == nil || !got.TrackingStartedAt.Equal(startedAt) {
		t.Errorf("tracking_started_at = %v, want %s", got.TrackingStartedAt, startedAt)
	}
	if got.UpdatedAt == nil || !got.UpdatedAt.Equal(updatedAt) {
		t.Errorf("updated_at = %v, want %s", got.UpdatedAt, updatedAt)
	}
}
