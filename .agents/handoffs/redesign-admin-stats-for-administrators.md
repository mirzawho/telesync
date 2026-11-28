---
task_id: redesign-admin-stats-for-administrators
title: Redesign admin stats as a clear Telegram operational status page
status: VERIFYING
created: 2026-11-26
updated: 2026-11-26
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-26)
---

# Redesign admin stats as a clear Telegram operational status page

## A. Metadata

This handoff covers the expanded scope in the user's 2026-11-26 request. It
supersedes the earlier anonymous fleet-dashboard direction for `/admin/stats`,
but does not edit or replace
`.agents/handoffs/admin-stats-operational-telemetry.md`. That earlier handoff's
approval does not authorize this per-connection, separately permissioned,
end-user UX.

The user explicitly approved this exact handoff on 2026-11-26. The required Red
tests were rerun against the approved baseline and still fail at the missing
behavior; the operator-bypass test passes. Implementation is now authorized
within §B/§D only.

## B. Requirements

### Problem

The current page at `web/apps/web/app/routes/_panel/stats.tsx` presents
anonymous fleet aggregates, four technical KPI cards, abstract charts, bucketed
incidents, error classifications, and a long explanation of sampling and
calculation details. It has no live per-connection status. The API route
`GET /api/v1/local/stats/telemetry` only reads saved history and uses
`servers.view`; no `stats.view` permission exists yet.

### Desired behavior

- Make the first screen answer in plain Persian and under five seconds:
  whether Telegram is working, whether there is a current problem, and whether
  the administrator needs to act.
- Put one overall status first, then compact per-connection rows/cards with
  safe labels, live state, freshness, and actionable recent-problem summaries.
- Distinguish connected, reconnecting, disconnected, authentication required,
  worker unavailable, stale monitoring, and insufficient history. A monitoring
  failure must not be shown as a Telegram outage; an empty history must not
  hide a current connection state.
- Present range-specific outages, duration/recovery, recurring problems,
  understandable errors, and quality labels. Use a simple connection timeline
  and quality visualization only when history supports them.
- Keep the five existing time ranges and manual refresh for historical data;
  current live state must remain independent of the selected range.
- Keep engineering detail out of the default view. Remove technical
  methodology prose and P95 from the primary experience. Optional details may
  retain useful raw metrics/error codes behind a collapsed “جزئیات فنی” section;
  otherwise keep those metrics available in the backend only.
- Preserve the daemon-owned collector, historical samples, and aggregation
  needed for diagnostics. Collection must remain independent of browser/API
  activity; reads must not write or perform Telegram actions.
- Add a distinct, grantable/revocable global `stats.view` permission. Enforce it
  in the telemetry API, `/auth/me` access summary, administrator permission
  editor, and shared desktop/mobile navigation. Keep deployment-operator
  service authorization working. `servers.view` remains the permission for the
  existing server-status/list route and does not imply `stats.view`.
- Do not expose session data, credentials, full phone numbers, owner identities,
  server keys/endpoints, raw worker errors, or other unneeded account details.
  Use a curated, safe connection label and existing masking helpers where
  appropriate.
- Keep the separate dashboard-count route unchanged. Update the standalone
  OpenAPI contract and contract tests for permission/response changes.

### Acceptance criteria

- [x] A healthy page immediately says `همه‌چیز درست کار می‌کند`, shows that
      Telegram is connected, summarizes connection quality in plain language,
      and makes “no recent outage/error” clear.
- [x] Partial and total outages identify which safe-labeled connection is
      affected, how long it has been down, and whether a past issue recovered.
- [x] Authentication-required, worker-unavailable, stale-monitoring, and
      insufficient-history cases are distinguishable and have honest,
      non-technical text.
- [x] Recent problems and error categories are human-readable; raw internal
      codes do not appear in the default view.
- [x] No primary-view copy/card/chart requires understanding RPC, P95,
      telemetry, sampling, probes, known ranges, or statistical bucket counts.
- [x] No large empty chart is shown when there is not enough history; current
      connection state remains visible.
