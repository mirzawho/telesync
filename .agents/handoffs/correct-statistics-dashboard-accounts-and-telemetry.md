---
task_id: correct-statistics-dashboard-accounts-and-telemetry
title: Replace the Telegram status page with the requested account statistics dashboard
status: VERIFYING
created: 2026-11-27
updated: 2026-11-27
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-27)
---

# Replace the Telegram status page with the requested account statistics dashboard

## A. Metadata

This is a corrective follow-up to
`.agents/handoffs/statistics-monitoring-dashboard-redesign.md`, which remains
`VERIFYING`. Its approval covers its original §B/§D only, not this substantially
expanded UX and account-level telemetry scope. The checkout is heavily modified;
all uncommitted source, tests, API docs, migrations, generated panel assets, and
other handoffs are user work and must be preserved. The preparation phase added
one test-only regression file and did not change production code. Implementation
is gated on explicit approval naming this handoff.

## B. Requirements

### Problem

`web/apps/web/app/routes/_panel/stats.tsx` remains primarily the previous
connection-status page inside the newer tab shell. The Telegram tab renders a
global health card, non-expandable connection cards, a global «مشکلات اخیر»
section, and a «جزئیات فنی» disclosure. It has no account-level response-time
chart, send-activity chart, KPI grid, or expandable report. Existing entries are
named with generated labels such as «اتصال ۱».

The previous dashboard handoff explicitly records this as incomplete: telemetry
latency is daemon-to-worker Health RPC duration, not Telegram RTT; worker
identity and authenticated Telegram RTT are not in the DTO; publishing outcomes
are not attributed comprehensively; WordPress monitoring is absent; hardware
data is unavailable; and browser review was not done. The corrective request
adds the account-level UI, real Telegram measurements, send outcome attribution,
and per-account paginated error history.

### Desired behavior

- Replace the Telegram tab layout with compact range-aware KPIs, optional search
  and status filters, and independent account cards collapsed by default.
- Show safe actual Telegram display identity/username when available, falling
  back to configured user-facing names before a localized generic fallback.
- Each card has an accessible, keyboard-operable, independently controlled
  Collapsible, a visible labeled expand action, compact account metrics,
  response-time chart and truthful status timeline.
- Expanded content includes numerical account metrics, historical Telegram
  response-time chart, account-attributed send/failure activity, connection
  stability, and newest-first account-specific paginated error history.
- Preserve expansion by stable account ID across refreshes, range changes, and
  changes to other accounts.
- Remove the global health banner, global Telegram recent-problems section, and
  technical-details disclosure everywhere in Statistics. No role can view raw
  diagnostics on this page.
- Persist real response measurements from a bounded read-only operation through
  each account's existing authenticated Telegram worker/client. Failed probes
  are unsuccessful observations; dashboard reads never probe.
- Attribute only actual logical publishing outcomes to the account that sent;
  exclude received/monitoring operations, duplicate retries and replays.
- Keep all aggregates and detail APIs scoped to resources the caller can see.
  Preserve the two independent statistics permissions and deny-by-default
  backend authorization. Channel totals and optional channel identity must use
  existing visibility rules.
- Audit Overview, WordPress, and Hardware tabs against the previous requirements.
  Do not expose hardware to callers lacking its independent permission.
- Render honest no-data, loading, partial-failure and stale states. Do not invent
  values or show unknown metrics as zero.
- Verify the finished page in a real browser, including expansion, refresh,
  range changes, multi-account behavior, RTL, responsive layout and permissions.

### Acceptance criteria

- [ ] Remove global health card, Telegram global recent problems, and Technical
      Details component/usage from every Statistics tab and role.
- [ ] Telegram tab has the six compact requested range/current-state-aware KPIs.
- [ ] Every authorized account has a stable-keyed independent Collapsible,
      initially collapsed, with visible accessible show/hide control.
- [ ] Cards show safe actual identity, status, compact metrics, response chart,
      and an accurate timeline with unknown gaps.
- [ ] Expansion renders account details even before history exists, with explicit
      loading, empty and per-account error states.
- [ ] Expanded report includes required statistics, Telegram response-time
      chart, send activity, stability and account-specific paginated errors.
- [ ] Historical range filters all corresponding aggregates and details while
      current inventory/status remain current.
- [ ] Refresh/range changes preserve expanded cards and selected tab/range.
- [ ] Authenticated Telegram response time is actually measured and persisted by
      an independent bounded collector; no browser-triggered probes.
