---
task_id: statistics-monitoring-dashboard-redesign
title: Rebuild Statistics as a permission-aware resource monitoring dashboard
status: VERIFYING
created: 2026-11-27
updated: 2026-11-27
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-27)
---

# Rebuild Statistics as a permission-aware resource monitoring dashboard

## A. Metadata

The user explicitly approved this exact handoff on 2026-11-27. Implementation
is authorized within §B/§D only. The existing checkout is heavily modified and
contains partially implemented, uncommitted Statistics/connection-telemetry
work; preserve all unrelated and generated user files. Implementation is in
progress. After the user challenged the hardware configuration message, the
hardware monitoring slice was implemented automatically; the complete
cross-resource monitoring dashboard remains incomplete.

## B. Requirements

### Problem

`/admin/stats` is currently a Telegram connection status page backed by
connection telemetry. It is gated by the existing `stats.view` permission and
does not provide a cross-resource Statistics experience for Telegram accounts,
WordPress websites, message outcomes, and server resources.

### Desired behavior

- Keep `/admin/stats`, rename the page/navigation/document title to «آمار», and
  make it available to every authenticated user.
- Provide URL-backed time range and four tabs: overview, Telegram accounts,
  WordPress websites, and hardware resources. The hardware tab and data are
  absent unless the caller has `stats.view_hardware`.
- Add exactly two new independent global permissions:
  `stats.view_all_resources` and `stats.view_hardware`. The first widens
  Telegram/WordPress statistics visibility only; the second grants hardware
  visibility only. Both are denied by default and grantable in create/edit UI.
- Apply authorization before aggregation using existing resource ownership and
  per-resource visibility rules. Do not disclose unauthorized rows, totals,
  chart points, averages, or identifiers.
- Persist real monitoring history and logical publish outcomes; never synthesize
  chart values or invoke external checks from dashboard reads/refresh.
- Reuse the daemon lifecycle, SQLite migration/repository patterns, Telegram
  worker/RPC boundary, safe WordPress client, React Router/resource cache,
  Persian RTL UI, and existing UI primitives.
- Expose only curated user-facing DTOs; never expose raw errors, worker/session
  details, credentials, transport configuration, internal IDs, or diagnostic
  data.
- Update standalone OpenAPI and contract tests for every changed/new route.

### Acceptance criteria

- [ ] The default tab is «کلی», range defaults to 24h, and selection is URL-backed.
- [ ] Every authenticated caller can open the page; unauthorized direct API
      requests do not return restricted data.
- [ ] `stats.view_all_resources` and `stats.view_hardware` are independent in
      permission editing, API authorization, and all four permission combinations.
- [ ] Overview and Telegram/WordPress tabs show only caller-visible resources.
- [ ] Telegram state history, current state, freshness, account-specific
      response-time samples, incidents, delivery outcomes and errors use real
      persisted observations and truthful definitions.
- [ ] WordPress connectivity and credential verification use safe read-only
      integration requests; failure and authentication status remain distinct.
- [x] CPU, memory and disk metrics are collected in the daemon's actual
      resource environment, stored durably, bounded/aggregated, and hidden from
      callers without hardware permission. Linux reads cgroup-v2 CPU/memory and
      the filesystem containing the daemon data directory; unavailable readings
      are stored as null. Live deployment metrics remain unverified.
- [ ] Monitoring is independent of browser traffic; checks are bounded,
      cancellable, non-overlapping and do not probe disabled resources.
- [ ] Page, APIs, permissions, localization/RTL, stale/error/empty/loading states,
      pagination, privacy and relevant responsive/accessibility behavior have
      automated coverage.
- [ ] Existing authorized behavior, migration history, WordPress SSRF guards,
      Telegram client isolation and publish authorization remain intact.
- [ ] Focused tests, OpenAPI tests, relevant builds and regressions are run and
      reported honestly; embedded assets are synchronized only through a safe
      non-destructive process.

### Out of scope

- Replacing the global admin shell or unrelated pages.
- Exposing infrastructure diagnostics or adding Prometheus/Grafana/Redis.
- Browser-triggered health checks, Telegram message reads, publishing, account
  reauthentication, or WordPress mutations.
- Granting any permissions beyond the two specified.

## C. Code discovery

### Relevant files

