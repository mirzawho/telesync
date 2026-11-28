---
task_id: wordpress-statistics-health-dashboard
title: WordPress statistics and health monitoring dashboard
status: VERIFYING
created: 2026-11-28
updated: 2026-11-28
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-28)
---

# WordPress statistics and health monitoring dashboard

## A. Metadata

The existing working tree is heavily modified and contains many untracked files,
including current Statistics route/tests, telemetry and hardware work. All such
work is user-owned and must be preserved. This handoff was prepared against the
working tree as inspected; the baseline commit is recorded for identification,
not as a clean-tree claim.

## B. Requirements

### Problem

The WordPress tab at `/admin/stats?tab=wordpress` currently renders only the
registered-site count. There is no WordPress health sample history, per-site
health summary, or WordPress publication outcome aggregation in the Statistics
API. The Telegram Statistics tab already has a background sampler, durable
samples, range aggregation, per-account cards and a status timeline that provide
the intended architectural and UI pattern.

### Desired behavior

- Add durable background WordPress monitoring and range-based aggregate/read
  APIs; page refresh reads saved data and does not trigger remote checks.
- Keep DNS, network probing, anonymous Website HTTP, anonymous REST API,
  authenticated REST API, permission inference, and TLS observations separate.
- Use the existing WordPress client and the same sealed Application Password
  authentication mechanism as publishing. No test may mutate a real site.
- Return curated, sanitized DTOs only; never return or persist credentials,
  Authorization headers, or full remote response bodies.
- Derive the overall state from fresh Website/REST/auth/permission checks.
  ICMP/network probe failure alone must not mark a site unhealthy. Stale or
  missing samples remain unknown.
- Aggregate successful, failed, pending/in-flight and unknown WordPress publish
  operations without counting retries as separate publications.
- Scope every site result through the existing site visibility authorization.
- Present the WordPress tab in the same visual/system pattern as Telegram,
  with summary metrics, distinguishable site cards, status timelines, compact
  details and publication outcome chart. Overview must consume the same
  aggregate logic rather than duplicating it.
- Document any new route/contract in `docs/openapi.yaml` and its contract tests.

### Acceptance criteria

- [ ] Website identity, domain, registered base URL, icon, resolved IPs and
      latest check time are shown per visible site.
- [ ] DNS resolution and IP changes are persisted and visible; IPv4/IPv6 and
      DNS duration are represented without claiming DNS addresses are origin IPs.
- [ ] ICMP outcomes distinguish success, timeout, inaccessible/unsupported and
      execution error; no fabricated ping values. TCP connect latency, if used,
      is labelled as TCP and never as ICMP.
- [ ] Anonymous Website and public REST API checks are independent, bounded,
      validated and send no credentials. REST success requires a valid,
      expected JSON response, not merely HTTP 200.
- [ ] Authenticated read-only check uses the configured WordPress authentication
      via the shared client. Invalid credentials, permission denial, API
      unavailable, timeout, TLS error, unexpected response, not configured and
      unknown remain distinguishable where evidence permits.
- [ ] Capability/write permission is reported unknown unless it can be
      established read-only; monitoring never creates a post/media/user.
- [ ] TLS validity, hostname and expiration are recorded with verification
      enabled. HTTP sites show HTTPS as not used; credentials are never sent
      over insecure transport.
- [ ] Health precedence is tested: unavailable Website → unavailable; failed
      public REST → REST problem; bad auth → auth problem; denied permission →
      permission problem; all required checks successful → healthy; otherwise
      unknown/unstable. Network/ICMP does not override healthy HTTP/API checks.
- [ ] Historical uptime uses only known observation intervals; long gaps and
      missing samples remain unknown, not up or down.
- [ ] WordPress publication counts and chart are range-based and do not count
      idempotent replays/retries repeatedly.
- [ ] Background collector is bounded, configurable, cancellable, prevents
      per-site overlap, isolates site errors, rate-limits manual rechecks if
      offered, and prunes retained samples.
- [ ] API and UI apply the selected range, preserve loading/error/empty states,
      and Overview reuses the same WordPress aggregate.
- [ ] Tests cover authorization isolation, SSRF/redirect/rebinding protections,
      response limits, no credential leakage, and a single-site failure not
      stopping other sites.
