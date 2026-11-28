package telemetry

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"

	"github.com/mirza/telesync/internal/channelstore"
)

// OperationalConnection is the curated per-account shape used by Statistics.
// It exposes the safe remote display identity, masked phone, and configured
// server display name needed to recognize an account. Opaque ownership, server
// keys/configuration, session, and free-text error fields remain private.
type OperationalConnection struct {
	ConnectionID           string                     `json:"connection_id"`
	Label                  string                     `json:"label"`
	DisplayName            string                     `json:"display_name"`
	TelegramUserID         int64                      `json:"telegram_user_id,omitempty"`
	FirstName              string                     `json:"first_name,omitempty"`
	LastName               string                     `json:"last_name,omitempty"`
	ProfileUpdatedAt       *string                    `json:"profile_updated_at,omitempty"`
	ServerName             string                     `json:"server_name,omitempty"`
	Username               string                     `json:"username,omitempty"`
	PhoneMasked            string                     `json:"phone_masked,omitempty"`
	CreatedAt              *string                    `json:"created_at,omitempty"`
	LiveStatus             string                     `json:"live_status"`
	MonitoringStatus       string                     `json:"monitoring_status"`
	HistoryStatus          string                     `json:"history_status"`
	QualityStatus          string                     `json:"quality_status"`
	LatencyMS              *int64                     `json:"latency_ms"`
	LastSampleAt           *string                    `json:"last_sample_at"`
	DisconnectedSince      *string                    `json:"disconnected_since,omitempty"`
	DisconnectedForSeconds *int64                     `json:"disconnected_for_seconds,omitempty"`
	OutageCount            int                        `json:"outage_count"`
	TotalDowntimeSeconds   int64                      `json:"total_downtime_seconds"`
	LastOutage             *OperationalIncident       `json:"last_outage"`
	Series                 []SeriesPoint              `json:"series"`
	Incidents              []OperationalIncident      `json:"incidents"`
	Errors                 []ErrorBucket              `json:"errors"`
	Activity               []OperationalActivity      `json:"activity"`
	ResponseSeries         []OperationalResponsePoint `json:"response_series"`
	AvailabilityPercent    *float64                   `json:"availability_percent"`
	MonitoringSamples      *int64                     `json:"monitoring_samples"`
	MonitoringCoverageSecs *int64                     `json:"monitoring_coverage_seconds"`
	Sends                  *OperationalSends          `json:"sends"`
	MessageActivitySeries  []OperationalSendActivity  `json:"message_activity_series"`
	ErrorHistory           []OperationalError         `json:"error_history"`
}

// Response latency remains null until workers measure an actual Telegram RPC
// round trip. Internal Health RPC duration is not a Telegram response time.
type OperationalResponsePoint struct {
	At        string `json:"at"`
	LatencyMS *int64 `json:"latency_ms"`
	Connected *bool  `json:"connected"`
}

type OperationalSends struct {
	Sent         *int64 `json:"sent"`
	Failed       *int64 `json:"failed"`
	Unknown      *int64 `json:"unknown"`
	Pending      *int64 `json:"pending"`
	ChannelCount *int64 `json:"channel_count"`
}

type OperationalSendActivity struct {
	At     string `json:"at"`
	Sent   int64  `json:"sent"`
	Failed int64  `json:"failed"`
}

type OperationalError struct {
	At          string `json:"at"`
	Category    string `json:"category"`
	Description string `json:"description"`
	Count       int    `json:"count"`
	Status      string `json:"status"`
}

type OperationalIncident struct {
	StartedAt       string  `json:"started_at"`
	RecoveredAt     *string `json:"recovered_at"`
	DurationSeconds int64   `json:"duration_seconds"`
}

type OperationalActivity struct {
	Type      string `json:"type"`
	At        string `json:"at"`
	FromState string `json:"from_state,omitempty"`
	ToState   string `json:"to_state,omitempty"`
	ErrorCode string `json:"error_code,omitempty"`
}

