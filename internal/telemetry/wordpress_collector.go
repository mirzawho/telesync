package telemetry

import (
	"context"
	"errors"
	"net"
	"net/url"
	"sort"
	"sync"
	"time"

	"github.com/mirza/telesync/internal/channelstore"
	"github.com/mirza/telesync/internal/wordpress"
)

const (
	DefaultWordPressInterval      = time.Minute
	DefaultWordPressAuthInterval  = 5 * time.Minute
	DefaultWordPressRetention     = 30 * 24 * time.Hour
	DefaultWordPressTimeout       = 10 * time.Second
	DefaultWordPressConcurrency   = 4
	wordPressSampleFreshnessLimit = 2 * DefaultWordPressInterval
)

type WordPressSiteLister interface {
	ListWordPressSites(context.Context) ([]channelstore.WordPressSite, error)
}

type WordPressSampleStore interface {
	RecordWordPressMonitoringSample(context.Context, channelstore.WordPressMonitoringSample) error
	PruneWordPressMonitoringSamples(context.Context, time.Time) (int64, error)
}

type WordPressHealthClient interface {
	CheckPublicWebsite(context.Context, string) wordpress.HealthProbeResult
	CheckPublicREST(context.Context, string) wordpress.HealthProbeResult
	CheckAuthentication(context.Context, string, string, string) wordpress.HealthProbeResult
}

type WordPressCredential func(context.Context, int64) (channelstore.WordPressSite, string, error)

type WordPressCollectorConfig struct {
	Sites        WordPressSiteLister
	Credential   WordPressCredential
	Client       WordPressHealthClient
	Samples      WordPressSampleStore
	Interval     time.Duration
	AuthEvery    time.Duration
	Retention    time.Duration
	Timeout      time.Duration
	Concurrency  int
	LookupIPAddr func(context.Context, string) ([]net.IPAddr, error)
	Now          func() time.Time
	Logf         func(string, ...any)
}

type WordPressCollector struct {
	cfg         WordPressCollectorConfig
	lookupIP    func(context.Context, string) ([]net.IPAddr, error)
	mu          sync.Mutex
	collecting  bool
	lastAuth    map[int64]time.Time
	authResults map[int64]wordpressAuthResult
}

type wordpressAuthResult struct {
	authentication wordpress.HealthProbeStatus
	permission     string
	httpStatus     *int
	responseMS     *int64
}

func NewWordPressCollector(cfg WordPressCollectorConfig) (*WordPressCollector, error) {
	if cfg.Sites == nil || cfg.Credential == nil || cfg.Client == nil || cfg.Samples == nil {
		return nil, errors.New("telemetry: WordPress sites, credential resolver, client and samples are required")
	}
	if cfg.Interval <= 0 {
		cfg.Interval = DefaultWordPressInterval
	}
	if cfg.AuthEvery <= 0 {
		cfg.AuthEvery = DefaultWordPressAuthInterval
	}
	if cfg.Retention <= 0 {
		cfg.Retention = DefaultWordPressRetention
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = DefaultWordPressTimeout
	}
	if cfg.Concurrency <= 0 {
		cfg.Concurrency = DefaultWordPressConcurrency
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	lookupIP := cfg.LookupIPAddr
	if lookupIP == nil {
		lookupIP = net.DefaultResolver.LookupIPAddr
	}
	if cfg.Logf == nil {
		cfg.Logf = func(string, ...any) {}
	}
	return &WordPressCollector{
		cfg: cfg, lookupIP: lookupIP,
		lastAuth:    make(map[int64]time.Time),
		authResults: make(map[int64]wordpressAuthResult),
	}, nil
}

func (c *WordPressCollector) Run(ctx context.Context) error {
	if err := c.Collect(ctx); err != nil && ctx.Err() == nil {
		c.cfg.Logf("wordpress monitoring: collection cycle failed")
	}
	ticker := time.NewTicker(c.cfg.Interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			if err := c.Collect(ctx); err != nil && ctx.Err() == nil {
				c.cfg.Logf("wordpress monitoring: collection cycle failed")
			}
		}
	}
}

func (c *WordPressCollector) Collect(ctx context.Context) error {
	c.mu.Lock()
	if c.collecting {
		c.mu.Unlock()
		return errors.New("telemetry: WordPress collection already in progress")
	}
	c.collecting = true
	c.mu.Unlock()
	defer func() {
		c.mu.Lock()
		c.collecting = false
		c.mu.Unlock()
	}()
	now := c.cfg.Now().UTC()
	var cycleErr error
	if _, err := c.cfg.Samples.PruneWordPressMonitoringSamples(ctx, now.Add(-c.cfg.Retention)); err != nil {
		cycleErr = errors.Join(cycleErr, err)
	}
	sites, err := c.cfg.Sites.ListWordPressSites(ctx)
	if err != nil {
		return errors.Join(cycleErr, err)
	}
	jobs := make(chan channelstore.WordPressSite)
	results := make(chan channelstore.WordPressMonitoringSample, len(sites))
	var workers sync.WaitGroup
	for i := 0; i < min(c.cfg.Concurrency, len(sites)); i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for site := range jobs {
				results <- c.checkSite(ctx, site, now)
			}
		}()
	}
	for _, site := range sites {
		select {
		case jobs <- site:
		case <-ctx.Done():
			close(jobs)
			workers.Wait()
			close(results)
			for range results {
			}
			return cycleErr
		}
	}
	close(jobs)
	workers.Wait()
	close(results)
	for sample := range results {
		if ctx.Err() != nil {
			break
		}
		if err := c.cfg.Samples.RecordWordPressMonitoringSample(ctx, sample); err != nil {
			cycleErr = errors.Join(cycleErr, err)
		}
	}
	return cycleErr
}