| Path | Role today |
| --- | --- |
| `web/apps/web/app/routes/_panel/stats.tsx` | Current route, `stats.view` gate, time range and connection-status UI; no four-tab dashboard. |
| `web/apps/web/app/routes.ts`, `web/apps/web/app/lib/nav.ts` | Panel route registration and shared permission-filtered navigation. Stats currently uses `access.stats`. |
| `web/apps/web/app/lib/session.ts`, `web/apps/web/app/lib/types.ts` | `/auth/me` access and API response types. |
| `web/apps/web/app/components/administrators/permissions-dialog.tsx`, `web/apps/web/app/lib/admin-permissions.ts` | Existing grant editor; currently includes a single «آمار اتصال» / `stats.view` grant. |
| `web/packages/ui/src/components/{tabs,table,select}.tsx` | Existing local Base UI/shadcn-style primitives. No local Chart component or Recharts dependency was found. |
| `internal/channelstore/permission.go` | Permission catalog includes `stats.view` and `servers.view`; neither requested new permission exists. |
| `internal/gateway/stats.go`, `internal/gateway/users.go` | Existing dashboard count and `GET /local/stats/telemetry` handlers. Telemetry requires `stats.view`; page data is not the requested multi-resource contract. |
| `internal/telemetry/{collector,aggregate,operational}.go` | Uncommitted current implementation collects eligible Telegram worker `Health` samples every 30s, aggregates 90 days, and produces fleet/per-account connection views. |
| `internal/channelstore/{connection_telemetry,account_statistics,send_operations,publish_operations,wordpress}.go` | Current SQLite telemetry, account-scoped send counts, logical send records, publishing records and site ownership/storage. |
| `internal/runtime/runtime.go`, `cmd/telesync/runtime.go` | Start/stop telemetry beside supervisor and automation; runtime wires account inventory and worker registry. |
| `internal/worker/worker.go`, `internal/gotdclient/manager.go` | Worker `Health` is status-oriented; current telemetry measures daemon→worker RPC duration, not Telegram response time. Gotd is only imported by `gotdclient`. |
| `internal/wordpress/client.go` | `Probe` uses authenticated GET `/wp-json/wp/v2/settings`, existing URL/SSRF policy, timeout, no proxy and no redirects; no persistent site monitoring exists. |
| `internal/gateway/wordpress.go`, `internal/gateway/access.go`, `internal/gateway/stats.go` | Site owner listing and `visible()` per-site authorization patterns. |
| `internal/channelstore/migrate.go` | Forward-only migration list. Current dirty tree adds migration 26 for connection telemetry; never rewrite it or another applied migration. |
| `docs/openapi.yaml`, `docs/docs.go`, `docs/operational_stats_openapi_test.go` | Standalone API source, embedded spec, and current operational-stats contract; these are uncommitted work in this checkout. |
| `web/apps/web/app/routes/_panel/stats-operational.test.tsx`, `internal/gateway/stats_operational_test.go` | Existing tests for the in-progress Telegram-only operational page and API. |
| `.agents/handoffs/admin-stats-operational-telemetry.md`, `.agents/handoffs/redesign-admin-stats-for-administrators.md` | Existing user-owned approved handoffs, both `VERIFYING`; neither authorizes this broader feature. Preserve them. |

### Symbols and contracts

- `channelstore.GlobalPermission.Valid()` / `GlobalPermissions()` — source of
  grantable global permission keys.
- `gateway.Server.connectionTelemetryStats()` — requires existing
  `PermissionStatsView`, validates `1h|6h|24h|7d|30d`, aggregates stored samples,
  and resolves current status via the daemon callback.
- `telemetry.Collector.Collect()` — bounded worker-health collection, every
  30 seconds by default, 10-second check timeout, concurrency 8; persists
  connection samples and prunes after 90 days.
- `telemetry.OperationalDashboard()` — combines all supplied account inventory,
  per-account stored samples and a current-status callback.
- `channelstore.Store.AccountStatistics()` — currently counts `sent`/`failed`
  message-send operations and connection samples; caller must verify ownership.
- `channelstore.SendOperation` — logical send statuses include queued,
  processing, retrying, sent, failed, and unknown; request idempotency avoids
  duplicate logical sends.
- `wordpress.Client.Probe()` — current safe authenticated read checks settings;
  it does not independently express connectivity and authentication/permission
  states in a persisted statistics model.
