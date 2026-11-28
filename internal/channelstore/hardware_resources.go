package channelstore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"time"
)

// HardwareResourceSample is a single curated observation of the daemon's
// resource environment. Nil metrics mean the source could not measure them.
type HardwareResourceSample struct {
	SampledAt               time.Time
	CPUPercent              *float64
	MemoryUsedBytes         *int64
	MemoryTotalBytes        *int64
	DiskUsedBytes           *int64
	DiskTotalBytes          *int64
	NetworkRXBytesPerSecond *float64
	NetworkTXBytesPerSecond *float64
}

func (s *Store) RecordHardwareResourceSample(ctx context.Context, sample HardwareResourceSample) error {
	if s == nil || s.db == nil {
		return errors.New("channelstore: record hardware resource sample: store is closed")
	}
	if sample.SampledAt.IsZero() {
		return errors.New("channelstore: record hardware resource sample: sample time is empty")
	}
	if sample.CPUPercent != nil && (*sample.CPUPercent < 0 || *sample.CPUPercent > 100) {
		return errors.New("channelstore: record hardware resource sample: invalid CPU percentage")
	}
	for _, value := range []*int64{
		sample.MemoryUsedBytes, sample.MemoryTotalBytes,
		sample.DiskUsedBytes, sample.DiskTotalBytes,
	} {
		if value != nil && *value < 0 {
			return errors.New("channelstore: record hardware resource sample: invalid byte count")
		}
	}
	var cpu, memoryUsed, memoryTotal, diskUsed, diskTotal, networkRX, networkTX any
	if sample.CPUPercent != nil {
		cpu = *sample.CPUPercent
	}
	if sample.MemoryUsedBytes != nil {
		memoryUsed = *sample.MemoryUsedBytes
	}
	if sample.MemoryTotalBytes != nil {
		memoryTotal = *sample.MemoryTotalBytes
	}
	if sample.DiskUsedBytes != nil {
		diskUsed = *sample.DiskUsedBytes
	}
	if sample.DiskTotalBytes != nil {
		diskTotal = *sample.DiskTotalBytes
	}
	for _, value := range []*float64{
		sample.NetworkRXBytesPerSecond, sample.NetworkTXBytesPerSecond,
	} {
		if value != nil && (math.IsNaN(*value) || math.IsInf(*value, 0) || *value < 0) {
			return errors.New("channelstore: record hardware resource sample: invalid network rate")
		}
	}
	if sample.NetworkRXBytesPerSecond != nil {
		networkRX = *sample.NetworkRXBytesPerSecond
	}
	if sample.NetworkTXBytesPerSecond != nil {
		networkTX = *sample.NetworkTXBytesPerSecond
	}
	_, err := s.db.ExecContext(ctx, `
INSERT INTO hardware_resource_samples (
	sampled_at, cpu_percent, memory_used_bytes, memory_total_bytes,
	disk_used_bytes, disk_total_bytes, network_rx_bytes_per_second,
	network_tx_bytes_per_second
) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (sampled_at) DO UPDATE SET
	cpu_percent = excluded.cpu_percent,
	memory_used_bytes = excluded.memory_used_bytes,
	memory_total_bytes = excluded.memory_total_bytes,
	disk_used_bytes = excluded.disk_used_bytes,
	disk_total_bytes = excluded.disk_total_bytes,
	network_rx_bytes_per_second = excluded.network_rx_bytes_per_second,
	network_tx_bytes_per_second = excluded.network_tx_bytes_per_second`,
		formatTelemetryTime(sample.SampledAt), cpu, memoryUsed, memoryTotal,
		diskUsed, diskTotal, networkRX, networkTX)
	if err != nil {
		return fmt.Errorf("channelstore: record hardware resource sample: %w", err)
	}
	return nil
}

func (s *Store) HardwareResourceSamples(ctx context.Context, from, to time.Time) ([]HardwareResourceSample, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("channelstore: read hardware resource samples: store is closed")
	}
	if from.IsZero() || to.IsZero() || from.After(to) {
		return nil, errors.New("channelstore: read hardware resource samples: invalid time range")
	}
	rows, err := s.db.QueryContext(ctx, `
SELECT sampled_at, cpu_percent, memory_used_bytes, memory_total_bytes,
       disk_used_bytes, disk_total_bytes, network_rx_bytes_per_second,
       network_tx_bytes_per_second
FROM hardware_resource_samples
WHERE sampled_at >= ? AND sampled_at <= ?
ORDER BY sampled_at`, formatTelemetryTime(from), formatTelemetryTime(to))
	if err != nil {
		return nil, fmt.Errorf("channelstore: read hardware resource samples: %w", err)
	}
	defer rows.Close()
	samples := make([]HardwareResourceSample, 0)
	for rows.Next() {
		var sample HardwareResourceSample
		var rawTime string
		var cpu sql.NullFloat64
		var memoryUsed, memoryTotal, diskUsed, diskTotal sql.NullInt64
		var networkRX, networkTX sql.NullFloat64
		if err := rows.Scan(&rawTime, &cpu, &memoryUsed, &memoryTotal, &diskUsed, &diskTotal, &networkRX, &networkTX); err != nil {
			return nil, fmt.Errorf("channelstore: read hardware resource sample: %w", err)
		}
		parsed, err := time.Parse(time.RFC3339Nano, rawTime)
		if err != nil {
			return nil, fmt.Errorf("channelstore: parse hardware resource sample time: %w", err)
		}
		sample.SampledAt = parsed.UTC()
		if cpu.Valid {
			sample.CPUPercent = &cpu.Float64
		}
		if memoryUsed.Valid {
			sample.MemoryUsedBytes = &memoryUsed.Int64
		}
		if memoryTotal.Valid {
			sample.MemoryTotalBytes = &memoryTotal.Int64
		}
		if diskUsed.Valid {
			sample.DiskUsedBytes = &diskUsed.Int64
		}
		if diskTotal.Valid {
			sample.DiskTotalBytes = &diskTotal.Int64
		}
		if networkRX.Valid {
			sample.NetworkRXBytesPerSecond = &networkRX.Float64
		}
		if networkTX.Valid {
			sample.NetworkTXBytesPerSecond = &networkTX.Float64
		}
		samples = append(samples, sample)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("channelstore: read hardware resource samples: %w", err)
	}
	return samples, nil
}