- [ ] Relevant Go, OpenAPI, web typecheck/build and regression checks pass.

### Out of scope

- Publishing to test real WordPress sites or creating temporary remote content.
- Claiming an IP is an origin IP based on DNS, or treating ICMP as HTTP health.
- Inferring WordPress write capabilities by performing a write.
- Replacing the existing Telegram monitoring model or changing unrelated dirty
  work.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `web/apps/web/app/routes/_panel/stats.tsx` | Statistics page, Telegram cards/timeline, range selector and current count-only WordPress tab. Untracked in the inspected worktree. |
| `web/apps/web/app/lib/types.ts` | Frontend API DTOs; WordPress identity exists, no WordPress monitoring DTO was found. |
| `internal/gateway/stats.go` | Count dashboard and Telegram telemetry response/aggregation. Modified in the inspected worktree. |
| `internal/gateway/wordpress.go` | WordPress route, `WordPressClient`, backend-only `Credential` decryption path and visibility helpers. Modified in the inspected worktree. |
| `internal/wordpress/client.go` | Shared WordPress REST client; Basic Auth, response limit, HTTPS/public-host policy, resolve-once safe dial and no redirects. |
| `internal/channelstore/wordpress.go` | WordPress site record: URL/title/icon/username and sealed credential. |
| `internal/channelstore/connection_telemetry.go` | Durable Telegram monitoring sample pattern and query methods. |
| `internal/telemetry/collector.go`, `aggregate.go`, `operational.go` | Telegram background lifecycle, bounded concurrency, retention, range aggregation and curated statistics DTO patterns. |
| `internal/channelstore/publish_operations.go` | Durable publication idempotency/status model (`in_flight`, `succeeded`, `failed`, `unknown`). |
| `internal/channelstore/migrate.go` | Append-only migration definitions, including existing telemetry and hardware sample tables. |
| `internal/runtime/runtime.go`, `cmd/telesync/runtime.go` | Background runner startup and graceful shutdown wiring. |
| `docs/openapi.yaml`, `docs/openapi_test.go` | Standalone API contract and contract tests. |
| `internal/telemetry/wordpress_health_test.go` | New behavior-first health-precedence test; currently Red (see §F). |

### Symbols and contracts

- `telemetry.New(Config)` / `(*Collector).Run(ctx)` — existing configurable
  periodic sampler pattern with cancellation, bounded concurrency and retention.
- `channelstore.ConnectionTelemetrySample` and
  `RecordConnectionTelemetrySample` — durable normalized sample model; this is
  Telegram-only and should not be overloaded with WordPress fields.
- `wordpress.Client.Probe(ctx, baseURL, username, password)` — authenticated
  `GET /wp-json/wp/v2/settings` and optional media read. It currently requires
  `manage_options`, so it cannot by itself classify authentication separately
  from capability denial.
- `gateway.Server.Credential(ctx, id)` — existing backend-only credential
  decryption path. Calls must be made only after site visibility authorization.
- `channelstore.PublishOperation` — records idempotent operation state and
  destination type/id; retry reopening uses the existing row.
- `GET /api/v1/local/stats/dashboard` currently returns visible collection
  counts. `GET /api/v1/local/stats/telemetry?range=...` returns Telegram
  operational metrics and persisted Telegram history.

### Dependencies and call paths

- Runtime starts `BackgroundRunner` implementations alongside supervisor and
  automation runners and waits for them during shutdown.
- Telegram sampler: runtime → telemetry collector → worker health → SQLite
  sample store → gateway range aggregation → Statistics route.
- WordPress publishing: gateway permission/route → `Credential` decrypts the
  stored secret → shared WordPress client sends Basic Auth REST request.
- Planned monitoring must reuse the runtime runner, SQLite migration/store,
  gateway authorization and shared WordPress client boundaries; it must not
  make remote calls from the page loader.

### Graphify findings

- `graph_stats`: 12,408 nodes, 57,031 edges, 32 communities (92% extracted).
- Targeted queries connected the Statistics frontend to
  `internal/gateway/stats.go`, the shared WordPress client and its SSRF
  protections, WordPress persistence, and runtime telemetry runner.
- Graph freshness against the modified worktree is unverified. Graphify output
  itself is already modified/untracked in the worktree; preserve it.
