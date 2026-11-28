---
task_id: complete-telegram-account-statistics
title: Complete Telegram account statistics collection and presentation
status: VERIFYING
created: 2026-11-28
updated: 2026-11-28
baseline_commit: 053a02791a90
approval: granted (by user, 2026-11-28)
---

# Complete Telegram account statistics collection and presentation

## A. Metadata

Discovery, plan, and behavior-first Red tests are complete. This is preparation
only: no production source, API contract, or schema was changed. The worktree
contains extensive pre-existing modifications and untracked files; preserve
them.

## B. Requirements

### Problem

The Telegram tab currently renders six narrow summary cards, duplicates the
dashboard metric-card implementation, and renders account charts and detail
panels whose fields are absent from the operational Statistics API. Some
background observations exist, but their measured latency is the time taken by
the worker-health RPC and is not Telegram request RTT.

### Desired behavior

- Reuse one shared statistic-card component in the dashboard, Telegram summary,
  and (where appropriate) account detail metrics.
- Show six complete summary labels in a responsive 1/2/3-column layout.
- Identify each account safely using available Telegram profile identity,
  fallback identity, connection state and a non-secret Telesync reference.
- Keep account details independently expandable and stable across refreshes;
  put a shared-Button details toggle in the card footer.
- Show concise dashes for missing summary values; omit empty summary charts.
- Return account-scoped, range-filtered real RTT, send outcomes, connection
  history/coverage, and safe paginated error history from the existing protected
  Statistics data flow.
- Collect observations in the daemon without relying on an open admin page or
  creating another Telegram session. Never represent worker-RPC duration as
  Telegram RTT.
- Keep existing account isolation, permissions, official/custom backend
  isolation, retention, and restart durability.

### Acceptance criteria

- [x] Summary grid is 3 columns on desktop, 2 on tablet, 1 on mobile; labels
  wrap rather than truncate.
- [x] Dashboard and Telegram summaries use the same reusable metric-card
  implementation; dashboard behavior is unchanged.
- [x] Account identity uses actual account data and a safe Avatar fallback;
  generic duplicate titles are not used when identity exists.
- [ ] Summary includes response time in ms, uptime percentage, sends, errors,
  last check and live connection badge; selected-range vs current values are
  labelled distinctly.
- [x] Empty summary measurements/chart content do not reserve large blank areas.
- [x] Detail toggle is a shared Button in the footer, has correct Chevron and
  label, and per-account open state survives refresh.
- [ ] Detail API includes account-scoped send success/failure and rate, managed
  channel count, monitor samples and coverage, uptime/outages/downtime, actual
  Telegram RTT series and min/mean/max/last, and safe paginated newest-first
  errors.
- [x] Missing RTT observations remain null/unknown; the worker Health RPC
  duration is not presented as Telegram RTT.
- [x] Sampled gaps do not imply
  connected or disconnected.
- [x] All historical values honor the URL-selected range; live status and
  identity do not.
- [x] Daemon-owned collection continues without the UI and persisted history
  survives restart under explicit retention.
- [ ] API/OpenAPI/frontend/storage/collector tests pass; no mock or fabricated
  historical data is introduced.

### Out of scope

- Other Statistics tabs, global page redesign, Telegram account lifecycle,
  unrelated dashboard counts, new monitoring services, or replacing the current
  account/worker architecture.
- Live Telegram publication or test sends without an explicitly authorized
  test destination.
- Displaying secrets, session material, access hashes, raw phone numbers, or
  private message payloads.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `web/apps/web/app/routes/_panel/stats.tsx` | Current Statistics loader, tabs, summary, account cards, charts, timeline and details. |