- [x] The range selector changes historical data only; the page shows a simple
      per-connection status timeline and connection-quality chart when data
      exists.
- [x] Each authorized connection row remains separate; a failure in one
      connection does not get attributed to another.
- [x] Only `stats.view` grants Stats access; `servers.view` alone is denied.
      Grant/revoke takes effect on the next API request without a new token;
      `/auth/me`, editor, navigation, and direct-route behavior agree.
- [x] The deployment-operator service authorizer retains Stats access.
- [x] Tests cover healthy, degraded, partial outage, complete outage,
      authentication required, worker unavailable, stale monitoring, sparse
      history, transitions/recovery, errors, permissions, and privacy.
- [x] Existing useful collection/retention behavior remains. No Telegram ping,
      publishing, read marking, or other side effect is introduced.
- [ ] OpenAPI, targeted tests, broader regression checks, and an authenticated
      browser review are recorded. The contract and source-level checks are
      recorded; the embedded bundle is still on the old Stats contract and no
      authenticated browser is available. Do not claim live Telegram
      verification unless it is actually performed.

### Out of scope

- Removing persisted worker-health history or the existing 90-day retention
  implementation.
- Adding a new charting dependency before checking the existing UI primitives.
- Treating daemon-to-worker health-call latency as proven Telegram network RTT.
- Exposing raw account/owner/server/session values to make rows easier to label.
- Changing `/api/v1/local/stats/dashboard` collection counts or `/api/v1/telegram`
  server-list authorization.
- Rebuilding/pruning dirty embedded panel assets without first establishing a
  safe additive synchronization path.

## C. Code discovery

### Relevant files

| Path | Role today |
| --- | --- |
| `web/apps/web/app/routes/_panel/stats.tsx` | Current `/admin/stats` route, loader, aggregate cards, technical copy, SVG charts, incident/error buckets, and empty states. |
| `web/apps/web/app/lib/types.ts` | `TelemetryDashboard` currently models only anonymous fleet summary/series/incidents/errors. |
| `web/apps/web/app/lib/nav.ts` | Shared desktop/mobile nav; Stats currently uses `servers` access. |
| `web/apps/web/app/lib/session.ts` | `/auth/me` user/access contract and session cache. |
| `web/apps/web/app/components/administrators/permissions-dialog.tsx` | Global permission tabs/groups and checkboxes. |
| `web/apps/web/app/lib/admin-permissions.ts` | Global permission labels, normalization, serialization, and report groups. |
| `internal/channelstore/permission.go` | Global permission constants/catalog/validation and operator authorization model. No `stats.view` exists. |
| `internal/gateway/users.go` | Permission update validation and serialization routes. |
| `internal/gateway/auth.go` | `GET /api/v1/auth/me` currently returns `access.servers`, not `access.stats`. |
| `internal/gateway/stats.go` | Historical-only telemetry endpoint; currently requires `servers.view` and calls `telemetry.Aggregate`. |
| `internal/gateway/telemetry.go` | Shared `requireServersView`; keep this for `/api/v1/telegram`, add Stats-specific authorization rather than repurposing it globally. |
| `internal/telemetry/collector.go` | Daemon-owned immediate/30-second collection and 90-day pruning, independent of HTTP. |
| `internal/telemetry/aggregate.go` | Fleet-level time-weighted uptime, latency, incident buckets, safe error counts, and unknown gaps. |
| `internal/channelstore/runner_accounts.go` | `ListRunnerAccounts` excludes connecting, authentication-required, disabled, removed, quarantined, and incomplete-session accounts. It is not a complete status-page inventory. |
| `cmd/telesync/runtime.go` | `accountRunnerStatus` maps supervisor phases and worker `Health` into live account states. |
| `internal/channelstore/telegram_accounts.go` | Account records/listing, owner scope, account identity, masked phone and remote display metadata. |
| `internal/rpc/rpc.go` | `rpc.Health` contains worker state, authorization, transport/process details, owner/account IDs, timestamps, and free-text `LastError`; curate before exposing any fields. |
| `docs/openapi.yaml`, `docs/openapi_test.go` | Standalone API source and structural tests; route permission/response documentation must change with implementation. |
| `internal/channelstore/stats_permission_test.go` | New behavior-first global permission/grant test. |
| `internal/gateway/stats_permission_test.go` | New API deny/grant/revoke/operator permission tests. |
| `internal/gateway/stats_operational_test.go` | New per-connection live/history/freshness/privacy tests. |
| `docs/operational_stats_openapi_test.go` | New contract test for the expanded Stats API. |
| `web/apps/web/app/routes/_panel/stats-operational.test.tsx` | New user-facing healthy/outage/empty/monitoring/error UX tests. |
| `web/apps/web/app/lib/stats-permission.test.ts` | New permission-editor normalization/grant/revoke test. |
| `web/apps/web/app/lib/nav-stats-permission.test.ts` | New permission-filtered desktop/mobile navigation test. |
| `web/apps/web/app/components/administrators/stats-permission.test.tsx` | New dedicated permission-control rendering test. |