- `channelstore.Store.ListWordPressSitesForOwner()` and gateway `visible()` —
  ownership and per-site view patterns. No hardware collection/store was found.

### Dependencies and call paths

- Existing: daemon runtime → `telemetry.Collector` → `ListRunnerAccounts` →
  actual account worker `Health` RPC → SQLite → protected telemetry API →
  `/admin/stats`. The persisted latency measures daemon-worker communication,
  not Telegram RTT.
- Existing: page loader → `requireSession`/`access.stats` → cached telemetry
  resource; manual refresh bypasses resource freshness but only reads stored
  monitoring results.
- Existing WordPress check: registration → `WordPressClient.Probe` →
  guarded authenticated GET; management list filters owner, and item access
  uses per-site `visible()`.
- Existing sends: gateway acceptance → durable `message_send_operations` →
  worker/publisher terminal result; account stats currently count those records.
  Automation/webhook executions have separate durable workflow/delivery state
  and must be reconciled without double-counting logical publishes.
- Proposed: authorized visible-resource queries → backend aggregation and safe
  dashboard DTOs; independent collectors persist Telegram, WordPress and
  hardware samples. The GET endpoints never make external calls.

### Graphify findings

- `graphify-out/graph.json` currently contains 12,408 nodes and **0 edges**;
  `graphify-out/GRAPH_REPORT.md` is dated 2026-11-09. `graphify stats` is
  unsupported and no Graphify MCP `graph_stats` tool is available. A broad
  query located candidate files but was truncated/noisy. Graph relationships
  and freshness against `053a02791a90de7defd51391172d88cf0c51cd39` are
  unverified; all load-bearing facts above were checked in source.
- Graphify output and cache are dirty user work; no graph rebuild was attempted.

### Constraints that apply

- This handoff is the only authorization channel; stop until the user explicitly
  approves its exact name. No production code may be changed in preparation.
- Recheck the heavily modified worktree before implementation; preserve all
  existing files, staged/unstaged state and generated panel assets.
- TDD, behavior-first Go seams, `gateway.visible()` deny-by-default semantics,
  local resource IDs before channel permission checks, and independent Telegram
  client paths are mandatory.
- Current Stats implementation and uncommitted tests are user work; do not
  overwrite them. Existing `stats.view` is currently an active grant and API
  check; the new requirement says every authenticated user can open Statistics.
- Follow `telesync-admin-ui` route/cache/table/RTL contracts and
  `api-documentation` for API/OpenAPI changes.
- Update `.agents/memory/STATE.md` and append `.agents/memory/LOG.md` after
  implementation; preserve product status unless it actually changes.

### Unknowns / risks

- **Permission compatibility:** existing `stats.view` currently gates the page
  and telemetry API and is editable. The new page must not require it. Decide in
  implementation whether to retain it as an inert/deprecated stored grant for
  compatibility or remove its editor/API use; do not silently broaden any other
  route. Do not add a third new permission.
- **Telegram measurement:** current Health RPC latency is not account-specific
  Telegram service latency. The worker-facing `Telegram` interface and gotd
  manager must be inspected for a safe, low-cost read-only operation through the
  already-authenticated worker/session; no duplicate session or guessed latency
  is acceptable.
- **Account assignments:** account ownership is present; confirm whether there
  is an explicit account assignment model beyond ownership before implementing
  “own or explicitly assigned.” Do not infer access from channel grants.
- **Publish accounting:** establish whether `publish_operations` or
  `message_send_operations` is authoritative for each manual/automation path,
  terminal outcomes, retries and attribution to the account that actually sent.
  Current `AccountStatistics` is not proof that both workflows are fully
  represented.
- **WordPress permissions:** existing `Probe`’s settings endpoint may be
  unavailable to lower-privilege but otherwise valid publishing users. Determine
  a safe read-only operation that separates unauthenticated, invalid credentials,
  insufficient permissions and network failure without claiming publishing
  permission unless verified.
- **Hardware/container scope:** no existing metrics provider was found.
  Deployment limits and “environment Telesync runs in” are not resolved by
  current code/config. Verify supported deployment modes and container limits
  before selecting a dependency or denominator.
