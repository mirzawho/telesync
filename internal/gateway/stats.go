package gateway

import (
	"context"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/mirza/telesync/internal/channelstore"
	"github.com/mirza/telesync/internal/telemetry"
)

// statsPrefix is the dashboard's one counts route. There is nothing below it:
// the panel asks for four numbers in one request instead of four list calls.
const statsPrefix = "/api/v1/local/stats/dashboard"
const telemetryStatsPrefix = "/api/v1/local/stats/telemetry"
const wordPressStatsPrefix = "/api/v1/local/stats/wordpress"

type wordPressMonitoringReader interface {
	WordPressMonitoringSamples(context.Context, int64, time.Time, time.Time) ([]channelstore.WordPressMonitoringSample, error)
	WordPressPublishStatistics(context.Context, int64, time.Time, time.Time) (channelstore.WordPressPublishStatistics, error)
}

type wordPressSiteStatistics struct {
	SiteID             int64                  `json:"site_id"`
	Title              string                 `json:"title"`
	OverallStatus      string                 `json:"overall_status"`
	WebsiteStatus      string                 `json:"website_status"`
	PublicRESTStatus   string                 `json:"public_rest_status"`
	Authentication     string                 `json:"authentication_status"`
	PermissionStatus   string                 `json:"permission_status"`
	NetworkProbeStatus string                 `json:"network_probe_status"`
	SampledAt          *time.Time             `json:"sampled_at"`
	Succeeded          int64                  `json:"publish_succeeded"`
	Failed             int64                  `json:"publish_failed"`
	Pending            int64                  `json:"publish_pending"`
	Unknown            int64                  `json:"publish_unknown"`
	PublishErrors      int64                  `json:"publish_errors"`
	History            []wordPressHealthPoint `json:"history"`
}

type wordPressHealthPoint struct {
	At     time.Time `json:"at"`
	Status string    `json:"status"`
}

type wordPressStatisticsView struct {
	Range        string                    `json:"range"`
	From         time.Time                 `json:"from"`
	To           time.Time                 `json:"to"`
	Sites        []wordPressSiteStatistics `json:"sites"`
	Healthy      int                       `json:"healthy"`
	Unstable     int                       `json:"unstable"`
	Unavailable  int                       `json:"unavailable"`
	Unknown      int                       `json:"unknown"`
	Succeeded    int64                     `json:"publish_succeeded"`
	Failed       int64                     `json:"publish_failed"`
	Pending      int64                     `json:"publish_pending"`
	UnknownPosts int64                     `json:"publish_unknown"`
	Errors       int64                     `json:"publish_errors"`
}