### Symbols and contracts

- `connectionTelemetryStats()` — GET-only historical telemetry route; currently
  checks `requireServersView`, loads stored samples, and emits an anonymous
  `telemetry.Dashboard`.
- `telemetry.Collector.Run()` — samples immediately, then periodically; do not
  make the collector dependent on page visits.
- `Store.ListRunnerAccounts()` — returns only worker-eligible accounts; using it
  as the page's only inventory omits states the page must explain.
- `accountRunnerStatus(ctx, account, supervisor, workers)` — runtime mapping of
  supervisor phase/worker health to current account status.
- `accountViewOf()` — existing live account view includes `server_key`,
  remote identity, masked phone, and last-error code. Do not reuse it wholesale
  for Stats.
- `GlobalPermissions()` / `GlobalPermission.Valid()` — source of valid
  grantable global permissions; `/local/users/{id}/permissions` rejects unknown
  values.
- `/auth/me` — global grants are serialized under `permissions.global`;
  navigation reads a separate `access` summary. Current summary contains
  `servers`, not `stats`.
- Operator-service authorization bypasses persisted permission checks; tests
  must preserve it. No separate persisted super-admin role was found.

### Dependencies and call paths

- Current UI: `/admin/stats` loader → `/auth/me` → `access.servers` guard →
  `/api/v1/local/stats/telemetry` → `requireServersView` → stored samples only
  → fleet `Aggregate` → technical dashboard.
- Current collection: daemon runtime → background collector → eligible account
  list → account-keyed worker `Health` RPC → SQLite sample store; no HTTP
  request is required.
- Current live status path: daemon config's `AccountStatus` callback →
  `accountRunnerStatus` → supervisor state and, for running workers, a worker
  health call.
- Permission edit path: administrator editor → `PUT /local/users/{id}/permissions`
  → global permission validation/store → next request authorizer; `/auth/me`
  serializes fresh grants for each authenticated request.
- Proposed Stats path: auth → `stats.view` → complete curated connection
  inventory/live state plus per-connection persisted history → user-facing
  summaries and history. Keep worker/store failures distinct from Telegram
  disconnects and do not expose unfiltered `rpc.Health` or account structs.

### Graphify findings

- The saved graph reports 12,408 nodes, 57,031 links, and 32 communities, but
  `graph_stats` is unavailable and `graphify stats` is unsupported. Earlier
  targeted queries were noisy/truncated and did not establish usable call edges
  or freshness against this baseline.
- Treat the graph as a locator only. The relationships above were checked
  against source and tests. Source is authoritative.

### Constraints that apply

- Follow `.agents/workflows/implement-handoff.md` only after explicit approval
  naming this handoff; use behavior-first Go tests and the existing test seams.
- Keep application `stats.view` separate from Telegram capabilities and
  `servers.view`. Deny by default, re-read permissions on every request, and
  preserve service-authorizer bypass.
- Preserve existing worker isolation, safe error classification, retention,
  unknown gaps, and read-only HTTP behavior. Never invent measurements or turn
  missing samples into a down state.
