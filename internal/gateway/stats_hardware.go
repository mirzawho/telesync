package gateway

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/mirza/telesync/internal/channelstore"
)

const hardwareStatsPrefix = "/api/v1/local/stats/hardware"

type hardwareSampleReader interface {
	HardwareResourceSamples(context.Context, time.Time, time.Time) ([]channelstore.HardwareResourceSample, error)
}

type hardwarePoint struct {
	At                      time.Time `json:"at"`
	CPUPercent              *float64  `json:"cpu_percent"`
	LogicalCPUs             *int      `json:"logical_cpus"`
	MemoryUsedBytes         *int64    `json:"memory_used_bytes"`
	MemoryTotalBytes        *int64    `json:"memory_total_bytes"`
	MemoryAvailable         *int64    `json:"memory_available_bytes"`
	DiskUsedBytes           *int64    `json:"disk_used_bytes"`
	DiskTotalBytes          *int64    `json:"disk_total_bytes"`
	NetworkRXBytesPerSecond *float64  `json:"network_rx_bytes_per_second"`
	NetworkTXBytesPerSecond *float64  `json:"network_tx_bytes_per_second"`
}

type hardwareStatsResponse struct {
	Range     string          `json:"range"`
	SampledAt *time.Time      `json:"sampled_at"`
	Current   *hardwarePoint  `json:"current"`
	Series    []hardwarePoint `json:"series"`
}

type hardwareMetricSummary struct {
	Minimum *float64 `json:"minimum"`
	Average *float64 `json:"average"`
	Maximum *float64 `json:"maximum"`
	Latest  *float64 `json:"latest"`
}

type hardwareSummaryResponse struct {
	From      time.Time             `json:"from"`
	To        time.Time             `json:"to"`
	CPU       hardwareMetricSummary `json:"cpu"`
	Memory    hardwareMetricSummary `json:"memory_used_bytes"`
	Disk      hardwareMetricSummary `json:"disk_used_bytes"`
	NetworkRX hardwareMetricSummary `json:"network_rx_bytes_per_second"`
	NetworkTX hardwareMetricSummary `json:"network_tx_bytes_per_second"`
}

type hardwareSamplesResponse struct {
	Samples    []hardwarePoint `json:"samples"`
	Page       int             `json:"page"`
	PerPage    int             `json:"per_page"`
	Total      int             `json:"total"`
	TotalPages int             `json:"total_pages"`
}

// hardwareResourceStats returns only bounded, curated resource measurements.
// Authorization is checked before the storage interface is inspected or read.
func (s *Server) hardwareResourceStats(w http.ResponseWriter, r *http.Request, requestID string) {
	rest := strings.TrimPrefix(r.URL.Path, s.fullPath(hardwareStatsPrefix))
	if rest != "" && rest != "/" && rest != "/current" && rest != "/history" &&
		rest != "/summary" && rest != "/samples" {
		s.notFound(w, requestID)
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		s.fail(w, http.StatusMethodNotAllowed, CodeMethodNotAllowed,
			"Use GET to read hardware resource history.", requestID)
		return
	}
	if !s.requireGlobal(w, r, requestID, channelstore.PermissionStatsViewHardware) {
		return
	}
	if rest == "/current" {
		s.hardwareResourceCurrent(w, r, requestID)
		return
	}
	from, to, window, ok := hardwareTimeRange(r, s.cfg.Now().UTC())
	if !ok {
		s.fail(w, http.StatusBadRequest, CodeInvalidInput,
			"Choose a valid hardware statistics range.", requestID)
		return
	}
	store, ok := s.cfg.Channels.(hardwareSampleReader)
	if !ok {
		s.fail(w, http.StatusServiceUnavailable, CodeWorkerUnavail,
			"Hardware resource history is temporarily unavailable.", requestID)
		return
	}
	if rest == "/samples" {
		s.hardwareResourceSamplePage(w, r, requestID, from, to, store)
		return
	}
	samples, err := store.HardwareResourceSamples(r.Context(), from, to)
	if err != nil {
		s.storeError(w, "hardware_resource_samples", err, requestID)
		return
	}
	if rest == "/summary" {
		writeJSON(w, http.StatusOK, envelope{
			Data: map[string]any{"summary": summarizeHardwareSamples(from, to, samples)},
			Meta: metaFor(requestID, s.cfg.Now().UTC()),
		})
		return
	}
	answer := aggregateHardwareSamples(window, from, to, samples)
	if rest == "/history" {
		writeJSON(w, http.StatusOK, envelope{
			Data: map[string]any{"history": map[string]any{
				"range": window, "from": from, "to": to, "series": answer.Series,
			}},
			Meta: metaFor(requestID, s.cfg.Now().UTC()),
		})
		return
	}
	writeJSON(w, http.StatusOK, envelope{
		Data: map[string]any{"hardware": answer},
		Meta: metaFor(requestID, to),
	})
}

