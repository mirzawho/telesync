package channelstore_test

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/mirza/telesync/internal/channelstore"
)

func TestWordPressMonitoringSamplesPersistAndPruneWithoutLosingUnknowns(t *testing.T) {
	store := openStore(t)
	ctx := context.Background()
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	site, err := store.CreateWordPressSite(ctx, monitoringTestSite(t, "https://monitor.example.com"))
	if err != nil {
		t.Fatal(err)
	}
	responseMS := int64(142)
	sample := channelstore.WordPressMonitoringSample{
		SiteID: site.ID, SampledAt: now,
		OverallStatus:     "healthy",
		WebsiteStatus:     "healthy",
		PublicRESTStatus:  "healthy",
		Authentication:    "healthy",
		PermissionStatus:  "unknown",
		ResolvedIPs:       []string{"203.0.113.10", "2001:db8::10"},
		WebsiteResponseMS: &responseMS,
	}
	if err := store.RecordWordPressMonitoringSample(ctx, sample); err != nil {
		t.Fatalf("record WordPress monitoring sample: %v", err)
	}
	rows, err := store.WordPressMonitoringSamples(ctx, site.ID, now.Add(-time.Minute), now.Add(time.Minute))
	if err != nil {
		t.Fatalf("read WordPress monitoring samples: %v", err)
	}
	if len(rows) != 1 || rows[0].OverallStatus != "healthy" ||
		rows[0].PermissionStatus != "unknown" || rows[0].WebsiteResponseMS == nil ||
		*rows[0].WebsiteResponseMS != responseMS || len(rows[0].ResolvedIPs) != 2 {
		t.Fatalf("persisted WordPress sample = %+v", rows)
	}
	pruned, err := store.PruneWordPressMonitoringSamples(ctx, now.Add(time.Second))
	if err != nil || pruned != 1 {
		t.Fatalf("prune = %d, %v; want one expired observation", pruned, err)
	}
}

func TestWordPressMonitoringSampleRejectsUnsafeErrorAndInvalidMeasurements(t *testing.T) {
	store := openStore(t)
	site, err := store.CreateWordPressSite(context.Background(), monitoringTestSite(t, "https://monitor.example.com"))
	if err != nil {
		t.Fatal(err)
	}
	for _, sample := range []channelstore.WordPressMonitoringSample{
		{SiteID: site.ID, SampledAt: time.Now(), OverallStatus: "healthy", ErrorCode: "Authorization: secret"},
		{SiteID: site.ID, SampledAt: time.Now(), OverallStatus: "healthy", DNSLatencyMS: int64Ptr(-1)},
	} {
		if err := store.RecordWordPressMonitoringSample(context.Background(), sample); err == nil {
			t.Errorf("unsafe sample %+v was accepted", sample)
		}
	}
}

func TestWordPressPublishStatisticsCountsPersistedOperationsOnceBySiteAndRange(t *testing.T) {
	store := openStore(t)
	ctx := context.Background()
	rec, err := store.CreateWordPressSite(ctx, monitoringTestSite(t, "https://publish.example.com"))
	if err != nil {
		t.Fatal(err)
	}
	owner, err := store.CreateUser(ctx, "Publish owner", "publish-owner", "hash", true)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	for _, item := range []struct {
		key    string
		status channelstore.PublishStatus
	}{
		{"wp-success", channelstore.PublishSucceeded},
		{"wp-failure", channelstore.PublishFailed},
		{"wp-unknown", channelstore.PublishUnknown},
	} {
		op, _, err := store.BeginPublishOperation(ctx, channelstore.PublishOperation{
			UserID: owner.ID, IdempotencyKey: item.key, RequestHash: item.key,
			DestinationType: "wordpress", DestinationID: strconv.FormatInt(rec.ID, 10),
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := store.FinishPublishOperation(ctx, op.ID, item.status, "", ""); err != nil {
			t.Fatal(err)
		}
	}
	stats, err := store.WordPressPublishStatistics(ctx, rec.ID, now.Add(-time.Minute), now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if stats.Succeeded != 1 || stats.Failed != 1 || stats.Unknown != 1 ||
		stats.Pending != 0 || stats.LastSuccessAt == nil {
		t.Fatalf("WordPress publication statistics = %+v", stats)
	}
	outside, err := store.WordPressPublishStatistics(ctx, rec.ID, now.Add(time.Hour), now.Add(2*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if outside.Succeeded+outside.Failed+outside.Unknown+outside.Pending != 0 {
		t.Fatalf("out-of-range publication statistics = %+v", outside)
	}
}

func int64Ptr(v int64) *int64 { return &v }

func monitoringTestSite(t *testing.T, rawURL string) channelstore.WordPressSite {
	rec := site(rawURL, "monitor-user")
	rec.Credential = testBox(t, "test-only")
	return rec
}