- No open PRs were reported.

### Constraints that apply

- Preserve all current working-tree changes; do not reset, clean, overwrite or
  regenerate embedded assets except through the established build when approved.
- Behavior-first Go tests; use `httptest`/in-memory transports and controlled
  resolvers. No live credentials or remote side effects.
- Deny-by-default permissions: every site route/query must use the established
  site visibility rules. Do not expose site records merely because a caller has
  global Statistics access.
- Use a new migration, never edit an applied migration. Apply sample retention
  and indexes appropriate to per-site/time-range queries.
- Route/DTO changes require updating `docs/openapi.yaml` and contract tests.
- Follow WordPress HTTPS/public-host/resolve-once/no-redirect/no-proxy guards.
  Revalidate redirect destinations if the policy ever changes; never forward
  credentials to a different origin.
- HTTP health checks and anonymous REST checks must not use the authenticated
  request builder. Bound timeout and response body size and sanitize errors.
- Distinguish backend/unit tests, build/typecheck and live verification; no
  sandbox skip counts as a pass.

### Unknowns / risks

- Exact monitor schedules are not currently established for WordPress.
  Requested 1m/5m/1h cadence is a proposal; make all intervals configurable
  together in one WordPress monitoring config and avoid scattered constants.
- Go's standard library does not expose portable ICMP without platform
  privileges. Decide whether to use a vetted non-root ICMP implementation or
  report unsupported and separately measure TCP connect latency. Never shell
  out with an untrusted hostname.
- `WordPressClient` is currently HTTPS/public-host-only and has no anonymous
  check method. Public HTTP support and mixed-content policy must not silently
  weaken the credential transport restriction.
- Read-only detection of post/media write capabilities may not be reliable
  through the installed WordPress/API/plugin setup; default to unknown absent
  authoritative evidence.
- `publish_operations` is described as an idempotency/retry record, not a full
  publication history. Confirm its retained outcomes are sufficient for the
  requested time-range report; do not count replay attempts as new operations.
- The checkout has extensive staged/unstaged/untracked/deleted work, including
  statistics code/tests, telemetry/hardware files, generated panel assets and
  API documentation changes. Full-suite failures may be unrelated; validate
  using a narrow overlay only when it excludes a clearly unrelated dirty test,
  and report both raw and filtered results.
- Several requested capabilities form a large feature across runtime, storage,
  security, API and UI. Implement in vertical slices and keep unsupported
  measurements explicitly unknown rather than promising fabricated metrics.

## D. Implementation plan

1. `internal/telemetry/wordpress_health.go` — implement the contract exercised
   by §E: `WordPressHealthChecks` with website, public REST, authentication,
   permission and network probe statuses; typed `WordPressOverallHealth`;
   `DeriveWordPressHealth(checks)`. Network probe status is informational and
   cannot change overall HTTP/API health. Missing/unrecognized evidence yields
   unknown.
2. `internal/wordpress/client.go` — add bounded anonymous Website/REST probes
   and authenticated read-only current-user authentication probe using the
   same safe origin/policy and Basic Auth. Track response status/latencies,
   validate content shape, classify errors without leaking response data, and
   never follow redirects or send credentials to another origin. Keep TLS
   verification enabled.
3. `internal/channelstore/` — add a new migration and store model for WordPress
   samples, indexed by `(site_id, sampled_at)`, with normalized statuses,
   nullable measurements, resolved IPs, sanitized error codes and retention.
   Cascade deletion with site deletion. Add publication-operation aggregation
   that counts each persisted operation once by destination/site and range.
4. `internal/telemetry/` — implement an independently configured WordPress
   collector using injected inventory/client/store/clock seams; per-site
   timeout, bounded concurrency, overlap prevention, cancellation, per-site
   fault isolation and pruning. Keep DNS/TCP/TLS/HTTP/API/auth checks separate.
5. `internal/runtime/runtime.go`, `cmd/telesync/runtime.go` — wire the runner
   through existing lifecycle and shutdown. Read intervals/concurrency/retention
   from a single configuration section with validated defaults.
6. `internal/gateway/stats.go`, `gateway.go`, `users.go` (or the matching route
   owners in this checkout) — add range query and response DTOs, authorize every
   returned site using `visible()`, use freshness rules for current status,
   aggregate publish operations and expose the same aggregate for Overview.
   Add a rate-limited manual per-site recheck only if the existing handler
   seams make it safe; ordinary refresh must remain read-only.