- **Multiple daemon instances:** no collector lease/leader coordination was
  verified. Establish deployment topology and prevent duplicated polling or
  duplicate event recording where multi-instance operation is supported.
- **Resource access:** WordPress has owner and per-site grants; Telegram
  accounts have owners; channel-level visibility applies to channel identities.
  Define authorization and all-resource query paths before any aggregation.
- **Presentation dependencies:** Recharts and a local shadcn Chart component
  were not found by targeted manifest/file searches. Verify actual package
  manifests/lockfile before proposing a compatible dependency; do not assume
  installation availability.
- **Embedded assets:** `internal/panel/files` has extensive dirty generated
  assets and the normal build script mirrors/prunes. Safe additive asset
  synchronization remains unknown.

## D. Implementation plan

1. Re-read current `git status`, both existing Stats handoffs, and affected
   source. Establish current migration/version, ownership/assignment model,
   deployment topology, supported gotd read-only probe, and publish-record
   attribution. Do not treat prior handoff approval or its `VERIFYING` code as
   approval for this redesign.
2. Define permission compatibility and API DTO/endpoint contracts. Add tests
   for the four independent permission combinations, every-authenticated-user
   page access, backend resource scopes, no pre-aggregation leakage, direct-ID
   denial, and no hardware request/response when unauthorized.
3. Implement permission catalog, `/auth/me`, administrator create/edit
   checkboxes, nav visibility, and resource-scope repository seams. Keep
   all-resource and hardware access independent; preserve owner/per-site/channel
   checks and any required operator policy.
4. Extend SQLite only with new forward migrations. Add durable schemas/repo
   tests for state/latency samples, WordPress checks, resource samples,
   publishing outcomes where existing durable operations do not suffice,
   aggregation/retention, restart survival and indexes. Preserve existing
   telemetry history and migration 26.
5. Implement daemon-owned collectors through existing runtime runner lifecycle:
   Telegram account-specific authenticated read through worker; WordPress
   guarded read-only probe; CPU/RAM/disk scoped to actual runtime limits.
   Add timeouts, bounded concurrency, no overlap, cancellation, disabled-resource
   skips, safe classifications, staleness, incidents, deduplication and recovery
   tests. Keep frontend refresh read-only.
6. Implement dedicated safe statistics API responses and backend-side
   authorization. Validate ranges/filters/pagination, aggregate only permitted
   resource sets, preserve channel visibility, omit internal IDs/raw data, and
   update `docs/openapi.yaml` plus contract tests.
7. Replace the Telegram-only `/admin/stats` content with the four-tab,
   permission-aware Persian RTL dashboard. Reuse existing page, tabs, cards,
   table, pagination, select, progress, skeleton/empty/error, cache and theme
   conventions. Introduce compatible Recharts shadcn components only after
   verifying dependency/version, and split tab/detail requests appropriately.
8. Add frontend behavior tests for URL range/tab state, tab visibility, account
   expansion, filters, backend pagination, error states, refreshing, private
   data absence, RTL and keyboard behavior. Run focused tests before production
   work in each phase; then focused Go/OpenAPI/web checks and broad regressions.
9. Inspect the exact embed build effects and current dirty output. Only update
   embedded assets if a non-destructive path can preserve user work; otherwise
   report the unsynchronized status explicitly. Update `STATE.md` and `LOG.md`.

### Must not change

- `/admin/stats` route unless architectural necessity is demonstrated.
- Existing migrations, saved telemetry, safe WordPress HTTP policy, or worker
  process/session isolation.
- Unrelated application features, panel shell, or generated user assets.
- Monitoring reads into writes; no page visit may trigger external probes.
- External API contracts without explicit consumer inspection and OpenAPI
  compatibility updates.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `internal/channelstore/statistics_dashboard_permissions_test.go` | `TestStatisticsDashboardPermissionsAreIndependent` | Both new keys are grantable and distinct. | FAIL (genuine Red) | `go test ./internal/channelstore -run '^TestStatisticsDashboardPermissionsAreIndependent$' -count=1` |
