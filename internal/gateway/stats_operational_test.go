package gateway_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/mirza/telesync/internal/channelstore"
	"github.com/mirza/telesync/internal/gateway"
)

type operationalAccountStore struct {
	gateway.AccountStore
	ownerID *int64
}

func (s operationalAccountStore) ListOperationalAccounts(ctx context.Context) ([]channelstore.Account, error) {
	return s.ListByOwner(ctx, *s.ownerID)
}

func (s operationalAccountStore) ListOperationalAccountsForOwner(ctx context.Context, ownerID int64) ([]channelstore.Account, error) {
	return s.ListByOwner(ctx, ownerID)
}

type operationalStatsResponse struct {
	Data struct {
		Telemetry struct {
			OverallStatus string            `json:"overall_status"`
			Connections   []json.RawMessage `json:"connections"`
		} `json:"telemetry"`
	} `json:"data"`
}

type operationalConnection struct {
	ConnectionID     string            `json:"connection_id"`
	Label            string            `json:"label"`
	ServerName       string            `json:"server_name"`
	LiveStatus       string            `json:"live_status"`
	MonitoringStatus string            `json:"monitoring_status"`
	HistoryStatus    string            `json:"history_status"`
	QualityStatus    string            `json:"quality_status"`
	LatencyMS        *int64            `json:"latency_ms"`
	LastSampleAt     json.RawMessage   `json:"last_sample_at"`
	Series           []json.RawMessage `json:"series"`
	Incidents        []json.RawMessage `json:"incidents"`
	Errors           []struct {
		Code  string `json:"code"`
		Count int    `json:"count"`
	} `json:"errors"`
	Activity []struct {
		Type      string `json:"type"`
		FromState string `json:"from_state"`
		ToState   string `json:"to_state"`
		ErrorCode string `json:"error_code"`
	} `json:"activity"`
}

func newOperationalStatsEnv(t *testing.T) (*accountEnv, time.Time, map[string]string) {
	t.Helper()
	now := time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)
	var ownerID int64
	liveStatuses := map[string]string{}
	env := newAccountEnv(t, registry{}, func(cfg *gateway.Config) {
		cfg.Servers = []gateway.ServerInfo{{Key: "official", Name: "سرور رسمی", Enabled: true}}
		cfg.Accounts = operationalAccountStore{
			AccountStore: cfg.Accounts,
			ownerID:      &ownerID,
		}
		cfg.AccountStatus = func(_ context.Context, account channelstore.Account) string {
			if status := liveStatuses[account.ID]; status != "" {
				return status
			}
			return account.Status
		}
		cfg.Now = func() time.Time { return now }
	})
	ownerID = env.defaults.user.ID
	return env, now, liveStatuses
}

func operationalConnections(t *testing.T, body string) map[string]operationalConnection {
	t.Helper()
	var response operationalStatsResponse
	if err := json.Unmarshal([]byte(body), &response); err != nil {
		t.Fatalf("decode operational stats: %v\n%s", err, body)
	}
	if len(response.Data.Telemetry.Connections) == 0 {
		t.Fatalf("stats response has no per-connection data: %s", body)
	}
	out := make(map[string]operationalConnection, len(response.Data.Telemetry.Connections))
	for _, raw := range response.Data.Telemetry.Connections {
		var connection operationalConnection
		if err := json.Unmarshal(raw, &connection); err != nil {
			t.Fatalf("decode connection row: %v", err)
		}
		if connection.ConnectionID == "" {
			t.Fatalf("connection row has no safe connection_id: %s", raw)
		}
		if connection.Label == "" {
			t.Fatalf("connection row has no safe human-readable label: %s", raw)
		}
		out[connection.ConnectionID] = connection
	}
	return out
}