| `web/apps/web/app/routes/_panel/dashboard.tsx` | Existing dashboard `StatCard`/`StatCardRow`; card is currently route-local and specialized. |
| `web/apps/web/app/components/accounts/account-option.tsx` | Shared safe account identity and Avatar fallback; currently lacks remote profile photo rendering. |
| `web/apps/web/app/lib/types.ts` | `TelemetryDashboard` and `TelemetryConnection` response types. |
| `internal/telemetry/collector.go` | Daemon background collector, currently 30s cadence; calls private worker `Health`. |
| `internal/telemetry/operational.go` | Operational per-account API DTO and aggregates; currently emits basic identity/status/series/incidents/errors/activity only. |
| `internal/telemetry/aggregate.go` | Range bucketing, sampled uptime and incident aggregation; clips known intervals at two sample periods. |
| `internal/channelstore/connection_telemetry.go` | Durable per-account samples and pruning; no free-text error fields. |
| `internal/channelstore/account_statistics.go` | Existing account-scoped send and connection sample aggregate. |
| `internal/gateway/stats.go` | Authenticated Statistics endpoint, account filtering and response composition. |
| `internal/gateway/telegram_accounts.go` | Separate owner-scoped `/telegram/accounts/{id}/stats` endpoint; returns only scalar totals. |
| `internal/channelstore/send_operations.go` | Durable account-bound send operation outcomes; stores safe error code plus free-form failure message. |
| `internal/sending/service.go` | Shared direct sending execution path; terminal success/failure/unknown and retry behavior. |
| `cmd/telesync/runtime.go` | Wires telemetry collector and hardware collector into daemon. |
| `internal/worker/worker.go` | `Health` uses `checkedStatus`/in-memory Manager status; not a Telegram network probe. |
| `web/packages/ui/src/components/` | Shared Base UI/shadcn-style primitives; no Chart wrappers currently exist. |
| `docs/openapi.yaml` and `internal/gateway/*stats*test.go` | Existing API contract and statistics route regressions. |

### Symbols and contracts

- `StatsContent` and `ConnectionCard` — UI consumes `GET /local/stats/telemetry`;
  it does not call `/telegram/accounts/{id}/stats`.
- `dashboard.StatCardRow`/`StatCard` — existing dashboard-specific count cards;
  no shared metric card is presently exported for reuse.
- `telemetry.New` / `Collector.Run` — collection starts immediately and then
  uses a 30-second default interval with 90-day retention.
- `Collector.sample` — times `HealthWorker.Health`, which is an internal
  worker/socket RPC. On failure it records unknown state and no latency; on
  success its elapsed time is stored as `latency_ms`.
- `Service.Health` → `checkedStatus` → `s.tg.Status(ctx)` — status is read from
  the long-lived adapter; it does not issue a Telegram RTT probe.
- `OperationalDashboard` → `operationalConnection` — samples are filtered and
  grouped per account before serialized output.
- `Store.AccountStatistics` — counts statuses in `message_send_operations` and
  connection samples for one account and range; the existing personal account
  endpoint returns only sent/failed/unknown/pending and sample totals.
- `sending.Service.Execute` — common durable send path; idempotency and terminal
  outcomes exist, but current Statistics API does not join those records.

### Dependencies and call paths

- Dashboard route → route-local `StatCardRow` → route-local `StatCard`.
- Stats route loader → `GET /local/stats/telemetry` → gateway account-scope
  filter → persisted connection samples → `OperationalDashboard` → Stats UI.
- Daemon `runtime.go` → `telemetry.RunnerGroup` → collector → account worker
  private Health RPC → SQLite `connection_telemetry_samples`.
- Publish/direct-send acceptance → shared durable `sending.Service` →
  `message_send_operations`; no current connection from those rows to
  `OperationalDashboard`.
- Separate account stats route → owned account lookup → `Store.AccountStatistics`
  → scalar-only JSON. The Stats page does not consume this response.

### Graphify findings

- `graph_stats` reported 12,408 nodes, 57,031 edges and 32 communities.
- Graph queries located dashboard `StatCard`, Stats `ConnectionCard`,
  `OperationalDashboard`, collector and account-statistics storage. Broad BFS
  results were noisy; all relied-upon behavior above was verified by reading
  the cited source.
- Graph freshness against dirty working-tree files is unverified. Baseline
  commit is `053a02791a90`.

### Verified facts

- The current Stats summary is `grid-cols-2 md:grid-cols-3 xl:grid-cols-6`;
  each label has `truncate`.
- Stats directly imports Recharts. No `ChartContainer` or shadcn Chart wrapper
  exists in `web/packages/ui`; Recharts is already an app dependency.
- The account summary inserts the “هنوز اندازه‌گیری پاسخ‌گویی ثبت نشده است”
  placeholder even when its series is empty. The same card also renders its
  detail toggle in the header.
- `OperationalConnection` does not serialize `response_series`, `sends`,
  `message_activity_series`, `error_history`, or `availability_percent`, though
  the frontend type/view has optional fields for several of them.
- Current `accountDisplayName` falls back to the generic «حساب تلگرام» when
  neither remote display name nor username exists.
- The telemetry table stores account ID, sample time, normalized state,
  nullable latency and bounded error code. Its repository already has restart
  persistence and pruning tests.
- Account-specific send records already persist in SQLite and include
  `account_id`; their stored free-form `last_error_message` must not be sent to
  the browser without redaction.
- Existing sampled uptime is not exact event-based uptime. Its current API does
  not expose coverage alongside the percentage.
