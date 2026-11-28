package gateway_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/mirza/telesync/internal/channelstore"
)

func TestAccountStatisticsAreOwnerScopedAndValidateTimeRange(t *testing.T) {
	env := newAccountsEnv(t)
	base := "/api/v1/telegram/accounts/"

	for _, tc := range []struct {
		name   string
		who    identity
		path   string
		status int
	}{
		{
			name:   "owned account with seven day range",
			who:    env.a.identity,
			path:   base + env.a.account.ID + "/stats?range=7d",
			status: http.StatusOK,
		},
		{
			name:   "owned account with default range",
			who:    env.a.identity,
			path:   base + env.a.account.ID + "/stats",
			status: http.StatusOK,
		},
		{
			name:   "unsupported range",
			who:    env.a.identity,
			path:   base + env.a.account.ID + "/stats?range=all",
			status: http.StatusBadRequest,
		},
		{
			name:   "another user's account",
			who:    env.a.identity,
			path:   base + env.b.account.ID + "/stats?range=7d",
			status: http.StatusNotFound,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := env.statusOf(t, tc.who, http.MethodGet, tc.path, ""); got != tc.status {
				t.Fatalf("GET %s = %d, want %d", tc.path, got, tc.status)
			}
		})
	}
}

func TestAccountStatisticsAggregatePersistedDataForOneAccount(t *testing.T) {
	env := newAccountsEnv(t)
	// Give the real store clock room to persist the operation before the
	// handler's fixed range endpoint.
	now := time.Now().UTC().Add(time.Hour)
	cfg := env.handlerConfig()
	cfg.Now = func() time.Time { return now }
	env.useConfig(cfg)

	op, _, err := env.store.BeginSendOperation(context.Background(), channelstore.SendOperation{
		UserID: env.a.user.ID, AccountID: env.a.account.ID,
		ClientKey: "official", DestinationChannelID: "5001",
		RequestFingerprint: "stats-test-fingerprint",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := env.store.FinishSendOperation(context.Background(), op.ID,
		channelstore.SendSent, 42, "sent", "", ""); err != nil {
		t.Fatal(err)
	}
	latency := int64(12)
	if err := env.store.RecordConnectionTelemetrySample(context.Background(), channelstore.ConnectionTelemetrySample{
		AccountID: env.a.account.ID, SampledAt: now.Add(-time.Hour),
		State: channelstore.TelemetryStateConnected, LatencyMS: &latency,
	}); err != nil {
		t.Fatal(err)
	}
	// A sample for another account must not leak into this account's response.
	if err := env.store.RecordConnectionTelemetrySample(context.Background(), channelstore.ConnectionTelemetrySample{
		AccountID: env.b.account.ID, SampledAt: now.Add(-time.Hour),
		State: channelstore.TelemetryStateConnected,
	}); err != nil {
		t.Fatal(err)
	}

	resp := env.send(t, env.a.token, http.MethodGet,
		"/api/v1/telegram/accounts/"+env.a.account.ID+"/stats?range=7d", "")
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("stats status=%d body=%s", resp.StatusCode, raw)
	}
	var got struct {
		Data struct {
			Sends struct {
				Sent int64 `json:"sent"`
			} `json:"sends"`
			Connection struct {
				Samples          int64      `json:"samples"`
				ConnectedSamples int64      `json:"connected_samples"`
				CollectionFrom   *time.Time `json:"collection_from"`
			} `json:"connection"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got.Data.Sends.Sent != 1 ||
		got.Data.Connection.Samples != 1 ||
		got.Data.Connection.ConnectedSamples != 1 ||
		got.Data.Connection.CollectionFrom == nil {
		t.Fatalf("account stats = %+v, expected one send and only one account sample", got.Data)
	}
}