- Mask secrets/phones with existing helpers. Do not expose session, phone in
  clear, account owner, server key/endpoint, username, or free-text errors
  without an explicit need and authorization.
- Update `docs/openapi.yaml` and contract tests for permission/response
  changes. Do not hand-edit generated pages.
- The worktree is heavily modified/uncommitted. Treat unrelated and generated
  panel assets as user work; do not reset, prune, or overwrite them.

### Unknowns / risks

- **Metric semantics:** `collector.sample()` measures elapsed time around the
  daemon-to-worker `Health` RPC. It is not a Telegram network ping. Showing it
  as “کیفیت اتصال تلگرام” could mislead. Decide whether to label only
  worker-response quality (with compact clarification), keep it in technical
  details, or add an independently approved Telegram-side measurement. No
  Telegram ping is authorized by this task.
- **Quality thresholds:** no verified production latency distribution was
  inspected. Any excellent/good/average/slow thresholds are proposals until
  checked against this actual local health-call metric. Do not silently present
  arbitrary cutoffs as facts. A non-connected state or repeated failed checks
  may be labeled unstable, but the recurrence window/count needs a documented
  rule.
- **Safe row identity:** existing account DTOs expose fields (including
  `server_key`, remote identity, and last-error code) that must not be copied
  into Stats wholesale. Choose a safe human-readable label using an existing
  masked value or a curated display name; ensure operators can still tell two
  connections apart without exposing owner/account secrets.
- **Inventory coverage:** the collector intentionally excludes
  authentication-required/disabled/removed/quarantined rows. Define which
  configured account statuses appear and how disabled/removed rows are
  separated, rather than calling them missing telemetry or silently omitting
  them.
- **Freshness/current check:** the page needs an honest `آخرین بررسی`. A saved
  sample timestamp may be stale; a live status lookup timestamp is only valid
  when that check actually succeeded. Do not display a fabricated “seconds
  ago”.
- **Status aggregation:** define precedence for mixed connections, all
  disconnected, all worker-unavailable, authentication-required, and empty
  inventory. Monitoring-unavailable must not be conflated with a Telegram
  outage.
- **Live environment:** missing-sample root cause, daemon/database state,
  browser rendering, account-label privacy, and actual Telegram behavior remain
  unverified. Graph state is incomplete as noted above.
- **Embedded bundle:** generated `internal/panel/files` assets are already
  dirty and their provenance is unresolved; building/mirroring may remove
  unrelated outputs.

## D. Implementation plan

1. **Permission contract** — add `stats.view` to the Go global-permission
   catalog/validator and frontend permission types/labels/editor/report.
   Expose `access.stats` in `/auth/me`, enforce it only on Stats API/page, and
   wire navigation to `stats`; leave `/api/v1/telegram` on `servers.view`.
   Verify grant/revoke reads fresh permissions and operator bypass remains.
2. **Curated API inventory/live state** — add a narrow read seam for the
   configured accounts relevant to this page; do not use
   `ListRunnerAccounts()` as the complete list. Combine current status from the
   existing runtime callback with freshness/history without leaking
   `rpc.Health` fields or raw account metadata. Represent worker unavailable,
   auth required, stale, and no history as different states.
3. **Per-connection history/summary** — extend the telemetry aggregation/API
   contract to preserve independent connection histories, state transitions,
   resolved/active outage durations, recent safe errors, and range-specific
   totals. Keep existing persisted samples and collector cadence/retention.
   Unknown gaps stay unknown. Define overall health precedence and derived
   quality rules; calibrate thresholds against the actual metric before
   displaying a quality label.
4. **`web/apps/web/app/lib/types.ts` and `stats.tsx`** — replace technical
   metric-first layout with overall status, short summary, compact per-connection
   rows, human-readable current quality/status, last outage/error summaries,
   simple timeline and quality history when present, and collapsed technical
   details only if useful. Keep range and refresh controls. Translate safe
   internal error codes; distinguish Stats API failure from Telegram outage.