- [ ] Logical send outcomes from supported manual and automation paths are
      attributable without retry/replay double counting.
- [ ] Backend scopes resource sets before aggregation and protects all new
      detail/history routes; unauthorized identities/channels never influence
      returned metrics.
- [ ] No raw technical error, internal identifier, worker/session/network
      configuration, credential or diagnostic response is exposed.
- [ ] Overview, WordPress, Hardware and two-permission behavior are audited;
      missing previous requirements are implemented or explicitly blocked with
      evidence.
- [ ] Add deterministic UI/API/store/collector tests; focused tests and builds
      pass or blockers are recorded.
- [ ] Browser interactions are verified, including multiple independent cards,
      changing range and refreshing without collapse. Capture screenshots if
      supported.
- [ ] Update OpenAPI and contract tests for changed APIs, and project memory
      after implementation.

### Out of scope

- Changing unrelated admin pages, global shell/sidebar, Telegram publishing
  semantics, account configuration, login or reconnect behavior.
- External monitoring requests caused by expanding or refreshing the page.
- Exposing internal technical diagnostics at any permission level.
- Replacing/rewriting existing applied migrations or discarding dirty generated
  assets.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `web/apps/web/app/routes/_panel/stats.tsx` | Current tab shell, route loader, refresh/range behavior, global status card, static account cards, global error panel, technical disclosure and current Overview/WordPress/Hardware views. |
| `web/apps/web/app/routes/_panel/stats-operational.test.tsx` | Existing tests affirming the older global health banner and connection-status presentation; reconcile obsolete assertions only after approval. |
| `web/apps/web/app/routes/_panel/statistics-dashboard-red.test.tsx` | Existing uncommitted dashboard/permissions tests; preserve. |
| `web/apps/web/app/routes/_panel/stats-dashboard-corrective.responsive.test.tsx` | New preparation-only regression tests for forbidden sections and missing account KPI/expand interface. |
| `web/apps/web/app/lib/types.ts` | `TelemetryConnection` has pseudonymous ID, generic label, live/monitoring/history status, worker RPC latency, status series, incidents, errors and activity; no Telegram identity or send activity. |
| `internal/telemetry/operational.go` | Generates «اتصال <ordinal>» labels; emits no remote identity; latency derives from connection-health samples. |
| `internal/channelstore/connection_telemetry.go` | Persists state, timestamp, optional latency and safe health error code, but not observation operation kind or Telegram RTT. |
| `internal/telemetry/collector.go`, `internal/runtime/runtime.go`, `cmd/telesync/runtime.go` | Background worker-health collection and lifecycle wiring; inspect before selecting a distinct Telegram probe collector. |
| `internal/worker/worker.go`, `internal/rpc/rpc.go`, `internal/gotdclient/manager.go` | Existing worker profile/health boundaries and sole gotd adapter. `Profile`/`Self` identity and safe authenticated read operation need confirmation. |
| `internal/channelstore/account_statistics.go` | Existing account-level sent/failed summary; inspect definitions, retention and supported send paths before reusing. |
| `internal/channelstore/send_operations.go`, `publish_operations.go`, `internal/sending/service.go`, `internal/automation/publishing/telegram.go` | Existing durable send/publish operations and manual/automation terminal results; attribution/idempotency coverage requires audit. |
| `internal/gateway/telegram_accounts.go` | Existing owner-scoped account statistics API; determine whether it can safely support the detailed report or needs separate history contract. |
| `internal/gateway/stats.go`, `stats_hardware.go`, `access.go` | Existing operational aggregates, hardware samples and visibility policy; current Stats route reads telemetry/dashboard/hardware. |
| `internal/channelstore/migrate.go`, telemetry/hardware stores | Dirty tree contains telemetry/hardware schema additions. Establish actual latest migration and avoid changing an applied migration. |
| `docs/openapi.yaml`, `docs/operational_stats_openapi_test.go`, other stats contract tests | Uncommitted standalone API contract and coverage; preserve and update for any changed/new route. |
| `web/packages/ui/src/components/{card,avatar,badge,table,pagination,select}.tsx` | Existing shadcn-style primitives. No local Collapsible/Chart implementation or Recharts dependency was found in targeted searches. |
| `web/apps/web/package.json`, workspace lockfile | App dependencies currently include no Recharts; verify package manager lockfile before proposing dependency changes. |
| `.agents/handoffs/statistics-monitoring-dashboard-redesign.md` | Prior approved cross-resource scope, still VERIFYING; records known incomplete backend and verification work. |

