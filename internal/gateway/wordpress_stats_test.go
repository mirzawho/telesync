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

func TestWordPressStatisticsReadsPersistedDataWithoutProbingAndOmitsSecrets(t *testing.T) {
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	env := newWPEnv(t, func(cfg *gateway.Config) { cfg.Now = func() time.Time { return now } })
	credential, err := env.enc.Seal("do-not-return-this")
	if err != nil {
		t.Fatal(err)
	}
	site, err := env.wpStore.CreateWordPressSite(context.Background(), channelstore.WordPressSite{
		URL: "https://site.example.com", Title: "Statistics Site", Username: "monitor",
		Credential: credential,
		CreatedAt:  now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	responseMS := int64(81)
	err = env.wpStore.RecordWordPressMonitoringSample(context.Background(), channelstore.WordPressMonitoringSample{
		SiteID: site.ID, SampledAt: now.Add(-time.Minute),
		OverallStatus: "healthy", WebsiteStatus: "healthy", PublicRESTStatus: "healthy",
		Authentication: "healthy", PermissionStatus: "unknown", NetworkProbeStatus: "unsupported",
		WebsiteResponseMS: &responseMS,
	})
	if err != nil {
		t.Fatal(err)
	}
	before := env.hitsFor("/wp-json/wp/v2/settings")
	resp := env.send(t, operatorToken, http.MethodGet, "/api/v1/local/stats/wordpress?range=24h", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET WordPress statistics = %d: %s", resp.StatusCode, bodyOf(resp))
	}
	var decoded struct {
		Data struct {
			WordPress struct {
				Healthy int `json:"healthy"`
				Sites   []struct {
					SiteID int64  `json:"site_id"`
					Title  string `json:"title"`
					Status string `json:"overall_status"`
				} `json:"sites"`
			} `json:"wordpress"`
		} `json:"data"`
	}
	raw := bodyOf(resp)
	if err := json.Unmarshal([]byte(raw), &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Data.WordPress.Healthy != 1 || len(decoded.Data.WordPress.Sites) != 1 ||
		decoded.Data.WordPress.Sites[0].SiteID != site.ID ||
		decoded.Data.WordPress.Sites[0].Title != "Statistics Site" ||
		decoded.Data.WordPress.Sites[0].Status != "healthy" {
		t.Fatalf("WordPress statistics response = %s", raw)
	}
	if strings.Contains(raw, "do-not-return-this") || strings.Contains(raw, "site.example.com") {
		t.Fatalf("statistics response exposed credential or URL: %s", raw)
	}
	if got := env.hitsFor("/wp-json/wp/v2/settings"); got != before {
		t.Fatalf("statistics request triggered remote WordPress probe: settings hits %d -> %d", before, got)
	}
}