func TestOperationalStatsReturnsLiveConnectionWithoutHistory(t *testing.T) {
	env, _, liveStatuses := newOperationalStatsEnv(t)
	connectionID := env.sessionAccount(t, env.defaults, "official", channelstore.NetworkTelegram, &fakeWorker{})
	liveStatuses[connectionID] = channelstore.AccountStatusAuthenticationRequired

	resp := env.send(t, env.defaults.token, http.MethodGet, statsPermissionsPath+"?range=1h", "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET stats = %d: %s", resp.StatusCode, bodyOf(resp))
	}
	body := bodyOf(resp)
	rows := operationalConnections(t, body)
	connection := onlyOperationalConnection(t, rows)
	if strings.Contains(body, connectionID) {
		t.Fatal("response exposed the persisted account identifier")
	}
	if connection.LiveStatus != channelstore.AccountStatusAuthenticationRequired {
		t.Errorf("live status = %q, want authentication_required", connection.LiveStatus)
	}
	if connection.ServerName != "سرور رسمی" {
		t.Errorf("server_name = %q, want configured safe display name", connection.ServerName)
	}
	if strings.Contains(body, `"server_key"`) {
		t.Fatal("response exposed the configured server key")
	}
	var overall operationalStatsResponse
	if err := json.Unmarshal([]byte(body), &overall); err != nil {
		t.Fatal(err)
	}
	if overall.Data.Telemetry.OverallStatus != "authentication_required" {
		t.Errorf("overall status = %q, want authentication_required", overall.Data.Telemetry.OverallStatus)
	}
	if connection.MonitoringStatus != "unavailable" {
		t.Errorf("monitoring status = %q, want unavailable without a sample", connection.MonitoringStatus)
	}
	if connection.HistoryStatus != "insufficient_history" {
		t.Errorf("history status = %q, want insufficient_history", connection.HistoryStatus)
	}
	if string(connection.LastSampleAt) != "null" {
		t.Errorf("last_sample_at = %s, want null", connection.LastSampleAt)
	}
}

func TestOperationalStatsKeepsLiveHealthyStateWhenHistoryIsMissing(t *testing.T) {
	env, _, liveStatuses := newOperationalStatsEnv(t)
	connectionID := env.sessionAccount(t, env.defaults, "official", channelstore.NetworkTelegram, &fakeWorker{})
	liveStatuses[connectionID] = channelstore.AccountStatusConnected

	resp := env.send(t, env.defaults.token, http.MethodGet, statsPermissionsPath+"?range=1h", "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET stats = %d: %s", resp.StatusCode, bodyOf(resp))
	}
	body := bodyOf(resp)
	rows := operationalConnections(t, body)
	connection := onlyOperationalConnection(t, rows)
	var overall operationalStatsResponse
	if err := json.Unmarshal([]byte(body), &overall); err != nil {
		t.Fatal(err)
	}
	if overall.Data.Telemetry.OverallStatus != "healthy" {
		t.Errorf("overall status = %q, want healthy from the current live check",
			overall.Data.Telemetry.OverallStatus)
	}
	if connection.LiveStatus != channelstore.AccountStatusConnected ||
		connection.MonitoringStatus != "unavailable" ||
		connection.HistoryStatus != "insufficient_history" {
		t.Errorf("live status/history should remain independent: %+v", connection)
	}
}

func TestOperationalStatsDistinguishesStaleMonitoringFromNoHistory(t *testing.T) {
	env, now, liveStatuses := newOperationalStatsEnv(t)
	staleID := env.sessionAccount(t, env.defaults, "official", channelstore.NetworkTelegram, &fakeWorker{})
	noHistoryID := env.sessionAccount(t, env.defaults, "official", channelstore.NetworkTelegram, &fakeWorker{})
	liveStatuses[staleID] = channelstore.AccountStatusConnected
	liveStatuses[noHistoryID] = "worker_unavailable"

	if err := env.store.RecordConnectionTelemetrySample(t.Context(), channelstore.ConnectionTelemetrySample{
		AccountID: staleID,
		SampledAt: now.Add(-5 * time.Minute),
		State:     channelstore.TelemetryStateConnected,
		LatencyMS: int64Pointer(27),
	}); err != nil {
		t.Fatalf("record stale sample: %v", err)
	}

	resp := env.send(t, env.defaults.token, http.MethodGet, statsPermissionsPath+"?range=1h", "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET stats = %d: %s", resp.StatusCode, bodyOf(resp))
	}
	body := bodyOf(resp)
	rows := operationalConnections(t, body)
	stale := operationalConnectionWithStatus(t, rows, channelstore.AccountStatusConnected)
	if stale.MonitoringStatus != "stale" || stale.HistoryStatus != "available" {
		t.Errorf("stale connection monitoring/history = %q/%q, want stale/available",
			stale.MonitoringStatus, stale.HistoryStatus)
	}
	var overall operationalStatsResponse
	if err := json.Unmarshal([]byte(body), &overall); err != nil {
		t.Fatal(err)
	}
	if overall.Data.Telemetry.OverallStatus != "degraded" {
		t.Errorf("mixed connected/worker-unavailable status = %q, want degraded",
			overall.Data.Telemetry.OverallStatus)
	}
	missing := operationalConnectionWithStatus(t, rows, "worker_unavailable")
	if missing.LiveStatus != "worker_unavailable" ||
		missing.MonitoringStatus != "unavailable" ||
		missing.HistoryStatus != "insufficient_history" {
		t.Errorf("no-history connection = %+v, want live worker_unavailable and separate unavailable/insufficient history",
			missing)
	}
}