### Symbols and contracts

- `StatsContent()` — composes four tabs; Telegram currently calls
  `OverallStatus`, `ConnectionCard`, `RecentProblems`, and a native `<details>`
  technical section.
- `clientLoader()` — fetches persisted `/local/stats/telemetry`, dashboard
  counts, and hardware only with the hardware permission.
- `refresh()` — currently stores local telemetry/hardware by range; no stable
  account expansion state exists.
- `telemetry.OperationalDashboard()` / `operationalConnection()` — constructs
  generic labels and response DTO from worker-health telemetry.
- `Store.AccountStatistics()` — existing account summary; it is not evidence
  that all successful/failed logical publishing paths are represented.
- `gateway.visible()` — mandatory channel/site visibility policy; preserve
  permission checks before aggregation.
- `Store.RecordConnectionTelemetrySample()` — persists existing health
  observations, not yet verified as a valid repository for Telegram RTT.

### Dependencies and call paths

- Current page: route loader → `/local/stats/telemetry` → gateway visibility
  scope → stored worker Health samples + current worker state → generic
  operational DTO → static `ConnectionCard`.
- Current monitoring: daemon runtime → telemetry collector → worker `Health`
  RPC → SQLite; elapsed time measures daemon-to-worker health RPC, not an
  operation against Telegram.
- Current send data: existing send/publish repositories → manual sending and
  automation workflows. Their terminal-state semantics and replay behavior
  need a path-by-path audit before aggregation.
- Required (proposal): independent daemon collector → existing authenticated
  account worker → lightweight read-only Telegram operation → bounded timeout →
  per-account success/failure observation in durable store → authorized,
  range-filtered API → account charts. No collector operation is initiated by
  UI events.
- Frontend account data should be loaded on first expansion through the existing
  app-resource cache, then reused/refreshed by range without resetting local
  expanded IDs.

### Graphify findings

- Called Graphify statistics first: 12,408 nodes, 57,031 edges, 32 communities,
  92% EXTRACTED / 8% INFERRED. Targeted graph queries located `Dashboard()`,
  `StatsContent`, account telemetry types, telemetry backend and publishing
  paths, but broad traversals were noisy/truncated. Source files above were
  checked for all load-bearing facts.
- `graphify-out/graph.json` is modified in the current worktree; correspondence
  to baseline `053a027` is unverified. Do not rebuild/overwrite it.

### Constraints that apply

- Follow `.agents/workflows/implement-handoff.md` only after explicit approval
  naming this handoff. Preparation does not edit production code.
- Preserve all unrelated dirty work and generated assets. This checkout contains
  many untracked files and concurrent handoffs.
- Use behavior-first tests. UI follows `.agents/skills/telesync-admin-ui/`;
  Go tests use `.agents/skills/tdd-go/`; API changes load
  `.agents/skills/api-documentation/`.
- Keep official/custom Telegram profiles isolated, do not create sessions or
  silently fall back between clients.
- Do not change the existing two independent permissions. Authenticate all
  endpoints and filter permitted resource rows before aggregation.
- Do not display invented data, mislabel worker RPC latency as Telegram RTT, or
  turn unknown samples into connected/disconnected values.
- Never expose raw diagnostics or technical fields on Statistics.
- Keep UI direction/layout Persian RTL and use existing design tokens/primitives.

### Unknowns / risks

- Which safe read-only Telegram operation measures a real account connection
  response without message reads, side effects, or profile/client isolation
  regressions; operation and timeout must be verified against gotd v0.162.0.
- Whether the worker already returns a Telegram display name/username via
  `Profile`, and what channel/account identity fields the current authorization
  permits to expose.
- Whether all message send paths persist an authoritative account-attributed
  terminal result; retries/replays may otherwise be counted more than once.
- Whether existing account statistics API is paginated and has enough history
  for charting, or only an aggregate.
- Whether the dirty hardware files in this checkout now satisfy historical
  collection and actual environment/container scope; the previous handoff says
  hardware was unavailable. Reconcile source and current tests before any claim.
- Existing account error rows include connection-health categories only.
  Publishing failures require safe categorization, localized descriptions and
  incident state; no raw exception payloads.
- No shadcn-style Collapsible or Chart primitive and no Recharts dependency
  were found. Confirm installed package/lockfile state and Base UI availability
  before selecting implementation; avoid duplicate component packages.
