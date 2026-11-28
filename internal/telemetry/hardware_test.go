package telemetry

import (
	"context"
	"testing"
	"time"

	"github.com/mirza/telesync/internal/channelstore"
)

type fakeHardwareSource struct {
	reading HardwareReading
	err     error
}

func (s fakeHardwareSource) Read(context.Context) (HardwareReading, error) {
	return s.reading, s.err
}

type fakeHardwareStore struct {
	samples []channelstore.HardwareResourceSample
	pruned  int64
}

func (s *fakeHardwareStore) RecordHardwareResourceSample(_ context.Context, sample channelstore.HardwareResourceSample) error {
	s.samples = append(s.samples, sample)
	return nil
}

func (s *fakeHardwareStore) PruneHardwareResourceSamples(context.Context, time.Time) (int64, error) {
	return s.pruned, nil
}

func (s *fakeHardwareStore) HardwareResourceSamples(context.Context, time.Time, time.Time) ([]channelstore.HardwareResourceSample, error) {
	return append([]channelstore.HardwareResourceSample(nil), s.samples...), nil
}

func TestHardwareCollectorPersistsOnlyRealReadingsAndPrunesRetention(t *testing.T) {
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	source := fakeHardwareSource{reading: HardwareReading{
		CPUPercent:  pointerFloat64(23.25),
		MemoryUsed:  pointerInt64(512),
		MemoryTotal: pointerInt64(2048),
		DiskUsed:    pointerInt64(4096),
		DiskTotal:   pointerInt64(8192),
	}}
	store := &fakeHardwareStore{pruned: 1}
	collector, err := NewHardwareCollector(HardwareCollectorConfig{
		Source: source, Samples: store, Now: func() time.Time { return now },
		Retention: 24 * time.Hour,
	})
	if err != nil {
		t.Fatalf("NewHardwareCollector: %v", err)
	}
	if err := collector.Collect(context.Background()); err != nil {
		t.Fatalf("Collect: %v", err)
	}
	if len(store.samples) != 1 || !store.samples[0].SampledAt.Equal(now) {
		t.Fatalf("persisted samples = %+v, want one timestamped sample", store.samples)
	}
	if store.samples[0].CPUPercent == nil || *store.samples[0].CPUPercent != 23.25 ||
		store.samples[0].MemoryUsedBytes == nil || *store.samples[0].MemoryUsedBytes != 512 ||
		store.samples[0].DiskTotalBytes == nil || *store.samples[0].DiskTotalBytes != 8192 {
		t.Fatalf("persisted metrics = %+v, want source readings", store.samples[0])
	}
}

func TestHardwareCollectorDoesNotInventUnavailableMetrics(t *testing.T) {
	store := &fakeHardwareStore{}
	collector, err := NewHardwareCollector(HardwareCollectorConfig{
		Source:  fakeHardwareSource{reading: HardwareReading{}},
		Samples: store,
	})
	if err != nil {
		t.Fatalf("NewHardwareCollector: %v", err)
	}
	if err := collector.Collect(context.Background()); err != nil {
		t.Fatalf("Collect: %v", err)
	}
	if len(store.samples) != 1 {
		t.Fatalf("persisted samples = %d, want explicit unavailable observation", len(store.samples))
	}
	sample := store.samples[0]
	if sample.CPUPercent != nil || sample.MemoryUsedBytes != nil ||
		sample.MemoryTotalBytes != nil || sample.DiskUsedBytes != nil ||
		sample.DiskTotalBytes != nil || sample.NetworkRXBytesPerSecond != nil ||
		sample.NetworkTXBytesPerSecond != nil {
		t.Fatalf("unavailable source produced invented metric values: %+v", sample)
	}
}

func TestHardwareCollectorPersistsNetworkRatesAndKeepsMissingRatesNull(t *testing.T) {
	source := fakeHardwareSource{reading: HardwareReading{
		NetworkRXBytesPerSecond: pointerFloat64(1024.5),
	}}
	store := &fakeHardwareStore{}
	collector, err := NewHardwareCollector(HardwareCollectorConfig{
		Source: source, Samples: store,
	})
	if err != nil {
		t.Fatalf("NewHardwareCollector: %v", err)
	}
	if err := collector.Collect(context.Background()); err != nil {
		t.Fatalf("Collect: %v", err)
	}
	if len(store.samples) != 1 {
		t.Fatalf("persisted samples = %d, want one", len(store.samples))
	}
	got := store.samples[0]
	if got.NetworkRXBytesPerSecond == nil || *got.NetworkRXBytesPerSecond != 1024.5 {
		t.Errorf("persisted RX rate = %v, want 1024.5 B/s", got.NetworkRXBytesPerSecond)
	}
	if got.NetworkTXBytesPerSecond != nil {
		t.Errorf("unavailable TX rate = %v, want null", *got.NetworkTXBytesPerSecond)
	}
}

func TestHardwareCollectorPersistsNetworkCounterSnapshotThroughExistingCycle(t *testing.T) {
	store := &fakeHardwareStore{}
	collector, err := NewHardwareCollector(HardwareCollectorConfig{
		Source: fakeHardwareSource{reading: HardwareReading{
			NetworkCounters: &channelstore.NetworkCounterSnapshot{
				NamespaceID: "netns-7",
				BootID:      "boot-9",
				Interfaces: []channelstore.NetworkInterfaceCounter{{
					Name: "eth0", Index: 4, RXBytes: 1_000, TXBytes: 2_000,
				}},
			},
		}},
		Samples: store,
	})
	if err != nil {
		t.Fatalf("NewHardwareCollector: %v", err)
	}
	if err := collector.Collect(context.Background()); err != nil {
		t.Fatalf("Collect: %v", err)
	}
	if len(store.samples) != 1 {
		t.Fatalf("collector persisted %d samples, want one existing hardware sample", len(store.samples))
	}
	got := store.samples[0].NetworkCounters
	if got == nil || got.NamespaceID != "netns-7" || got.BootID != "boot-9" ||
		len(got.Interfaces) != 1 || got.Interfaces[0].Name != "eth0" ||
		got.Interfaces[0].Index != 4 || got.Interfaces[0].RXBytes != 1_000 ||
		got.Interfaces[0].TXBytes != 2_000 {
		t.Fatalf("persisted network snapshot = %+v, want exact source counters", got)
	}
}

func TestHardwareCollectorDefaultsToSixtySecondSamplingAndThirtyDayRetention(t *testing.T) {
	collector, err := NewHardwareCollector(HardwareCollectorConfig{
		Source:  fakeHardwareSource{},
		Samples: &fakeHardwareStore{},
	})
	if err != nil {
		t.Fatalf("NewHardwareCollector: %v", err)
	}
	if collector.interval != 60*time.Second {
		t.Errorf("sampling interval = %s, want 60s", collector.interval)
	}
	if collector.retention != 30*24*time.Hour {
		t.Errorf("retention = %s, want 30d", collector.retention)
	}
}

func pointerFloat64(value float64) *float64 { return &value }
func pointerInt64(value int64) *int64       { return &value }
