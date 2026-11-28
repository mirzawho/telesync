---
task_id: admin-stats-operational-telemetry
title: Permission-controlled anonymous Telegram operations dashboard
status: VERIFYING
created: 2026-11-26
updated: 2026-11-26
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-26)
---

# Permission-controlled anonymous Telegram operations dashboard

## A. Metadata

The user explicitly approved this exact handoff on 2026-11-26. Source
implementation and task-focused validation are complete. The daemon's generated
panel bundle could not be safely refreshed without overwriting dirty user-owned
assets; broader dirty-worktree regression and frontend typecheck also remain
red, so this handoff is VERIFYING.

## B. Requirements

### Problem

The existing `GET /api/v1/local/stats/dashboard` reports permission-aware
collection counts only. It has no persistent operational history. The current
admin panel has no `/admin/stats` page. Worker health is currently read on
demand; textual connection-transition logs are not a durable telemetry source.

### Desired behavior

- Add a dedicated RTL admin page at `/admin/stats` for Telegram connection
  history, uptime, worker-health latency, incidents, and categorized connection
  errors.
- Keep collection independent of HTTP requests and browser activity. Persist
  observations in the daemon-owned SQLite store so the history survives daemon
  and browser restarts.
- Support exactly `1h`, `6h`, `24h`, `7d`, and `30d`; aggregate on the backend.
  Default to `24h` when no range is supplied. Provide a force-refresh action.
- Reuse the existing global `servers.view` permission for the API and navigation.
  **Visibility decision confirmed by the user:** return fleet-level aggregates
  only. Never return account IDs, owner IDs, server keys, endpoints, usernames,
  phone numbers, or raw worker error text.
- Collect a health observation every 30 seconds. Retain samples for 90 days.
  These are proposed operating defaults; no runtime configuration knob was
  requested.
- Define `mean_latency_ms` and `p95_latency_ms` as successful daemon-to-worker
  `Health` RPC round-trip times, not Telegram network RTT.
- Define `uptime_percent` over intervals with known observations only.
  Connected intervals count as up; known non-connected states count as down.
  Missing workers and observation gaps longer than two polling intervals are
  unknown, not downtime. With no observations, uptime and latency are `null`,
  and histories are empty rather than fabricated zeros.
- Define an incident as an observed transition from connected to a known
  non-connected state, resolved by a later connected observation. Group error
  statistics by a small safe classification; do not persist or expose raw
  `LastError` strings. Error counts represent failed health observations, while
  incidents represent outage episodes.
- Include documented collection cadence, retention, latency/uptime semantics,
  incident/error definitions, and unknown-state handling in the served API
  reference.
- Render complete loading, empty/unknown, error, and success states. Keep the
  existing dashboard-count page separate and add no chart dependency unless
  implementation proves one is necessary.

### Acceptance criteria

- [x] A daemon-owned collector records observations without browser/API traffic.
- [x] Observations and derived history persist across store/daemon restarts and
      are pruned after the documented retention period.
- [x] The server aggregates each supported range; invalid ranges return 400.
- [x] The API requires authentication and `servers.view`; denied users receive
      403 and do not trigger worker calls.
- [x] API/UI expose only anonymous aggregate data and safe error categories.
- [x] Uptime, latency, incidents, errors, empty data, and unknown gaps follow the
      definitions above.
- [x] `/admin/stats` is registered, permission-filtered in desktop/mobile
      navigation, and renders all loading/empty/error/success states.
- [x] OpenAPI and its contract tests describe the new route and semantics.
- [ ] Focused backend/frontend tests and required regression checks pass.

### Out of scope

- Per-account or per-owner telemetry views.
- Message, publishing, automation, HTTP request, or general application error
  analytics; the requested error statistics are Telegram worker-health errors.
- Telegram `Ping` calls or claims of end-to-end Telegram RTT.
- Changing the existing dashboard collection-count endpoint.
- Adding a user-editable permission. `servers.view` is the existing permission.

## C. Code discovery

### Relevant files