func (s *Server) hardwareResourceCurrent(w http.ResponseWriter, r *http.Request, requestID string) {
	if s.cfg.HardwareSource == nil {
		s.fail(w, http.StatusServiceUnavailable, CodeWorkerUnavail,
			"Live hardware readings are temporarily unavailable.", requestID)
		return
	}
	reading, err := s.cfg.HardwareSource.Read(r.Context())
	if err != nil {
		s.fail(w, http.StatusServiceUnavailable, CodeWorkerUnavail,
			"Live hardware readings are temporarily unavailable.", requestID)
		return
	}
	at := s.cfg.Now().UTC()
	point := hardwarePoint{
		At: at, CPUPercent: reading.CPUPercent, LogicalCPUs: reading.LogicalCPUs,
		MemoryUsedBytes: reading.MemoryUsed, MemoryTotalBytes: reading.MemoryTotal,
		MemoryAvailable: reading.MemoryAvailable, DiskUsedBytes: reading.DiskUsed,
		DiskTotalBytes:          reading.DiskTotal,
		NetworkRXBytesPerSecond: reading.NetworkRXBytesPerSecond,
		NetworkTXBytesPerSecond: reading.NetworkTXBytesPerSecond,
	}
	writeJSON(w, http.StatusOK, envelope{
		Data: map[string]any{"current": point},
		Meta: metaFor(requestID, at),
	})
}

type hardwarePagedSampleReader interface {
	HardwareResourceSamplesPage(context.Context, time.Time, time.Time, int, int, string, bool) ([]channelstore.HardwareResourceSample, int, error)
}

func (s *Server) hardwareResourceSamplePage(
	w http.ResponseWriter,
	r *http.Request,
	requestID string,
	from, to time.Time,
	store hardwareSampleReader,
) {
	page, err := positiveQueryInt(r, "page", 1, 1_000_000)
	if err != nil {
		s.fail(w, http.StatusBadRequest, CodeInvalidInput, "Invalid hardware sample page.", requestID)
		return
	}
	perPage, err := positiveQueryInt(r, "per_page", 20, 100)
	if err != nil {
		s.fail(w, http.StatusBadRequest, CodeInvalidInput, "Invalid hardware sample page size.", requestID)
		return
	}
	sortBy := r.URL.Query().Get("sort")
	if sortBy == "" {
		sortBy = "sampled_at"
	}
	switch sortBy {
	case "sampled_at", "cpu_percent", "memory_used_bytes", "disk_used_bytes",
		"network_rx_bytes_per_second", "network_tx_bytes_per_second":
	default:
		s.fail(w, http.StatusBadRequest, CodeInvalidInput,
			"Choose a supported hardware sample sort field.", requestID)
		return
	}
	order := strings.ToLower(r.URL.Query().Get("order"))
	if order == "" {
		order = "desc"
	}
	if order != "asc" && order != "desc" {
		s.fail(w, http.StatusBadRequest, CodeInvalidInput, "Invalid hardware sample sort order.", requestID)
		return
	}
	pager, ok := store.(hardwarePagedSampleReader)
	if !ok {
		s.fail(w, http.StatusServiceUnavailable, CodeWorkerUnavail,
			"Hardware sample history is temporarily unavailable.", requestID)
		return
	}
	samples, total, err := pager.HardwareResourceSamplesPage(
		r.Context(), from, to, page, perPage, sortBy, order == "desc",
	)
	if err != nil {
		s.fail(w, http.StatusServiceUnavailable, CodeWorkerUnavail,
			"Hardware sample history is temporarily unavailable.", requestID)
		return
	}
	points := make([]hardwarePoint, 0, len(samples))
	for _, sample := range samples {
		points = append(points, hardwarePoint{
			At: sample.SampledAt, CPUPercent: sample.CPUPercent,
			MemoryUsedBytes: sample.MemoryUsedBytes, MemoryTotalBytes: sample.MemoryTotalBytes,
			DiskUsedBytes: sample.DiskUsedBytes, DiskTotalBytes: sample.DiskTotalBytes,
			NetworkRXBytesPerSecond: sample.NetworkRXBytesPerSecond,
			NetworkTXBytesPerSecond: sample.NetworkTXBytesPerSecond,
		})
	}
	totalPages := 0
	if total > 0 {
		totalPages = (total + perPage - 1) / perPage
	}
	writeJSON(w, http.StatusOK, envelope{
		Data: map[string]any{"samples": hardwareSamplesResponse{
			Samples: points, Page: page, PerPage: perPage, Total: total, TotalPages: totalPages,
		}},
		Meta: metaFor(requestID, s.cfg.Now().UTC()),
	})
}