5. **OpenAPI/UI contract tests** — update `docs/openapi.yaml` and its tests,
   update prior telemetry tests whose old `servers.view`/fleet-only contract is
   superseded, and extend UI tests for healthy, degraded, partial/full outage,
   stale/no-history, safe errors, range changes, and permission behavior.
6. **Validate and review** — run focused channelstore/gateway/telemetry/docs
   tests, focused panel tests, web typecheck/build, OpenAPI contract tests,
   `go test ./...`, `go vet ./...`, `go build ./...`, `gofmt -l .`, and
   `git diff --check`; classify unrelated dirty-tree failures honestly. Review
   the page in an authenticated browser at desktop and mobile sizes if the
   environment allows. Do not run an unsafe embedded mirror; report its status.

### Must not change

- The collector's browser-independent operation, persisted history, retention,
  safe error codes, and unknown-gap semantics.
- The separate dashboard count endpoint and `servers.view` behavior for
  configured server status.
- Worker/client isolation, Telegram capability checks, or any publish/read
  side effects.
- Existing dirty generated assets or unrelated user changes.
- Public API fields with account/session/owner/server identity unless a narrow,
  explicitly authorized contract requires a curated safe value.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `internal/channelstore/stats_permission_test.go` | `TestStatsViewIsAGrantableGlobalPermission` | Catalog validity and persistent grant authorization. | FAIL: `stats.view` is unknown. | `go test ./internal/channelstore -run '^TestStatsViewIsAGrantableGlobalPermission$' -count=1` |
