// Package telemetry samples private worker health and builds anonymous
// fleet-level connection metrics.
package telemetry

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"sync"
	"time"

	"github.com/mirza/telesync/internal/channelstore"
	"github.com/mirza/telesync/internal/rpc"
)

const (
	DefaultInterval      = 30 * time.Second
	DefaultRetention     = 90 * 24 * time.Hour
	DefaultHealthTimeout = 10 * time.Second
	DefaultConcurrency   = 8
	maxKnownGap          = 2 * DefaultInterval
)

type AccountLister interface {
	ListRunnerAccounts(context.Context) ([]channelstore.Account, error)
}

type HealthWorker interface {
	Health(context.Context) (rpc.Health, error)
}

type SampleStore interface {
	RecordConnectionTelemetrySample(context.Context, channelstore.ConnectionTelemetrySample) error
	PruneConnectionTelemetrySamples(context.Context, time.Time) (int64, error)
}

// Ticker is the small clock seam used to verify collection cadence without
// sleeping in tests.
type Ticker interface {
	C() <-chan time.Time
	Stop()
}

type TickerFactory func(time.Duration) Ticker

type Config struct {
	Accounts      AccountLister
	Worker        func(accountID string) (HealthWorker, bool)
	Samples       SampleStore
	Interval      time.Duration
	Retention     time.Duration
	HealthTimeout time.Duration
	Concurrency   int
	Now           func() time.Time
	NewTicker     TickerFactory
	Logf          func(string, ...any)
}

type Collector struct {
	accounts      AccountLister
	worker        func(string) (HealthWorker, bool)
	samples       SampleStore
	interval      time.Duration
	retention     time.Duration
	healthTimeout time.Duration
	concurrency   int
	now           func() time.Time
	newTicker     TickerFactory
	logf          func(string, ...any)
}

type realTicker struct{ ticker *time.Ticker }

func (t realTicker) C() <-chan time.Time { return t.ticker.C }
func (t realTicker) Stop()               { t.ticker.Stop() }

func New(cfg Config) (*Collector, error) {
	if cfg.Accounts == nil || cfg.Worker == nil || cfg.Samples == nil {
		return nil, errors.New("telemetry: accounts, worker lookup and sample store are required")
	}
	if cfg.Interval <= 0 {
		cfg.Interval = DefaultInterval
	}
	if cfg.Retention <= 0 {
		cfg.Retention = DefaultRetention
	}
	if cfg.HealthTimeout <= 0 {
		cfg.HealthTimeout = DefaultHealthTimeout
	}
	if cfg.Concurrency <= 0 {
		cfg.Concurrency = DefaultConcurrency
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.NewTicker == nil {
		cfg.NewTicker = func(interval time.Duration) Ticker {
			return realTicker{ticker: time.NewTicker(interval)}
		}
	}
	if cfg.Logf == nil {
		cfg.Logf = func(string, ...any) {}
	}
	return &Collector{
		accounts: cfg.Accounts, worker: cfg.Worker, samples: cfg.Samples,
		interval: cfg.Interval, retention: cfg.Retention,
		healthTimeout: cfg.HealthTimeout, concurrency: cfg.Concurrency,
		now: cfg.Now, newTicker: cfg.NewTicker, logf: cfg.Logf,
	}, nil
}

// Run samples immediately and then on a fixed interval. A cycle is completed
// before the next begins, so slow health calls never overlap the next cycle.
func (c *Collector) Run(ctx context.Context) error {
	if err := c.Collect(ctx); err != nil && ctx.Err() == nil {
		c.logf("telemetry: collection cycle failed")
	}
	ticker := c.newTicker(c.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C():
			if err := c.Collect(ctx); err != nil && ctx.Err() == nil {
				c.logf("telemetry: collection cycle failed")
			}
		}
	}
}

