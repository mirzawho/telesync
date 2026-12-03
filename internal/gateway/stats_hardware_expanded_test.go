package gateway_test

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/mirza/telesync/internal/channelstore"
	"github.com/mirza/telesync/internal/gateway"
	"github.com/mirza/telesync/internal/telemetry"
)

type dashboardHardwareSource struct{}

func (dashboardHardwareSource) Read(context.Context) (telemetry.HardwareReading, error) {
	cpu, logical, used, total, available := 73.5, 8, int64(700), int64(1024), int64(324)
	return telemetry.HardwareReading{
		CPUPercent: &cpu, LogicalCPUs: &logical,
		MemoryUsed: &used, MemoryTotal: &total, MemoryAvailable: &available,
		NetworkRXBytesPerSecond: ptrFloat64(2048),
		NetworkTXBytesPerSecond: ptrFloat64(512),
	}, nil
}

func TestHardwareStatisticsExposesSeparateLiveHistorySummaryAndPagedSamples(t *testing.T) {
	env := newAccountEnv(t, registry{}, func(cfg *gateway.Config) {
		cfg.HardwareSource = dashboardHardwareSource{}
		cfg.Now = func() time.Time { return time.Now().UTC() }
	})
	from := time.Now().UTC().Add(-time.Hour).Format(time.RFC3339)
	to := time.Now().UTC().Format(time.RFC3339)
	window := "?from=" + from + "&to=" + to
	reader := env.account(t, "hardware-dashboard-reader", channelstore.PermissionStatsViewHardware)
	for _, path := range []string{
		"/api/v1/local/stats/hardware/current",
		"/api/v1/local/stats/hardware/history" + window,
		"/api/v1/local/stats/hardware/summary" + window,
		"/api/v1/local/stats/hardware/samples" + window + "&page=1&per_page=2&sort=sampled_at&order=desc",
	} {
		t.Run(path, func(t *testing.T) {
			resp := env.send(t, reader.token, http.MethodGet, path, "")
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("GET %s = %d, want %d: %s",
					path, resp.StatusCode, http.StatusOK, bodyOf(resp))
			}
		})
	}
}