7. `docs/openapi.yaml`, `docs/openapi_test.go` — document the final implemented
   routes, range parameters, DTOs, auth and error responses.
8. `web/apps/web/app/lib/types.ts`, `stats.tsx` and focused route/component
   tests — implement the WordPress cards, summary metrics, timeline, compact
   details and publish donut using the existing Telegram patterns and chart
   library. Preserve RTL URL/IP handling, zero-vs-missing, selected range,
   errors/loading/empty states and responsive/dark styling.
9. Add end-to-end mocked tests for health combinations, SSRF/redirects,
   DNS multi-address changes, TLS outcomes, operation counting, visibility and
   collector isolation. Run focused Go tests, OpenAPI contracts, web tests,
   typecheck/build and broader regression/static checks; record actual outcomes.

### Must not change

- Existing Telegram collector semantics and `ConnectionTelemetrySample`.
- Existing WordPress publishing semantics, credential storage format and
  `Probe` permission behavior unless separately covered by regression tests.
- Existing dirty files outside this task; do not replace the current Statistics
  or WordPress route work with a new implementation.
- Applied migrations, credentials, generated assets by hand, and any live
  WordPress site contents.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `internal/telemetry/wordpress_health_test.go` | `TestDeriveWordPressHealthUsesIndependentHTTPRESTAndAuthenticationChecks` | Healthy, ICMP-independent health, invalid credentials, permission denial, REST failure, site outage precedence and unknown data | RED: required symbols do not exist; compile failure is the exact documented contract gap. The unfiltered package test first hits unrelated dirty `hardware_test.go` API drift; see §F. | `go test -overlay /private/var/folders/bf/3vs5mcfd79b4gpgd0qxln7dw0000gn/T/opencode/wordpress-stats-red/overlay.json ./internal/telemetry -run '^TestDeriveWordPressHealthUsesIndependentHTTPRESTAndAuthenticationChecks$' -count=1` |

Additional test files to add during implementation:

- `internal/wordpress/client_test.go`: independent unauthenticated probes,
  valid/invalid current-user response, 401/403/429/500, timeout, invalid JSON,
  redirect to another origin, body cap, TLS/hostname/expiry, no credential
  forwarding and SSRF/rebinding defenses.
- `internal/channelstore/wordpress_monitoring_test.go`: persist/query/prune,
  IP changes/multiple IPs, migration preservation, site deletion and no secret
  persistence.
- `internal/telemetry/wordpress_collector_test.go`: cadence, concurrency,
  overlap prevention, cancellation, timeout and one failing site not blocking
  others; no fake samples for unsupported checks.
- `internal/gateway/wordpress_stats_test.go`: range aggregation, publication
  outcomes/retries, per-site visibility, no secret leakage and summary sharing
  with Overview.
- `web/apps/web/app/routes/_panel/stats-wordpress.test.tsx`: identity, distinct
  sites, statuses/timeline/range, missing data, error/empty/loading and
  publication chart.
- OpenAPI contract tests for every new route and response DTO.

## F. Red-phase evidence

- Initial command:
  `go test ./internal/telemetry -run '^TestDeriveWordPressHealthUsesIndependentHTTPRESTAndAuthenticationChecks$' -count=1`
- Result: exit code 1 before reaching the new assertion because pre-existing
  dirty `internal/telemetry/hardware_test.go` references API names absent from
  the current dirty `HardwareReading` and `HardwareResourceSample`:
  ```
  unknown field NetworkCounters in struct literal of type HardwareReading
  undefined: channelstore.NetworkCounterSnapshot
  undefined: channelstore.NetworkInterfaceCounter
  ```
- Filtered command used a Go overlay that substitutes only that unrelated
  `hardware_test.go` with `package telemetry_test`:
  `go test -overlay /private/var/folders/bf/3vs5mcfd79b4gpgd0qxln7dw0000gn/T/opencode/wordpress-stats-red/overlay.json ./internal/telemetry -run '^TestDeriveWordPressHealthUsesIndependentHTTPRESTAndAuthenticationChecks$' -count=1`