func TestOperationalStatsOverallDistinguishesCompleteOutageFromMonitoringFailure(t *testing.T) {
	t.Run("complete outage", func(t *testing.T) {
		env, now, liveStatuses := newOperationalStatsEnv(t)
		connectionIDs := []string{
			env.sessionAccount(t, env.defaults, "official", channelstore.NetworkTelegram, &fakeWorker{}),
			env.sessionAccount(t, env.defaults, "official", channelstore.NetworkTelegram, &fakeWorker{}),
		}
		for _, id := range connectionIDs {
			liveStatuses[id] = channelstore.AccountStatusDisconnected
			if err := env.store.RecordConnectionTelemetrySample(t.Context(), channelstore.ConnectionTelemetrySample{
				AccountID: id, SampledAt: now, State: channelstore.TelemetryStateDisconnected,
			}); err != nil {
				t.Fatal(err)
			}
		}
		resp := env.send(t, env.defaults.token, http.MethodGet, statsPermissionsPath+"?range=1h", "")
		defer resp.Body.Close()
		body := bodyOf(resp)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET stats = %d: %s", resp.StatusCode, body)
		}
		var answer operationalStatsResponse
		if err := json.Unmarshal([]byte(body), &answer); err != nil {
			t.Fatal(err)
		}
		if answer.Data.Telemetry.OverallStatus != "outage" {
			t.Errorf("overall status = %q, want outage", answer.Data.Telemetry.OverallStatus)
		}
	})

	t.Run("worker unavailable", func(t *testing.T) {
		env, _, liveStatuses := newOperationalStatsEnv(t)
		connectionID := env.sessionAccount(t, env.defaults, "official", channelstore.NetworkTelegram, &fakeWorker{})
		liveStatuses[connectionID] = "worker_unavailable"
		resp := env.send(t, env.defaults.token, http.MethodGet, statsPermissionsPath+"?range=1h", "")
		defer resp.Body.Close()
		body := bodyOf(resp)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET stats = %d: %s", resp.StatusCode, body)
		}
		var answer operationalStatsResponse
		if err := json.Unmarshal([]byte(body), &answer); err != nil {
			t.Fatal(err)
		}
		if answer.Data.Telemetry.OverallStatus != "monitoring_unavailable" {
			t.Errorf("overall status = %q, want monitoring_unavailable", answer.Data.Telemetry.OverallStatus)
		}
	})
}