func (c *WordPressCollector) checkSite(
	ctx context.Context, site channelstore.WordPressSite, sampledAt time.Time,
) channelstore.WordPressMonitoringSample {
	sample := channelstore.WordPressMonitoringSample{
		SiteID: site.ID, SampledAt: sampledAt,
		OverallStatus: "unknown", WebsiteStatus: "unknown",
		PublicRESTStatus: "unknown", Authentication: "unknown",
		PermissionStatus: "unknown", NetworkProbeStatus: "unsupported",
		ResolvedIPs: []string{},
	}
	if site.ID <= 0 {
		sample.ErrorCode = "probe_failed"
		return sample
	}
	checkCtx, cancel := context.WithTimeout(ctx, c.cfg.Timeout)
	defer cancel()
	dnsStarted := time.Now()
	addresses, dnsErr := c.lookupIP(checkCtx, wordpressHost(site.URL))
	if dnsErr != nil {
		sample.ErrorCode = "dns_failed"
		if timeoutError(dnsErr) {
			sample.ErrorCode = "dns_timeout"
		}
	} else {
		for _, address := range addresses {
			sample.ResolvedIPs = append(sample.ResolvedIPs, address.IP.String())
		}
		sort.Strings(sample.ResolvedIPs)
		dnsMS := int64(time.Since(dnsStarted) / time.Millisecond)
		sample.DNSLatencyMS = &dnsMS
	}

	website := c.cfg.Client.CheckPublicWebsite(checkCtx, site.URL)
	sample.WebsiteStatus = string(website.Status)
	sample.WebsiteHTTPStatus = websiteInt(website.HTTPStatus)
	sample.WebsiteResponseMS = website.ResponseTimeMS
	publicREST := c.cfg.Client.CheckPublicREST(checkCtx, site.URL)
	sample.PublicRESTStatus = string(publicREST.Status)
	sample.PublicRESTHTTPStatus = websiteInt(publicREST.HTTPStatus)
	sample.PublicRESTResponseMS = publicREST.ResponseTimeMS

	c.mu.Lock()
	lastAuth := c.lastAuth[site.ID]
	shouldCheckAuth := lastAuth.IsZero() || sampledAt.Sub(lastAuth) >= c.cfg.AuthEvery
	if shouldCheckAuth {
		c.lastAuth[site.ID] = sampledAt
	}
	lastAuthResult := c.authResults[site.ID]
	c.mu.Unlock()
	if shouldCheckAuth {
		record, password, err := c.cfg.Credential(checkCtx, site.ID)
		switch {
		case err != nil:
			sample.Authentication = "unknown"
			sample.ErrorCode = "probe_failed"
		case record.Username == "" || password == "":
			sample.Authentication = "not_configured"
		default:
			auth := c.cfg.Client.CheckAuthentication(
				checkCtx, record.URL, record.Username, password)
			sample.Authentication = string(auth.Status)
			sample.AuthHTTPStatus = websiteInt(auth.HTTPStatus)
			sample.AuthResponseMS = auth.ResponseTimeMS
			if auth.Status == wordpress.HealthProbePermissionDenied {
				sample.PermissionStatus = "permission_denied"
			} else if auth.Status == wordpress.HealthProbeHealthy {
				// The current-user endpoint proves authentication, not write
				// capabilities. Those remain unknown without a read-only source.
				sample.PermissionStatus = "unknown"
			}
		}
		c.mu.Lock()
		c.authResults[site.ID] = wordpressAuthResult{
			authentication: wordpress.HealthProbeStatus(sample.Authentication),
			permission:     sample.PermissionStatus,
			httpStatus:     sample.AuthHTTPStatus,
			responseMS:     sample.AuthResponseMS,
		}
		c.mu.Unlock()
	} else if lastAuth.IsZero() || sampledAt.Sub(lastAuth) > c.cfg.AuthEvery {
		sample.Authentication = "unknown"
	} else {
		sample.Authentication = string(lastAuthResult.authentication)
		sample.PermissionStatus = lastAuthResult.permission
		sample.AuthHTTPStatus = lastAuthResult.httpStatus
		sample.AuthResponseMS = lastAuthResult.responseMS
	}

	sample.OverallStatus = string(DeriveWordPressHealth(WordPressHealthChecks{
		Website:        WordPressCheckStatus(sample.WebsiteStatus),
		PublicRESTAPI:  WordPressCheckStatus(sample.PublicRESTStatus),
		Authentication: WordPressCheckStatus(sample.Authentication),
		Permissions:    WordPressCheckStatus(sample.PermissionStatus),
		NetworkProbe:   WordPressCheckStatus(sample.NetworkProbeStatus),
	}))
	return sample
}

func wordpressHost(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	return parsed.Hostname()
}

func websiteInt(value int) *int {
	if value == 0 {
		return nil
	}
	return &value
}

func timeoutError(err error) bool {
	var networkError net.Error
	return errors.As(err, &networkError) && networkError.Timeout()
}