- Existing tests cover account scoping, telemetry API behavior, storage
  persistence, collector behavior, shared outgoing operation outcomes and
  current Stats markup.

### Constraints that apply

- Follow `.agents/workflows/implement-handoff.md` only after explicit approval
  naming this handoff. Continue behavior-first TDD; see
  `.agents/skills/tdd-go/SKILL.md`.
- Load/use `.agents/skills/api-documentation/SKILL.md` for any changed API
  response; update `docs/openapi.yaml` and contract tests.
- Preserve worker/account isolation and use only the configured account's
  existing authenticated connection. Never interpret worker unavailable,
  `needs_auth`, disabled or missing samples as network downtime.
- Reads must not cause Telegram writes, mark messages read, or create
  unrequested Sessions.
- Do not expose the raw account/server key or opaque ID as the primary label.
  Owner requested a Telesync reference, but policy-safe representation needs to
  be reconciled with the no-backend-values disclosure rule; prefer the existing
  safe stable pseudonym unless the owner explicitly approves a non-secret
  reference form.
- Preserve user-owned generated assets. `web/scripts/build-panel.mjs` mirrors
  and prunes `internal/panel/files`; inspect its effects and current dirty files
  before any embed synchronization.

### Unknowns / risks

- Whether every configured/custom MTProto backend supports the proposed
  lightweight authenticated Telegram health RPC, its flood-wait behavior, and
  acceptable probe cadence need verification. Do not fallback to a new Session,
  other account, official DC, or network.
- Current status/account inventory resolution and avatar retrieval are separate
  from operational sample history. A remote profile photo field/URL is not in
  the operational DTO; use the existing Avatar fallback until a safe supported
  source is verified.
- Send history retention is controlled by the send-operation cleanup policy;
  aligning it with telemetry history and honestly describing coverage may need a
  product/owner decision.
- Existing account/channel relation must be checked before defining the
  “current channel count” query. Do not conflate Telegram dialogs with locally
  managed channels.
- Exact error pagination contract (page/per_page/total metadata) and whether
  probe failures, send failures, or both comprise the error count must be
  explicitly defined and kept consistent.
- Real Telegram RTT and live/browser end-to-end verification are unavailable
  without an authorized test account, running daemon and permitted test
  destination.
- Worktree is broadly dirty, including Stats, gateway, telemetry, OpenAPI and
  embedded assets; failures cannot be classified as clean-baseline failures.

## D. Implementation plan

1. **Frontend Red tests** — extend the Statistics UI regressions for 1/2/3
   responsive summary columns, complete labels, identity/fallback, omitted
   empty summary chart, footer toggle labels/chevron, independent disclosure,
   and preserving open state across changed data. Add tests before changing
   `stats.tsx` or dashboard production code.
2. **Shared UI card** — extract the existing dashboard metric-card rendering
   into a reusable `web/apps/web/app/components/stat-card.tsx` contract and
   refactor `dashboard.tsx` to use it unchanged; use the same component in
   Telegram summary and per-account metrics. Keep unavailable values distinct
   from zero; add dashboard regression coverage.
3. **Frontend data rendering** — make Stats summary use 1/2/3 columns and
   non-truncated labels, enrich identity using only a safe API-provided profile
   name/username/avatar and stable Telesync reference, show live status badge
   and selected-range labels, remove empty miniature chart and redundant prose,
   and move independent Collapsible Button/Chevron controls to the card footer.
   Keep state keyed by connection identity through data refresh and only update
   affected resources.
4. **Storage/collector Red tests** — first add store/collector tests for
   nullable actual Telegram RTT, per-account timestamps, invalid/timeout probe
   behavior, interval configuration, duplicate collector prevention, error
   sanitization, outage gaps/coverage and restart persistence. Then implement
   the smallest account-scoped storage/migration change while preserving
   existing samples and retention.
5. **Actual Telegram probe** — extend the existing gotd/worker/RPC seams so the
   collector times one lightweight authenticated request over the account's
   already-running client. Have the gotd layer report RTT separately from
   internal worker RPC duration. Handle timeout, authorization-required,
   FloodWait and unsupported probe distinctly; never store a failed attempt as
   zero latency or connected. Use configurable cadence default 60 seconds
   (unless the verified existing architecture/owner chooses otherwise).
6. **Send/error histories** — aggregate durable send-operation terminal outcomes
   by account and selected range from the existing shared sending layer. Count
   one operation, not each retry; define sent/failed/unknown/pending explicitly.
   Add account-scoped, bounded and newest-first error pagination; expose safe
   category/code/operation reference and sanitized description only. Add
   migrations only if existing tables do not cover required data; do not rewrite
   applied migrations or discard historical data.