- Browser automation and at least one authorized account/environment may be
  unavailable; report any resulting acceptance criteria as unverified.

## D. Implementation plan

1. Recheck current worktree and read `.agents/workflows/implement-handoff.md`,
   the three Statistics handoffs, UI/TDD/API skills, exact package lock state,
   current migration version, API routes and relevant existing tests. Do not
   assume earlier handoff notes reflect current dirty files.
2. Add behavior-first backend tests for account identity privacy, real RTT
   successful/failed samples, aggregation gaps, sends attributed by account and
   deduplicated logical operation, account-specific errors/pagination, channel
   visibility and independent all-resource/hardware permissions.
3. Add worker/RPC/gotd operation only after proving a lightweight authenticated
   read-only Telegram operation fits the existing boundary. Add collector/store
   support with bounded timeout/concurrency, no overlap, retention, and honest
   failed samples. Add a forward migration only if existing schema cannot
   represent observations/outcomes.
4. Complete authoritative message outcome attribution across manual and
   automation publishing. Aggregate logical terminal success/failure using
   durable operation identifiers and actual sending account; exclude retries,
   replays, reads and monitoring.
5. Add curated backend DTO/repository routes for account summary/detail,
   historical samples, send activity and account-specific paginated errors.
   Enforce owner/assignment and `gateway.visible()` before query/aggregation;
   omit raw/internal data. Update `docs/openapi.yaml` and route contract tests.
6. Verify and complete prior Overview, WordPress and Hardware requirements
   without widening permissions or exposing technical details.
7. Replace, rather than append to, Telegram tab content. Use compact KPI cards,
   identity/avatar/status, independently controlled stable-ID Collapsible,
   compact/detailed Recharts charts, gap-aware timeline, stability summary and
   server-paginated safe error table. Load detail on expansion through shared
   cache; preserve expanded IDs during range/refresh and isolate per-account
   failures. Install only dependencies validated against lockfile and package
   conventions.
8. Update old tests that specifically assert removed behavior, add accessible
   component tests, and run focused tests before production implementation
   phases. Browser-test the requested interaction sequence, permissions and
   responsive RTL; capture the requested screenshots when supported.
9. Run focused Go, OpenAPI, web test/typecheck/build and relevant regressions;
   inspect exact embedded asset build effects before synchronizing. Record actual
   verification and unmet criteria honestly. Update `STATE.md` and append
   `LOG.md`.

### Must not change

- Existing permission semantics, resource ownership, channel visibility, custom
  Telegram backend isolation, worker/session lifecycle or publishing behavior
  beyond accurate outcome recording.
- Read-only semantics of dashboard/API reads; only daemon collectors persist
  external monitoring observations.
- Applied migrations, saved telemetry, WordPress SSRF rules or unrelated user
  changes and generated assets.
- Any route/API contract without corresponding OpenAPI update and test.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `web/apps/web/app/routes/_panel/stats-dashboard-corrective.responsive.test.tsx` | `Telegram statistics omit global health, recent-problem, and technical sections` | Rejects explicitly forbidden current content. | FAIL (genuine Red) | `node scripts/test-responsive.mjs app/routes/_panel/stats-dashboard-corrective.responsive.test.tsx` from `web/apps/web` |
| Same | `Telegram account rows expose compact metrics and an expandable report` | Requires KPI labels and visible details action/metrics. | FAIL (genuine Red) | Same command |
| `web/apps/web/app/routes/_panel/stats-operational.test.tsx` | Existing healthy/outage/status tests | Currently affirm old banner/global incidents; reconcile after approval. | Not run in this preparation | `node scripts/test-responsive.mjs app/routes/_panel/stats-operational.test.tsx` |
| `internal/gateway/stats_operational_test.go` | Existing account-scoped status/history/privacy tests | Base for telemetry API regression; does not cover Telegram RTT, sends, paginated errors. | Not run in this preparation | `go test ./internal/gateway -run 'OperationalStats|ConnectionTelemetry' -count=1` |

## F. Red-phase evidence

- Command: `node scripts/test-responsive.mjs app/routes/_panel/stats-dashboard-corrective.responsive.test.tsx`
- Exit code: `1` (expected: missing requested UI behavior).
- Failure excerpts:
  ```
  Telegram statistics omit global health, recent-problem, and technical sections
  AssertionError: expected output not to match /همه‌چیز درست کار می‌کند/
  Telegram account rows expose compact metrics and an expandable report
  AssertionError: Telegram dashboard is missing تعداد حساب‌ها
  ```