func TestOperationalStatsKeepsPerConnectionTransitionsIncidentsLatencyAndErrors(t *testing.T) {
	env, now, liveStatuses := newOperationalStatsEnv(t)
	outageID := env.sessionAccount(t, env.defaults, "official", channelstore.NetworkTelegram, &fakeWorker{})
	healthyID := env.sessionAccount(t, env.defaults, "official", channelstore.NetworkTelegram, &fakeWorker{})
	liveStatuses[outageID] = channelstore.AccountStatusReconnecting
	liveStatuses[healthyID] = channelstore.AccountStatusConnected

	samples := []channelstore.ConnectionTelemetrySample{
		{AccountID: outageID, SampledAt: now.Add(-90 * time.Second), State: channelstore.TelemetryStateConnected, LatencyMS: int64Pointer(20)},
		{AccountID: outageID, SampledAt: now.Add(-60 * time.Second), State: channelstore.TelemetryStateDisconnected, LatencyMS: int64Pointer(40)},
		{AccountID: outageID, SampledAt: now.Add(-30 * time.Second), State: channelstore.TelemetryStateConnected, LatencyMS: int64Pointer(60)},
		{AccountID: outageID, SampledAt: now, State: channelstore.TelemetryStateUnknown, ErrorCode: channelstore.TelemetryErrorHealthTimeout},
		{AccountID: healthyID, SampledAt: now.Add(-60 * time.Second), State: channelstore.TelemetryStateConnected, LatencyMS: int64Pointer(90)},
		{AccountID: healthyID, SampledAt: now.Add(-30 * time.Second), State: channelstore.TelemetryStateConnected, LatencyMS: int64Pointer(100)},
	}
	for _, sample := range samples {
		if err := env.store.RecordConnectionTelemetrySample(t.Context(), sample); err != nil {
			t.Fatalf("record sample for %s: %v", sample.AccountID, err)
		}
	}

	resp := env.send(t, env.defaults.token, http.MethodGet, statsPermissionsPath+"?range=1h", "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET stats = %d: %s", resp.StatusCode, bodyOf(resp))
	}
	raw := bodyOf(resp)
	rows := operationalConnections(t, raw)
	var overall operationalStatsResponse
	if err := json.Unmarshal([]byte(raw), &overall); err != nil {
		t.Fatal(err)
	}
	if overall.Data.Telemetry.OverallStatus != "degraded" {
		t.Errorf("mixed connection states overall = %q, want degraded",
			overall.Data.Telemetry.OverallStatus)
	}
	outage := operationalConnectionWithStatus(t, rows, channelstore.AccountStatusReconnecting)
	if outage.LiveStatus != channelstore.AccountStatusReconnecting {
		t.Errorf("live status = %q, want reconnecting", outage.LiveStatus)
	}
	if len(outage.Series) == 0 || len(outage.Incidents) != 1 {
		t.Errorf("outage connection omitted its own latency series or incident history: %+v", outage)
	}
	if len(outage.Errors) != 1 ||
		outage.Errors[0].Code != channelstore.TelemetryErrorHealthTimeout ||
		outage.Errors[0].Count != 1 {
		t.Errorf("outage connection error history = %+v", outage.Errors)
	}
	if !hasActivity(outage.Activity, "state_transition", channelstore.TelemetryStateConnected, channelstore.TelemetryStateDisconnected) ||
		!hasActivity(outage.Activity, "state_transition", channelstore.TelemetryStateDisconnected, channelstore.TelemetryStateConnected) {
		t.Errorf("outage connection activity omitted disconnect/recovery transitions: %+v", outage.Activity)
	}

	healthy := operationalConnectionWithStatus(t, rows, channelstore.AccountStatusConnected)
	if len(healthy.Incidents) != 0 || len(healthy.Errors) != 0 {
		t.Errorf("healthy connection inherited another connection's outage/errors: %+v", healthy)
	}
	if outage.ConnectionID == healthy.ConnectionID || strings.Contains(raw, outageID) ||
		strings.Contains(raw, healthyID) {
		t.Errorf("response does not use distinct pseudonymous connection identifiers: %s", raw)
	}
	for _, private := range []string{
		`"owner_user_id"`, `"server_key"`, `"endpoint"`, `"remote_user_id"`,
		`"remote_username"`, `"username"`, `"phone_number"`, `"last_error"`,
		"raw Telegram failure",
	} {
		if strings.Contains(raw, private) {
			t.Errorf("per-connection response exposed %q: %s", private, raw)
		}
	}
}

func onlyOperationalConnection(t *testing.T, rows map[string]operationalConnection) operationalConnection {
	t.Helper()
	if len(rows) != 1 {
		t.Fatalf("got %d operational connections, want one", len(rows))
	}
	for _, row := range rows {
		return row
	}
	panic("unreachable")
}

func operationalConnectionWithStatus(t *testing.T, rows map[string]operationalConnection, status string) operationalConnection {
	t.Helper()
	for _, row := range rows {
		if row.LiveStatus == status {
			return row
		}
	}
	t.Fatalf("no operational connection has live status %q: %+v", status, rows)
	return operationalConnection{}
}

func hasActivity(activity []struct {
	Type      string `json:"type"`
	FromState string `json:"from_state"`
	ToState   string `json:"to_state"`
	ErrorCode string `json:"error_code"`
}, kind, from, to string) bool {
	for _, event := range activity {
		if event.Type == kind && event.FromState == from && event.ToState == to {
			return true
		}
	}
	return false
}
