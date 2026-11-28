---
task_id: redesign-statistics-overview-dashboard
title: Redesign Statistics Overview Dashboard
status: VERIFYING
created: 2026-11-28
updated: 2026-11-28
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-28)
---

# Redesign Statistics Overview Dashboard

## A. Metadata

The user explicitly approved this handoff on 2026-11-28; implementation is
underway.

## B. Requirements

### Problem

The current `OverviewSummary` in `web/apps/web/app/routes/_panel/stats.tsx`
renders only Telegram and WordPress counts plus CPU (and only when authorized).
It does not summarize service health, activity, hardware capacities, or provide
detail links. The surrounding page already has Telegram, WordPress, and Hardware
tabs.

### Desired behavior

- Present a compact, data-backed system-health summary, differentiating current
  status from selected-range statistics and unknown/unavailable data.
- Summarize Telegram accounts using the existing range-filtered telemetry,
  including current connection statuses, send counts, error counts, safe display
  names, server keys where returned, and known availability values.
- Keep WordPress and hardware summaries honest about the currently available
  API data; do not trigger external health checks or invent counts/measurements.
- Provide compact active issues and relevant detail navigation while preserving
  the chosen `range` in tab links.
- Preserve the existing dedicated tabs, permission scoping, refresh behavior,
  RTL/Persian numerals, and embedded-asset safety.

### Acceptance criteria

- [ ] Overview is meaningfully populated without duplicating dedicated-tab
  details.
- [ ] Current connection state and selected-range activity are labeled
  distinctly; null/failed reads are not displayed as zero.
- [ ] Telegram and WordPress detail links preserve the selected range.
- [ ] Hardware metrics use only recorded measurements and do not make live
  hardware reads or external service checks merely by opening Overview.
- [ ] Partial failures in one data source do not erase successful sections.
- [ ] Relevant panel tests, typecheck, production build, and scoped formatting
  pass; existing unrelated failures are reported accurately.

### Out of scope

- Redesign of Telegram, WordPress, or Hardware dedicated tabs.
- New WordPress monitoring/health checks, publish history API, or operational
  telemetry backend unless implementation discovery proves a small existing
  endpoint is available and required.
- OpenAPI/API contract changes without a separate explicit, justified need.
- Mirroring/pruning `internal/panel/files` while its generated assets contain
  existing user work.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `web/apps/web/app/routes/_panel/stats.tsx` | URL-backed tab/range route, shared loader, page composition, and all four tab views |
| `web/apps/web/app/routes/_panel/stats.test.tsx` | Existing Statistics loader/render tests; added overview behavior tests |
| `web/apps/web/app/routes/_panel/stats-operational.test.tsx` | Operational Telegram coverage and error/unknown-state expectations |
| `web/apps/web/app/routes/_panel/stats-dashboard-corrective.responsive.test.tsx` | Dedicated Telegram UI expectations |
| `internal/gateway/stats.go` | `/local/stats/dashboard` counts and `/local/stats/telemetry` range-filtered account telemetry |
| `internal/gateway/stats_hardware.go` | Permission-protected hardware history/current/summary handlers |
| `.agents/memory/STATE.md` | Prior Stats implementation gaps and current heavily modified worktree state |
| `.agents/skills/telesync-admin-ui/SKILL.md` | Route-owned fetches, API failure states, RTL and shared UI constraints |

### Symbols and contracts

- `clientLoader()` gets selected `range`, auth access, `/local/stats/telemetry`,
  `/local/stats/dashboard`, and permission-gated `/local/stats/hardware` in
  parallel with `Promise.allSettled`. A 401 remains fatal; other sources can be
  missing independently.
- `StatsContent()` renders Overview, Telegram, WordPress, and permission-gated
  Hardware tabs. `changeTab()` modifies URL search params while retaining
  unrelated params, including `range`.
- `OverviewSummary()` currently renders two count cards plus CPU text.
- `TelegramSummary()` uses range-filtered connection telemetry; the dedicated
  Telegram view includes per-account summaries/details.
- Hardware tab separately polls `/local/stats/hardware/current` every five
  seconds only while active. Do not reuse this live-read behavior in Overview.
- `dashboardStats()` returns visibility-scoped counts; WordPress is one nullable
  count and not a site inventory.