func (s *Server) wordPressStatistics(w http.ResponseWriter, r *http.Request, requestID string) {
	rest := strings.TrimPrefix(r.URL.Path, s.fullPath(wordPressStatsPrefix))
	if rest != "" && rest != "/" {
		s.notFound(w, requestID)
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		s.fail(w, http.StatusMethodNotAllowed, CodeMethodNotAllowed,
			"Use GET to read WordPress statistics.", requestID)
		return
	}
	rangeName, duration, ok := connectionTelemetryRange(r)
	if !ok {
		s.fail(w, http.StatusBadRequest, CodeInvalidInput,
			"Choose one supported statistics range.", requestID)
		return
	}
	if s.cfg.WordPress == nil {
		s.fail(w, http.StatusServiceUnavailable, CodeWorkerUnavail,
			"WordPress site storage is not configured.", requestID)
		return
	}
	store, ok := s.cfg.Channels.(wordPressMonitoringReader)
	if !ok {
		s.fail(w, http.StatusServiceUnavailable, CodeWorkerUnavail,
			"WordPress monitoring storage is not configured.", requestID)
		return
	}
	authr := actorAuth(r)
	sites, err := s.listOwnedWordPressSites(r.Context(), authr)
	if err != nil {
		s.storeError(w, "wordpress_statistics_sites", err, requestID)
		return
	}
	to := s.cfg.Now().UTC()
	from := to.Add(-duration)
	answer := wordPressStatisticsView{
		Range: rangeName, From: from, To: to,
		Sites: make([]wordPressSiteStatistics, 0, len(sites)),
	}
	for _, site := range sites {
		if !visible(authr, channelstore.KindWordPress, channelstore.ActionView, site.ID) {
			continue
		}
		samples, err := store.WordPressMonitoringSamples(r.Context(), site.ID, from, to)
		if err != nil {
			s.storeError(w, "wordpress_monitoring_samples", err, requestID)
			return
		}
		row := wordPressSiteStatistics{
			SiteID: site.ID, Title: site.Title, OverallStatus: "unknown",
			WebsiteStatus: "unknown", PublicRESTStatus: "unknown",
			Authentication: "unknown", PermissionStatus: "unknown",
			NetworkProbeStatus: "unknown", History: make([]wordPressHealthPoint, 0),
		}
		step := 1
		if len(samples) > 120 {
			step = (len(samples) + 119) / 120
		}
		for index := 0; index < len(samples); index += step {
			row.History = append(row.History, wordPressHealthPoint{
				At: samples[index].SampledAt, Status: samples[index].OverallStatus,
			})
		}
		if len(samples) > 0 && (len(samples)-1)%step != 0 {
			latest := samples[len(samples)-1]
			row.History = append(row.History, wordPressHealthPoint{
				At: latest.SampledAt, Status: latest.OverallStatus,
			})
		}
		if len(samples) != 0 {
			latest := samples[len(samples)-1]
			sampleInterval := s.cfg.WordPressSampleInterval
			if sampleInterval <= 0 {
				sampleInterval = telemetry.DefaultWordPressInterval
			}
			fresh := latest.SampledAt.After(to.Add(-2 * sampleInterval))
			if fresh {
				row.OverallStatus = latest.OverallStatus
				row.WebsiteStatus = latest.WebsiteStatus
				row.PublicRESTStatus = latest.PublicRESTStatus
				row.Authentication = latest.Authentication
				row.PermissionStatus = latest.PermissionStatus
				row.NetworkProbeStatus = latest.NetworkProbeStatus
				sampledAt := latest.SampledAt
				row.SampledAt = &sampledAt
			}
		}
		publish, err := store.WordPressPublishStatistics(r.Context(), site.ID, from, to)
		if err != nil {
			s.storeError(w, "wordpress_publish_statistics", err, requestID)
			return
		}
		row.Succeeded, row.Failed = publish.Succeeded, publish.Failed
		row.Pending, row.Unknown = publish.Pending, publish.Unknown
		row.PublishErrors = publish.ErrorCount
		answer.Succeeded += publish.Succeeded
		answer.Failed += publish.Failed
		answer.Pending += publish.Pending
		answer.UnknownPosts += publish.Unknown
		answer.Errors += publish.ErrorCount
		switch row.OverallStatus {
		case "healthy":
			answer.Healthy++
		case "unstable", "authentication_problem", "permission_problem", "rest_api_problem":
			answer.Unstable++
		case "unavailable":
			answer.Unavailable++
		default:
			answer.Unknown++
		}
		answer.Sites = append(answer.Sites, row)
	}
	writeJSON(w, http.StatusOK, envelope{
		Data: map[string]any{"wordpress": answer},
		Meta: metaFor(requestID, to),
	})
}

// dashboardStatsView is the response's data.stats.
//
// Every field is a pointer and none is omitempty. A null field says the caller
// may not see that collection at all — "you may not look" and "there is nothing
// there" must not be told apart — while a number counts exactly the rows the
// matching list route would paginate through for the same caller. A missing key
// would read as null to a caller that does not check, so all four are always
// present.
type dashboardStatsView struct {
	Categories     *int `json:"categories"`
	Channels       *int `json:"channels"`
	WordPressSites *int `json:"wordpress_sites"`
	Administrators *int `json:"administrators"`
}