| Path | Role today |
| --- | --- |
| `internal/gateway/stats.go` | Existing permission-aware collection counts at `/api/v1/local/stats/dashboard`; not historical telemetry. |
| `internal/gateway/gateway.go` | Root API dispatch, gateway config, and shared auth flow. Dirty in the current worktree. |
| `internal/gateway/users.go` | Local API route dispatch, including the dashboard-count route. Dirty in the current worktree. |
| `internal/gateway/telemetry.go` | `requireServersView`; reuses `servers.view` and currently protects configured-server identity/status. |
| `internal/gateway/servers.go` | On-demand configured-server health responses. The account-keyed worker registry is deliberately not queried for global configured-server rows. |
| `internal/rpc/rpc.go` | `rpc.Health` carries current state, process start/uptime, last success, and last error. |
| `internal/worker/worker.go` | `Service.Health` reports the worker's current health. |
| `internal/gotdclient/manager.go` | `ManagerOptions.OnEvent` is a formatted log callback for connection transitions, not a durable typed event stream. |
| `cmd/telesync/runtime.go` | Opens the one daemon-owned SQLite store, builds the account worker registry, discovers `ListRunnerAccounts`, and calculates account status on demand. `runAccountWorkerProcess` currently sends manager events to logs. Dirty in the current worktree. |
| `internal/runtime/runtime.go` | `RunDaemon` starts the supervisor and optional automation runner independently of HTTP requests; natural place to supervise another background runner. Dirty in the current worktree. |
| `internal/channelstore/telegram_accounts.go` | Account rows currently keep current status/last-connected fields; no time-series history API. |
| `internal/channelstore/migrate.go` | Ordered SQLite migrations. The current dirty worktree adds versions 24 and 25; do not edit an applied migration or assume its uncommitted changes are part of `HEAD`. |
| `web/apps/web/app/routes.ts` | React Router children under the panel; no `stats` route today. |
| `web/apps/web/app/lib/nav.ts` | Shared desktop/mobile destinations; current access model omits `servers` from `NavAccess`. |
| `web/apps/web/app/lib/session.ts` | `/auth/me` access summary already includes `servers`. |
| `web/apps/web/app/lib/app-resources.ts` | Shared resource cache exposes `ensureAppResource` and force-refresh `refreshAppResource`. |
| `web/apps/web/app/lib/automation-nav.test.ts` | Existing route-matching and navigation test harness, run by `scripts/test-automation.mjs`. |
| `docs/openapi.yaml`, `docs/openapi_test.go` | Existing standalone OpenAPI source and contract tests are untracked user work in this checkout; inspect and preserve them during implementation. |

### Symbols and contracts

- `gateway.Server.requireServersView()` — returns 403 unless the caller has
  `channelstore.PermissionServersView`.
- `rpc.Health` — state/authorization/transport plus `StartedAt`, current worker
  `UptimeSeconds`, `LastSuccessAt`, and a free-text `LastError`.
- `channelstore.Store.ListRunnerAccounts(ctx)` — daemon-side inventory used for
  account worker restoration.
- `gateway.Registry.Worker(key)` — resolves the currently registered account
  worker; worker calls implement `Health(context.Context) (rpc.Health, error)`.
- `runtime.BackgroundRunner` — existing `Run(context.Context) error` seam used
  to run work independently of browser/API activity.
- `refreshAppResource(token, path, query)` — bypasses the shared resource
  freshness window for a user-requested refresh.
- `channelstore.PermissionServersView` — existing `servers.view` global right;
  `/auth/me` exposes the matching `access.servers` flag.

### Dependencies and call paths

- Today: dashboard loader → `/local/stats/dashboard` → `gateway.serveAPI` →
  `serveLocal` → `dashboardStats` → local stores; it only counts collections.
- Today: daemon `runDaemon` → opens one SQLite store → registers account RPC
  clients → `runtime.RunDaemon`; worker health otherwise runs when a user/API
  requests it.
- Today: gotd connection transition → formatted `OnEvent` callback → worker
  logger. This is not persisted history and must not be parsed as telemetry.
- Proposed: daemon telemetry runner → account inventory + account worker
  registry → bounded `Health` RPC probes → minimal SQLite samples; no browser
  request participates.
- Proposed API: `GET /api/v1/local/stats/telemetry?range=24h` → authentication →
  `requireServersView` → server-side range aggregation → anonymous response.
- Proposed UI: `/admin/stats` loader → `ensureAppResource`; range changes select
  a supported query, and refresh uses `refreshAppResource`.

### Graphify findings

- Existing graph JSON reports 12,408 nodes, 57,031 links, and 32 communities
  (previously recorded from JSON; no `graph_stats` tool is available).
- Vocabulary expansion used `stats`, `telemetry`, `supervisor`, `lifecycle`,
  `worker`, `uptime`, and `status`. A broad Graphify query found the supervisor,
  telemetry helper, and relevant tests. `--context call` returned only locator
  nodes, not usable call edges.