- `connectionTelemetryStats()` scopes accounts before aggregating and returns
  connection current status, persisted monitoring history, and per-account send
  totals/activity/errors where the store supports it.
- Hardware range endpoint returns sampled history and a current value from the
  sampled dashboard; the separate `/current` handler reads `HardwareSource`
  directly. Hardware fields are nullable.

### Dependencies and call paths

- `StatsRoute` → `clientLoader` → `/auth/me` + dashboard/telemetry/(permitted)
  hardware → `StatsContent` → selected tab view.
- Telegram tab → `TelegramSummary` + `ConnectionCard`; errors and send-operation
  totals come from the existing telemetry contract.
- WordPress tab → `ResourceSummary`; only visible-site count is available to
  Statistics today. There is no WordPress connectivity-monitoring or
  range-filtered publish summary in the inspected Stats backend.
- Hardware tab → `HardwareSummary`; history and current polling are intentionally
  separated.

### Graphify findings

- Initial graph stats: 12,408 nodes, 57,031 edges, 32 communities, 92% extracted.
- Graph queries located `StatsContent`, `dashboardStats`, and telemetry/
  hardware handler files. The graph is a locator, not proof of freshness against
  the heavily modified tree; all implementation facts above were verified by
  source reads.
- No open pull requests were found targeting the detected base branch.

### Constraints that apply

- Keep source changes behavior-first and preserve the extensive unrelated dirty
  work and generated embedded assets.
- Use `EmptyState`, `ErrorState`, `LoadingState`, existing shadcn components,
  Lucide icons, Persian formatting, and logical RTL layout.
- Avoid N+1 reads, history-list downloads, extra polling, health checks, and
  aggregation of operation categories with different units.
- Preserve permissions and safe identity; no phone numbers, credentials, or
  backend secrets in overview labels.

### Unknowns / risks

- WordPress site names/domains/statuses are not provided by the existing
  Statistics counts endpoint; using the WordPress collection would add a request
  and still would not provide reliable connectivity state. Do not infer online
  status from registration.
- The Statistics contract currently has no WordPress publish outcomes, so
  published/failed post KPIs cannot be asserted without new backend data.
- `total_errors` must not double count Telegram telemetry errors and failed send
  operations. Keep separate metrics unless the existing definitions establish
  disjointness.
- `overall_status` on Telegram telemetry is not a whole-system health status;
  calculate overview health explicitly from known current service states and
  keep unavailable hardware non-fatal.
- `git status` shows a very large number of untracked/modified implementation
  and embedded files, including prior Stats work. These are user-owned work and
  must not be cleaned, regenerated, or overwritten.

## D. Implementation plan

1. `web/apps/web/app/routes/_panel/stats.tsx` — factor small pure overview
   selectors from already-loaded `telemetry`, `dashboard`, and permitted
   sampled `hardware`; model unknown separately from zero. Preserve section
   availability when `clientLoader` receives partial failures.
2. Same route — replace count-only `OverviewSummary` with compact health,
   combined KPI row(s), bounded Telegram summary, honest WordPress count/limited
   status, sampled hardware bars/capacity/uptime only when provided, and
   actionable active issues. No additional backend requests unless new source
   review establishes a necessary existing endpoint and permission contract.
3. Same route — generate tab links from current URL parameters with the
   destination `tab` set, retaining `range`; keep the range selector and refresh
   behavior unchanged.
4. `web/apps/web/app/routes/_panel/stats.test.tsx` — extend behavior-first tests
   for current health, mixed per-source states, range-aware links, bounded
   summaries, unknown hardware, and no false zero/error assertions.
5. Run focused panel tests and verify existing dedicated-tab tests; run web
   typecheck/build and scoped Prettier/diff checks. Avoid embedded asset mirroring
   unless a safe additive integration is established.

### Must not change

- Dedicated Telegram/WordPress/Hardware tabs, permissions, endpoint contracts,
  telemetry semantics, range URL behavior, or current hardware polling cadence.