| `web/apps/web/app/routes/_panel/statistics-dashboard-red.test.tsx` | `statistics page is named for cross-resource statistics and exposes its four tabs` | Requires renamed page and main resource tabs. | FAIL (genuine Red) | `node scripts/test-responsive.mjs app/routes/_panel/statistics-dashboard-red.test.tsx` from `web/apps/web` |
| Same | `an authenticated user can open Statistics without either optional permission` | Page access must not depend on `stats.view` or hardware permission. | FAIL (genuine Red) | Same command |
| `internal/gateway/stats_permission_test.go`, `internal/gateway/stats_operational_test.go` | Existing Stats permission/inventory/privacy tests | Current dirty-tree behavior to preserve/reconcile; not sufficient for the new matrix. | Existing tests; not run in this preparation | `go test ./internal/gateway -run 'Stats|OperationalStats' -count=1` |
| `web/apps/web/app/routes/_panel/stats-operational.test.tsx` | Existing Stats UI tests | Current in-progress Telegram-only UX; adapt only after approval and preserve valid assertions. | Existing tests; not run in this preparation | `node scripts/test-responsive.mjs app/routes/_panel/stats-operational.test.tsx` |

Implementation must add behavior tests for scope filtering, all four permission
combinations, Telegram and WordPress monitoring semantics, actual publishing
outcomes, hardware calculations/limits/retention, privacy, and frontend states;
the preparation Red set is intentionally a small representative slice, not
coverage of the full feature.

## F. Red-phase evidence

- `go test ./internal/channelstore -run '^TestStatisticsDashboardPermissionsAreIndependent$' -count=1`
  - Exit code: `1`.
  - Failure: `stats.view_all_resources is not a grantable global permission`.
  - Genuine Red: test compiled and `GlobalPermission.Valid()` asserted the
    requested missing catalog entry; no production code was modified.
- `node scripts/test-responsive.mjs app/routes/_panel/statistics-dashboard-red.test.tsx`
  - Exit code: `1`; tests compiled and ran (0/2 passed).
  - Failures: rendered page lacks «آمار»/cross-resource tabs; the authenticated
    loader returns `forbidden` when `access.stats` is false.
  - Genuine Red: current route title and `stats.view` gating contradict explicit
    new requirements; tests assert user-visible behavior.
- No environment failures occurred in the focused Red runs. No broad test suite,
  build, live daemon, authenticated browser, Telegram, or WordPress check was
  run during preparation.

## G. Implementation instructions

1. Begin only after explicit approval naming
   `statistics-monitoring-dashboard-redesign.md`.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this handoff,
   `tdd-go`, `telesync-admin-ui`, and `api-documentation`.
3. Recheck the dirty tree and user-owned files before edits. The current Stats,
   telemetry, permissions, API docs, tests and generated assets are not clean
   baseline files.
4. Rerun the exact Red commands in §F and compare results. Continue behavior-first
   in scoped phases; expand tests before each collector/API/UI implementation.
5. Record every actual check and any unsupported metric in §I/§J. Do not claim a
   metric operational unless it is collected, durably stored where required,
   authorized, and displayed with real values.

## H. Validation

- Focused Go: permission, channelstore migration/repository, telemetry,
  runtime/collector, worker/gotd read-only probe, gateway authorization and
  WordPress monitoring tests.
- Contract: `go test ./docs ./internal/gateway -run 'OpenAPI|ScalarDocs|Stats' -count=1`.
- Frontend: focused stats, nav, permission editor, responsive/RTL/accessibility,
  then panel and full web tests; web typecheck/build and UI package typecheck.
- Repository: `gofmt -l .`, `go vet ./...`, `go test ./... -count=1`,
  `go build ./...`, `git diff --check`.
- Distinguish current dirty-worktree failures from proven baseline failures.
  Browser/live verification is separate and must be reported as unverified if
  unavailable.

## I. Progress

- [x] Discovery completed (Graphify unavailable/stale; source verified)
- [x] Plan written
- [x] Tests written (§E)
- [x] Red verified (§F)
- [x] Approved by user
- [x] Implementation started
- [x] Targeted access/UI/API contract tests passed
- [ ] Regression tests passed
- [ ] Validation complete → status `DONE`

## J. Final notes

### Implemented in this session

- Added `stats.view_all_resources` and `stats.view_hardware` as grantable global
  permission keys. Retained `stats.view` as a deprecated recognized grant for
  stored-data compatibility, but removed it from the permission editor and
  Statistics access decision. The editor exposes exactly the two requested
  new grants; `/auth/me` reports independent `stats_all_resources` and
  `stats_hardware` summaries.
