---
task_id: refactor-telegram-account-statistics-ui
title: Refactor Telegram Accounts Statistics UI
status: VERIFYING
created: 2026-11-28
updated: 2026-11-28
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-28)
---

# Refactor Telegram Accounts Statistics UI

## A. Metadata

The current checkout has extensive dirty and untracked work. Preserve all
unrelated and generated files. Implementation is gated on explicit user
approval naming this handoff.

## B. Requirements

### Problem

The Telegram tab currently shows six KPIs including response time, repeats
identity and selected-range information, has no configured server name, renders
decimal uptime, and repeats operational data across the collapsed card and its
details. Its send chart is a time-series Bar chart and the details include
response-time, connection-stability, and error-history sections.

The overview send total is blank for a legitimate zero-count account. The
frontend only aggregates sends if every connection has a non-null `sends.sent`;
the telemetry API currently leaves all send counts null when a successful
per-account query finds zero operations. The API does distinguish query errors
(the handler returns an error) from a successful zero-row aggregate, so the
missing zero is an API DTO construction issue, not evidence of a failed read.

### Desired behavior

- Keep exactly five Telegram KPIs; remove response-time presentation.
- Render account identity and configured server display name from existing
  account/configuration data, without a per-account request or displaying the
  pseudonymous connection ID as identity.
- Keep a compact collapsed summary with integer-rounded localized uptime,
  send/error counts, last check, status timeline and details toggle.
- Keep supplemental detail metrics in a compact grid and use a responsive
  donut Pie chart of mutually exclusive send states (sent/failed/unknown/queued)
  for the selected range. Exclude zero-value slices, show counts and
  percentages, total in the center, legend, and an empty state when no data
  exists.
- Remove response-time chart, repeated stability section and error-history UI;
  preserve backend historical storage and API collection mechanisms.
- Preserve truthful zero / unavailable / failed distinctions and account
  isolation. Preserve other Statistics tabs, selected range, refresh, RTL,
  Persian digits, loading/error/empty states, and existing chart dependencies.

### Acceptance criteria

- [ ] Five overview KPIs only; no response-time KPI or chart.
- [ ] A real account display name/handle and configured server name are used
      when available; safe, meaningful fallbacks are used otherwise.
- [ ] Server identity is resolved in the existing telemetry response, not via
      N+1 browser requests; no account IDs, endpoints, credentials or private
      identity fields are exposed.
- [ ] Successful zero-send aggregation serializes observed zero counts;
      unavailable data remains null/unavailable and read errors remain errors.
- [ ] Account summaries retain identity, server, status, integer uptime, sends,
      errors, last check, status timeline and details toggle, without duplicated
      range or response time.
- [ ] Expanded details contain only the six requested supplementary metrics and
      a real-data status donut chart; no separate status-count cards.
- [ ] RTT, stability-history and error-history sections are absent from the UI;
      backend telemetry/error persistence remains unchanged.
- [ ] RTL, locale-formatted digits, responsiveness, refresh/range behavior and
      non-Telegram tabs remain intact.
- [ ] Focused tests, typecheck, frontend build, relevant Go tests, OpenAPI
      contract tests if DTO changes, and `git diff --check` are run and reported.

### Out of scope

- Delete backend send/error/connection telemetry or historical database data.
- Add dependencies or change other Statistics tabs, authorization policy, or
  time-range semantics.
- Claim live Telegram or authenticated-browser verification without performing
  it.

## C. Code discovery

Only verified facts and explicit unknowns are listed. The working tree is
heavily modified; source facts below describe the files read in this checkout,
not a clean HEAD.

### Relevant files

