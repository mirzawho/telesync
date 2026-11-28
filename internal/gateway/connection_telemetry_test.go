package gateway_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/mirza/telesync/internal/channelstore"
)

const connectionTelemetryPath = "/api/v1/local/stats/telemetry"

func TestConnectionTelemetryStatsIsAvailableToAuthenticatedUser(t *testing.T) {
	env := newAccountEnv(t, registry{})
	reader := env.account(t, "telemetry-reader", channelstore.PermissionChannelsView)

	resp := env.send(t, reader.token, http.MethodGet, connectionTelemetryPath+"?range=1h", "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET telemetry status = %d, want 200: %s", resp.StatusCode, bodyOf(resp))
	}
}

func TestConnectionTelemetryStatsRejectsUnsupportedRange(t *testing.T) {
	env := newAccountEnv(t, registry{})

	resp := env.send(t, env.defaults.token, http.MethodGet, connectionTelemetryPath+"?range=2h", "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("GET unsupported range status = %d, want 400: %s", resp.StatusCode, bodyOf(resp))
	}
	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode invalid-range response: %v", err)
	}
	if body.Error.Code != "invalid_input" {
		t.Fatalf("error code = %q, want invalid_input", body.Error.Code)
	}
}

func TestConnectionTelemetryStatsRejectsRepeatedRange(t *testing.T) {
	env := newAccountEnv(t, registry{})
	resp := env.send(t, env.defaults.token, http.MethodGet,
		connectionTelemetryPath+"?range=1h&range=6h", "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("GET repeated range status = %d, want 400: %s", resp.StatusCode, bodyOf(resp))
	}
}

func TestConnectionTelemetryEmptyRangesAreUnknownNotZero(t *testing.T) {
	env := newAccountEnv(t, registry{})
	viewer := env.account(t, "telemetry-viewer")

	for _, window := range []string{"1h", "6h", "24h", "7d", "30d"} {
		t.Run(window, func(t *testing.T) {
			resp := env.send(t, viewer.token, http.MethodGet,
				connectionTelemetryPath+"?range="+window, "")
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("GET telemetry status = %d, want 200: %s", resp.StatusCode, bodyOf(resp))
			}

			var answer struct {
				Data struct {
					Telemetry struct {
						Range   string `json:"range"`
						Summary struct {
							UptimePercent *float64 `json:"uptime_percent"`
							MeanLatencyMS *float64 `json:"mean_latency_ms"`
							P95LatencyMS  *float64 `json:"p95_latency_ms"`
							IncidentCount int      `json:"incident_count"`
							ErrorCount    int      `json:"error_count"`
						} `json:"summary"`
						Series    []json.RawMessage `json:"series"`
						Incidents []json.RawMessage `json:"incidents"`
						Errors    []json.RawMessage `json:"errors"`
					} `json:"telemetry"`
				} `json:"data"`
			}
			raw := bodyOf(resp)
			if err := json.Unmarshal([]byte(raw), &answer); err != nil {
				t.Fatalf("decode telemetry response: %v", err)
			}
			got := answer.Data.Telemetry
			if got.Range != window {
				t.Errorf("range = %q, want %q", got.Range, window)
			}
			if got.Summary.UptimePercent != nil || got.Summary.MeanLatencyMS != nil ||
				got.Summary.P95LatencyMS != nil {
				t.Errorf("metrics without observations must be unknown, got %+v", got.Summary)
			}
			if got.Summary.IncidentCount != 0 || got.Summary.ErrorCount != 0 ||
				len(got.Series) != 0 || len(got.Incidents) != 0 || len(got.Errors) != 0 {
				t.Errorf("empty history reported invented data: %+v", got)
			}
			for _, privateField := range []string{
				`"account_id"`, `"owner_user_id"`, `"server_key"`, `"endpoint"`, `"last_error"`,
			} {
				if strings.Contains(raw, privateField) {
					t.Errorf("anonymous telemetry response includes %s: %s", privateField, raw)
				}
			}
		})
	}
}