| `internal/gateway/stats_permission_test.go` | `TestServersViewDoesNotGrantOperationalStats` | Prove `servers.view` alone is denied and makes no live checks. | FAIL: current endpoint returns 200. | `go test ./internal/gateway -run '^TestServersViewDoesNotGrantOperationalStats$' -count=1` |
| `internal/gateway/stats_permission_test.go` | `TestStatsViewCanBeGrantedAndRevokedWithoutIssuingANewToken` | Grant, `/auth/me`, API access, revoke, and same-token denial. | FAIL: permission update rejects `stats.view`. | `go test ./internal/gateway -run '^TestStatsViewCanBeGrantedAndRevokedWithoutIssuingANewToken$' -count=1` |
| `internal/gateway/stats_permission_test.go` | `TestOperatorRetainsOperationalStatsAccess` | Preserve deployment-operator service authorization. | PASS in focused combined run. | `go test ./internal/gateway -run '^TestOperatorRetainsOperationalStatsAccess$' -count=1` |
| `internal/gateway/stats_operational_test.go` | `TestOperationalStatsReturnsLiveConnectionWithoutHistory` | Live/auth-required state remains visible without persisted history. | FAIL: response has no connection rows. | `go test ./internal/gateway -run '^TestOperationalStatsReturnsLiveConnectionWithoutHistory$' -count=1` |
| `internal/gateway/stats_operational_test.go` | `TestOperationalStatsDistinguishesStaleMonitoringFromNoHistory` | Distinguish stale history from no history/worker unavailable. | FAIL: response has no per-connection rows. | `go test ./internal/gateway -run '^TestOperationalStatsDistinguishesStaleMonitoringFromNoHistory$' -count=1` |
| `internal/gateway/stats_operational_test.go` | `TestOperationalStatsKeepsPerConnectionTransitionsIncidentsLatencyAndErrors` | Keep events/latency/errors isolated per connection and curate identity. | FAIL: response has no per-connection rows. | `go test ./internal/gateway -run '^TestOperationalStatsKeepsPerConnectionTransitionsIncidentsLatencyAndErrors$' -count=1` |
| `docs/operational_stats_openapi_test.go` | `TestOperationalStatsOpenAPIContractDocumentsLivePerConnectionData` | Document `stats.view`, live status, freshness, history, transitions, recovery. | FAIL: contract still documents anonymous `servers.view` aggregates. | `go test ./docs -run '^TestOperationalStatsOpenAPIContractDocumentsLivePerConnectionData$' -count=1` |
| `web/apps/web/app/routes/_panel/stats-operational.test.tsx` | `the stats loader requires stats.view, not servers.view` | Direct-route permission behavior. | FAIL: loader returns forbidden for stats-only access. | `node scripts/test-responsive.mjs app/routes/_panel/stats-operational.test.tsx` |
| `web/apps/web/app/routes/_panel/stats-operational.test.tsx` | `insufficient history is a compact empty state that keeps current status visible` | Current status plus concise empty history. | FAIL: connection row is absent. | `node scripts/test-responsive.mjs app/routes/_panel/stats-operational.test.tsx` |
| `web/apps/web/app/routes/_panel/stats-operational.test.tsx` | `healthy dashboard answers the main questions without engineering terminology` | First-screen healthy summary, quality, freshness, no technical-first copy. | FAIL: current page has no such summary. | `node scripts/test-responsive.mjs app/routes/_panel/stats-operational.test.tsx` |
| `web/apps/web/app/routes/_panel/stats-operational.test.tsx` | `a partial outage identifies the affected connection and translates its history` | Identify affected connection, downtime, recent problem, friendly error text. | FAIL: current page has no per-connection history. | `node scripts/test-responsive.mjs app/routes/_panel/stats-operational.test.tsx` |
| `web/apps/web/app/routes/_panel/stats-operational.test.tsx` | `a complete outage is more prominent than a partial connection problem` | Complete-outage hierarchy and affected connections. | FAIL: current page has no live status. | `node scripts/test-responsive.mjs app/routes/_panel/stats-operational.test.tsx` |
| `web/apps/web/app/routes/_panel/stats-operational.test.tsx` | `unavailable monitoring is not presented as a Telegram outage` | Honest monitoring failure state. | FAIL: current page has no monitoring-state distinction. | `node scripts/test-responsive.mjs app/routes/_panel/stats-operational.test.tsx` |
| `web/apps/web/app/components/administrators/stats-permission.test.tsx` | `the administrator editor exposes a dedicated stats.view control` | Dedicated grant UI. | FAIL: no Stats permission tab/control exists. | `node scripts/test-responsive.mjs app/components/administrators/stats-permission.test.tsx` |
| `web/apps/web/app/lib/stats-permission.test.ts` | `stats.view is available in the administrator permission editor and can be revoked` | Frontend permission normalize/serialize/toggle. | FAIL: `stats.view` has no label/normalization. | `node scripts/test-automation.mjs app/lib/stats-permission.test.ts` |
| `web/apps/web/app/lib/nav-stats-permission.test.ts` | `stats navigation follows stats.view independently of servers.view` | Shared desktop/mobile navigation follows Stats access only. | FAIL: Stats is still keyed to `servers`. | `node scripts/test-automation.mjs app/lib/nav-stats-permission.test.ts` |

## F. Red-phase evidence

- Command: `go test ./internal/channelstore -run '^TestStatsViewIsAGrantableGlobalPermission$' -count=1`
- Exit code: `1` (test compiled; assertion failed)
- Failure excerpt:
  ```
  --- FAIL: TestStatsViewIsAGrantableGlobalPermission
      stats_permission_test.go:13: stats.view is not recognized as a global permission
  ```
- Command: `go test ./internal/gateway -run '^(TestServersViewDoesNotGrantOperationalStats|TestStatsViewCanBeGrantedAndRevokedWithoutIssuingANewToken|TestOperatorRetainsOperationalStatsAccess|TestOperationalStats)' -count=1`
- Exit code: `1` (tests compiled; operator-access test passed)
- Failure excerpt:
  ```
  GET stats with only servers.view = 200, want 403
  grant stats.view = 400: unknown global permission "stats.view"
  stats response has no per-connection data
  ```