| Path | Role |
| --- | --- |
| `web/apps/web/app/routes/_panel/stats.tsx` | Statistics loader, refresh/range controls, Telegram summary, account card/details, charts and timeline. |
| `web/apps/web/app/lib/types.ts` | Frontend telemetry DTO types. |
| `internal/gateway/stats.go` | `GET /api/v1/local/stats/telemetry`, scopes account inventory and samples, queries account send statistics and assembles telemetry response. |
| `internal/telemetry/operational.go` | Operational connection DTO, per-account identity and sampled status aggregation. |
| `internal/channelstore/account_statistics.go` | Per-account send outcome SQL aggregate and selected-range activity/error data. |
| `internal/gateway/servers.go` | Safe configured server view contains key and display name; excludes endpoints and credentials. |
| `internal/appconfig/config.go` | Configured clients have a `Name`; account storage retains its `ServerKey`. |
| `docs/openapi.yaml` | Standalone telemetry API contract; update if its response schema changes. |
| `web/apps/web/app/routes/_panel/stats.test.tsx` | Existing Statistics SSR/loader tests (currently dirty/untracked in this checkout). |
| `web/apps/web/app/routes/_panel/stats-telegram-refactor.red.test.tsx` | New Telegram summary behavior tests, added in this preparation. |
| `internal/gateway/stats_telegram_refactor_test.go` | New zero-count telemetry DTO regression, added in this preparation. |
| `web/apps/web/scripts/test-panel.mjs` | Panel test bundle list; includes the new test file. |

### Symbols and contracts

- `StatsContent` renders tabs and passes a single `TelemetryDashboard` to
  `TelegramSummary` and `ConnectionCard`.
- `TelegramSummary` currently computes sends only when every connection has
  non-null `sends.sent`. Its six KPI list includes average response time.
- `ConnectionCard` currently displays identity, pseudonymous connection ID,
  repeated range text and response-time metric; uptime is rendered from the
  raw float; it keeps the RTL-aware `ConnectionTimeline`.
- `AccountReport` currently has repeated identity/status/count cards, the RTT
  chart and summary values, a Bar chart over `message_activity_series`, a
  standalone stability section and error-history section.
- `connectionTelemetryStats` gets owned or globally authorized account
  inventory, filters stored samples to that inventory, builds the operational
  dashboard, then enriches each account with store-level stats.
- `AccountStatistics` counts each send status in disjoint SQL CASE clauses.
  A successful no-operations query returns `SendOperations == 0` and zero
  counts. `stats.go` currently only populates send-count pointers when
  `SendOperations > 0`, resulting in null for successful zero-count accounts.
- `OperationalConnection` deliberately excludes server keys, account IDs,
  endpoints, session data and private error text. `gateway.Config.Servers`
  carries safe configured server names and keys; account rows carry `ServerKey`.
- The separate `/api/v1/telegram/accounts/{account_id}/stats` endpoint is not
  used by the Statistics page; the page reads `/local/stats/telemetry` once.

### Dependencies and call paths

- Stats page loader → `/local/stats/telemetry?range=…` → gateway account
  inventory + account-filtered telemetry samples → `telemetry.OperationalDashboard`
  → per-account `AccountStatistics` / `AccountSendDetails` → frontend cards.
- `ConnectionTimeline` uses `connection.series`; it is currently `dir="ltr"`
  and explicitly labels oldest-to-newest, with null sample values grey.
- Recharts and shared `ChartContainer`, `ChartTooltip`, and `ChartLegend` already
  exist; PieChart is already used for hardware disk capacity.

### Graphify findings

- `graph_stats` returned 12,408 nodes, 57,031 edges, 32 communities (92%
  extracted). Targeted queries surfaced account/API and channelstore symbols,
  but did not reliably trace the untracked current Stats route. Current Graphify
  freshness against this extensively modified working tree is unverified.
- Current `git status` includes numerous existing untracked UI/backend files,
  generated panel assets, and Graphify cache/output. Do not overwrite, clean,
  rebuild embedded assets, or infer ownership from the untracked status.

### Constraints that apply

- `AGENTS.md`: behavior-first TDD; this session is preparation only and must
  stop before production code. Implementation requires explicit approval naming
  this handoff. Keep app permissions and Telegram capabilities distinct, retain
  API error semantics, preserve secrets/identity isolation, update OpenAPI for
  contract changes, and update `STATE.md`/`LOG.md`.
- Admin UI skill: keep route-owned data fetching and range state; use shared
  states, design primitives and existing account identity contracts; preserve
  RTL and do not turn failed reads into empty/zero data.
- API documentation skill: if the telemetry DTO changes, update
  `docs/openapi.yaml` and run gateway/docs contract tests.

### Unknowns / risks

- The current operational telemetry DTO has display name, username and masked
  phone, but no profile-photo URL. Whether the account profile-avatar API/cache
  can supply avatars safely without per-account requests is not yet verified.
  Do not invent URLs or expose profile data outside existing authorization.
