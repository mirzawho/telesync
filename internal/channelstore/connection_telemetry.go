package channelstore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	TelemetryStateUnknown      = "unknown"
	TelemetryStateStarting     = "starting"
	TelemetryStateConnected    = "connected"
	TelemetryStateDisconnected = "disconnected"
	TelemetryStateNeedsAuth    = "needs_auth"
	TelemetryStateError        = "error"
	TelemetryStateStopping     = "stopping"

	TelemetryErrorWorkerUnavailable = "worker_unavailable"
	TelemetryErrorHealthTimeout     = "health_timeout"
	TelemetryErrorHealthRPCFailed   = "health_rpc_failed"
	TelemetryErrorIdentityMismatch  = "identity_mismatch"
)

var (
	telemetryStates = map[string]struct{}{
		TelemetryStateUnknown: {}, TelemetryStateStarting: {},
		TelemetryStateConnected: {}, TelemetryStateDisconnected: {},
		TelemetryStateNeedsAuth: {}, TelemetryStateError: {},
		TelemetryStateStopping: {},
	}
	telemetryErrors = map[string]struct{}{
		"": {}, TelemetryErrorWorkerUnavailable: {},
		TelemetryErrorHealthTimeout: {}, TelemetryErrorHealthRPCFailed: {},
		TelemetryErrorIdentityMismatch: {},
	}
)

// ConnectionTelemetrySample is a minimal, internal worker-health observation.
// AccountID is used only to correlate samples in SQLite and is never part of
// the gateway's response DTOs.
type ConnectionTelemetrySample struct {
	AccountID string
	SampledAt time.Time
	State     string
	LatencyMS *int64
	ErrorCode string
}

// RecordConnectionTelemetrySample stores one normalized observation. Free-form
// worker errors and all owner/server/Telegram identity data are intentionally
// absent from this type.
func (s *Store) RecordConnectionTelemetrySample(ctx context.Context, sample ConnectionTelemetrySample) error {
	if s == nil || s.db == nil {
		return errors.New("channelstore: record connection telemetry: store is closed")
	}
	if strings.TrimSpace(sample.AccountID) == "" {
		return errors.New("channelstore: record connection telemetry: account reference is empty")
	}
	if sample.SampledAt.IsZero() {
		return errors.New("channelstore: record connection telemetry: sample time is empty")
	}
	if _, ok := telemetryStates[sample.State]; !ok {
		return errors.New("channelstore: record connection telemetry: invalid state")
	}
	if sample.LatencyMS != nil && *sample.LatencyMS < 0 {
		return errors.New("channelstore: record connection telemetry: invalid latency")
	}
	if _, ok := telemetryErrors[sample.ErrorCode]; !ok {
		return errors.New("channelstore: record connection telemetry: invalid error code")
	}

	var latency any
	if sample.LatencyMS != nil {
		latency = *sample.LatencyMS
	}
	_, err := s.db.ExecContext(ctx, `
INSERT INTO connection_telemetry_samples (account_id, sampled_at, state, latency_ms, error_code)
VALUES (?, ?, ?, ?, ?)`,
		sample.AccountID, formatTelemetryTime(sample.SampledAt), sample.State, latency, sample.ErrorCode)
	if err != nil {
		return fmt.Errorf("channelstore: record connection telemetry sample: %w", err)
	}
	return nil
}

// ConnectionTelemetrySamples returns observations in [from, to], plus the
// latest sample before from for each account so callers can calculate interval
// metrics without exposing account identity. It never returns samples after to.
func (s *Store) ConnectionTelemetrySamples(ctx context.Context, from, to time.Time) ([]ConnectionTelemetrySample, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("channelstore: read connection telemetry: store is closed")
	}
	if from.IsZero() || to.IsZero() || from.After(to) {
		return nil, errors.New("channelstore: read connection telemetry: invalid time range")
	}

	rows, err := s.db.QueryContext(ctx, `
SELECT account_id, sampled_at, state, latency_ms, error_code
FROM connection_telemetry_samples
WHERE sampled_at >= ? AND sampled_at <= ?
UNION ALL
SELECT previous.account_id, previous.sampled_at, previous.state,
       previous.latency_ms, previous.error_code
FROM connection_telemetry_samples AS previous
WHERE previous.sampled_at < ?
  AND NOT EXISTS (
    SELECT 1 FROM connection_telemetry_samples AS later
    WHERE later.account_id = previous.account_id
      AND later.sampled_at < ?
      AND (later.sampled_at > previous.sampled_at OR
           (later.sampled_at = previous.sampled_at AND later.id > previous.id))
  )
ORDER BY account_id, sampled_at`,
		formatTelemetryTime(from), formatTelemetryTime(to),
		formatTelemetryTime(from), formatTelemetryTime(from))
	if err != nil {
		return nil, fmt.Errorf("channelstore: read connection telemetry samples: %w", err)
	}
	defer rows.Close()

	samples := make([]ConnectionTelemetrySample, 0)
	for rows.Next() {
		var sample ConnectionTelemetrySample
		var rawTime string
		var latency sql.NullInt64
		if err := rows.Scan(&sample.AccountID, &rawTime, &sample.State, &latency, &sample.ErrorCode); err != nil {
			return nil, fmt.Errorf("channelstore: read connection telemetry sample: %w", err)
		}
		parsed, err := time.Parse(time.RFC3339Nano, rawTime)
		if err != nil {
			return nil, fmt.Errorf("channelstore: parse connection telemetry time: %w", err)
		}
		sample.SampledAt = parsed.UTC()
		if latency.Valid {
			value := latency.Int64
			sample.LatencyMS = &value
		}
		samples = append(samples, sample)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("channelstore: read connection telemetry samples: %w", err)
	}
	return samples, nil
}

// PruneConnectionTelemetrySamples removes observations strictly older than
// before. The daemon calls this with its 90-day retention cutoff.
func (s *Store) PruneConnectionTelemetrySamples(ctx context.Context, before time.Time) (int64, error) {
	if s == nil || s.db == nil {
		return 0, errors.New("channelstore: prune connection telemetry: store is closed")
	}
	if before.IsZero() {
		return 0, errors.New("channelstore: prune connection telemetry: cutoff is empty")
	}
	result, err := s.db.ExecContext(ctx,
		`DELETE FROM connection_telemetry_samples WHERE sampled_at < ?`,
		formatTelemetryTime(before))
	if err != nil {
		return 0, fmt.Errorf("channelstore: prune connection telemetry samples: %w", err)
	}
	removed, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("channelstore: count pruned connection telemetry samples: %w", err)
	}
	return removed, nil
}

func formatTelemetryTime(value time.Time) string {
	return value.UTC().Format("2006-01-02T15:04:05.000000000Z")
}