- Both tests compile and run against unchanged production code. They assert
  current user-visible behavior that contradicts the requested redesign.
- Environment/unrelated failures: none in this focused run. No production code
  was edited. Browser interaction behavior is not yet covered by the SSR tests.

## G. Implementation instructions

1. Approval received: user explicitly approved
   `correct-statistics-dashboard-accounts-and-telemetry.md` on 2026-11-27.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this handoff and
   relevant skills. Preserve the current dirty tree.
3. Rerun the exact Red command in §F and compare with recorded failure evidence.
4. Execute §D incrementally; add backend tests before backend code and UI tests
   before UI code. Do not call a build, SSR test, or fixture screenshot browser
   verification.
5. Record completed criteria and actual command outcomes in §I/§J.

## H. Validation

- Focused collector/store/worker/gotd, publishing attribution, gateway
  authorization/pagination and OpenAPI contract tests.
- Focused stats UI/permission/responsive/RTL tests; `npm run typecheck` and
  `npm run build` in `web/apps/web`; shared UI typecheck if modified.
- `go test ./... -count=1`, `go vet ./...`, `go build ./...`, `gofmt -l .`,
  relevant docs/OpenAPI contract tests, and `git diff --check`, reporting
  existing dirty-worktree failures without claiming a clean baseline.
- Real browser interactions and screenshots; distinguish these from SSR/build
  verification and live Telegram connection verification.

## I. Progress

- [x] Discovery completed
- [x] Plan written
- [x] Tests written (§E)
- [x] Red verified (§F)
- [x] Approved by user
- [x] Implementation started
- [x] Removed the Telegram global health, recent-problem, and technical
      sections. Added six compact KPI cards, collapsed independently controlled
      account cards, safe remote display identity/username/masked phone, and
      truthful response-chart empty states.
- [x] Added safe account identity/creation fields to the operational telemetry
      DTO and documented them in the OpenAPI schema/contract test.
- [x] Reconciled old Statistics SSR expectations with the replacement UI and
      fixed the account-statistics test's real-store-clock range fixture.
- [x] Focused Statistics responsive/UI tests: 18/18; focused telemetry/gateway
      tests; relevant OpenAPI contract test; frontend typecheck and build;
      `go vet ./...`, `go build ./...`, changed-file gofmt, and
      `git diff --check`.
- [ ] Persisted authenticated Telegram response-time probes, send/activity
      aggregation across manual and automation paths, and account-specific
      paginated error APIs are not implemented. Expanded report sections use
      honest unavailable/empty states and do not claim those values exist.
- [ ] Full Go suite is not green: dirty-tree failures remain in OpenAPI
      canonical local-channel routes, broad gateway authorization/resource
      tests, and gotdclient sticker/readback. The checkout baseline is heavily
      modified, so those failures cannot be classified as pre-existing here.
- [ ] No browser executable/automation was available. Expansion, multi-account
      interaction, range/refresh state preservation, responsive RTL and
      screenshots remain unverified.
- [ ] Overview/WordPress/Hardware were reviewed but not completed against the
      previous handoff: WordPress remains count-only; Hardware displays current
      values and sampled rows rather than the full requested chart audit.
- [ ] Remaining acceptance criteria and validation are incomplete; status
      remains `VERIFYING`, not `DONE`.

## J. Final notes

- The earlier handoff approval authorizes the earlier scoped dashboard shell,
  not this corrective account-level redesign.
- Current focused Red: 0/2 tests pass, with assertion failures for the existing
  banner and missing KPI/expand interface.
- The screenshot referenced by the user was not available as a file in this
  session; the implementation audit was verified directly against `stats.tsx`
  and the provided requirements.
- Implementation changed the Telegram Statistics UI, shared Collapsible
  wrapper, safe operational account identity DTO, OpenAPI contract, and one
  account-statistics test clock fixture. No migration, Telegram probe, send
  attribution pipeline, paginated error route, or browser verification was
  completed.
- `npm install` added Recharts to the app and workspace lockfile. `npm run
  build` succeeded; the embedded panel mirror/prune script was deliberately not
  run because generated panel files are user-owned dirty work.
- `go test ./... -count=1` failed in the unrelated dirty-tree suites listed in
  §I; `go vet ./...` and `go build ./...` passed. The focused docs test for the
  updated telemetry schema passed; the full docs package still fails the
  canonical local-channel route assertions.
