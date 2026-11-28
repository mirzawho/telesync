package telemetry

import (
	"math"
	"sort"
	"time"

	"github.com/mirza/telesync/internal/channelstore"
)

type Dashboard struct {
	Range         string                  `json:"range"`
	OverallStatus string                  `json:"overall_status"`
	Summary       Summary                 `json:"summary"`
	Series        []SeriesPoint           `json:"series"`
	Incidents     []IncidentBucket        `json:"incidents"`
	Errors        []ErrorBucket           `json:"errors"`
	Connections   []OperationalConnection `json:"connections"`
}

type Summary struct {
	UptimePercent *float64 `json:"uptime_percent"`
	MeanLatencyMS *float64 `json:"mean_latency_ms"`
	P95LatencyMS  *float64 `json:"p95_latency_ms"`
	IncidentCount int      `json:"incident_count"`
	ErrorCount    int      `json:"error_count"`
}

type SeriesPoint struct {
	At            string   `json:"at"`
	UptimePercent *float64 `json:"uptime_percent"`
	MeanLatencyMS *float64 `json:"mean_latency_ms"`
}

// IncidentBucket is deliberately a time-bucket aggregate. It contains no
// account-level incident records or identifiers.
type IncidentBucket struct {
	At              string `json:"at"`
	Count           int    `json:"count"`
	ResolvedCount   int    `json:"resolved_count"`
	UnresolvedCount int    `json:"unresolved_count"`
	DurationSeconds int64  `json:"duration_seconds"`
}

type ErrorBucket struct {
	Code  string `json:"code"`
	Count int    `json:"count"`
}

type intervalTotals struct {
	known     time.Duration
	connected time.Duration
}

type bucketTotals struct {
	intervalTotals
	latencyTotal float64
	latencyCount int
}

type incidentTotals struct {
	count           int
	resolved        int
	unresolved      int
	durationSeconds int64
}

// Aggregate turns private samples into anonymous fleet-level metrics. Only
// known intervals contribute to uptime; an interval longer than two sample
// periods is clipped, leaving the rest unknown.
func Aggregate(samples []channelstore.ConnectionTelemetrySample, from, to time.Time, rangeName string) Dashboard {
	result := Dashboard{
		Range:  rangeName,
		Series: []SeriesPoint{}, Incidents: []IncidentBucket{}, Errors: []ErrorBucket{},
	}
	if from.IsZero() || to.IsZero() || !from.Before(to) {
		return result
	}
	sorted := append([]channelstore.ConnectionTelemetrySample(nil), samples...)
	sortSamples(sorted)
	width := bucketWidth(rangeName)
	count := int(math.Ceil(float64(to.Sub(from)) / float64(width)))
	if count < 1 {
		return result
	}
	buckets := make([]bucketTotals, count)
	incidentBuckets := make(map[int]incidentTotals)
	hasRangeObservation := false
	latencies := make([]int64, 0)
	errorCounts := make(map[string]int)
	var uptime intervalTotals

	for _, sample := range sorted {
		if sample.SampledAt.Before(from) || sample.SampledAt.After(to) {
			continue
		}
		hasRangeObservation = true
		if sample.LatencyMS != nil && *sample.LatencyMS >= 0 {
			latencies = append(latencies, *sample.LatencyMS)
			index := bucketIndex(sample.SampledAt, from, width, count)
			buckets[index].latencyTotal += float64(*sample.LatencyMS)
			buckets[index].latencyCount++
		}
		if safeErrorCode(sample.ErrorCode) {
			errorCounts[sample.ErrorCode]++
			result.Summary.ErrorCount++
		}
	}

	for start := 0; start < len(sorted); {
		end := start + 1
		for end < len(sorted) && sorted[end].AccountID == sorted[start].AccountID {
			end++
		}
		group := sorted[start:end]
		for i := range group {
			sample := group[i]
			var intervalEnd time.Time
			if i+1 < len(group) {
				next := group[i+1].SampledAt
				if next.Sub(sample.SampledAt) <= maxKnownGap {
					intervalEnd = next
				} else {
					intervalEnd = sample.SampledAt.Add(maxKnownGap)
				}
			} else {
				intervalEnd = sample.SampledAt.Add(maxKnownGap)
			}
			if intervalEnd.After(to) {
				intervalEnd = to
			}
			intervalStart := sample.SampledAt
			if intervalStart.Before(from) {
				intervalStart = from
			}
			if knownState(sample.State) && intervalEnd.After(intervalStart) {
				addKnownInterval(&uptime, buckets, sample.State, intervalStart, intervalEnd, from, width)
				hasRangeObservation = true
			}
		}
		addIncidents(group, from, to, width, count, incidentBuckets, &result.Summary.IncidentCount)
		start = end
	}

	if uptime.known > 0 {
		value := 100 * float64(uptime.connected) / float64(uptime.known)
		result.Summary.UptimePercent = &value
	}
	if len(latencies) > 0 {
		sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
		total := int64(0)
		for _, latency := range latencies {
			total += latency
		}
		mean := float64(total) / float64(len(latencies))
		p95Index := int(math.Ceil(0.95*float64(len(latencies)))) - 1
		if p95Index < 0 {
			p95Index = 0
		}
		p95 := float64(latencies[p95Index])
		result.Summary.MeanLatencyMS = &mean
		result.Summary.P95LatencyMS = &p95
	}

	if hasRangeObservation {
		result.Series = make([]SeriesPoint, count)
		for i := range buckets {
			point := SeriesPoint{At: from.Add(time.Duration(i) * width).UTC().Format(time.RFC3339)}
			if buckets[i].known > 0 {
				value := 100 * float64(buckets[i].connected) / float64(buckets[i].known)
				point.UptimePercent = &value
			}
			if buckets[i].latencyCount > 0 {
				value := buckets[i].latencyTotal / float64(buckets[i].latencyCount)
				point.MeanLatencyMS = &value
			}
			result.Series[i] = point
		}
	}

	incidentIndexes := make([]int, 0, len(incidentBuckets))
	for index := range incidentBuckets {
		incidentIndexes = append(incidentIndexes, index)
	}
	sort.Ints(incidentIndexes)
	for _, index := range incidentIndexes {
		totals := incidentBuckets[index]
		result.Incidents = append(result.Incidents, IncidentBucket{
			At:              from.Add(time.Duration(index) * width).UTC().Format(time.RFC3339),
			Count:           totals.count,
			ResolvedCount:   totals.resolved,
			UnresolvedCount: totals.unresolved,
			DurationSeconds: totals.durationSeconds,
		})
	}

	for code, count := range errorCounts {
		result.Errors = append(result.Errors, ErrorBucket{Code: code, Count: count})
	}
	sort.Slice(result.Errors, func(i, j int) bool {
		if result.Errors[i].Count != result.Errors[j].Count {
			return result.Errors[i].Count > result.Errors[j].Count
		}
		return result.Errors[i].Code < result.Errors[j].Code
	})
	return result
}

