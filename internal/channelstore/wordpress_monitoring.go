package channelstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	wordpressMonitorStatuses = map[string]struct{}{
		"": {}, "healthy": {}, "unavailable": {}, "unknown": {}, "unstable": {},
		"authentication_problem": {}, "permission_problem": {}, "rest_api_problem": {},
		"timeout": {}, "inaccessible": {}, "unsupported": {}, "error": {},
		"invalid_credentials": {}, "permission_denied": {}, "not_configured": {},
		"api_unavailable": {}, "tls_error": {}, "unexpected_response": {},
	}
	wordpressMonitorErrorCodes = map[string]struct{}{
		"": {}, "dns_failed": {}, "dns_timeout": {}, "connect_failed": {},
		"connect_timeout": {}, "tls_failed": {}, "http_timeout": {},
		"rest_invalid": {}, "auth_invalid": {}, "permission_denied": {},
		"probe_failed": {},
	}
)

// WordPressMonitoringSample is one curated, composite observation of a
// registered site. Resolved IPs are DNS answers only and are not origin IPs.
// Free-form response/error bodies and credentials are deliberately absent.
type WordPressMonitoringSample struct {
	ID                   int64
	SiteID               int64
	SampledAt            time.Time
	OverallStatus        string
	WebsiteStatus        string
	PublicRESTStatus     string
	Authentication       string
	PermissionStatus     string
	NetworkProbeStatus   string
	ResolvedIPs          []string
	DNSLatencyMS         *int64
	TCPLatencyMS         *int64
	WebsiteHTTPStatus    *int
	WebsiteResponseMS    *int64
	PublicRESTHTTPStatus *int
	PublicRESTResponseMS *int64
	AuthHTTPStatus       *int
	AuthResponseMS       *int64
	ErrorCode            string
}

