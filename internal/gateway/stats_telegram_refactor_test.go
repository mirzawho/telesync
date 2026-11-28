package gateway_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/mirza/telesync/internal/channelstore"
)

func TestOperationalStatsReportsZeroSendCountsWhenTheSelectedRangeHasNoSends(t *testing.T) {
	env, _, _ := newOperationalStatsEnv(t)
	env.sessionAccount(t, env.defaults, "official", channelstore.NetworkTelegram, &fakeWorker{})

	resp := env.send(t, env.defaults.token, http.MethodGet, statsPermissionsPath+"?range=24h", "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET stats = %d: %s", resp.StatusCode, bodyOf(resp))
	}

	var payload struct {
		Data struct {
			Telemetry struct {
				Connections []struct {
					Sends *struct {
						Sent    *int64 `json:"sent"`
						Failed  *int64 `json:"failed"`
						Unknown *int64 `json:"unknown"`
						Pending *int64 `json:"pending"`
					} `json:"sends"`
				} `json:"connections"`
			} `json:"telemetry"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(bodyOf(resp)), &payload); err != nil {
		t.Fatalf("decode stats: %v", err)
	}
	if len(payload.Data.Telemetry.Connections) != 1 {
		t.Fatalf("got %d connections, want one", len(payload.Data.Telemetry.Connections))
	}
	sends := payload.Data.Telemetry.Connections[0].Sends
	if sends == nil || sends.Sent == nil || sends.Failed == nil ||
		sends.Unknown == nil || sends.Pending == nil {
		t.Fatalf("successful account aggregation must distinguish zero from unavailable: %+v", sends)
	}
	if *sends.Sent != 0 || *sends.Failed != 0 || *sends.Unknown != 0 || *sends.Pending != 0 {
		t.Fatalf("send counts = %+v, want observed zero counts", sends)
	}
}
