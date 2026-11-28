package gateway_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/mirza/telesync/internal/channelstore"
)

func TestOperationalStatisticsIncludeAccountScopedHistory(t *testing.T) {
	env, _, _ := newOperationalStatsEnv(t)
	now := time.Now().UTC().Add(time.Hour)
	cfg := env.handlerConfig()
	cfg.Now = func() time.Time { return now }
	env.useConfig(cfg)
	accountID := env.sessionAccount(t, env.defaults, "official", channelstore.NetworkTelegram, &fakeWorker{})

	op, _, err := env.store.BeginSendOperation(context.Background(), channelstore.SendOperation{
		UserID: env.defaults.user.ID, AccountID: accountID,
		ClientKey: "official", DestinationChannelID: "5001",
		RequestFingerprint: "operational-stats-detail-fingerprint",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := env.store.FinishSendOperation(context.Background(), op.ID,
		channelstore.SendFailed, 0, "sending_message", "telegram_send_failed", "private failure text"); err != nil {
		t.Fatal(err)
	}
	latency := int64(37)
	if err := env.store.RecordConnectionTelemetrySample(context.Background(), channelstore.ConnectionTelemetrySample{
		AccountID: accountID, SampledAt: now.Add(-time.Hour),
		State: channelstore.TelemetryStateConnected, LatencyMS: &latency,
	}); err != nil {
		t.Fatal(err)
	}

	resp := env.send(t, env.defaults.token, http.MethodGet, statsPermissionsPath+"?range=24h", "")
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("stats status=%d body=%s", resp.StatusCode, raw)
	}

	var payload struct {
		Data struct {
			Telemetry struct {
				Connections []json.RawMessage `json:"connections"`
			} `json:"telemetry"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Data.Telemetry.Connections) != 1 {
		t.Fatalf("got %d scoped connection(s), want one: %s", len(payload.Data.Telemetry.Connections), raw)
	}
	var connection map[string]json.RawMessage
	if err := json.Unmarshal(payload.Data.Telemetry.Connections[0], &connection); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{
		"response_series", "message_activity_series", "error_history",
		"availability_percent", "monitoring_samples",
		"monitoring_coverage_seconds", "sends",
	} {
		if _, ok := connection[field]; !ok {
			t.Errorf("account statistics omit %q: %s", field, payload.Data.Telemetry.Connections[0])
		}
	}
	var sends struct {
		Sent         *int64 `json:"sent"`
		Failed       *int64 `json:"failed"`
		Unknown      *int64 `json:"unknown"`
		Pending      *int64 `json:"pending"`
		ChannelCount *int64 `json:"channel_count"`
	}
	if err := json.Unmarshal(connection["sends"], &sends); err != nil {
		t.Fatalf("decode sends: %v", err)
	}
	if sends.Failed == nil || *sends.Failed != 1 {
		t.Errorf("failed send count = %v, want 1", sends.Failed)
	}
	if sends.Sent == nil || sends.Unknown == nil || sends.Pending == nil {
		t.Errorf("send outcomes must distinguish observed zero from missing: %+v", sends)
	}
	var responseSeries []map[string]any
	if err := json.Unmarshal(connection["response_series"], &responseSeries); err != nil {
		t.Fatalf("decode response series: %v", err)
	}
	if len(responseSeries) != 0 {
		t.Errorf("worker Health RPC latency must not be presented as Telegram RTT: %v", responseSeries)
	}
	var errorHistory []struct {
		Category    string `json:"category"`
		Description string `json:"description"`
	}
	if err := json.Unmarshal(connection["error_history"], &errorHistory); err != nil {
		t.Fatalf("decode error history: %v", err)
	}
	if len(errorHistory) != 1 || errorHistory[0].Category != "send_failed" {
		t.Errorf("error history = %+v, want one safe send failure", errorHistory)
	}
	if strings.Contains(errorHistory[0].Description, "private failure text") {
		t.Fatal("error history exposed the private send failure description")
	}
	var activity []map[string]any
	if err := json.Unmarshal(connection["message_activity_series"], &activity); err != nil {
		t.Fatalf("decode send activity: %v", err)
	}
	if len(activity) == 0 {
		t.Error("message activity omits the failed send in the selected range")
	}
	var monitoring struct {
		Samples  int64 `json:"monitoring_samples"`
		Coverage int64 `json:"monitoring_coverage_seconds"`
	}
	if err := json.Unmarshal(payload.Data.Telemetry.Connections[0], &monitoring); err != nil {
		t.Fatalf("decode monitoring coverage: %v", err)
	}
	if monitoring.Samples != 1 || monitoring.Coverage <= 0 {
		t.Errorf("monitoring coverage = %+v, want a sample and positive known duration", monitoring)
	}
	for _, private := range []string{"private failure text", accountID} {
		if strings.Contains(string(payload.Data.Telemetry.Connections[0]), private) {
			t.Errorf("statistics exposed private or internal value %q", private)
		}
	}
}