// OperationalDashboard combines the existing fleet history with live
// per-account states. The status callback is supplied by the daemon and uses
// its existing worker-health contract; latency remains only a worker RPC
// response metric and is not used to derive the quality label.
func OperationalDashboard(
	accounts []channelstore.Account,
	samples []channelstore.ConnectionTelemetrySample,
	from, to time.Time,
	rangeName string,
	liveStatus func(channelstore.Account) string,
) Dashboard {
	result := Aggregate(samples, from, to, rangeName)
	result.Connections = make([]OperationalConnection, 0, len(accounts))

	byAccount := make(map[string][]channelstore.ConnectionTelemetrySample, len(accounts))
	for _, sample := range samples {
		byAccount[sample.AccountID] = append(byAccount[sample.AccountID], sample)
	}
	for _, account := range accounts {
		status := account.Status
		if liveStatus != nil {
			if current := liveStatus(account); current != "" {
				status = current
			}
		}
		row := operationalConnection(account, status,
			byAccount[account.ID], from, to, rangeName)
		result.Connections = append(result.Connections, row)
	}
	result.OverallStatus = overallStatus(result.Connections)
	return result
}

func operationalConnection(
	account channelstore.Account,
	liveStatus string,
	samples []channelstore.ConnectionTelemetrySample,
	from, to time.Time,
	rangeName string,
) OperationalConnection {
	row := OperationalConnection{
		ConnectionID:          safeConnectionID(account.ID),
		Label:                 accountDisplayName(account),
		DisplayName:           accountDisplayName(account),
		TelegramUserID:        account.RemoteUserID,
		FirstName:             account.RemoteFirstName,
		LastName:              account.RemoteLastName,
		Username:              strings.TrimPrefix(strings.TrimSpace(account.RemoteUsername), "@"),
		PhoneMasked:           account.PhoneNumberMasked,
		LiveStatus:            liveStatus,
		MonitoringStatus:      "unavailable",
		HistoryStatus:         "insufficient_history",
		QualityStatus:         "unavailable",
		Series:                []SeriesPoint{},
		Incidents:             []OperationalIncident{},
		Errors:                []ErrorBucket{},
		Activity:              []OperationalActivity{},
		ResponseSeries:        []OperationalResponsePoint{},
		MessageActivitySeries: []OperationalSendActivity{},
		ErrorHistory:          []OperationalError{},
	}
	if !account.ProfileUpdatedAt.IsZero() {
		updatedAt := account.ProfileUpdatedAt.UTC().Format(time.RFC3339)
		row.ProfileUpdatedAt = &updatedAt
	}
	if !account.CreatedAt.IsZero() {
		createdAt := account.CreatedAt.UTC().Format(time.RFC3339)
		row.CreatedAt = &createdAt
	}
	if liveStatus == channelstore.AccountStatusDisconnected &&
		account.LastDisconnectedAt.After(time.Time{}) {
		value := account.LastDisconnectedAt.UTC().Format(time.RFC3339)
		row.DisconnectedSince = &value
		duration := int64(to.Sub(account.LastDisconnectedAt).Seconds())
		if duration < 0 {
			duration = 0
		}
		row.DisconnectedForSeconds = &duration
	}
	if len(samples) == 0 {
		return row
	}

	sortSamples(samples)
	last := samples[len(samples)-1]
	lastAt := last.SampledAt.UTC().Format(time.RFC3339)
	row.LastSampleAt = &lastAt
	if last.LatencyMS != nil && *last.LatencyMS >= 0 {
		value := *last.LatencyMS
		row.LatencyMS = &value
	}
	if to.Sub(last.SampledAt) <= 2*DefaultInterval && !last.SampledAt.After(to) {
		row.MonitoringStatus = "fresh"
	} else {
		row.MonitoringStatus = "stale"
	}

	inRange := make([]channelstore.ConnectionTelemetrySample, 0, len(samples))
	for _, sample := range samples {
		if !sample.SampledAt.Before(from) && !sample.SampledAt.After(to) {
			inRange = append(inRange, sample)
		}
	}
	if len(inRange) > 0 {
		row.HistoryStatus = "available"
	}
	history := Aggregate(samples, from, to, rangeName)
	row.Series = history.Series
	row.Errors = history.Errors
	row.Incidents, row.Activity, row.OutageCount, row.TotalDowntimeSeconds =
		connectionActivity(samples, from, to)
	if len(row.Incidents) > 0 {
		row.LastOutage = &row.Incidents[len(row.Incidents)-1]
	}
	switch {
	case liveStatus == channelstore.AccountStatusConnected &&
		row.MonitoringStatus == "fresh" &&
		len(row.Incidents) == 0 && len(row.Errors) == 0:
		row.QualityStatus = "good"
	case liveStatus != channelstore.AccountStatusConnected ||
		len(row.Incidents) > 0 || len(row.Errors) > 0:
		row.QualityStatus = "unstable"
	}
	return row
}