func positiveQueryInt(r *http.Request, key string, fallback, max int) (int, error) {
	raw := r.URL.Query().Get(key)
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < 1 || value > max {
		return 0, fmt.Errorf("invalid %s", key)
	}
	return value, nil
}

func hardwareTimeRange(r *http.Request, now time.Time) (time.Time, time.Time, string, bool) {
	query := r.URL.Query()
	fromRaw, toRaw := query.Get("from"), query.Get("to")
	if fromRaw != "" || toRaw != "" {
		if fromRaw == "" || toRaw == "" || query.Get("range") != "" {
			return time.Time{}, time.Time{}, "", false
		}
		from, fromErr := time.Parse(time.RFC3339Nano, fromRaw)
		to, toErr := time.Parse(time.RFC3339Nano, toRaw)
		if fromErr != nil || toErr != nil || from.After(to) || to.After(now.Add(time.Minute)) ||
			to.Sub(from) > 30*24*time.Hour {
			return time.Time{}, time.Time{}, "", false
		}
		return from.UTC(), to.UTC(), "custom", true
	}
	rangeName := query.Get("range")
	if rangeName == "" {
		rangeName = "24h"
	}
	durations := map[string]time.Duration{
		"1h": time.Hour, "6h": 6 * time.Hour, "12h": 12 * time.Hour,
		"24h": 24 * time.Hour, "7d": 7 * 24 * time.Hour, "30d": 30 * 24 * time.Hour,
	}
	duration, ok := durations[rangeName]
	if !ok {
		return time.Time{}, time.Time{}, "", false
	}
	return now.Add(-duration), now, rangeName, true
}

func summarizeHardwareSamples(from, to time.Time, samples []channelstore.HardwareResourceSample) hardwareSummaryResponse {
	cpuValues := make([]float64, 0, len(samples))
	memoryValues := make([]float64, 0, len(samples))
	diskValues := make([]float64, 0, len(samples))
	networkRXValues := make([]float64, 0, len(samples))
	networkTXValues := make([]float64, 0, len(samples))
	for _, sample := range samples {
		if sample.CPUPercent != nil {
			cpuValues = append(cpuValues, *sample.CPUPercent)
		}
		if sample.MemoryUsedBytes != nil {
			memoryValues = append(memoryValues, float64(*sample.MemoryUsedBytes))
		}
		if sample.DiskUsedBytes != nil {
			diskValues = append(diskValues, float64(*sample.DiskUsedBytes))
		}
		if sample.NetworkRXBytesPerSecond != nil {
			networkRXValues = append(networkRXValues, *sample.NetworkRXBytesPerSecond)
		}
		if sample.NetworkTXBytesPerSecond != nil {
			networkTXValues = append(networkTXValues, *sample.NetworkTXBytesPerSecond)
		}
	}
	return hardwareSummaryResponse{
		From: from, To: to, CPU: summarizeHardwareMetric(cpuValues),
		Memory: summarizeHardwareMetric(memoryValues), Disk: summarizeHardwareMetric(diskValues),
		NetworkRX: summarizeHardwareMetric(networkRXValues),
		NetworkTX: summarizeHardwareMetric(networkTXValues),
	}
}

func summarizeHardwareMetric(values []float64) hardwareMetricSummary {
	if len(values) == 0 {
		return hardwareMetricSummary{}
	}
	minimum, maximum, sum := values[0], values[0], 0.0
	for _, value := range values {
		if value < minimum {
			minimum = value
		}
		if value > maximum {
			maximum = value
		}
		sum += value
	}
	average, latest := sum/float64(len(values)), values[len(values)-1]
	return hardwareMetricSummary{
		Minimum: &minimum, Average: &average, Maximum: &maximum, Latest: &latest,
	}
}

type hardwareBucket struct {
	count          int
	cpuSum         float64
	cpuCount       int
	memoryUsed     float64
	memoryTotal    float64
	memoryCount    int
	diskUsed       float64
	diskTotal      float64
	diskCount      int
	networkRX      float64
	networkRXCount int
	networkTX      float64
	networkTXCount int
}