func bucketWidth(rangeName string) time.Duration {
	switch rangeName {
	case "1h":
		return time.Minute
	case "6h":
		return 5 * time.Minute
	case "7d":
		return time.Hour
	case "30d":
		return 4 * time.Hour
	default:
		return 15 * time.Minute
	}
}

func bucketIndex(at, from time.Time, width time.Duration, count int) int {
	index := int(at.Sub(from) / width)
	if index < 0 {
		return 0
	}
	if index >= count {
		return count - 1
	}
	return index
}

func knownState(state string) bool {
	return state != "" && state != channelstore.TelemetryStateUnknown
}

func addKnownInterval(total *intervalTotals, buckets []bucketTotals, state string,
	start, end, from time.Time, width time.Duration) {
	for cursor := start; cursor.Before(end); {
		index := bucketIndex(cursor, from, width, len(buckets))
		bucketEnd := from.Add(time.Duration(index+1) * width)
		segmentEnd := end
		if bucketEnd.Before(segmentEnd) {
			segmentEnd = bucketEnd
		}
		segment := segmentEnd.Sub(cursor)
		total.known += segment
		buckets[index].known += segment
		if state == channelstore.TelemetryStateConnected {
			total.connected += segment
			buckets[index].connected += segment
		}
		cursor = segmentEnd
	}
}

func safeErrorCode(code string) bool {
	switch code {
	case channelstore.TelemetryErrorWorkerUnavailable,
		channelstore.TelemetryErrorHealthTimeout,
		channelstore.TelemetryErrorHealthRPCFailed,
		channelstore.TelemetryErrorIdentityMismatch:
		return true
	default:
		return false
	}
}

func addIncidents(group []channelstore.ConnectionTelemetrySample, from, to time.Time,
	width time.Duration, count int, buckets map[int]incidentTotals, incidentCount *int) {
	var activeAt *time.Time
	for i := range group {
		sample := group[i]
		if activeAt != nil && sample.State == channelstore.TelemetryStateConnected {
			index := bucketIndex(*activeAt, from, width, count)
			totals := buckets[index]
			totals.resolved++
			totals.durationSeconds += int64(sample.SampledAt.Sub(*activeAt).Seconds())
			buckets[index] = totals
			activeAt = nil
		}
		if i == 0 || !isKnownDown(sample.State) {
			continue
		}
		previous := group[i-1]
		if previous.State != channelstore.TelemetryStateConnected ||
			sample.SampledAt.Before(previous.SampledAt) ||
			sample.SampledAt.Sub(previous.SampledAt) > maxKnownGap ||
			sample.SampledAt.Before(from) || sample.SampledAt.After(to) {
			continue
		}
		started := sample.SampledAt
		activeAt = &started
		index := bucketIndex(started, from, width, count)
		totals := buckets[index]
		totals.count++
		buckets[index] = totals
		*incidentCount = *incidentCount + 1
	}
	if activeAt != nil {
		index := bucketIndex(*activeAt, from, width, count)
		totals := buckets[index]
		totals.unresolved++
		totals.durationSeconds += int64(to.Sub(*activeAt).Seconds())
		buckets[index] = totals
	}
}

func isKnownDown(state string) bool {
	return knownState(state) && state != channelstore.TelemetryStateConnected
}