// RecordWordPressMonitoringSample persists one normalized observation.
func (s *Store) RecordWordPressMonitoringSample(ctx context.Context, sample WordPressMonitoringSample) error {
	if s == nil || s.db == nil {
		return errors.New("channelstore: record wordpress monitoring: store is closed")
	}
	if sample.SiteID <= 0 || sample.SampledAt.IsZero() {
		return errors.New("channelstore: record wordpress monitoring: site and sample time are required")
	}
	for _, status := range []string{
		sample.OverallStatus, sample.WebsiteStatus, sample.PublicRESTStatus,
		sample.Authentication, sample.PermissionStatus, sample.NetworkProbeStatus,
	} {
		if _, ok := wordpressMonitorStatuses[status]; !ok {
			return errors.New("channelstore: record wordpress monitoring: invalid status")
		}
	}
	if _, ok := wordpressMonitorErrorCodes[sample.ErrorCode]; !ok {
		return errors.New("channelstore: record wordpress monitoring: invalid error code")
	}
	for _, value := range []*int64{
		sample.DNSLatencyMS, sample.TCPLatencyMS, sample.WebsiteResponseMS,
		sample.PublicRESTResponseMS, sample.AuthResponseMS,
	} {
		if value != nil && *value < 0 {
			return errors.New("channelstore: record wordpress monitoring: invalid latency")
		}
	}
	for _, value := range []*int{
		sample.WebsiteHTTPStatus, sample.PublicRESTHTTPStatus, sample.AuthHTTPStatus,
	} {
		if value != nil && (*value < 100 || *value > 599) {
			return errors.New("channelstore: record wordpress monitoring: invalid HTTP status")
		}
	}
	ips := make([]string, 0, len(sample.ResolvedIPs))
	for _, ip := range sample.ResolvedIPs {
		ip = strings.TrimSpace(ip)
		if ip == "" || strings.ContainsAny(ip, "\r\n\t ") {
			return errors.New("channelstore: record wordpress monitoring: invalid resolved IP")
		}
		ips = append(ips, ip)
	}
	encodedIPs, err := json.Marshal(ips)
	if err != nil {
		return fmt.Errorf("channelstore: encode resolved IPs: %w", err)
	}
	_, err = s.db.ExecContext(ctx, `
INSERT INTO wordpress_monitoring_samples (
	site_id, sampled_at, overall_status, website_status, public_rest_status,
	authentication_status, permission_status, network_probe_status, resolved_ips,
	dns_latency_ms, tcp_latency_ms, website_http_status, website_response_ms,
	public_rest_http_status, public_rest_response_ms, auth_http_status, auth_response_ms,
	error_code
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		sample.SiteID, formatTelemetryTime(sample.SampledAt), sample.OverallStatus,
		sample.WebsiteStatus, sample.PublicRESTStatus, sample.Authentication,
		sample.PermissionStatus, sample.NetworkProbeStatus, string(encodedIPs),
		wpNullableInt64(sample.DNSLatencyMS), wpNullableInt64(sample.TCPLatencyMS),
		wpNullableInt(sample.WebsiteHTTPStatus), wpNullableInt64(sample.WebsiteResponseMS),
		wpNullableInt(sample.PublicRESTHTTPStatus), wpNullableInt64(sample.PublicRESTResponseMS),
		wpNullableInt(sample.AuthHTTPStatus), wpNullableInt64(sample.AuthResponseMS), sample.ErrorCode)
	if err != nil {
		return fmt.Errorf("channelstore: record wordpress monitoring sample: %w", err)
	}
	return nil
}

// WordPressMonitoringSamples returns observations for one site and inclusive
// time range, ordered oldest first.
func (s *Store) WordPressMonitoringSamples(ctx context.Context, siteID int64, from, to time.Time) ([]WordPressMonitoringSample, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("channelstore: read wordpress monitoring: store is closed")
	}
	if siteID <= 0 || from.IsZero() || to.IsZero() || from.After(to) {
		return nil, errors.New("channelstore: read wordpress monitoring: invalid query")
	}
	rows, err := s.db.QueryContext(ctx, `
SELECT id, site_id, sampled_at, overall_status, website_status, public_rest_status,
	authentication_status, permission_status, network_probe_status, resolved_ips,
	dns_latency_ms, tcp_latency_ms, website_http_status, website_response_ms,
	public_rest_http_status, public_rest_response_ms, auth_http_status, auth_response_ms,
	error_code
FROM wordpress_monitoring_samples
WHERE site_id = ? AND sampled_at >= ? AND sampled_at <= ?
ORDER BY sampled_at, id`, siteID, formatTelemetryTime(from), formatTelemetryTime(to))
	if err != nil {
		return nil, fmt.Errorf("channelstore: query wordpress monitoring samples: %w", err)
	}
	defer rows.Close()
	samples := make([]WordPressMonitoringSample, 0)
	for rows.Next() {
		var sample WordPressMonitoringSample
		var sampledAt, resolvedIPs string
		var dnsMS, tcpMS, websiteMS, restMS, authMS sql.NullInt64
		var websiteHTTP, restHTTP, authHTTP sql.NullInt64
		if err := rows.Scan(&sample.ID, &sample.SiteID, &sampledAt, &sample.OverallStatus,
			&sample.WebsiteStatus, &sample.PublicRESTStatus, &sample.Authentication,
			&sample.PermissionStatus, &sample.NetworkProbeStatus, &resolvedIPs,
			&dnsMS, &tcpMS, &websiteHTTP, &websiteMS, &restHTTP, &restMS,
			&authHTTP, &authMS, &sample.ErrorCode); err != nil {
			return nil, fmt.Errorf("channelstore: scan wordpress monitoring sample: %w", err)
		}
		sample.SampledAt, err = time.Parse(time.RFC3339Nano, sampledAt)
		if err != nil {
			return nil, fmt.Errorf("channelstore: parse wordpress monitoring time: %w", err)
		}
		if err := json.Unmarshal([]byte(resolvedIPs), &sample.ResolvedIPs); err != nil {
			return nil, fmt.Errorf("channelstore: decode wordpress monitoring IPs: %w", err)
		}
		sample.DNSLatencyMS = wpInt64Pointer(dnsMS)
		sample.TCPLatencyMS = wpInt64Pointer(tcpMS)
		sample.WebsiteResponseMS = wpInt64Pointer(websiteMS)
		sample.PublicRESTResponseMS = wpInt64Pointer(restMS)
		sample.AuthResponseMS = wpInt64Pointer(authMS)
		sample.WebsiteHTTPStatus = wpIntPointer(websiteHTTP)
		sample.PublicRESTHTTPStatus = wpIntPointer(restHTTP)
		sample.AuthHTTPStatus = wpIntPointer(authHTTP)
		samples = append(samples, sample)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("channelstore: iterate wordpress monitoring samples: %w", err)
	}
	return samples, nil
}

// PruneWordPressMonitoringSamples removes observations older than cutoff.
func (s *Store) PruneWordPressMonitoringSamples(ctx context.Context, cutoff time.Time) (int64, error) {
	if s == nil || s.db == nil {
		return 0, errors.New("channelstore: prune wordpress monitoring: store is closed")
	}
	if cutoff.IsZero() {
		return 0, errors.New("channelstore: prune wordpress monitoring: cutoff is empty")
	}
	result, err := s.db.ExecContext(ctx,
		`DELETE FROM wordpress_monitoring_samples WHERE sampled_at < ?`,
		formatTelemetryTime(cutoff))
	if err != nil {
		return 0, fmt.Errorf("channelstore: prune wordpress monitoring samples: %w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("channelstore: count pruned wordpress monitoring samples: %w", err)
	}
	return count, nil
}

// WordPressPublishStatistics counts idempotent operation rows for one site,
// not HTTP retries. Each idempotency key contributes at most once.
type WordPressPublishStatistics struct {
	Succeeded     int64
	Failed        int64
	Pending       int64
	Unknown       int64
	ErrorCount    int64
	LastSuccessAt *time.Time
}

func (s *Store) WordPressPublishStatistics(
	ctx context.Context, siteID int64, from, to time.Time,
) (WordPressPublishStatistics, error) {
	if s == nil || s.db == nil {
		return WordPressPublishStatistics{}, errors.New("channelstore: read wordpress publish statistics: store is closed")
	}
	if siteID <= 0 || from.IsZero() || to.IsZero() || from.After(to) {
		return WordPressPublishStatistics{}, errors.New("channelstore: read wordpress publish statistics: invalid query")
	}
	var out WordPressPublishStatistics
	var lastSuccess sql.NullString
	err := s.db.QueryRowContext(ctx, `
SELECT
	COALESCE(SUM(CASE WHEN status = 'succeeded' THEN 1 ELSE 0 END), 0),
	COALESCE(SUM(CASE WHEN status = 'failed' THEN 1 ELSE 0 END), 0),
	COALESCE(SUM(CASE WHEN status = 'in_flight' THEN 1 ELSE 0 END), 0),
	COALESCE(SUM(CASE WHEN status = 'unknown' THEN 1 ELSE 0 END), 0),
	COALESCE(SUM(CASE WHEN error_code <> '' THEN 1 ELSE 0 END), 0),
	MAX(CASE WHEN status = 'succeeded' THEN created_at ELSE NULL END)
FROM publish_operations
WHERE destination_type = 'wordpress' AND destination_id = ?
	AND created_at >= ? AND created_at <= ?`,
		fmt.Sprint(siteID), formatTelemetryTime(from), formatTelemetryTime(to)).
		Scan(&out.Succeeded, &out.Failed, &out.Pending, &out.Unknown,
			&out.ErrorCount, &lastSuccess)
	if err != nil {
		return WordPressPublishStatistics{}, fmt.Errorf("channelstore: aggregate wordpress publish statistics: %w", err)
	}
	if lastSuccess.Valid {
		parsed, err := time.Parse(time.RFC3339Nano, lastSuccess.String)
		if err != nil {
			return WordPressPublishStatistics{}, fmt.Errorf("channelstore: parse wordpress last publish time: %w", err)
		}
		out.LastSuccessAt = &parsed
	}
	return out, nil
}

func wpNullableInt64(value *int64) any {
	if value == nil {
		return nil
	}
	return *value
}

func wpNullableInt(value *int) any {
	if value == nil {
		return nil
	}
	return *value
}

func wpInt64Pointer(value sql.NullInt64) *int64 {
	if !value.Valid {
		return nil
	}
	out := value.Int64
	return &out
}

func wpIntPointer(value sql.NullInt64) *int {
	if !value.Valid {
		return nil
	}
	out := int(value.Int64)
	return &out
}
