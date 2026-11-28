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

const hardwareStatisticsPath = "/api/v1/local/stats/hardware"

func TestHardwareStatisticsRequiresOnlyItsIndependentPermission(t *testing.T) {
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	env := newAccountEnv(t, registry{}, func(cfg *gateway.Config) {
		cfg.Now = func() time.Time { return now }
	})
	reader := env.account(t, "hardware-reader", channelstore.PermissionStatsViewHardware)
	cpu := 25.0
	used, total := int64(100), int64(1000)
	if err := env.store.RecordHardwareResourceSample(context.Background(), channelstore.HardwareResourceSample{
		SampledAt: now.Add(-time.Minute), CPUPercent: &cpu,
		MemoryUsedBytes: &used, MemoryTotalBytes: &total,
		DiskUsedBytes: &used, DiskTotalBytes: &total,
	}); err != nil {
		t.Fatalf("record hardware sample: %v", err)
	}
	resp := env.send(t, reader.token, http.MethodGet, hardwareStatisticsPath+"?range=1h", "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET hardware stats with hardware-only permission = %d: %s",
			resp.StatusCode, bodyOf(resp))
	}
	body := bodyOf(resp)
	if strings.Contains(body, "owner_user_id") || strings.Contains(body, "server_key") {
		t.Fatalf("hardware response exposed unrelated private details: %s", body)
	}
	var answer struct {
		Data struct {
			Hardware struct {
				Current *struct {
					CPUPercent *float64 `json:"cpu_percent"`
				} `json:"current"`
				Series []json.RawMessage `json:"series"`
			} `json:"hardware"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(body), &answer); err != nil {
		t.Fatalf("decode hardware stats: %v", err)
	}
	if answer.Data.Hardware.Current == nil ||
		answer.Data.Hardware.Current.CPUPercent == nil ||
		*answer.Data.Hardware.Current.CPUPercent != cpu ||
		len(answer.Data.Hardware.Series) != 1 {
		t.Fatalf("hardware response = %+v, want stored sample", answer.Data.Hardware)
	}
}

func TestHardwareStatisticsDoesNotFollowAllResourcesPermission(t *testing.T) {
	env := newAccountEnv(t, registry{})
	reader := env.account(t, "all-resources-reader", channelstore.PermissionStatsViewAllResources)
	resp := env.send(t, reader.token, http.MethodGet, hardwareStatisticsPath+"?range=1h", "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("GET hardware stats with only all-resource permission = %d, want 403: %s",
			resp.StatusCode, bodyOf(resp))
	}
}