- Result: exit code 1 at compile with expected missing production contract:
  ```
  undefined: telemetry.WordPressHealthChecks
  undefined: telemetry.WordPressOverallHealth
  undefined: telemetry.WordPressCheckHealthy
  undefined: telemetry.DeriveWordPressHealth
  ```
- Why this is a genuine Red: §D.1 specifies the exact API and behavior required
  by this table test. The compiler reaches the newly added test once only the
  unrelated dirty hardware test is overlaid; no assertion was weakened.
- Environment/unrelated failures: unfiltered package test remains blocked by
  the existing hardware API/test drift described above. No production source
  code was modified.

## G. Implementation instructions

1. Verify the user explicitly approved this exact handoff before implementation.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this file,
   `.agents/skills/tdd-go/SKILL.md`, `.agents/skills/api-documentation/SKILL.md`,
   and the WordPress routing/SSRF workflow skill as applicable.
3. Preserve all dirty state. Before implementation, inspect `git status` and
   compare the existing working-tree files with this handoff; do not reset,
   clean, stage or overwrite user changes. If task files have materially moved,
   update the handoff findings first.
4. Recreate the temporary Go overlay if it is unavailable, excluding only the
   unrelated hardware test, then rerun the §F test and compare the Red evidence.
5. Implement in §D order. Add/adjust tests before production code and never use
   live WordPress credentials or destructive remote operations.
6. Run §H and record all results in §J. Update `STATE.md` and append `LOG.md`
   without replacing existing user notes.

## H. Validation

- Targeted health logic: `go test ./internal/telemetry -run 'TestDeriveWordPressHealth' -count=1`
- WordPress client/store/gateway/collector tests with focused package selectors.
- Contract: `go test ./docs ./internal/gateway -run 'OpenAPI|ScalarDocs|WordPressStats' -count=1`
- Regression: `go test ./...`; `npm run typecheck` and the relevant web test/build
  commands in `web/`.
- Static/build: `gofmt -l .`, `go vet ./...`, `go build ./...`.
- Dirty-tree test overlay may be used only to isolate documented unrelated
  failures; report raw and overlaid outcomes separately.
- Done when all §B criteria are met and verified; ICMP/platform constraints and
  live-site behavior must be stated honestly. No live verification is required
  for unit acceptance and none may be claimed unless explicitly performed.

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

User explicitly approved this handoff on 2026-11-28. Implemented typed health
classification; bounded anonymous Website/public REST and authenticated
read-only current-user probes; migration 33 and curated per-site sample and
publish-operation storage; a background collector with bounded concurrency,
configurable schedules, DNS answer capture, per-site isolation, auth cadence,
retention and overlap prevention; runtime wiring; a protected-by-auth,
visibility-filtered range API with capped health history and publish totals;
OpenAPI response/path documentation; and WordPress Statistics cards, per-site
check details, health-history strip, publication donut and Overview issue/summary
integration. Probe permission and ICMP remain unknown/unsupported rather than
being inferred. The Statistics API does not probe sites.

Focused classifier, collector, WordPress client, store/prune/publish aggregation,
gateway no-probe/secret-exclusion, appconfig, and OpenAPI parse tests pass. The
newly affected Go packages required temporary overlays only to exclude unrelated
dirty hardware tests that reference absent APIs. `go build ./...` passes. The
full `go test ./...` remains red from existing hardware API/test drift, workflow
fixtures, docs contract drift and a gotd sticker readback failure. Full
`go vet ./...` is blocked by hardware test compile errors. Repository
`gofmt -l .` still lists unrelated files; task Go files are formatted.
`npm run typecheck` has only the existing channel-dialog and stale hardware
fixture errors, not this route. `node scripts/test-panel.mjs` fails in unrelated
channel-information/message-action/hardware assertions; no focused WordPress UI
test or browser check was run. No live WordPress checks were performed.

The focused WordPress Statistics UI rendering test passes. The same Stats test
bundle passes 11/12; its sole failure is the existing unrelated hardware
lifetime-traffic assertion. The OpenAPI YAML parses and references declared
components, and the gateway endpoint behavior test passes. Remaining
verification: reconcile dirty-tree regression failures and add exact route
contract assertions if desired. Do not claim live-site, ICMP, or actual
write-capability verification.
