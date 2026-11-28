package channelstore_test

import (
	"context"
	"testing"
	"time"

	"github.com/mirza/telesync/internal/channelstore"
)

func TestHardwareResourceSamplesPersistAndPrune(t *testing.T) {
	store := open(t)
	ctx := context.Background()
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	cpu := 37.5
	memUsed, memTotal := int64(256), int64(1024)
	diskUsed, diskTotal := int64(512), int64(4096)
	networkRX, networkTX := 1024.5, 512.25
	old := channelstore.HardwareResourceSample{
		SampledAt:  now.Add(-48 * time.Hour),
		CPUPercent: &cpu, MemoryUsedBytes: &memUsed, MemoryTotalBytes: &memTotal,
		DiskUsedBytes: &diskUsed, DiskTotalBytes: &diskTotal,
		NetworkRXBytesPerSecond: &networkRX,
		NetworkTXBytesPerSecond: &networkTX,
	}
	current := old
	current.SampledAt = now
	if err := store.RecordHardwareResourceSample(ctx, old); err != nil {
		t.Fatalf("record old resource sample: %v", err)
	}
	if err := store.RecordHardwareResourceSample(ctx, current); err != nil {
		t.Fatalf("record current resource sample: %v", err)
	}

	got, err := store.HardwareResourceSamples(ctx, now.Add(-time.Hour), now)
	if err != nil {
		t.Fatalf("read resource samples: %v", err)
	}
	if len(got) != 1 || !got[0].SampledAt.Equal(now) ||
		got[0].CPUPercent == nil || *got[0].CPUPercent != cpu ||
		got[0].MemoryUsedBytes == nil || *got[0].MemoryUsedBytes != memUsed ||
		got[0].DiskTotalBytes == nil || *got[0].DiskTotalBytes != diskTotal ||
		got[0].NetworkRXBytesPerSecond == nil || *got[0].NetworkRXBytesPerSecond != networkRX ||
		got[0].NetworkTXBytesPerSecond == nil || *got[0].NetworkTXBytesPerSecond != networkTX {
		t.Fatalf("recent resource samples = %+v, want the persisted current sample", got)
	}
	pruned, err := store.PruneHardwareResourceSamples(ctx, now.Add(-24*time.Hour))
	if err != nil {
		t.Fatalf("prune resource samples: %v", err)
	}
	if pruned != 1 {
		t.Fatalf("pruned = %d, want 1 expired sample", pruned)
	}
}

func TestHardwareResourceSamplesPageSortsAndPreservesNulls(t *testing.T) {
	store := open(t)
	ctx := context.Background()
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	cpuA, cpuB := 20.0, 80.0
	for i, cpu := range []*float64{&cpuA, nil, &cpuB} {
		sample := channelstore.HardwareResourceSample{
			SampledAt:  now.Add(time.Duration(i) * time.Minute),
			CPUPercent: cpu,
		}
		if err := store.RecordHardwareResourceSample(ctx, sample); err != nil {
			t.Fatalf("record sample %d: %v", i, err)
		}
	}
	rows, total, err := store.HardwareResourceSamplesPage(
		ctx, now, now.Add(2*time.Minute), 1, 2, "cpu_percent", true,
	)
	if err != nil {
		t.Fatalf("read sorted page: %v", err)
	}
	if total != 3 || len(rows) != 2 {
		t.Fatalf("page = %d rows / %d total, want 2 / 3", len(rows), total)
	}
	if rows[0].CPUPercent == nil || *rows[0].CPUPercent != cpuB ||
		rows[1].CPUPercent == nil || *rows[1].CPUPercent != cpuA {
		t.Fatalf("sorted CPU page = %v, want %v then %v", rows[0].CPUPercent, cpuB, cpuA)
	}
	nullRows, _, err := store.HardwareResourceSamplesPage(
		ctx, now, now.Add(2*time.Minute), 2, 2, "cpu_percent", true,
	)
	if err != nil {
		t.Fatalf("read null sample page: %v", err)
	}
	if len(nullRows) != 1 || nullRows[0].CPUPercent != nil {
		t.Fatalf("null CPU page = %+v, want one null row", nullRows)
	}
	if _, _, err := store.HardwareResourceSamplesPage(
		ctx, now, now.Add(time.Hour), 1, 101, "sampled_at", true,
	); err == nil {
		t.Fatal("page size over 100 unexpectedly accepted")
	}
	if _, _, err := store.HardwareResourceSamplesPage(
		ctx, now, now.Add(time.Hour), 1, 20, "sampled_at; DROP TABLE hardware_resource_samples", true,
	); err == nil {
		t.Fatal("non-allowlisted sort key unexpectedly accepted")
	}
}

func TestHardwareNetworkRatesSurviveStoreReopen(t *testing.T) {
	path := t.TempDir() + "/hardware.db"
	store, err := channelstore.Open(path, channelstore.Options{})
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	rx, tx := 4096.5, 512.25
	sampledAt := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)
	if err := store.RecordHardwareResourceSample(context.Background(), channelstore.HardwareResourceSample{
		SampledAt:               sampledAt,
		NetworkRXBytesPerSecond: &rx,
		NetworkTXBytesPerSecond: &tx,
	}); err != nil {
		t.Fatalf("record network rates: %v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatalf("close store: %v", err)
	}

	reopened, err := channelstore.Open(path, channelstore.Options{})
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	defer reopened.Close()
	rows, err := reopened.HardwareResourceSamples(
		context.Background(), sampledAt.Add(-time.Minute), sampledAt.Add(time.Minute),
	)
	if err != nil {
		t.Fatalf("read after restart: %v", err)
	}
	if len(rows) != 1 ||
		rows[0].NetworkRXBytesPerSecond == nil || *rows[0].NetworkRXBytesPerSecond != rx ||
		rows[0].NetworkTXBytesPerSecond == nil || *rows[0].NetworkTXBytesPerSecond != tx {
		t.Fatalf("network rates after reopen = %+v, want RX %v TX %v", rows, rx, tx)
	}
}