func aggregateHardwareSamples(window string, from, to time.Time, samples []channelstore.HardwareResourceSample) hardwareStatsResponse {
	const maxPoints = 120
	duration := to.Sub(from)
	bucketWidth := duration / maxPoints
	if bucketWidth < time.Minute {
		bucketWidth = time.Minute
	}
	buckets := make(map[int]*hardwareBucket)
	for _, sample := range samples {
		index := int(sample.SampledAt.Sub(from) / bucketWidth)
		if index < 0 {
			continue
		}
		bucket := buckets[index]
		if bucket == nil {
			bucket = &hardwareBucket{}
			buckets[index] = bucket
		}
		bucket.count++
		if sample.CPUPercent != nil {
			bucket.cpuSum += *sample.CPUPercent
			bucket.cpuCount++
		}
		if sample.MemoryUsedBytes != nil && sample.MemoryTotalBytes != nil {
			bucket.memoryUsed += float64(*sample.MemoryUsedBytes)
			bucket.memoryTotal += float64(*sample.MemoryTotalBytes)
			bucket.memoryCount++
		}
		if sample.DiskUsedBytes != nil && sample.DiskTotalBytes != nil {
			bucket.diskUsed += float64(*sample.DiskUsedBytes)
			bucket.diskTotal += float64(*sample.DiskTotalBytes)
			bucket.diskCount++
		}
		if sample.NetworkRXBytesPerSecond != nil {
			bucket.networkRX += *sample.NetworkRXBytesPerSecond
			bucket.networkRXCount++
		}
		if sample.NetworkTXBytesPerSecond != nil {
			bucket.networkTX += *sample.NetworkTXBytesPerSecond
			bucket.networkTXCount++
		}
	}
	indices := make([]int, 0, len(buckets))
	for index := range buckets {
		indices = append(indices, index)
	}
	sortInts(indices)
	answer := hardwareStatsResponse{
		Range: window, Series: make([]hardwarePoint, 0, len(indices)),
	}
	for _, index := range indices {
		bucket := buckets[index]
		at := from.Add(time.Duration(index)*bucketWidth + bucketWidth/2)
		if at.After(to) {
			at = to
		}
		point := hardwarePoint{At: at}
		if bucket.cpuCount > 0 {
			cpu := bucket.cpuSum / float64(bucket.cpuCount)
			point.CPUPercent = &cpu
		}
		if bucket.memoryCount > 0 {
			used := int64(math.Round(bucket.memoryUsed / float64(bucket.memoryCount)))
			total := int64(math.Round(bucket.memoryTotal / float64(bucket.memoryCount)))
			point.MemoryUsedBytes, point.MemoryTotalBytes = &used, &total
		}
		if bucket.diskCount > 0 {
			used := int64(math.Round(bucket.diskUsed / float64(bucket.diskCount)))
			total := int64(math.Round(bucket.diskTotal / float64(bucket.diskCount)))
			point.DiskUsedBytes, point.DiskTotalBytes = &used, &total
		}
		if bucket.networkRXCount > 0 {
			rate := bucket.networkRX / float64(bucket.networkRXCount)
			point.NetworkRXBytesPerSecond = &rate
		}
		if bucket.networkTXCount > 0 {
			rate := bucket.networkTX / float64(bucket.networkTXCount)
			point.NetworkTXBytesPerSecond = &rate
		}
		answer.Series = append(answer.Series, point)
	}
	if len(samples) > 0 {
		latest := samples[len(samples)-1]
		at := latest.SampledAt
		answer.SampledAt = &at
		point := hardwarePoint{
			At: at, CPUPercent: latest.CPUPercent,
			MemoryUsedBytes: latest.MemoryUsedBytes, MemoryTotalBytes: latest.MemoryTotalBytes,
			DiskUsedBytes: latest.DiskUsedBytes, DiskTotalBytes: latest.DiskTotalBytes,
			NetworkRXBytesPerSecond: latest.NetworkRXBytesPerSecond,
			NetworkTXBytesPerSecond: latest.NetworkTXBytesPerSecond,
		}
		answer.Current = &point
	}
	return answer
}

func sortInts(values []int) {
	for i := 1; i < len(values); i++ {
		for j := i; j > 0 && values[j] < values[j-1]; j-- {
			values[j], values[j-1] = values[j-1], values[j]
		}
	}
}