// dashboardStats serves GET /api/v1/local/stats/dashboard.
//
// Each collection is counted the way its list is read — the same visible()
// rule, so a number can never name a row the caller may not open — and is null
// when the caller may not see that collection at all. Accounts are the one
// exception: they are never row-narrowed, so the count is every account or
// nothing, decided by the global user right alone.
//
// The request never writes, marks anything read, or publishes.
func (s *Server) dashboardStats(w http.ResponseWriter, r *http.Request, requestID string) {
	// There is no collection below the route and no operation but the count.
	if rest := strings.TrimPrefix(r.URL.Path, s.fullPath(statsPrefix)); rest != "" && rest != "/" {
		s.dashboardMethod(w, requestID)
		return
	}
	if r.Method != http.MethodGet {
		s.dashboardMethod(w, requestID)
		return
	}
	// The three stores every count is drawn from. One that is missing is a 503,
	// never a count of 0: "not configured" and "nothing stored" are different
	// answers.
	if s.missingStatsStores() {
		s.statsUnconfigured(w, requestID)
		return
	}
	store, ok := s.cfg.Channels.(LocalChannelStore)
	if !ok {
		s.fail(w, http.StatusServiceUnavailable, CodeWorkerUnavail,
			"Local channel storage is not configured.", requestID)
		return
	}
	// A registered site store the request could not read is the same 503 the
	// WordPress routes answer. With no site store at all the route still
	// answers: the sites are simply not shown.
	if s.cfg.WordPress != nil && (s.cfg.Secrets == nil || s.cfg.WordPressClient == nil) {
		s.fail(w, http.StatusServiceUnavailable, CodeWorkerUnavail,
			"WordPress site storage is not configured.", requestID)
		return
	}

	ctx := r.Context()
	authr := actorAuth(r)
	stats := dashboardStatsView{}

	if authr.CanList(channelstore.KindCategory) || authr.HasAny(channelstore.KindCategory) {
		_, total, err := s.visibleCategories(ctx, authr, channelstore.ListQuery{Page: 1, PerPage: 1})
		if err != nil {
			s.storeError(w, "dashboard_categories", err, requestID)
			return
		}
		stats.Categories = &total
	}
	if authr.CanList(channelstore.KindChannel) || authr.HasAny(channelstore.KindChannel) {
		total, err := s.visibleChannelCount(ctx, store, authr)
		if err != nil {
			s.storeError(w, "dashboard_channels", err, requestID)
			return
		}
		stats.Channels = &total
	}
	if s.cfg.WordPress != nil && (authr.CanList(channelstore.KindWordPress) ||
		authr.HasAny(channelstore.KindWordPress) ||
		authr.Global(channelstore.PermissionStatsViewAllResources)) {
		var sites []channelstore.WordPressSite
		var err error
		if authr.Global(channelstore.PermissionStatsViewAllResources) {
			sites, err = s.cfg.WordPress.ListWordPressSites(ctx)
		} else {
			sites, err = s.listOwnedWordPressSites(ctx, authr)
		}
		if err != nil {
			s.storeError(w, "dashboard_wordpress_sites", err, requestID)
			return
		}
		total := 0
		for _, rec := range sites {
			if authr.Global(channelstore.PermissionStatsViewAllResources) ||
				visible(authr, channelstore.KindWordPress, channelstore.ActionView, rec.ID) {
				total++
			}
		}
		stats.WordPressSites = &total
	}
	if authr.Global(channelstore.PermissionUsersView) || authr.Global(channelstore.PermissionUsersManage) {
		_, total, err := s.cfg.Users.ListUsers(ctx, channelstore.UserFilter{Page: 1, PerPage: 20})
		if err != nil {
			s.storeError(w, "dashboard_administrators", err, requestID)
			return
		}
		stats.Administrators = &total
	}

	writeJSON(w, http.StatusOK, envelope{
		Data: map[string]any{"stats": stats},
		Meta: metaFor(requestID, s.cfg.Now()),
	})
}

// dashboardMethod is the route's single 405: the count is one GET on the route
// itself, so anything else — a method, or a path below it — is refused.
func (s *Server) dashboardMethod(w http.ResponseWriter, requestID string) {
	w.Header().Set("Allow", http.MethodGet)
	s.fail(w, http.StatusMethodNotAllowed, CodeMethodNotAllowed,
		"Use GET to read the dashboard counts.", requestID)
}

// missingStatsStores reports whether one of the three stores the counts are
// drawn from is not configured.
func (s *Server) missingStatsStores() bool {
	return s.cfg.Users == nil || s.cfg.Channels == nil || s.cfg.Categories == nil
}