func accountDisplayName(account channelstore.Account) string {
	if name := strings.TrimSpace(account.RemoteDisplayName); name != "" {
		return name
	}
	if username := strings.TrimSpace(account.RemoteUsername); username != "" {
		return "@" + strings.TrimPrefix(username, "@")
	}
	return "Connection: " + safeConnectionID(account.ID)
}

// safeConnectionID is a stable pseudonym used only to keep connection rows
// distinct across responses. It never returns the database account id itself.
func safeConnectionID(accountID string) string {
	digest := sha256.Sum256([]byte(accountID))
	return "connection-" + hex.EncodeToString(digest[:16])
}

func connectionActivity(
	samples []channelstore.ConnectionTelemetrySample,
	from, to time.Time,
) ([]OperationalIncident, []OperationalActivity, int, int64) {
	incidents := make([]OperationalIncident, 0)
	activity := make([]OperationalActivity, 0)
	var active *OperationalIncident
	var activeStart time.Time
	for index, sample := range samples {
		inRange := !sample.SampledAt.Before(from) && !sample.SampledAt.After(to)
		if index > 0 {
			previous := samples[index-1]
			if previous.State != sample.State && inRange {
				activity = append(activity, OperationalActivity{
					Type: "state_transition", At: sample.SampledAt.UTC().Format(time.RFC3339),
					FromState: previous.State, ToState: sample.State,
				})
				if previous.State == channelstore.TelemetryStateConnected &&
					knownState(sample.State) && sample.State != channelstore.TelemetryStateConnected {
					started := sample.SampledAt.UTC().Format(time.RFC3339)
					active = &OperationalIncident{StartedAt: started}
					activeStart = sample.SampledAt
				}
				if active != nil && sample.State == channelstore.TelemetryStateConnected {
					recovered := sample.SampledAt.UTC().Format(time.RFC3339)
					active.RecoveredAt = &recovered
					active.DurationSeconds = int64(sample.SampledAt.Sub(activeStart).Seconds())
					incidents = append(incidents, *active)
					active = nil
				}
			}
		}
		if inRange && sample.ErrorCode != "" {
			activity = append(activity, OperationalActivity{
				Type: "error", At: sample.SampledAt.UTC().Format(time.RFC3339),
				ErrorCode: sample.ErrorCode,
			})
		}
	}
	var downtime int64
	for index := range incidents {
		downtime += incidents[index].DurationSeconds
	}
	if active != nil {
		active.DurationSeconds = int64(to.Sub(activeStart).Seconds())
		incidents = append(incidents, *active)
		downtime += active.DurationSeconds
	}
	if len(activity) > 20 {
		activity = activity[len(activity)-20:]
	}
	return incidents, activity, len(incidents), downtime
}

func overallStatus(connections []OperationalConnection) string {
	if len(connections) == 0 {
		return "no_connections"
	}
	activeConnections := make([]OperationalConnection, 0, len(connections))
	for _, connection := range connections {
		if connection.LiveStatus != channelstore.AccountStatusDisabled {
			activeConnections = append(activeConnections, connection)
		}
	}
	if len(activeConnections) == 0 {
		return "no_active_connections"
	}
	connected := 0
	unavailable := 0
	authenticationRequired := 0
	for _, connection := range activeConnections {
		switch connection.LiveStatus {
		case channelstore.AccountStatusConnected:
			connected++
		case channelstore.AccountStatusAuthenticationRequired:
			authenticationRequired++
		case "worker_unavailable", "unknown", "":
			unavailable++
		}
	}
	switch {
	case connected == len(activeConnections):
		return "healthy"
	case connected > 0:
		return "degraded"
	case unavailable == len(activeConnections):
		return "monitoring_unavailable"
	case authenticationRequired == len(activeConnections):
		return "authentication_required"
	}
	confirmedDown := 0
	for _, connection := range activeConnections {
		if connection.LiveStatus == channelstore.AccountStatusDisconnected {
			confirmedDown++
		}
	}
	if confirmedDown == len(activeConnections) {
		return "outage"
	}
	return "degraded"
}