- Server name can be mapped from `Config.Servers` using the stored account
  `ServerKey`. Verify how disabled/unconfigured clients are represented and
  provide a safe fallback without returning endpoint or credential values.
- Existing dirty OpenAPI/type fixtures and an untracked hardware stats test
  already block some broad checks; re-run targeted checks and report those
  limitations rather than treating them as passes.

## D. Implementation plan

1. **`internal/gateway/stats.go` and gateway tests** — on successful per-account
   stats reads, return zero-valued sent/failed/unknown/pending pointers even when
   there are no send operations. Keep query failures as request errors and keep
   fields unavailable if the statistics seam is not configured. Add assertions
   for zero and mixed accounts so account totals cannot cross-contaminate.
2. **`internal/telemetry/operational.go`, `internal/gateway/stats.go`,
   `docs/openapi.yaml`, and contract tests (only if response DTO changes)** —
   add one safe configured server display name per account, resolved against
   `Config.Servers` by stored `ServerKey`. Avoid exposing backend endpoint,
   credentials, opaque account IDs or another owner's records. Keep it additive.
   Investigate existing avatar capabilities before deciding whether a permitted
   image can be added without N+1 requests.
3. **`web/apps/web/app/lib/types.ts` and `_panel/stats.tsx`** — simplify the
   five KPIs and responsive layout; correct count aggregation to retain zero
   while preserving unavailable/error states; render localized whole-number
   uptime and an identity/server-forward collapsed summary; keep the timeline.
4. **`_panel/stats.tsx`** — reduce expanded details to six supplementary values
   and replace the send Bar chart with a donut chart computed from the four
   mutually exclusive `sends` counts. Exclude zero slices, show localized
   counts/percentages and total, and render a compact no-data state. Remove
   obsolete RTT, standalone stability and error-history UI and only the
   now-unused frontend imports/types/helpers.
5. **Tests and translations** — preserve other-tab behaviors, extend tests for
   loader errors/ranges, zero vs missing, identity/server fallbacks, timeline,
   collapsed/expanded content, donut category counts/percentages/zero slices,
   and locale/RTL markup. Update any locale catalogs if the app has them.
6. **Validation** — targeted Go and panel tests, app typecheck/build, relevant
   OpenAPI contract tests if the API response changes, formatting and
   `git diff --check`. Inspect effects before any embed step; do not mirror or
   prune dirty generated assets without an explicit safe plan.

### Must not change

- Other Statistics tabs, telemetry persistence/retention, error-history
  recording, send operations, permission scoping, API time ranges, or selected
  account isolation.
- Existing user changes and generated `internal/panel/files` assets.
- Do not substitute `0` for a failed/unavailable read; do not infer successful
  connection from missing samples.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `web/apps/web/app/routes/_panel/stats-telegram-refactor.red.test.tsx` | `Telegram overview keeps five useful metrics and omits response-time KPI` | Asserts five overview KPIs and no response-time KPI. | PASS (both original Reds now green) | `node scripts/test-panel.mjs` |
| Same | `collapsed Telegram card identifies its account and server without duplicate metrics` | Asserts account and configured server identity, retained timeline and removed duplicated content. | PASS (both original Reds now green) | `node scripts/test-panel.mjs` |
| `internal/gateway/stats_telegram_refactor_test.go` | `TestOperationalStatsReportsZeroSendCountsWhenTheSelectedRangeHasNoSends` | Distinguishes successful zero send counts from unavailable counts. | PASS with temporary overlay excluding unrelated compile-broken hardware test | `go test -overlay=<temp-overlay.json> ./internal/gateway -run '^TestOperationalStats' -count=1` |
| `web/apps/web/app/routes/_panel/stats.test.tsx` | Existing Statistics tests | Regression coverage for loader, range, tabs and hardware. | Suite has unrelated existing failures; see §F. | `node scripts/test-panel.mjs` |

## F. Red-phase evidence

- UI command: focused esbuild bundle of
  `stats-telegram-refactor.red.test.tsx`, then `node --test <bundle>`.
- UI result: exit code `1`; 2 tests, 0 passed, 2 failed. The first fails because
  `TelegramSummary` still renders «میانگین زمان پاسخ‌گویی». The second fails
  because `ConnectionCard` does not render `server_name`. Both are direct,
  user-visible requirements missing from the current implementation.