// HardwareResourceSamplesPage returns one bounded, sortable page and the total
// number of valid time-window rows. sortBy is a fixed allowlist; callers cannot
// provide SQL identifiers.
func (s *Store) HardwareResourceSamplesPage(
	ctx context.Context,
	from, to time.Time,
	page, perPage int,
	sortBy string,
	descending bool,
) ([]HardwareResourceSample, int, error) {
	if s == nil || s.db == nil {
		return nil, 0, errors.New("channelstore: read hardware resource page: store is closed")
	}
	if from.IsZero() || to.IsZero() || from.After(to) || page < 1 || perPage < 1 || perPage > 100 {
		return nil, 0, errors.New("channelstore: read hardware resource page: invalid range or pagination")
	}
	columns := map[string]string{
		"sampled_at":                  "sampled_at",
		"cpu_percent":                 "cpu_percent",
		"memory_used_bytes":           "memory_used_bytes",
		"disk_used_bytes":             "disk_used_bytes",
		"network_rx_bytes_per_second": "network_rx_bytes_per_second",
		"network_tx_bytes_per_second": "network_tx_bytes_per_second",
	}
	column, ok := columns[sortBy]
	if !ok {
		return nil, 0, errors.New("channelstore: read hardware resource page: invalid sort key")
	}
	direction := "ASC"
	if descending {
		direction = "DESC"
	}
	var total int
	if err := s.db.QueryRowContext(ctx, `
SELECT COUNT(*) FROM hardware_resource_samples
WHERE sampled_at >= ? AND sampled_at <= ?`,
		formatTelemetryTime(from), formatTelemetryTime(to)).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("channelstore: count hardware resource page: %w", err)
	}
	rows, err := s.db.QueryContext(ctx, `
SELECT sampled_at, cpu_percent, memory_used_bytes, memory_total_bytes,
       disk_used_bytes, disk_total_bytes, network_rx_bytes_per_second,
       network_tx_bytes_per_second
FROM hardware_resource_samples
WHERE sampled_at >= ? AND sampled_at <= ?
ORDER BY `+column+" "+direction+`, sampled_at DESC
LIMIT ? OFFSET ?`,
		formatTelemetryTime(from), formatTelemetryTime(to), perPage, (page-1)*perPage)
	if err != nil {
		return nil, 0, fmt.Errorf("channelstore: read hardware resource page: %w", err)
	}
	defer rows.Close()
	samples := make([]HardwareResourceSample, 0, perPage)
	for rows.Next() {
		var sample HardwareResourceSample
		var rawTime string
		var cpu sql.NullFloat64
		var memoryUsed, memoryTotal, diskUsed, diskTotal sql.NullInt64
		var networkRX, networkTX sql.NullFloat64
		if err := rows.Scan(&rawTime, &cpu, &memoryUsed, &memoryTotal, &diskUsed, &diskTotal, &networkRX, &networkTX); err != nil {
			return nil, 0, fmt.Errorf("channelstore: scan hardware resource page: %w", err)
		}
		parsed, err := time.Parse(time.RFC3339Nano, rawTime)
		if err != nil {
			return nil, 0, fmt.Errorf("channelstore: parse hardware resource page time: %w", err)
		}
		sample.SampledAt = parsed.UTC()
		if cpu.Valid {
			sample.CPUPercent = &cpu.Float64
		}
		if memoryUsed.Valid {
			sample.MemoryUsedBytes = &memoryUsed.Int64
		}
		if memoryTotal.Valid {
			sample.MemoryTotalBytes = &memoryTotal.Int64
		}
		if diskUsed.Valid {
			sample.DiskUsedBytes = &diskUsed.Int64
		}
		if diskTotal.Valid {
			sample.DiskTotalBytes = &diskTotal.Int64
		}
		if networkRX.Valid {
			sample.NetworkRXBytesPerSecond = &networkRX.Float64
		}
		if networkTX.Valid {
			sample.NetworkTXBytesPerSecond = &networkTX.Float64
		}
		samples = append(samples, sample)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("channelstore: iterate hardware resource page: %w", err)
	}
	return samples, total, nil
}

func (s *Store) PruneHardwareResourceSamples(ctx context.Context, before time.Time) (int64, error) {
	if s == nil || s.db == nil {
		return 0, errors.New("channelstore: prune hardware resource samples: store is closed")
	}
	if before.IsZero() {
		return 0, errors.New("channelstore: prune hardware resource samples: cutoff is empty")
	}
	result, err := s.db.ExecContext(ctx,
		`DELETE FROM hardware_resource_samples WHERE sampled_at < ?`,
		formatTelemetryTime(before))
	if err != nil {
		return 0, fmt.Errorf("channelstore: prune hardware resource samples: %w", err)
	}
	removed, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("channelstore: count pruned hardware resource samples: %w", err)
	}
	return removed, nil
}
