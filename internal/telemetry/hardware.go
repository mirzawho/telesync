package telemetry

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/mirza/telesync/internal/channelstore"
)

const (
	DefaultHardwareInterval  = 60 * time.Second
	DefaultHardwareRetention = 30 * 24 * time.Hour
)

type HardwareReading struct {
	CPUPercent              *float64
	LogicalCPUs             *int
	MemoryUsed              *int64
	MemoryTotal             *int64
	MemoryAvailable         *int64
	DiskUsed                *int64
	DiskTotal               *int64
	NetworkRXBytesPerSecond *float64
	NetworkTXBytesPerSecond *float64
}

type HardwareSource interface {
	Read(context.Context) (HardwareReading, error)
}

type HardwareSampleStore interface {
	RecordHardwareResourceSample(context.Context, channelstore.HardwareResourceSample) error
	PruneHardwareResourceSamples(context.Context, time.Time) (int64, error)
}

type HardwareCollectorConfig struct {
	Source    HardwareSource
	Samples   HardwareSampleStore
	Interval  time.Duration
	Retention time.Duration
	Now       func() time.Time
	Logf      func(string, ...any)
}

type HardwareCollector struct {
	source    HardwareSource
	samples   HardwareSampleStore
	interval  time.Duration
	retention time.Duration
	now       func() time.Time
	logf      func(string, ...any)
	cycleMu   sync.Mutex
}

func NewHardwareCollector(cfg HardwareCollectorConfig) (*HardwareCollector, error) {
	if cfg.Source == nil || cfg.Samples == nil {
		return nil, errors.New("telemetry: hardware source and sample store are required")
	}
	if cfg.Interval <= 0 {
		cfg.Interval = DefaultHardwareInterval
	}
	if cfg.Retention <= 0 {
		cfg.Retention = DefaultHardwareRetention
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Logf == nil {
		cfg.Logf = func(string, ...any) {}
	}
	return &HardwareCollector{
		source: cfg.Source, samples: cfg.Samples, interval: cfg.Interval,
		retention: cfg.Retention, now: cfg.Now, logf: cfg.Logf,
	}, nil
}

func (c *HardwareCollector) Run(ctx context.Context) error {
	if err := c.Collect(ctx); err != nil && ctx.Err() == nil {
		c.logf("telemetry: hardware collection cycle failed")
	}
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			if err := c.Collect(ctx); err != nil && ctx.Err() == nil {
				c.logf("telemetry: hardware collection cycle failed")
			}
		}
	}
}

func (c *HardwareCollector) Collect(ctx context.Context) error {
	c.cycleMu.Lock()
	defer c.cycleMu.Unlock()
	at := c.now().UTC()
	_, pruneErr := c.samples.PruneHardwareResourceSamples(ctx, at.Add(-c.retention))
	if ctx.Err() != nil {
		return ctx.Err()
	}
	reading, readErr := c.source.Read(ctx)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	sample := channelstore.HardwareResourceSample{
		SampledAt: at, CPUPercent: reading.CPUPercent,
		MemoryUsedBytes: reading.MemoryUsed, MemoryTotalBytes: reading.MemoryTotal,
		DiskUsedBytes: reading.DiskUsed, DiskTotalBytes: reading.DiskTotal,
		NetworkRXBytesPerSecond: reading.NetworkRXBytesPerSecond,
		NetworkTXBytesPerSecond: reading.NetworkTXBytesPerSecond,
	}
	recordErr := c.samples.RecordHardwareResourceSample(ctx, sample)
	return errors.Join(
		wrapHardwareError("prune", pruneErr),
		wrapHardwareError("read", readErr),
		wrapHardwareError("persist", recordErr),
	)
}

func wrapHardwareError(operation string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("telemetry: hardware %s: %w", operation, err)
}

type RunnerGroup []interface{ Run(context.Context) error }

func (g RunnerGroup) Run(ctx context.Context) error {
	var wg sync.WaitGroup
	for _, runner := range g {
		if runner == nil {
			continue
		}
		wg.Add(1)
		go func(runner interface{ Run(context.Context) error }) {
			defer wg.Done()
			_ = runner.Run(ctx)
		}(runner)
	}
	wg.Wait()
	return nil
}