// Collect performs one cycle and returns storage/inventory errors without
// logging error text that might contain account or endpoint details.
func (c *Collector) Collect(ctx context.Context) error {
	now := c.now().UTC()
	var cycleErr error

	if _, err := c.samples.PruneConnectionTelemetrySamples(ctx, now.Add(-c.retention)); err != nil {
		cycleErr = errors.Join(cycleErr, fmt.Errorf("telemetry: prune samples: %w", err))
	}
	accounts, err := c.accounts.ListRunnerAccounts(ctx)
	if err != nil {
		return errors.Join(cycleErr, fmt.Errorf("telemetry: list worker accounts: %w", err))
	}
	if len(accounts) == 0 {
		return cycleErr
	}

	workerCount := min(c.concurrency, len(accounts))
	jobs := make(chan channelstore.Account, len(accounts))
	results := make(chan channelstore.ConnectionTelemetrySample, len(accounts))
	var workers sync.WaitGroup
	for range workerCount {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for account := range jobs {
				results <- c.sample(ctx, account, now)
			}
		}()
	}
	for _, account := range accounts {
		jobs <- account
	}
	close(jobs)
	workers.Wait()
	close(results)

	if ctx.Err() != nil {
		return cycleErr
	}
	for sample := range results {
		if err := c.samples.RecordConnectionTelemetrySample(ctx, sample); err != nil {
			cycleErr = errors.Join(cycleErr, fmt.Errorf("telemetry: persist sample: %w", err))
		}
	}
	return cycleErr
}

func (c *Collector) sample(ctx context.Context, account channelstore.Account, sampledAt time.Time) channelstore.ConnectionTelemetrySample {
	sample := channelstore.ConnectionTelemetrySample{
		AccountID: account.ID,
		SampledAt: sampledAt,
		State:     channelstore.TelemetryStateUnknown,
	}
	if account.ID == "" {
		sample.ErrorCode = channelstore.TelemetryErrorIdentityMismatch
		return sample
	}
	worker, ok := c.worker(account.ID)
	if !ok || worker == nil {
		sample.ErrorCode = channelstore.TelemetryErrorWorkerUnavailable
		return sample
	}

	healthCtx, cancel := context.WithTimeout(ctx, c.healthTimeout)
	started := time.Now()
	health, err := worker.Health(healthCtx)
	elapsed := time.Since(started)
	cancel()
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(healthCtx.Err(), context.DeadlineExceeded) {
			sample.ErrorCode = channelstore.TelemetryErrorHealthTimeout
		} else {
			sample.ErrorCode = channelstore.TelemetryErrorHealthRPCFailed
		}
		return sample
	}
	if health.AccountID != account.ID {
		sample.ErrorCode = channelstore.TelemetryErrorIdentityMismatch
		return sample
	}

	latency := int64(math.Round(float64(elapsed) / float64(time.Millisecond)))
	if elapsed > 0 && latency == 0 {
		latency = 1
	}
	sample.LatencyMS = &latency
	sample.State = normalizeState(health)
	return sample
}

func normalizeState(health rpc.Health) string {
	switch health.State {
	case rpc.StateConnected:
		if health.Authorized {
			return channelstore.TelemetryStateConnected
		}
		return channelstore.TelemetryStateNeedsAuth
	case rpc.StateStarting:
		return channelstore.TelemetryStateStarting
	case rpc.StateDisconnected:
		return channelstore.TelemetryStateDisconnected
	case rpc.StateNeedsAuth:
		return channelstore.TelemetryStateNeedsAuth
	case rpc.StateError:
		return channelstore.TelemetryStateError
	case rpc.StateStopping:
		return channelstore.TelemetryStateStopping
	default:
		return channelstore.TelemetryStateUnknown
	}
}

// sortSamples orders the private per-account sequence used by the aggregator.
func sortSamples(samples []channelstore.ConnectionTelemetrySample) {
	sort.SliceStable(samples, func(i, j int) bool {
		if samples[i].AccountID != samples[j].AccountID {
			return samples[i].AccountID < samples[j].AccountID
		}
		return samples[i].SampledAt.Before(samples[j].SampledAt)
	})
}