- Graph freshness against `HEAD` is unverified and the top-level report is
  older than the graph. Source and tests, not inferred graph edges, are the
  evidence below.
- `graphify stats` returned `unknown command 'stats'`; no Graphify MCP
  `graph_stats` tool is exposed in this session.

### Constraints that apply

- One daemon owns SQLite; workers do not own the channel database. Preserve the
  isolated per-account worker/RPC boundary.
- Collection must not depend on an open browser. The API read remains
  side-effect-free; only the daemon collector writes samples.
- Never expose raw error text, account identity, server key, endpoint, phone, or
  credentials. Aggregate globally and deny by default behind `servers.view`.
- Never infer downtime from missing evidence. Do not claim Telegram RTT from a
  local worker-health RPC measurement.
- Add a new migration after the latest migration in the actual implementation
  worktree; do not rewrite applied migrations.
- Route/contract changes require `docs/openapi.yaml` and contract-test updates.
- Keep the current uncommitted routing, gateway, runtime, supervisor, migration,
  frontend, documentation, and embedded-panel work intact.
- Use TDD, preserve existing seams, and update `STATE.md`/`LOG.md` when the
  implementation is later completed.

### Unknowns / risks

- The 30-second cadence and 90-day retention are explicit proposed defaults,
  chosen to cover the required 30-day range with restart-safe history. They are
  not currently configurable.
- The latency metric is worker-health RPC latency, not a Telegram network
  measurement; the UI/docs must say so.
- Availability across a fleet with a changing number of accounts needs
  time-weighted aggregation over known per-account intervals. Gaps longer than
  two poll intervals must be excluded as unknown.
- A failed health RPC and a health response in a non-connected state need
  distinct safe error classification. Never persist `rpc.Health.LastError`
  verbatim.
- The telemetry table uses an opaque account reference internally to correlate
  samples. It must not be included in API DTOs, logs, incidents, or UI.
- The dirty worktree includes migration 24/25 and major route/runtime changes;
  their authorship and final integration status are not established. Recheck
  before any implementation edits.
- Full page-state UI tests are not part of this Red set yet; implementation
  must add loader/component tests for range selection, force refresh, loading,
  empty/unknown, API error, and populated chart/incident/error states before
  production UI code.

## D. Implementation plan

1. **`internal/channelstore/migrate.go` and new channelstore telemetry methods**
   — add a new migration after the actual current schema version. Create
   `connection_telemetry_samples` with `account_id`, `sampled_at`, `state`,
   nullable `latency_ms`, and safe `error_code`; add range/account indexes and
   useful constraints. Do not store owner IDs, server keys, endpoints, usernames,
   phone numbers, or free-text errors. Add append/query/prune methods and
   validation, ordering, restart, retention, and time-window tests. Prune
   observations older than 90 days without modifying applied migrations.
2. **New `internal/telemetry` collector and tests** — implement a
   `Run(context.Context) error` background collector with an injected clock,
   interval, account inventory, worker-health registry, and sample repository.
   Probe immediately and then every 30 seconds, use bounded concurrency, avoid
   overlapping cycles, verify worker/account identity, measure only successful
   `Health` RPC round-trip latency, and map failures to a fixed safe error-code
   set. No raw `LastError` strings or account identifiers in logs/output.
   Define unknown gaps and incident opening/resolution in tested helpers.
3. **`cmd/telesync/runtime.go` and `internal/runtime/runtime.go`** — wire the
   collector to the daemon's account store/worker registry; add an optional
   telemetry background runner to `DaemonOptions`, start it beside supervisor
   and automation, and cancel/await it on both normal shutdown and server error.
   Add tests proving the runner is active without an HTTP request and stops
   cleanly.
4. **`internal/gateway`** — add
   `GET /api/v1/local/stats/telemetry`, default `range=24h`, accept exactly
   `1h|6h|24h|7d|30d`, reject other query values, and require `servers.view`.
   Aggregate on the server into a summary, bucketed series, anonymous incident
   rows, and safe error-code counts. Return null uptime/latency and empty
   histories when no observations exist. Never return account/owner identifiers,
   keys, endpoint details, or raw error strings. Test permission denial, all
   ranges, invalid parameters, populated aggregates, incidents, unknown gaps,
   no-data semantics, and output privacy.