// statsUnconfigured is the 503 for a deployment without those stores.
func (s *Server) statsUnconfigured(w http.ResponseWriter, requestID string) {
	s.fail(w, http.StatusServiceUnavailable, CodeWorkerUnavail,
		"Dashboard counts need the local stores to be configured.", requestID)
}

type connectionTelemetryReader interface {
	ConnectionTelemetrySamples(context.Context, time.Time, time.Time) ([]channelstore.ConnectionTelemetrySample, error)
}

// connectionTelemetryStats serves operational status and history. History is
// read from persisted samples; current status is resolved through the existing
// account-status callback. No Telegram message or account data is read or
// changed by this endpoint.
func (s *Server) connectionTelemetryStats(w http.ResponseWriter, r *http.Request, requestID string) {
	rest := strings.TrimPrefix(r.URL.Path, s.fullPath(telemetryStatsPrefix))
	if rest != "" && rest != "/" {
		s.notFound(w, requestID)
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		s.fail(w, http.StatusMethodNotAllowed, CodeMethodNotAllowed,
			"Use GET to read connection telemetry.", requestID)
		return
	}
	window, duration, ok := connectionTelemetryRange(r)
	if !ok {
		s.fail(w, http.StatusBadRequest, CodeInvalidInput,
			"Choose one supported telemetry range.", requestID)
		return
	}
	store, ok := s.cfg.Channels.(connectionTelemetryReader)
	if !ok {
		s.fail(w, http.StatusServiceUnavailable, CodeWorkerUnavail,
			"Connection telemetry storage is not configured.", requestID)
		return
	}
	accounts, ok := s.cfg.Accounts.(operationalAccountReader)
	if !ok {
		s.fail(w, http.StatusServiceUnavailable, CodeWorkerUnavail,
			"Operational account inventory is not configured.", requestID)
		return
	}

	to := s.cfg.Now().UTC()
	from := to.Add(-duration)
	samples, err := store.ConnectionTelemetrySamples(r.Context(), from, to)
	if err != nil {
		s.storeError(w, "connection_telemetry", err, requestID)
		return
	}
	authr := actorAuth(r)
	var inventory []channelstore.Account
	if authr.Global(channelstore.PermissionStatsViewAllResources) {
		inventory, err = accounts.ListOperationalAccounts(r.Context())
	} else if scoped, ok := s.cfg.Accounts.(operationalOwnerAccountReader); ok {
		inventory, err = scoped.ListOperationalAccountsForOwner(r.Context(), authr.UserID())
	} else {
		s.fail(w, http.StatusServiceUnavailable, CodeWorkerUnavail,
			"Statistics account access is not configured.", requestID)
		return
	}
	if err != nil {
		s.storeError(w, "operational_accounts", err, requestID)
		return
	}
	visibleAccounts := make(map[string]struct{}, len(inventory))
	for _, account := range inventory {
		visibleAccounts[account.ID] = struct{}{}
	}
	visibleSamples := make([]channelstore.ConnectionTelemetrySample, 0, len(samples))
	for _, sample := range samples {
		if _, ok := visibleAccounts[sample.AccountID]; ok {
			visibleSamples = append(visibleSamples, sample)
		}
	}
	answer := telemetry.OperationalDashboard(inventory, visibleSamples, from, to, window,
		func(account channelstore.Account) string {
			if s.cfg.AccountStatus == nil {
				return account.Status
			}
			status := s.cfg.AccountStatus(r.Context(), account)
			if status == "" {
				return account.Status
			}
			return status
		})
	for index, account := range inventory {
		answer.Connections[index].ServerName = configuredServerName(s.cfg.Servers, account.ServerKey)
	}
	if statistics, ok := s.cfg.Channels.(operationalAccountStatisticsReader); ok {
		for index := range answer.Connections {
			account := inventory[index]
			stats, err := statistics.AccountStatistics(r.Context(), account.ID, from, to)
			if err != nil {
				s.storeError(w, "operational_account_statistics", err, requestID)
				return
			}
			visibleChannelCount, err := s.visibleAccountManagedChannelCount(
				r.Context(), authr, account.ID)
			if err != nil {
				s.storeError(w, "operational_account_channel_count", err, requestID)
				return
			}
			sendStats := &telemetry.OperationalSends{ChannelCount: visibleChannelCount}
			sendStats.Sent = int64Pointer(stats.SendSent)
			sendStats.Failed = int64Pointer(stats.SendFailed)
			sendStats.Unknown = int64Pointer(stats.SendUnknown)
			sendStats.Pending = int64Pointer(stats.SendPending)
			answer.Connections[index].Sends = sendStats
			sendActivity, sendErrors, err := statistics.AccountSendDetails(
				r.Context(), account.ID, from, to)
			if err != nil {
				s.storeError(w, "operational_account_send_details", err, requestID)
				return
			}
			for _, point := range sendActivity {
				answer.Connections[index].MessageActivitySeries = append(
					answer.Connections[index].MessageActivitySeries,
					telemetry.OperationalSendActivity{
						At:   point.At.UTC().Format(time.RFC3339),
						Sent: point.Sent, Failed: point.Failed,
					})
			}
			for _, record := range sendErrors {
				answer.Connections[index].ErrorHistory = append(
					answer.Connections[index].ErrorHistory,
					telemetry.OperationalError{
						At:          record.At.UTC().Format(time.RFC3339),
						Category:    "send_failed",
						Description: "ارسال پیام با موفقیت انجام نشد.",
						Count:       1,
						Status:      "failed",
					})
			}
			history := telemetry.Aggregate(visibleSamplesForAccount(visibleSamples, account.ID),
				from, to, window)
			answer.Connections[index].AvailabilityPercent = history.Summary.UptimePercent
			if stats.ConnectionSamples > 0 {
				answer.Connections[index].MonitoringSamples = int64Pointer(stats.ConnectionSamples)
				coverage := monitoringCoverageSeconds(
					visibleSamplesForAccount(visibleSamples, account.ID), from, to)
				answer.Connections[index].MonitoringCoverageSecs = int64Pointer(coverage)
			}
			answer.Connections[index].ErrorHistory = mergeOperationalErrors(
				answer.Connections[index].ErrorHistory,
				operationalErrorHistory(visibleSamplesForAccount(visibleSamples, account.ID), from, to))
		}
	}
	writeJSON(w, http.StatusOK, envelope{
		Data: map[string]any{"telemetry": answer},
		Meta: metaFor(requestID, to),
	})
}