- Go command: a temporary Go overlay replaced only the unrelated untracked
  `internal/gateway/stats_hardware_expanded_test.go` (which references absent
  `HardwareResourceSample.NetworkCounters`, `NetworkCounterSnapshot`, and
  `NetworkInterfaceCounter` APIs), then ran the focused test.
- Go result: exit code `1`; the test reached its assertion and failed because
  the response contains `sends` with `Sent`, `Failed`, `Unknown` and `Pending`
  all null after a successful zero-operation query. This is a genuine Red.
- Without the temporary overlay, the focused Go command is BLOCKED at compile
  by that unrelated untracked hardware test.
- Full panel runner also has unrelated dirty-tree failures in channel message
  action positioning and existing stats overview/hardware expectations. Do not
  attribute those to this task or report the runner as green.
- No production code changed.

## G. Implementation instructions

1. Verify the user explicitly approved this exact handoff by name; otherwise
   stop at `AWAITING_APPROVAL`.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this handoff,
   and the task-scoped skills. Preserve the uncommitted checkout and generated
   assets.
3. Re-run §F Red commands; use a temporary non-repository Go overlay only if
   the unrelated hardware test still prevents focused compilation.
4. Implement §D in order; keep API additions additive and maintain documented
   identity/privacy boundaries.
5. Run §H validation and record exact outcomes in §I and §J.

## H. Validation

- Targeted: focused new panel tests and
  `go test ./internal/gateway -run 'TestOperationalStatsReportsZeroSendCountsWhenTheSelectedRangeHasNoSends|TestOperationalStats' -count=1`
- Regression: panel suite, `npm run typecheck`, and `npm run build` in
  `web/apps/web`; relevant `go test ./internal/gateway` / `./docs`.
- Static: scoped formatting, `git diff --check`; Go build/vet as the worktree
  permits.
- Done when all §B criteria are covered and actual commands/outcomes are in §J.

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

Implementation is complete but status remains `VERIFYING` because broad
regression gates are red in this heavily modified worktree.

- **Changes:** Gateway now serializes successful zero-operation send counts as
  zero-valued fields and resolves a safe configured server display name from
  the account's server key. The telemetry DTO and OpenAPI contract add optional
  `server_name` only; no server key, endpoint, or credentials are returned.
- **UI:** Telegram overview now has five KPIs. Account cards prioritize remote
  display name/handle and server name (with a safe unknown-server fallback),
  omit pseudonymous connection IDs, show rounded localized uptime, send/error
  counts, last check, timeline, and details control. Expanded details have six
  supplemental metrics and a status donut with nonzero slices, localized
  percentages/counts/total and an empty/unavailable state. RTT charts,
  stability-history and error-history sections were removed from the Telegram
  details; telemetry collection and persistence remain unchanged. The Overview
  send chart retains its prior empty-state behavior.
- **Passing checks:** focused task UI tests (2/2); focused gateway operational
  tests using a temporary overlay (including zero counts and server identity);
  focused telemetry OpenAPI contract; `npm run build`; scoped Prettier,
  `gofmt` and `git diff --check`.
- **Broad checks:** panel suite remains red only in dirty channel-information,
  message-action-position and hardware lifetime-total expectations; this task's
  two tests and the updated stale response-time expectation pass. `go test
  ./...` and `go vet ./...` are blocked/fail on unrelated dirty hardware API
  drift, plus unrelated workflow/docs/gotd tests. No-overlay gateway test
  compilation is blocked by the existing untracked hardware test.
  `npm run typecheck` reports existing channel-dialog and stale hardware fixture
  errors; no error remains in the changed Stats route. Broad docs tests fail on
  existing local-channel and hardware OpenAPI drift; the focused telemetry
  contract test passes. `go build ./...` passes.
- `git diff --check` scoped to this task passes; repository-wide diff check
  continues to flag existing trailing whitespace in
  `web/apps/web/app/components/accounts/account-option.tsx`.
- The embedded `internal/panel/files` bundle was deliberately not rebuilt,
  because it is already user-dirty and the embed script prunes/mirrors that
  directory. No live daemon, browser, Telegram, or authorization session was
  verified. No clean baseline or commit was created.
- Updated the old Statistics test expectation because it explicitly required
  the removed response-time KPI; no other test assertions were relaxed.