5. **`docs/openapi.yaml` and docs contract tests** — document the new protected
   route, range enum/default, response and error statuses, plus collection,
   retention, worker-health latency, time-weighted uptime, incidents, error
   categories, and unknown handling. Keep the `/docs` spec root-mounted.
6. **`web/apps/web`** — add the `/stats` child route/page, a `servers` access
   filter in shared navigation, RTL title/description, range controls, refresh,
   responsive aggregate cards/charts/incidents/error summaries, and explicit
   loading/empty/error/success states. Use the existing UI/theme and resource
   cache; do not add a chart dependency by default. Add frontend tests for the
   loader and rendered states; update the standard test runner if needed.
7. **Validation and memory** — run focused Go/OpenAPI/frontend tests, full
   `go test ./...`, `go vet ./...`, `go build ./...`, `gofmt -l .`, frontend
   tests/typecheck/build, and `git diff --check`. Record actual outcomes, update
   `STATE.md` and append `LOG.md`, and update product status only if its status
   changes.

### Must not change

- Do not change or fold the existing collection-count endpoint into this
  operational telemetry API.
- Do not expose per-account history or relax `servers.view`.
- Do not add a browser-driven telemetry write or parse worker log text.
- Do not expose `rpc.Health.LastError`, credentials, phone numbers, account
  identities, configured server keys, or endpoint values.
- Do not weaken unknown-state, partial-failure, or custom/official client
  isolation behavior.
- Do not overwrite/delete any existing dirty file, generated panel bundle, or
  OpenAPI source.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `internal/channelstore/connection_telemetry_test.go` | `TestConnectionTelemetrySamplesPersistAcrossStoreRestart` | Requires the durable sample table, safe columns, and sample survival after reopening SQLite. | PASS: focused package run | `go test ./internal/channelstore -run 'ConnectionTelemetry' -count=1` |
| `internal/gateway/connection_telemetry_test.go` | `TestConnectionTelemetryStatsRequiresServersView` | No `servers.view` must be 403. | PASS | `go test ./internal/gateway -run '^TestConnectionTelemetry' -count=1` |
| `internal/gateway/connection_telemetry_test.go` | `TestConnectionTelemetryStatsRejectsUnsupportedRange` | Unsupported `range=2h` must be 400 `invalid_input`. | PASS | Same gateway command |
| `internal/gateway/connection_telemetry_test.go` | `TestConnectionTelemetryEmptyRangesAreUnknownNotZero` | All five windows must return 200; absent history has null uptime/latency and empty series/incidents/errors, with no identity fields. | PASS | Same gateway command |
| `docs/connection_telemetry_openapi_test.go` | `TestConnectionTelemetryOpenAPIContract` | Requires protected range route and documented measurement/retention semantics and statuses. | PASS | `go test ./docs -run '^TestConnectionTelemetryOpenAPIContract$' -count=1` |
| `web/apps/web/app/lib/automation-nav.test.ts` | `the stats destination is limited to callers with servers.view` | Navigation exposes stats only to the existing permission. | PASS | `node scripts/test-automation.mjs app/lib/automation-nav.test.ts` from `web/apps/web` |
| `web/apps/web/app/lib/automation-nav.test.ts` | `the admin stats page resolves at /admin/stats` | Real React Router route table resolves the dedicated page. | PASS | Same frontend command |
| `web/apps/web/app/routes/_panel/stats.test.tsx` | Stats loader, refresh, denied controls, and empty/unknown/error/populated rendering | Verifies range selection/default, permission gating, refresh, privacy, and truthful page states. | PASS: 6/6 | `node scripts/test-responsive.mjs app/routes/_panel/stats.test.tsx` |

## F. Red-phase evidence

- `go test ./internal/channelstore -run '^TestConnectionTelemetry' -count=1`
  - Exit code: `1`.
  - Failure excerpt:
    ```
    connection_telemetry_test.go:24: connection telemetry table is not installed: sql: no rows in result set
    ```
  - Genuine Red: production package and test compile; the assertion reaches the
    current SQLite schema and finds no durable telemetry table.
- `go test ./internal/gateway -run '^TestConnectionTelemetry' -count=1`
  - Exit code: `1`.
  - Failure excerpts:
    ```
    GET telemetry status = 404, want 403
    GET unsupported range status = 404, want 400
    GET telemetry status = 404, want 200
    ```
  - Genuine Red: package compiles; the requested API route is not registered.
    The tests assert denial, invalid-range behavior, all supported windows, and
    truthful no-data semantics.