func configuredServerName(servers []ServerInfo, serverKey string) string {
	for _, server := range servers {
		if server.Key == serverKey && strings.TrimSpace(server.Name) != "" {
			return strings.TrimSpace(server.Name)
		}
	}
	return ""
}

func (s *Server) visibleAccountManagedChannelCount(ctx context.Context,
	authr *channelstore.Authorizer, accountID string) (*int64, error) {
	store, ok := s.cfg.Channels.(LocalChannelStore)
	if !ok {
		return nil, nil
	}
	if !authr.CanList(channelstore.KindChannel) &&
		!authr.HasAny(channelstore.KindChannel) {
		return nil, nil
	}
	count := int64(0)
	for page := 1; ; page++ {
		query := channelstore.ChannelListQuery{Page: page, PerPage: 100}
		var (
			rows  []channelstore.Channel
			total int
			err   error
		)
		if authr.Global(channelstore.PermissionStatsViewAllResources) {
			rows, total, err = store.ListChannels(ctx, query)
		} else {
			rows, total, err = store.ListChannelsForOwner(ctx, authr.UserID(),
				[]string{accountID}, query)
		}
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			if row.AccountID == accountID &&
				visible(authr, channelstore.KindChannel, channelstore.ActionView, row.ID) {
				count++
			}
		}
		if len(rows) == 0 || page*query.PerPage >= total {
			break
		}
	}
	return int64Pointer(count), nil
}

func monitoringCoverageSeconds(samples []channelstore.ConnectionTelemetrySample,
	from, to time.Time) int64 {
	ordered := append([]channelstore.ConnectionTelemetrySample(nil), samples...)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].SampledAt.Before(ordered[j].SampledAt) })
	var coverage time.Duration
	for index, sample := range ordered {
		if sample.State == channelstore.TelemetryStateUnknown ||
			sample.State == channelstore.TelemetryStateStarting ||
			sample.State == channelstore.TelemetryStateStopping {
			continue
		}
		start := sample.SampledAt
		if start.Before(from) {
			start = from
		}
		end := sample.SampledAt.Add(2 * telemetry.DefaultInterval)
		if index+1 < len(ordered) && ordered[index+1].SampledAt.Before(end) {
			end = ordered[index+1].SampledAt
		}
		if end.After(to) {
			end = to
		}
		if end.After(start) {
			coverage += end.Sub(start)
		}
	}
	return int64(coverage.Seconds())
}