- Made `/admin/stats` and its navigation entry available to authenticated users.
  Added URL-backed `tab` state with default `overview`, 24-hour default range,
  overview/Telegram/WordPress tabs, and a hardware tab hidden unless
  `stats.view_hardware` is granted. The current Telegram view reuses real
  persisted worker-health telemetry; the overview/site counts reuse the
  existing dashboard counts endpoint.
- Scoped the existing connection-telemetry endpoint to caller-owned accounts
  unless `stats.view_all_resources` is granted. Samples are filtered to that
  inventory before aggregation. Added owner-scoped repository listing.
  Existing dashboard counts can count all WordPress sites for Statistics
  callers with `stats.view_all_resources`, without changing management-route
  authorization.
- Updated OpenAPI access summaries/telemetry semantics and focused tests.
- Added a daemon-owned hardware collector at a 30-second cadence with 90-day
  bounded retention, SQLite migration 28 and repository, Linux cgroup-v2 CPU
  and memory readings plus data-directory filesystem capacity. Unavailable
  platform/runtime readings persist as null rather than invented values.
  Runtime wiring starts collection independently of browser traffic.
- Added `GET /api/v1/local/stats/hardware`, range aggregation capped at 120
  buckets, `stats.view_hardware` authorization independent of
  `stats.view_all_resources`, OpenAPI schema, and an RTL dashboard summary/history
  view. Replaced all user-facing hardware “not configured” copy with automatic
  collection and honest waiting/unavailable states.
- The WordPress tab still shows only the existing authorized site count, not
  connection/authentication history. Publish outcomes are not aggregated.

### Validation observed

- Passed:
  - `go test ./internal/channelstore -run 'StatisticsDashboardPermissionsAreIndependent|ListOperationalAccounts' -count=1`
  - `go test ./internal/gateway -run 'StatisticsPermissionsAreIndependent|AuthenticatedUserCanReadOwnOperationalStats|AllResourcesStatisticsPermission|OperatorRetainsOperationalStatsAccess|ConnectionTelemetry|OperationalStats' -count=1`
  - `go test ./docs -run '^TestOperationalStatsOpenAPIContractDocumentsLivePerConnectionData$' -count=1`
  - Hardware repository retention, collector persistence/null behavior, API
    permission independence, and Stats OpenAPI contract tests.
  - Hardware dashboard responsive tests: 4/4; full focused panel test script:
    246/246; responsive suite: 68/68.
  - `npm run typecheck` (passed in the latest run), `npm run build`,
    `go vet ./...`, `go build ./...`, and `git diff --check`.
  - Focused responsive dashboard/telemetry/permission tests: 16/16.
  - Focused navigation/permission tests: 25/25.
- Not green:
  - `go test ./... -count=1` fails across many areas of this heavily modified
    worktree, including OpenAPI route inventory, channel/account authorization,
    automation, and gotdclient. Gateway dashboard-count tests also fail. There
    is no clean baseline to determine which failures predate this session.
  - `go test ./docs -run 'OpenAPI|ScalarDocs' -count=1` fails existing canonical
    local-channel route assertions; the focused operational Stats OpenAPI test
    passes.
- Linux hardware collector source was cross-compiled only; it was not executed
  in the production container. No live browser, Telegram, WordPress site, or
  multi-instance daemon verification was run. No dependency was added.
  Generated embedded assets were not intentionally synchronized or cleaned.

### Remaining before DONE

- Persist and collect WordPress reachability/authentication observations;
  distinguish network failure, invalid credentials, and insufficient privileges
  using the guarded WordPress client.
- Verify metric values inside the supported Docker/Linux cgroup-v2 deployment
  and determine whether multi-instance collection coordination is required.
- Add truthful logical publish outcome/error aggregation across manual and
  automation paths without retries or duplicate counts.
- Add migrations/repository/retention/restart coverage only where existing
  durable stores do not already satisfy those requirements.
- Complete cross-resource/four-way authorization tests, URL-backed range/tab
  tests, WordPress/publishing UI, filters, pagination, states, and privacy tests.
- Resolve dirty-tree dashboard/OpenAPI failures or compare with a clean
  baseline; run relevant full regression checks.

Handoff status remains `VERIFYING`; the feature is incomplete. Preserve all
existing uncommitted work and generated assets.