func TestConnectionTelemetryDefaultsTo24Hours(t *testing.T) {
	env := newAccountEnv(t, registry{})
	viewer := env.account(t, "telemetry-default-range")

	resp := env.send(t, viewer.token, http.MethodGet, connectionTelemetryPath, "")
	defer resp.Body.Close()
	var answer struct {
		Data struct {
			Telemetry struct {
				Range string `json:"range"`
			} `json:"telemetry"`
		} `json:"data"`
	}
	raw := bodyOf(resp)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET telemetry default range status = %d, want 200: %s", resp.StatusCode, raw)
	}
	if err := json.Unmarshal([]byte(raw), &answer); err != nil {
		t.Fatal(err)
	}
	if answer.Data.Telemetry.Range != "24h" {
		t.Fatalf("default range = %q, want 24h", answer.Data.Telemetry.Range)
	}
}

func TestConnectionTelemetryDoesNotAggregateSamplesOutsideCallerScope(t *testing.T) {
	env := newAccountEnv(t, registry{})
	viewer := env.account(t, "telemetry-aggregate-reader")
	now := time.Date(2026, 10, 24, 12, 0, 0, 0, time.UTC)
	for _, sample := range []channelstore.ConnectionTelemetrySample{
		{AccountID: "opaque-private-account", SampledAt: now.Add(-90 * time.Second), State: channelstore.TelemetryStateConnected, LatencyMS: int64Pointer(20)},
		{AccountID: "opaque-private-account", SampledAt: now.Add(-60 * time.Second), State: channelstore.TelemetryStateDisconnected, LatencyMS: int64Pointer(40)},
		{AccountID: "opaque-private-account", SampledAt: now.Add(-30 * time.Second), State: channelstore.TelemetryStateConnected, LatencyMS: int64Pointer(60)},
		{AccountID: "opaque-private-account", SampledAt: now, State: channelstore.TelemetryStateUnknown, ErrorCode: channelstore.TelemetryErrorHealthTimeout},
	} {
		if err := env.store.RecordConnectionTelemetrySample(t.Context(), sample); err != nil {
			t.Fatalf("record telemetry fixture: %v", err)
		}
	}

	resp := env.send(t, viewer.token, http.MethodGet, connectionTelemetryPath+"?range=1h", "")
	defer resp.Body.Close()
	raw := bodyOf(resp)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET telemetry status = %d, want 200: %s", resp.StatusCode, raw)
	}
	var answer struct {
		Data struct {
			Telemetry struct {
				Summary struct {
					UptimePercent *float64 `json:"uptime_percent"`
					MeanLatencyMS *float64 `json:"mean_latency_ms"`
					P95LatencyMS  *float64 `json:"p95_latency_ms"`
					IncidentCount int      `json:"incident_count"`
					ErrorCount    int      `json:"error_count"`
				} `json:"summary"`
				Incidents []struct {
					Count           int `json:"count"`
					ResolvedCount   int `json:"resolved_count"`
					UnresolvedCount int `json:"unresolved_count"`
				} `json:"incidents"`
				Errors []struct {
					Code  string `json:"code"`
					Count int    `json:"count"`
				} `json:"errors"`
			} `json:"telemetry"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(raw), &answer); err != nil {
		t.Fatalf("decode telemetry response: %v", err)
	}
	summary := answer.Data.Telemetry.Summary
	if summary.UptimePercent != nil || summary.MeanLatencyMS != nil ||
		summary.P95LatencyMS != nil {
		t.Errorf("out-of-scope samples influenced statistics: %+v", summary)
	}
	if summary.IncidentCount != 0 || summary.ErrorCount != 0 {
		t.Errorf("out-of-scope incidents/errors = %d/%d, want zero",
			summary.IncidentCount, summary.ErrorCount)
	}
	if len(answer.Data.Telemetry.Incidents) != 0 {
		t.Errorf("out-of-scope incidents leaked: %+v", answer.Data.Telemetry.Incidents)
	}
	if len(answer.Data.Telemetry.Errors) != 0 {
		t.Errorf("out-of-scope errors leaked: %+v", answer.Data.Telemetry.Errors)
	}
	for _, private := range []string{
		"opaque-private-account", `"account_id"`, `"owner_user_id"`, `"server_key"`,
		`"endpoint"`, `"username"`, `"phone_number"`, `"last_error"`,
	} {
		if strings.Contains(raw, private) {
			t.Errorf("telemetry response leaked %q: %s", private, raw)
		}
	}
}

func int64Pointer(value int64) *int64 { return &value }