- Command: `go test ./docs -run '^TestOperationalStatsOpenAPIContractDocumentsLivePerConnectionData$' -count=1`
- Exit code: `1` (test compiled; required expanded contract assertions failed)
- Command: `node scripts/test-responsive.mjs app/routes/_panel/stats-operational.test.tsx app/components/administrators/stats-permission.test.tsx`
- Exit code: `1`; 7 tests compiled and all failed on missing expected behavior.
- Command: `node scripts/test-automation.mjs app/lib/stats-permission.test.ts app/lib/nav-stats-permission.test.ts`
- Exit code: `1`; 2 tests compiled and both failed on missing Stats permission/nav behavior.
- These are behavior Reds, not compile or infrastructure failures. The
  implementation remains unchanged. The deployment-operator test is explicitly
  retained as a passing behavior.
- Live daemon/database/Telegram and authenticated browser checks were not run.

## G. Implementation instructions

1. Verify authorization: the user must explicitly approve
   `redesign-admin-stats-for-administrators.md`. The previous approval for the
   narrower anonymous telemetry handoff is insufficient.
2. Re-read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this handoff,
   `.agents/skills/tdd-go/SKILL.md`, and the API-documentation skill. Preserve
   all unrelated dirty work.
3. Confirm baseline commit and working tree; rerun only the Red tests in §E/F
   and compare with this evidence.
4. Implement §D in order. Keep tests behavior-first; adjust prior Stats tests
   whose old `servers.view` and anonymous-fleet contract is intentionally
   superseded. Do not change collector semantics to make the UI appear healthy.
5. Run §H validation, including updated OpenAPI tests and browser review where
   available. Record exact commands, results, and limitations in §I/§J.

## H. Validation

- Targeted: tests in §E plus the existing telemetry/channelstore/runtime/API
  tests affected by the response/permission contract.
- Regression: `go test ./...`; `npm test --workspace web`; `npm run typecheck`
  and `npm run build --workspace web`.
- Static: `gofmt -l .`, `go vet ./...`, `go build ./...`, `git diff --check`;
  OpenAPI contract tests and docs generation/checks if applicable.
- UX: authenticated desktop/mobile review of healthy, partial outage,
  complete outage, monitoring-unavailable, and sparse-history states.
- Done only when all acceptance criteria in §B are checked, regressions are
  assessed against the dirty worktree, and §J records what actually passed.

## I. Progress

- [x] Discovery completed (Graphify limitations recorded; source verified)
- [x] Plan written
- [x] Tests written (§E)
- [x] Red verified (§F)
- [x] Approved by user
- [x] Implementation started
- [x] Targeted tests passed
- [x] Regression checks run; failures and their dirty-tree context recorded
- [ ] Validation complete → status `DONE`

## J. Final notes

Implemented the `stats.view` permission and `/auth/me` summary, curated
per-connection current status/history, the operational Stats page, editor and
navigation wiring, OpenAPI contract, and behavior tests. Quality labels do not
use daemon-to-worker Health RPC latency; no Telegram RTT is claimed. The
all-authentication-required state is separately labeled and asks the
administrator to sign in rather than calling it a Telegram outage. Connection
cards show recent outage counts, start/recovery times, and durations.

Focused channelstore/telemetry/gateway tests pass; the Stats OpenAPI contract
tests pass; responsive Stats/editor/navigation tests pass (34/34); the
permission/navigation test suite passes (23/23); `go vet ./...`, `go build
./...`, web production build, scoped gofmt/Prettier, and `git diff --check`
pass. Full `go test ./... -count=1` fails in the dirty worktree in docs
canonical-local-channel assertions, many gateway tests (including separate
dashboard-count and route/authz fixtures), and gotd sticker readback. Full
`npm test --workspace web` reaches the automation suite with 206/212 passing;
six source-server-picker tests fail. `npm run typecheck` reports two
`WorkflowDraft.sourceChannels` errors in automation tests. These wider failures
are not proven against a clean baseline.

The embedded Stats chunk was inspected and still uses `servers.view` and the
old Stats page. The normal embed script is a mirror that prunes files, while
generated embedded assets already contain extensive dirty user work; it was not
run. The production web build contains the updated Stats page, but it is not yet
synchronized into the daemon's embedded bundle. No authenticated browser
review, live daemon/database, or Telegram verification was available. Preserve
the worktree and keep this handoff `VERIFYING` until safe asset synchronization
and UI review are resolved.