7. **Statistics API** — extend the existing permission-filtered
   `/api/v1/local/stats/telemetry` response (the page's current endpoint) with
   per-account range series, send aggregates/activity, current managed-channel
   count, RTT summary, monitoring coverage, outage totals and paginated safe
   error history. Retain current status/identity independently of range.
   Update DTO/types, OpenAPI and structural/authorization/range/isolation/privacy
   contract tests. The separate personal account stats endpoint must not become
   an unscoped workaround.
8. **Charts** — add/reuse shadcn-style Recharts Chart wrappers using the
   already-installed Recharts dependency (no second chart library). Use line
   RTT and bar/area send charts with date axes and point tooltips; omit charts
   without valid data. Verify color tokens, RTL and dark mode.
9. **Validation** — rerun focused Go storage/collector/worker/RPC/gateway/API
   and OpenAPI tests, Stats UI tests, web typecheck/build, relevant UI-package
   checks, `go vet ./...`, `go build ./...`, changed-file formatting and
   `git diff --check`. Inspect repository-wide failures against this dirty
   baseline without claiming unrelated failures are pre-existing. Only refresh
   embedded panel assets if the mirror/prune effects are demonstrably safe.
   Perform live probe/database/restart/browser checks only where an authorized
   environment exists, and state any unavailable verification.

### Must not change

- WordPress, Hardware, Overview tabs or unrelated Stats navigation/permissions.
- Telegram endpoint/key isolation, worker/session topology, existing send
  idempotency semantics, permissions, or account-owner scoping.
- Existing applied migrations or stored telemetry/send rows.
- Embedded generated assets until safe effects are inspected.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `web/apps/web/app/routes/_panel/stats-telegram-completion.red.test.tsx` | `Telegram summary uses a responsive three-column layout and complete shared metric labels` | Responsive grid and no clipped KPI labels | PASS after implementation | Build with the focused esbuild command in §F, then `node --test <bundle>` |
| `web/apps/web/app/routes/_panel/stats-telegram-completion.red.test.tsx` | `collapsed Telegram account summary identifies the account and omits empty chart messaging` | Real account identity and concise empty-data summary | PASS after implementation | Same focused command |
| `internal/gateway/stats_operational_completion_test.go` | `TestOperationalStatisticsIncludeAccountScopedHistory` | Existing Stats API supplies scoped send/activity/error/availability detail without private error text, and does not expose Health RPC duration as RTT | PASS after implementation | `go test ./internal/gateway -run '^TestOperationalStatisticsIncludeAccountScopedHistory$' -count=1` |
| `internal/gateway/account_statistics_test.go` | Existing owner/range and account aggregation tests | Preserve personal account stats owner isolation and current range behavior | Not rerun | `go test ./internal/gateway -run 'TestAccountStatistics' -count=1` |
| `internal/telemetry/*_test.go` | Existing collector, aggregate and operational tests | Preserve sample cadence, unknown gaps and per-account aggregation | Not rerun | `go test ./internal/telemetry -count=1` |

## F. Red-phase evidence

- Go command: `go test ./internal/gateway -run '^TestOperationalStatisticsIncludeAccountScopedHistory$' -count=1`
- Exit code: `1`; compilation succeeded and the API test reached the real
  `httptest` gateway + SQLite store.
- Failure excerpt:
  ```
  account statistics omit "response_series"
  account statistics omit "message_activity_series"
  account statistics omit "error_history"
  account statistics omit "availability"
  account statistics omit "sends"
  ```
- At preparation time, the response contained only current identity/status, sampled `series`,
  incidents/errors/activity; it does not contain the historical send and
  per-account detailed fields the existing UI attempts to render.
- Frontend focused bundle was built successfully with esbuild. Initially,
  `node --test` exited `1`: both new tests failed against unchanged source. The summary had
  `grid-cols-2 md:grid-cols-3 xl:grid-cols-6` and truncated labels; the account
  card omits its configured label/reference when remote profile identity exists
  and still renders the redundant “no response measurement” text.
- These were behavior failures, not compile or infrastructure failures. This
  red-phase evidence predates implementation and is not the current test result.
- `git diff --check` on the new test files passed.

## G. Implementation instructions

1. Verify the user explicitly approved
   `.agents/handoffs/complete-telegram-account-statistics.md`; otherwise stop.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this handoff,
   `.agents/skills/tdd-go/SKILL.md`, and the API-documentation skill. Do not
   repeat repository-wide discovery.
3. Check baseline and worktree carefully; it is intentionally dirty. Re-run the
   recorded Red tests against unchanged source and compare the failures.
4. Implement §D in order, preserving the existing user-owned work and narrowing
   changes to Telegram statistics. Tests come before production changes.
5. Do not call worker-health RPC latency “Telegram RTT”. If the configured
   backend cannot safely support a light probe, leave RTT null and record the
   limitation rather than fabricating a result.
6. Record implementation and validation facts in this handoff, `.agents/memory/STATE.md`
   and `.agents/memory/LOG.md`; update API docs for any contract change.

## H. Validation

- Targeted Go: storage, collector/aggregate, gotdclient, worker/RPC, gateway
  statistics, account authorization, and OpenAPI contract tests.
- Targeted frontend: Stats focused node test, existing panel/responsive tests,
  dashboard card regressions and chart tests.
- Regression: `go test ./... -count=1`, web test suites, `npm run typecheck`,
  web build, UI package typecheck, `go vet ./...`, `go build ./...`.
- Hygiene: changed Go `gofmt`, focused Prettier, `git diff --check`.
- Live verification: authenticated existing-account probe, durable SQLite
  samples across restart and restricted test-channel send only if an authorized
  test environment is available.
- Done when every §B criterion is implemented or explicitly blocked with an
  evidence-based reason; no sandbox skip is a pass.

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

The repo already has a 30-second daemon collector and durable samples, so the
root issue is not simply “collector never starts.” The existing recorded
latency is specifically the worker Health RPC duration, and the UI's optional
response/send/error fields are not part of the operational response contract.
The separate account stats route only provides scalar aggregates and is not
called by this Stats page. Historical RTT cannot be reconstructed from old
records; do not backfill it synthetically. No live Telegram, daemon/database
restart, browser, or test-channel send was performed during preparation.

### Implementation update — 2026-11-28

- Approval is recorded for this exact handoff. Status is `VERIFYING`; the
  implementation remains partial because actual RTT probing, error pagination,
  and several UI criteria are not yet safely implemented.
- Added shared `StatMetricCard`, used by the dashboard and Telegram KPI summary.
  The Telegram grid is 1/2/3 responsive columns, labels wrap, empty compact
  charts are omitted, cards show safe identity plus the stable pseudonymous
  Telesync reference, and the shared Button/Chevron toggle is in each footer.
  Expanded state remains keyed by stable `connection_id`.
- `/local/stats/telemetry` now includes selected-range send outcome totals,
  hourly sent/failed activity, permission-filtered current managed-channel
  counts (using `gateway.visible()`), monitoring sample counts and known-time
  coverage, availability, and up to 20 newest safe send/collector errors.
  Send free-text failures and opaque account IDs are never serialized. OpenAPI
  and frontend types were updated.
- `response_series` is deliberately empty until a verified Telegram RPC probe
  exists. The existing Health RPC duration remains documented as internal
  worker timing and is not used by the Telegram summary/detail RTT views.
  Historical records are not backfilled or fabricated.
- Remaining criteria: summary does not yet include every requested uptime and
  last-check metric; account detail metrics are not all using the shared card;
  charts still use direct Recharts rather than a shared shadcn/ui wrapper; error
  history is bounded but not paginated; no actual Telegram probe or real RTT
  series is implemented.
- The initial Red test fixture was corrected after implementation began: it
  asserted `availability` instead of the existing `availability_percent`
  contract, and its fixed 2026-11-26 clock put newly created send operations
  outside the queried range. Production code was not weakened to pass those
  assertions.
- Focused gateway, channelstore, and telemetry tests pass. OpenAPI YAML/component
  validation and Scalar docs tests pass. `go vet ./...`, `go build ./...`, web
  workspace typecheck, and web production build pass. Focused Telegram Stats UI
  tests pass 2/2; dashboard responsive regressions pass 6/6.
- The full `go test ./... -count=1` completed and failed across the dirty tree.
  Failures include an unrelated Hardware range enum mismatch (`12h` in OpenAPI
  vs the test's expected enum), missing canonical local-channel paths/obsolete
  leave path, numerous gateway authorization/route/dashboard/automation
  failures, and gotdclient tests. The failures were not compared against a clean
  baseline, so they cannot be asserted as pre-existing from this run alone.
- `node scripts/test-panel.mjs` previously reported 246/247 passing; its sole
  failure expects “منابع در لحظه” from the existing Hardware tab. No Hardware
  code was changed. No live Telegram, browser, daemon/database restart, or
  authorized test-channel action was performed.
