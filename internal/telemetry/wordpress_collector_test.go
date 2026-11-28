package telemetry_test

import (
	"context"
	"errors"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/mirza/telesync/internal/channelstore"
	"github.com/mirza/telesync/internal/telemetry"
	"github.com/mirza/telesync/internal/wordpress"
)

type wordpressSites []channelstore.WordPressSite

func (s wordpressSites) ListWordPressSites(context.Context) ([]channelstore.WordPressSite, error) {
	return append([]channelstore.WordPressSite(nil), s...), nil
}

type wordpressSamples struct {
	mu     sync.Mutex
	rows   []channelstore.WordPressMonitoringSample
	pruned int
}

func (s *wordpressSamples) RecordWordPressMonitoringSample(_ context.Context, sample channelstore.WordPressMonitoringSample) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rows = append(s.rows, sample)
	return nil
}

func (s *wordpressSamples) PruneWordPressMonitoringSamples(context.Context, time.Time) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pruned++
	return 0, nil
}

type wordpressHealthClient struct {
	mu        sync.Mutex
	authCalls int
}

func (c *wordpressHealthClient) CheckPublicWebsite(context.Context, string) wordpress.HealthProbeResult {
	return wordpress.HealthProbeResult{Status: wordpress.HealthProbeHealthy, HTTPStatus: 200}
}

func (c *wordpressHealthClient) CheckPublicREST(context.Context, string) wordpress.HealthProbeResult {
	return wordpress.HealthProbeResult{Status: wordpress.HealthProbeHealthy, HTTPStatus: 200}
}

func (c *wordpressHealthClient) CheckAuthentication(context.Context, string, string, string) wordpress.HealthProbeResult {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.authCalls++
	return wordpress.HealthProbeResult{Status: wordpress.HealthProbeHealthy, HTTPStatus: 200}
}

func TestWordPressCollectorPersistsIndependentChecksWithoutClaimingUnsupportedPermissions(t *testing.T) {
	samples := &wordpressSamples{}
	client := &wordpressHealthClient{}
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	collector, err := telemetry.NewWordPressCollector(telemetry.WordPressCollectorConfig{
		Sites: wordpressSites{{ID: 3, URL: "https://site.example.com", Username: "monitor"}},
		Credential: func(_ context.Context, id int64) (channelstore.WordPressSite, string, error) {
			if id != 3 {
				t.Fatalf("credential requested for site %d", id)
			}
			return channelstore.WordPressSite{ID: id, URL: "https://site.example.com", Username: "monitor"}, "secret", nil
		},
		Client: client, Samples: samples, Now: func() time.Time { return now },
		LookupIPAddr: func(_ context.Context, host string) ([]net.IPAddr, error) {
			if host != "site.example.com" {
				t.Fatalf("DNS lookup host = %q", host)
			}
			return []net.IPAddr{{IP: net.ParseIP("203.0.113.8")}}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := collector.Collect(context.Background()); err != nil {
		t.Fatalf("Collect: %v", err)
	}
	if len(samples.rows) != 1 {
		t.Fatalf("persisted samples = %d, want one", len(samples.rows))
	}
	got := samples.rows[0]
	if got.OverallStatus != "healthy" || got.WebsiteStatus != "healthy" ||
		got.PublicRESTStatus != "healthy" || got.Authentication != "healthy" ||
		got.PermissionStatus != "unknown" || got.NetworkProbeStatus != "unsupported" {
		t.Fatalf("sample statuses = %+v", got)
	}
	if len(got.ResolvedIPs) != 1 || got.ResolvedIPs[0] != "203.0.113.8" {
		t.Fatalf("DNS answers = %v", got.ResolvedIPs)
	}
	if samples.pruned != 1 || client.authCalls != 1 {
		t.Fatalf("prune/auth calls = %d/%d, want 1/1", samples.pruned, client.authCalls)
	}
}

func TestWordPressCollectorIsolatesCredentialFailureAndKeepsUnknownHealth(t *testing.T) {
	samples := &wordpressSamples{}
	collector, err := telemetry.NewWordPressCollector(telemetry.WordPressCollectorConfig{
		Sites: wordpressSites{{ID: 1, URL: "https://site.example.com", Username: "monitor"}},
		Credential: func(context.Context, int64) (channelstore.WordPressSite, string, error) {
			return channelstore.WordPressSite{}, "", errors.New("credential unavailable")
		},
		Client: &wordpressHealthClient{}, Samples: samples,
		LookupIPAddr: func(context.Context, string) ([]net.IPAddr, error) { return nil, nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := collector.Collect(context.Background()); err != nil {
		t.Fatalf("site-level credential failure should be recorded, not abort the cycle: %v", err)
	}
	if len(samples.rows) != 1 || samples.rows[0].Authentication != "unknown" ||
		samples.rows[0].OverallStatus != "unknown" || samples.rows[0].ErrorCode != "probe_failed" {
		t.Fatalf("sample after credential failure = %+v", samples.rows)
	}
}