func visibleSamplesForAccount(samples []channelstore.ConnectionTelemetrySample,
	accountID string) []channelstore.ConnectionTelemetrySample {
	result := make([]channelstore.ConnectionTelemetrySample, 0)
	for _, sample := range samples {
		if sample.AccountID == accountID {
			result = append(result, sample)
		}
	}
	return result
}

func operationalErrorHistory(samples []channelstore.ConnectionTelemetrySample,
	from, to time.Time) []telemetry.OperationalError {
	result := make([]telemetry.OperationalError, 0)
	for _, sample := range samples {
		if sample.SampledAt.Before(from) || sample.SampledAt.After(to) || sample.ErrorCode == "" {
			continue
		}
		result = append(result, telemetry.OperationalError{
			At:          sample.SampledAt.UTC().Format(time.RFC3339),
			Category:    sample.ErrorCode,
			Description: "بررسی وضعیت حساب با موفقیت کامل نشد.",
			Count:       1,
			Status:      sample.State,
		})
	}
	if len(result) > 20 {
		result = result[len(result)-20:]
	}
	for left, right := 0, len(result)-1; left < right; left, right = left+1, right-1 {
		result[left], result[right] = result[right], result[left]
	}
	return result
}

func mergeOperationalErrors(first, second []telemetry.OperationalError) []telemetry.OperationalError {
	result := append(first, second...)
	sort.Slice(result, func(i, j int) bool { return result[i].At > result[j].At })
	if len(result) > 20 {
		result = result[:20]
	}
	return result
}

func int64Pointer(value int64) *int64 { return &value }

type operationalAccountReader interface {
	ListOperationalAccounts(context.Context) ([]channelstore.Account, error)
}

type operationalOwnerAccountReader interface {
	ListOperationalAccountsForOwner(context.Context, int64) ([]channelstore.Account, error)
}

type operationalAccountStatisticsReader interface {
	AccountStatistics(context.Context, string, time.Time, time.Time) (channelstore.AccountStatistics, error)
	AccountSendDetails(context.Context, string, time.Time, time.Time) ([]channelstore.AccountSendActivityPoint, []channelstore.AccountSendError, error)
}

func (s *Server) requireGlobal(w http.ResponseWriter, r *http.Request, requestID string,
	permission channelstore.GlobalPermission) bool {
	if actorAuth(r).Global(permission) {
		return true
	}
	s.forbidden(w, requestID)
	return false
}

func connectionTelemetryRange(r *http.Request) (string, time.Duration, bool) {
	values, exists := r.URL.Query()["range"]
	if !exists {
		return "24h", 24 * time.Hour, true
	}
	if len(values) != 1 {
		return "", 0, false
	}
	switch values[0] {
	case "1h":
		return "1h", time.Hour, true
	case "6h":
		return "6h", 6 * time.Hour, true
	case "24h":
		return "24h", 24 * time.Hour, true
	case "7d":
		return "7d", 7 * 24 * time.Hour, true
	case "30d":
		return "30d", 30 * 24 * time.Hour, true
	default:
		return "", 0, false
	}
}

// visibleChannelCount is the local channel list's total for one caller: how many
// managed channels it may view.
//
// It mirrors listLocalChannels' branch exactly, so the dashboard's number and
// the list's meta.total cannot disagree: the global view counts every record
// unless one carries an explicit deny, and without it the count is the records
// with an explicit view:allow.
func (s *Server) visibleChannelCount(ctx context.Context, store LocalChannelStore,
	authr *channelstore.Authorizer) (int, error) {
	_, total, err := store.ListChannelsForOwner(ctx, authr.UserID(), nil, channelstore.ChannelListQuery{
		Page: 1, PerPage: 1,
	})
	return total, err
}
