package channelstore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"time"
)

// AccountStatistics is a deliberately narrow view over durable observations.
// Connection samples are sampled health checks, not exact uptime events; send
// counts are accepted Telesync operations, not all Telegram messages.
type AccountStatistics struct {
	From                     time.Time
	To                       time.Time
	SendSent                 int64
	SendFailed               int64
	SendUnknown              int64
	SendPending              int64
	SendOperations           int64
	ConnectionSamples        int64
	ConnectedSamples         int64
	ConnectionCollectionFrom *time.Time
}

type AccountSendActivityPoint struct {
	At     time.Time
	Sent   int64
	Failed int64
}

type AccountSendError struct {
	At time.Time
}

// AccountSendDetails returns hourly selected-range activity and a bounded,
// newest-first list of generic failed-send records. It never returns payloads,
// destination identifiers, operation IDs, or free-text errors.
func (s *Store) AccountSendDetails(ctx context.Context, accountID string, from, to time.Time) ([]AccountSendActivityPoint, []AccountSendError, error) {
	if s == nil || s.db == nil {
		return nil, nil, errors.New("channelstore: read account send details: store is closed")
	}
	if accountID == "" || from.IsZero() || to.IsZero() || from.After(to) {
		return nil, nil, errors.New("channelstore: read account send details: invalid query")
	}
	rows, err := s.db.QueryContext(ctx, `
SELECT created_at, status, COALESCE(completed_at, updated_at)
FROM message_send_operations
WHERE account_id = ? AND created_at >= ? AND created_at <= ?
  AND status IN ('sent', 'failed')
ORDER BY created_at ASC`,
		accountID, formatTime(from), formatTime(to))
	if err != nil {
		return nil, nil, fmt.Errorf("channelstore: read account send activity: %w", err)
	}
	defer rows.Close()
	activityByHour := make(map[time.Time]*AccountSendActivityPoint)
	errorsFound := make([]AccountSendError, 0)
	for rows.Next() {
		var createdRaw, completedRaw, status string
		if err := rows.Scan(&createdRaw, &status, &completedRaw); err != nil {
			return nil, nil, fmt.Errorf("channelstore: scan account send detail: %w", err)
		}
		createdAt, err := time.Parse(time.RFC3339Nano, createdRaw)
		if err != nil {
			return nil, nil, fmt.Errorf("channelstore: parse send activity time: %w", err)
		}
		hour := createdAt.UTC().Truncate(time.Hour)
		point := activityByHour[hour]
		if point == nil {
			point = &AccountSendActivityPoint{At: hour}
			activityByHour[hour] = point
		}
		if status == string(SendSent) {
			point.Sent++
		} else {
			point.Failed++
			completedAt, parseErr := time.Parse(time.RFC3339Nano, completedRaw)
			if parseErr != nil {
				return nil, nil, fmt.Errorf("channelstore: parse send error time: %w", parseErr)
			}
			errorsFound = append(errorsFound, AccountSendError{At: completedAt.UTC()})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("channelstore: iterate account send details: %w", err)
	}
	activity := make([]AccountSendActivityPoint, 0, len(activityByHour))
	for _, point := range activityByHour {
		activity = append(activity, *point)
	}
	sort.Slice(activity, func(i, j int) bool { return activity[i].At.Before(activity[j].At) })
	if len(errorsFound) > 20 {
		errorsFound = errorsFound[len(errorsFound)-20:]
	}
	for left, right := 0, len(errorsFound)-1; left < right; left, right = left+1, right-1 {
		errorsFound[left], errorsFound[right] = errorsFound[right], errorsFound[left]
	}
	return activity, errorsFound, nil
}

// AccountStatistics returns durable operation counts and sampled connection
// observations for one account. The caller must first verify account ownership.
func (s *Store) AccountStatistics(ctx context.Context, accountID string, from, to time.Time) (AccountStatistics, error) {
	if s == nil || s.db == nil {
		return AccountStatistics{}, errors.New("channelstore: read account statistics: store is closed")
	}
	if accountID == "" || from.IsZero() || to.IsZero() || from.After(to) {
		return AccountStatistics{}, errors.New("channelstore: read account statistics: invalid query")
	}
	out := AccountStatistics{From: from.UTC(), To: to.UTC()}
	err := s.db.QueryRowContext(ctx, `
SELECT
  COUNT(*),
  COALESCE(SUM(CASE WHEN status = 'sent' THEN 1 ELSE 0 END), 0),
  COALESCE(SUM(CASE WHEN status = 'failed' THEN 1 ELSE 0 END), 0),
  COALESCE(SUM(CASE WHEN status = 'unknown' THEN 1 ELSE 0 END), 0),
  COALESCE(SUM(CASE WHEN status IN ('queued', 'processing', 'retrying') THEN 1 ELSE 0 END), 0)
FROM message_send_operations
WHERE account_id = ? AND created_at >= ? AND created_at <= ?`,
		accountID, formatTime(from), formatTime(to)).Scan(
		&out.SendOperations, &out.SendSent, &out.SendFailed, &out.SendUnknown, &out.SendPending)
	if err != nil {
		return AccountStatistics{}, fmt.Errorf("channelstore: aggregate account sends: %w", err)
	}
	var first sql.NullString
	err = s.db.QueryRowContext(ctx, `
SELECT COUNT(*),
       COALESCE(SUM(CASE WHEN state = 'connected' THEN 1 ELSE 0 END), 0),
       MIN(sampled_at)
FROM connection_telemetry_samples
WHERE account_id = ? AND sampled_at >= ? AND sampled_at <= ?`,
		accountID, formatTelemetryTime(from), formatTelemetryTime(to)).Scan(
		&out.ConnectionSamples, &out.ConnectedSamples, &first)
	if err != nil {
		return AccountStatistics{}, fmt.Errorf("channelstore: aggregate account connection samples: %w", err)
	}
	if first.Valid {
		parsed, err := time.Parse(time.RFC3339Nano, first.String)
		if err != nil {
			return AccountStatistics{}, fmt.Errorf("channelstore: parse account statistics collection time: %w", err)
		}
		parsed = parsed.UTC()
		out.ConnectionCollectionFrom = &parsed
	}
	return out, nil
}