- Generated `internal/panel/files` user-owned work.
- Unrelated dirty files, handoffs, tests, or graphify output.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `web/apps/web/app/routes/_panel/stats.test.tsx` | `overview summarizes current service health and links to detail tabs preserving range` | Missing health summary, Telegram details, KPIs, and range-preserving links | FAIL (genuine Red: missing «وضعیت کلی سیستم») | `node scripts/test-panel.mjs` in `web/apps/web` |
| `web/apps/web/app/routes/_panel/stats.test.tsx` | `overview treats missing hardware as unknown rather than a service failure` | Unknown resources must not make overview claim healthy | FAIL (genuine Red: current Overview has no unknown system status) | `node scripts/test-panel.mjs` in `web/apps/web` |
| `web/apps/web/app/routes/_panel/stats.test.tsx` | existing Statistics test inventory | Protect existing tabs/range/loading/telemetry/hardware behavior | Mixed; see §F | `node scripts/test-panel.mjs` in `web/apps/web` |

## F. Red-phase evidence

- Command: `node scripts/test-panel.mjs` (from `web/apps/web`)
- Exit code: `1`.
- New assertions fail against current production code:
  - `overview summarizes current service health and links to detail tabs preserving range` — `overview is missing وضعیت کلی سیستم`.
  - `overview treats missing hardware as unknown rather than a service failure` —
    no «وضعیت نامشخص» is rendered.
- These are genuine Reds: the current `OverviewSummary()` only renders static
  Telegram/WordPress count summaries and an optional CPU line, so it has no
  system-health state or service-detail navigation.
- The runner also reports unrelated existing failures in channel-information
  dialog, message-action positioning, and a hardware lifetime-network totals
  assertion. It compiled and executed the two new tests; no production files
  were changed.
- Environment/infrastructure failures: none for these assertions.

## G. Implementation instructions

1. Verify you are authorized: the user explicitly named this handoff as
   approved. If not, stop and report `AWAITING_APPROVAL`.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this file, and
   `.agents/skills/tdd-go/SKILL.md`. Also follow the Admin UI skill noted above.
3. Confirm the baseline commit still exists and the working tree is sane;
   re-run the Red command in §F and compare with recorded evidence.
4. Execute §D in order. Do not rewrite §E tests except to fix genuine test
   bugs, and say so in §J if you do.
5. Run §H validation. Record results in §I and §J.

## H. Validation

- Targeted: `node scripts/test-panel.mjs` in `web/apps/web`; inspect and report
  task tests separately from unrelated existing failures.
- Regression: `npm run typecheck` and `npm run build` in `web/apps/web`.
- Static: focused Prettier check and `git diff --check`.
- Backend tests/build/OpenAPI checks are required only if a backend or contract
  change is ultimately shown to be necessary.
- Done when the Overview criteria in §B pass and §J records actual commands and
  outcomes. No browser/live-system verification is claimed unless performed.

## I. Progress

- [x] Discovery completed
- [x] Plan written
- [x] Tests written (§E)
- [x] Red verified (§F)
- [x] Approved by user
- [x] Implementation started
- [x] Implementation completed
- [ ] Targeted suite fully passed (new Overview assertions pass; suite has
  unrelated and pre-existing failures recorded below)
- [ ] Typecheck passed (blocked by existing channel-dialog and Stats fixture
  type errors)
- [x] Production build passed
- [x] Scoped formatting and diff checks passed
- [ ] Validation complete → status `DONE`

## J. Final notes

Implementation replaces the count-only Overview with an explicit Telegram
health summary, range-labelled activity KPIs and charts, bounded account list,
honest WordPress count, sampled hardware capacity indicators, issue list, and
range-preserving detail links. It uses only existing loader data; no backend,
permission, polling, dedicated-tab, or embedded-asset changes were made.

Validation on 2026-11-28:

- `node scripts/test-panel.mjs`: exit 1; all three new Overview tests pass.
  The runner reports eight other failures: five channel-information/message
  action failures; two existing Telegram-overview refactor expectations; and
  one hardware lifetime-network totals assertion.
- `npm run typecheck`: exit 2; blocked by pre-existing channel-dialog
  `onCopyHistory`/`layout` type errors and two Stats fixture properties absent
  from `HardwareResourcePoint` (`total_rx_bytes`).
- `npm run build`: passes.
- `npx prettier --check app/routes/_panel/stats.tsx
  app/routes/_panel/stats.test.tsx`: passes.
- `git diff --check` for the touched route, test, handoff, and memory files:
  passes.
- No browser or live-system verification was performed. Keep status `VERIFYING`
  until the known suite/typecheck failures are resolved or accepted separately.