func TestHardwareCurrentReadsLiveSourceWithoutWritingHistory(t *testing.T) {
	env := newAccountEnv(t, registry{}, func(cfg *gateway.Config) {
		cfg.HardwareSource = dashboardHardwareSource{}
	})
	reader := env.account(t, "hardware-live-reader", channelstore.PermissionStatsViewHardware)
	response := env.send(t, reader.token, http.MethodGet, "/api/v1/local/stats/hardware/current", "")
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("GET live hardware = %d: %s", response.StatusCode, bodyOf(response))
	}
	var body struct {
		Data struct {
			Current struct {
				CPU       *float64 `json:"cpu_percent"`
				Logical   *int     `json:"logical_cpus"`
				MemUsed   *int64   `json:"memory_used_bytes"`
				MemTotal  *int64   `json:"memory_total_bytes"`
				Available *int64   `json:"memory_available_bytes"`
				DiskTotal *int64   `json:"disk_total_bytes"`
			} `json:"current"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(bodyOf(response)), &body); err != nil {
		t.Fatal(err)
	}
	current := body.Data.Current
	if current.CPU == nil || *current.CPU != 73.5 ||
		current.Logical == nil || *current.Logical != 8 ||
		current.MemUsed == nil || *current.MemUsed != 700 ||
		current.MemTotal == nil || *current.MemTotal != 1024 ||
		current.Available == nil || *current.Available != 324 {
		t.Fatalf("live response = %+v", current)
	}
	if current.DiskTotal != nil {
		t.Fatalf("unavailable disk capacity was invented: %d", *current.DiskTotal)
	}
	rows, err := env.store.HardwareResourceSamples(context.Background(),
		time.Now().UTC().Add(-time.Minute), time.Now().UTC().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 0 {
		t.Fatalf("live API wrote %d history samples", len(rows))
	}
}

func TestHardwareRangeSummaryUsesRawSamplesAndPreservesMissingMetrics(t *testing.T) {
	env := newAccountEnv(t, registry{}, func(cfg *gateway.Config) {
		cfg.Now = func() time.Time { return time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC) }
	})
	reader := env.account(t, "hardware-summary-reader", channelstore.PermissionStatsViewHardware)
	from := time.Date(2026, 11, 27, 11, 0, 0, 0, time.UTC)
	values := []*float64{ptrFloat64(20), nil, ptrFloat64(80)}
	for i, value := range values {
		sample := channelstore.HardwareResourceSample{
			SampledAt:  from.Add(time.Duration(i) * time.Minute),
			CPUPercent: value,
		}
		if err := env.store.RecordHardwareResourceSample(context.Background(), sample); err != nil {
			t.Fatal(err)
		}
	}
	path := "/api/v1/local/stats/hardware/summary?from=" +
		from.Format(time.RFC3339) + "&to=" + from.Add(time.Hour).Format(time.RFC3339)
	response := env.send(t, reader.token, http.MethodGet, path, "")
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("GET summary = %d: %s", response.StatusCode, bodyOf(response))
	}
	body := bodyOf(response)
	if !strings.Contains(body, `"minimum":20`) ||
		!strings.Contains(body, `"average":50`) ||
		!strings.Contains(body, `"maximum":80`) ||
		!strings.Contains(body, `"latest":80`) {
		t.Fatalf("summary did not use valid raw samples: %s", body)
	}
}

func ptrFloat64(value float64) *float64 { return &value }

func TestHardwareNetworkRatesExposeLiveHistoryAndSummary(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	env := newAccountEnv(t, registry{}, func(cfg *gateway.Config) {
		cfg.HardwareSource = dashboardHardwareSource{}
		cfg.Now = func() time.Time { return now }
	})
	reader := env.account(t, "hardware-network-reader", channelstore.PermissionStatsViewHardware)
	rx, tx := 1200.5, 400.25
	if err := env.store.RecordHardwareResourceSample(context.Background(), channelstore.HardwareResourceSample{
		SampledAt: now.Add(-time.Minute), NetworkRXBytesPerSecond: &rx, NetworkTXBytesPerSecond: &tx,
	}); err != nil {
		t.Fatalf("record network sample: %v", err)
	}
	rx, tx = 1600.5, 600.25
	if err := env.store.RecordHardwareResourceSample(context.Background(), channelstore.HardwareResourceSample{
		SampledAt: now.Add(-59 * time.Second), NetworkRXBytesPerSecond: &rx, NetworkTXBytesPerSecond: &tx,
	}); err != nil {
		t.Fatalf("record second network sample: %v", err)
	}

	for _, test := range []struct {
		name string
		path string
		want []string
	}{
		{
			name: "live",
			path: "/api/v1/local/stats/hardware/current",
			want: []string{`"network_rx_bytes_per_second":2048`, `"network_tx_bytes_per_second":512`},
		},
		{
			name: "history",
			path: "/api/v1/local/stats/hardware/history?from=" +
				now.Add(-time.Hour).Format(time.RFC3339) + "&to=" + now.Format(time.RFC3339),
			want: []string{`"network_rx_bytes_per_second":1400.5`, `"network_tx_bytes_per_second":500.25`},
		},
		{
			name: "summary",
			path: "/api/v1/local/stats/hardware/summary?from=" +
				now.Add(-time.Hour).Format(time.RFC3339) + "&to=" + now.Format(time.RFC3339),
			want: []string{`"network_rx_bytes_per_second"`, `"network_tx_bytes_per_second"`, `"average":1400.5`},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			response := env.send(t, reader.token, http.MethodGet, test.path, "")
			defer response.Body.Close()
			body := bodyOf(response)
			if response.StatusCode != http.StatusOK {
				t.Fatalf("GET %s = %d: %s", test.path, response.StatusCode, body)
			}
			for _, fragment := range test.want {
				if !strings.Contains(body, fragment) {
					t.Errorf("response omits %q: %s", fragment, body)
				}
			}
		})
	}
}

func TestHardwareCurrentIncludesPersistentLifetimeNetworkTraffic(t *testing.T) {
	if _, ok := reflect.TypeOf(channelstore.HardwareResourceSample{}).FieldByName("NetworkCounters"); !ok {
		t.Skip("lifetime network counter storage is not implemented in this checkout")
	}
	now := time.Date(2026, 11, 28, 14, 0, 0, 0, time.UTC)
	env := newAccountEnv(t, registry{}, func(cfg *gateway.Config) {
		cfg.HardwareSource = dashboardHardwareSource{}
		cfg.Now = func() time.Time { return now }
	})
	reader := env.account(t, "hardware-lifetime-traffic-reader", channelstore.PermissionStatsViewHardware)
	for i, rx := range []uint64{100, 175} {
		at := now.Add(time.Duration(i) * time.Minute)
		sample := channelstore.HardwareResourceSample{SampledAt: at}
		field := reflect.ValueOf(&sample).Elem().FieldByName("NetworkCounters")
		if field.Kind() != reflect.Ptr || field.Type().Elem().Kind() != reflect.Struct {
			t.Fatal("NetworkCounters is not a pointer to a snapshot struct")
		}
		snapshot := reflect.New(field.Type().Elem())
		snapshot.Elem().FieldByName("NamespaceID").SetString("netns-lifetime")
		snapshot.Elem().FieldByName("BootID").SetString("boot-lifetime")
		interfaces := snapshot.Elem().FieldByName("Interfaces")
		entry := reflect.New(interfaces.Type().Elem()).Elem()
		entry.FieldByName("Name").SetString("eth0")
		entry.FieldByName("Index").SetInt(7)
		entry.FieldByName("RXBytes").SetUint(rx)
		entry.FieldByName("TXBytes").SetUint(rx / 2)
		interfaces.Set(reflect.Append(interfaces, entry))
		field.Set(snapshot)
		if err := env.store.RecordHardwareResourceSample(context.Background(), sample); err != nil {
			t.Fatalf("record cumulative counter snapshot %d: %v", i, err)
		}
	}
	if _, err := env.store.PruneHardwareResourceSamples(context.Background(), now.Add(time.Hour)); err != nil {
		t.Fatalf("prune historical samples: %v", err)
	}

	response := env.send(
		t, reader.token, http.MethodGet,
		"/api/v1/local/stats/hardware/current?from=2026-11-28T00:00:00Z&to=2026-11-28T00:01:00Z",
		"",
	)
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("GET current lifetime hardware traffic = %d: %s",
			response.StatusCode, bodyOf(response))
	}
	body := bodyOf(response)
	for _, fragment := range []string{
		`"total_rx_bytes":75`,
		`"total_tx_bytes":37`,
		`"total_traffic_bytes":112`,
		`"tracking_started_at":"2026-11-28T14:00:00Z"`,
		`"updated_at":"2026-11-28T14:01:00Z"`,
	} {
		if !strings.Contains(body, fragment) {
			t.Errorf("current response omits lifetime value %s: %s", fragment, body)
		}
	}
}