- `go test ./docs -run '^TestConnectionTelemetryOpenAPIContract$' -count=1`
  - Exit code: `1`.
  - Failure excerpt:
    ```
    connection_telemetry_openapi_test.go:19: GET /api/v1/local/stats/telemetry is missing
    ```
  - Genuine Red: docs package and YAML parse; the route contract is absent.
- `node scripts/test-automation.mjs app/lib/automation-nav.test.ts`
  - Exit code: `1`; 21 tests ran, 19 passed and exactly the two new stats
    assertions failed.
  - Failure excerpts:
    ```
    servers.view makes operational stats reachable
    /admin/stats resolves without a 404
    ```
  - Genuine Red: esbuild compiled the test bundle and existing tests passed;
    the new destination and route are absent.
- `gofmt -l` on the three new Go test files returned no files. `git diff --check`
  on the new tests and modified nav test passed.
- No production code was edited and no broad regression suite was run.
- There were no environment/infrastructure failures in the focused Red runs.

## G. Implementation instructions

1. Verify that the user explicitly approved this exact handoff. Otherwise stop
   at `AWAITING_APPROVAL`.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this file, and
   `.agents/skills/tdd-go/SKILL.md`.
3. Confirm the baseline commit still exists. Recheck the extensively dirty
   worktree and rerun the focused Red commands before editing. Preserve all
   pre-existing files, especially the untracked OpenAPI/docs work and migration
   24/25 changes.
4. Continue behavior-first: add collector/store aggregation and frontend page
   state tests before their production implementations. Existing Red assertions
   may be changed only to fix a demonstrated test bug; document any such change.
5. Execute §D in order and record actual results in §I and §J.

## H. Validation

- Targeted: the §E test commands plus focused collector/runtime/store tests.
- Regression: `go test ./... -count=1`; frontend standard test suite,
  `npm run typecheck`, and `npm run build` in `web/apps/web`.
- Static/docs: `gofmt -l .`, `go vet ./...`, `go build ./...`,
  `git diff --check`, and `go test ./docs ./internal/gateway -run
  'OpenAPI|ScalarDocs|ConnectionTelemetry' -count=1`.
- Do not describe a sandbox skip as a pass; record failures in this dirty tree
  without attributing them to this change unless proven.
- Done when all §B acceptance criteria are checked and the actual verification
  results are recorded.

## I. Progress

- [x] Discovery completed
- [x] Plan written
- [x] Tests written (§E)
- [x] Red verified (§F)
- [x] Approved by user
- [x] Implementation started
- [x] Targeted tests passed
- [ ] Regression tests passed
- [ ] Validation complete → status `DONE`

## J. Final notes

Implemented migration 26 and SQLite sample APIs; the daemon collector and
aggregation; independent runtime wiring; the `servers.view`-protected anonymous
telemetry API and OpenAPI contract; and the RTL `/admin/stats` page with
permission-filtered navigation, ranges, manual refresh, charts, incident/error
summaries, and explicit loading, empty, unknown, forbidden, and error states.

Task-focused checks pass: `go test ./internal/channelstore ./internal/telemetry
./internal/runtime ./cmd/telesync -count=1`, gateway telemetry tests, the
telemetry OpenAPI contract test, frontend stats tests (6/6), navigation/route
tests (21/21), panel tests (204/204), and the web production build. `go vet
./...`, `go build ./...`, `git diff --check`, and formatting checks for the
task's Go and frontend files pass.

The full regression is not green in this extensively modified worktree:
`go test ./... -count=1` fails in docs (separate channel-copy and canonical
local-channel OpenAPI expectations), gateway (authorization/route and fixture
failures), and gotdclient (sticker readback). The full web test command stops
in automation with 6 unrelated dirty-tree source-server-picker tests failing
(206/212 pass in that suite). `npm run typecheck` reports two unrelated
`WorkflowDraft.sourceChannels` errors in `workflow-form.test.tsx`; `npm run
build` passes. `gofmt -l .` still lists six files elsewhere in the dirty tree.
These failures are not proven baseline and are not attributed to this change.
`web/scripts/build-panel.mjs` is a mirror: it overwrites generated paths and
deletes embedded files absent from the new build. Because `internal/panel/files`
already contains dirty user-owned generated assets and no additive staging path
exists, the embed step was deliberately skipped. The daemon's current embedded
bundle therefore does not yet contain this page. No live browser/daemon/Telegram
verification was performed.
