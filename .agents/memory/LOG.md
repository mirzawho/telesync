# Log (newest last)

## 2026-12-02 — Implement Channel Copy publishing diagnostics

- Implemented the approved
  `.agents/handoffs/channel-copy-publishing-diagnostics.md`: original error
  causes survive publishing classification while caller messages stay sanitized;
  attempt trace IDs cross queue, source/destination RPC, worker, and gotd logs.
  Added migration 39 for bounded per-item attempt history, latest-summary/API
  surfaces, RTL history/details, and a safe isolated-destination reproduction
  procedure. Added build revision reporting. Delivery semantics, timeouts, and
  media limits were not changed.
- PASS: focused publishing/channelcopy/RPC/CLI Go suites; `go build ./...`;
  focused OpenAPI validity/copy contract; frontend copy API diagnostics tests
  (5/5); queue-detail diagnostics tests (4/4); and `git diff --check`.
- BLOCKED/FAIL: `go test ./...` and `go vet ./...` encounter pre-existing
  hardware-network API drift and a runtime fake-interface mismatch. The full
  gotd suite has a sticker readback test failure; focused document diagnostics
  passed earlier. Web typecheck has unrelated channel-information/hardware
  errors. Store migration retention and diagnostics-route authorization are not
  independently verified because the broader package suites do not compile.
- No authorized live Telegram reproduction was performed. Message 3427's cause
  and delivery outcome remain unknown; it was not resent and unknown outcomes
  remain protected from automatic retry. No production queue/database was
  changed. Handoff remains `VERIFYING`, not `DONE`.

## 2026-12-02 — Investigate persistent Channel Copy document unknown

- Verified `HEAD` and `origin/main` are `f111247` (`try to fix copy documents`),
  following `c3fabca` (`fix copy channel queue`). The latter introduced the
  durable queue; the former only changed unknown continuation/recovery/UI/API
  behavior and added mocked/synthetic document preservation/error-classification
  tests. Neither changed document publishing production code or exercised message
  3427 through a live source-download/destination-upload/Telegram path.
- The source maps a destination worker RPC timeout or unavailable response to
  `publish_outcome_unknown`. The RPC client timeout is `api.request_timeout`,
  whose source default is 30s and which is passed to account worker RPC clients.
  `classifySend` returns an error containing only the replacement code/message,
  not the original cause; channel-copy persistence replaces that with a second
  generic item message. A nil/unrecognized Telegram send result can also become
  unknown at destination-ID extraction. The supplied 38.265s interval is
  compatible with a 30s RPC timeout plus earlier source/media work and queue
  finalization, but does not identify which stage consumed time.
- No repo log files or SQLite database artifacts were present; no deployment
  revision/configuration, worker logs, per-stage durations, message metadata, or
  destination history were available. Therefore original error, exact failed
  stage, document properties, live deployment version, and actual delivery
  outcome are unconfirmed. Do not resend the unknown item.
- No implementation, schema, production database, Telegram state, or queue
  record changed. Investigation remains open pending sanitized runtime evidence.

## 2026-12-01 — Implement safe Channel Copy unknown continuation

- Implemented the approved
  `.agents/handoffs/channel-copy-unknown-continuation.md` queue behavior.
  Unknown publish outcomes and recovered in-flight sends now remain recorded
  without stopping later pending items. Unknown operations can resume only after
  discovery completes and only while pending items exist; existing sent,
  failed, and unknown item records are not reset or resent.
- Added the visible pending-only queue-detail action and explicit uncertainty
  caveat; synchronized the OpenAPI resume description and contract assertion.
  Document preparation/classification tests remain synthetic evidence only; no
  document pipeline production change was made.
- PASS: focused channelcopy suite, focused OpenAPI resume contract, document
  preservation/classification tests, gotd document filename test, queue detail
  UI tests (2/2), `go build ./...`, and `git diff --check`.
- BLOCKED/FAIL: broad channelstore/gateway test compilation hits unrelated
  missing hardware-network APIs; broad docs tests hit unrelated local-channel
  and hardware contract mismatches; broad gotd tests hit an unrelated sticker
  readback failure. Web typecheck has four unrelated channel-information/Stats
  diagnostics; panel suite has unrelated existing channel-information,
  chat-layout, and hardware failures. Exact document incident root cause still
  requires sanitized worker/RPC/publish evidence.
- No production database or live Telegram destination was changed or used.
  Handoff remains BLOCKED solely on the document incident evidence criterion.

## 2026-12-01 — Implement durable Channel Copy pagination and queue dashboard

- Implemented the user-approved
  `.agents/handoffs/channel-copy-pagination-and-queue-dashboard.md`. History RPC
  now carries an explicit before-ID; durable discovery checkpoints and validates
  cursor progress, and bounded oldest-first processing preserves albums.
- Added append-only migration 37 for cursor/item metadata and migration 38 for
  archive state. Added owner-scoped queue APIs and summary/detail/item paging,
  state-checked pause/resume/cancel, retry of confirmed failures only, and
  non-destructive archive. Unknown delivery outcomes are never retried.
- Added the Copy Queues navigation, list/detail pages, honest discovery progress,
  controls, and terminal-aware polling. Updated OpenAPI and contract assertions.
- PASS: focused channelcopy/worker/RPC tests; `go build ./...`; focused OpenAPI
  contract; frontend Copy Queue API tests 4/4; automation/navigation suite
  220/220; web production build; changed-Go gofmt and `git diff --check`.
- Blocked: channelstore/gateway tests fail at compile on unrelated dirty
  hardware-network tests referencing missing APIs. `npm run typecheck` has four
  unrelated channel-information/Stats errors. Panel runner is 272/278 with six
  unrelated channel-information/chat-layout/hardware assertions. `go vet ./...`
  is blocked by hardware API drift and an unrelated runtime fake interface.
  No clean-baseline comparison, browser interaction, or live Telegram run.
- Handoff remains `VERIFYING`; no exactly-once or live-verification claim.
  Embedded assets were not rebuilt; unrelated dirty work was preserved.

## 2026-12-01 — Implement v0.0.5 release preparation

- Implemented the user-approved `.agents/handoffs/release-v0.0.5.md`.
  `make version VERSION_ARG='v0.0.5 --no-tag'` updated the panel package and
  `apps/web` lockfile workspace to `0.0.5`; no local version tag exists.
- Added `telesync version` and passed the package version through regular,
  stripped release, and Docker Go builds. Focused CLI tests/vet passed; Node
  version tooling tests passed 20/20 and Docker contract tests 8/8. A direct
  static binary built with the release ldflags printed `telesync 0.0.5`;
  `go build ./...` passed.
- Scoped `gofmt`, `git diff --check`, sample JSON validation, and
  `go mod tidy -diff` passed. Full Go test/vet commands fail on unrelated dirty
  hardware API/test drift, OpenAPI contracts, workflow fixtures and a gotd
  sticker readback test. Frontend typecheck and panel tests also report
  unrelated channel-information/Stats/contract failures. No clean baseline
  comparison was made.
- Did not run `make build` or `make release`: pre-existing modified and
  untracked embedded panel assets could be overwritten. Handoff remains
  `VERIFYING` until the owner resolves the dirty build baseline. No
  commit/tag/push/upload/release/live service operation occurred.

## 2026-12-01 — Prepare v0.0.5 GitHub release

- Graphify reported 12,408 nodes, 57,031 edges and 32 communities; existing graph
  is stale relative to HEAD/working tree. Queried relevant release/version,
  panel, Docker, docs and CLI relationships and verified source facts directly.
- Confirmed `make version` exists and `version.mjs` supports `--no-tag`; plain
  version invocation would create a local tag. CI runs on `v*` and pushes
  versioned/production Docker images to GHCR. CLI has no version command.
- Reviewed README, runtime/migration docs, Makefile, Dockerfile, CI, ignore
  rules, tracked paths and reachable history. Heuristic token/private-key scans
  found no matches in checked source/doc patterns; `.env` and runtime data are
  ignored/untracked. `gitleaks` is unavailable; this is not a comprehensive
  credential scan. No tracked license/security/contributing/changelog files.
- The worktree already contains extensive unrelated dirty changes, generated
  assets and local runtime data; HEAD is one commit ahead of origin/main. Did
  not run builds or overwrite assets, change version/docs, create tags or
  publish.
- Added the CLI version behavior test. Focused command fails to compile as a
  documented missing-API Red (`cli.Deps.Version` absent); no production code
  changed. Handoff `.agents/handoffs/release-v0.0.5.md` is
  `AWAITING_APPROVAL`.

## 2026-12-01 — Prepare removal of Channel Copy progress view

- Graphify stats returned 12,408 nodes/57,031 edges; its local graph report is
  stale against HEAD. Narrower graph queries were noisy, so submission,
  lifecycle and toast facts were verified directly in source.
- Confirmed the dialog owns status polling/rendering and pause/resume/cancel
  controls, while the API helpers are a separate shared module. The accepted
  create POST uses `{ token }` without a dialog AbortSignal; closing the dialog
  cannot cancel the already accepted backend job. Channel Messages keeps the
  dialog mounted while closed; Channels conditionally mounts it.
- Confirmed app-wide Telesync toast system is `useToast` from
  `@workspace/ui/components/toast`, provided once by `app/root.tsx`.
- Added lifecycle source-contract tests to the existing dialog tests. Focused Red
  bundle compiles: 3 new tests fail as expected, 8 pass and one host-timezone
  DST fixture skips. No production code changed.
- Handoff `.agents/handoffs/remove-channel-copy-progress-view.md` is
  `AWAITING_APPROVAL`; do not implement without explicit approval naming it.

## 2026-12-01 — Implement accepted-submit Channel Copy dialog flow

- Implemented the user-approved
  `.agents/handoffs/remove-channel-copy-progress-view.md`: dialog now shows the
  shared success toast and closes on accepted POST; removed dialog-owned
  operation status/polling and controls; resets form on close/reopen while
  retaining values and idempotency intent on request failure. Shared API,
  backend behavior, and embedded assets were not changed.
- Focused dialog tests pass 12/12 under `TZ=America/New_York`; API tests pass
  3/3. Web production build, shared UI package typecheck, scoped Prettier, and
  `git diff --check` pass.
- `web/apps/web` typecheck fails on four diagnostics in channel-information and
  Stats files, outside the two changed dialog files. Panel suite reports 278
  tests: 271 pass, 6 fail and 1 skip. Failures cover four channel profile/info
  contracts, message-actions layout, and Stats lifetime network totals; no
  clean-baseline comparison was made. No DOM/browser harness was found.
- Handoff remains `VERIFYING`; do not claim the full suite/typecheck or browser
  verification passed. Existing unrelated dirty files were preserved.

## 2026-12-01 — Implement shared DateTimePicker navigation/time fix

- Implemented non-mutating Jalali month navigation from the actual displayed
  month boundary, removed duplicate RTL chevron transforms, and replaced native
  time input with reusable shared-Select hour/minute controls (00–23 / 00–59).
- Date/time selections now remain drafts until confirmation; opening resets the
  draft to the controlled value/current month, dismissal discards it, and clear
  remains an explicit immediate action. Preserved browser-local timezone/DST
  validation and RFC3339 instant serialization.
- Passed: DateTimePicker source tests 4/4; Jalali calendar tests 4/4; focused
  Channel History Copy tests 7 pass/1 expected timezone skip; web production
  build; shared UI typecheck; Prettier and scoped `git diff --check`.
- Aggregate panel suite remains failing in unrelated channel-information
  (2 tests), chat-layout (1) and Stats (1) tests. App typecheck remains blocked by
  four unrelated errors in channel-information and Stats. No browser/DOM harness
  available; no live copy or embedded-asset rebuild.
- Handoff
  `.agents/handoffs/fix-datetime-picker-jalali-navigation-and-time.md` is
  `VERIFYING`, not `DONE`, pending resolution of existing suite/typecheck
  failures and unavailable browser interaction checks.

## 2026-12-01 — Prepare shared DateTimePicker navigation/time fix

- Graphify reported 12,408 nodes/57,031 edges; the local report is stale against
  HEAD, so implementation facts were verified in source. No open PR targets main.
- Reproduced the exact month skip: `adjacentJalaliMonth` resets a date at the
  first of the displayed Jalali month to Gregorian day 15. For 1 Azar 1405 this
  is still Aban; the backward scan then returns Mehr. Reproduction:
  `آذر → مهر → مرداد → خرداد`. The two chevrons are also flipped by RTL CSS
  after their explicit Lucide directions. Date/time edits currently call
  `onChange` before the visible confirmation.
- Installed dependencies have Base UI 1.9.0 and shadcn CLI 4.23.0, but no
  shadcn Calendar, react-day-picker, Jalali date library, reusable TimePicker,
  DOM test package, browser automation package or shadcn MCP. Existing shared
  Select/Input/Button primitives are available; no dependency is proposed.
- Added four failing component source assertions, a Jalali month-sequence test
  against the planned `navigateJalaliMonth` helper, and panel-runner entries.
  The four source tests compile and fail as expected. The helper behavior test
  has the documented expected compile Red because the helper is not implemented.
  No production code changed.
- Handoff
  `.agents/handoffs/fix-datetime-picker-jalali-navigation-and-time.md` is
  `AWAITING_APPROVAL`; implementation requires explicit approval naming it.

## 2026-12-01 — Implement Channel History Copy dialog UX

- Implemented the approved
  `.agents/handoffs/refactor-channel-history-copy-dialog.md`: concise
  account-ID-safe source copy, shared account/channel fields, equal-width Tabs,
  active-range validation/payload construction, and a reusable Jalali local
  date/time picker. Existing `capability=send` loading, request DTOs,
  idempotency and operation polling/controls remain unchanged.
- Added helper tests for date/instant serialization, invalid local values,
  daylight-saving gaps/overlaps, Persian/Arabic digits, positive/safe IDs,
  inclusive endpoints, optional end omission, and date ordering. Focused
  `TZ=America/New_York` test bundle passes 8/8.
- `npm run build`, scoped Prettier and scoped `git diff --check` pass. The panel
  suite is 259 pass / 6 fail / 1 skipped (266 total); all task assertions and
  existing channel-copy API tests pass. Six failures concern channel-information
  dialog, message-action positioning and hardware lifetime totals, not this
  change. Account and responsive suites have 12 and 2 unrelated working-tree
  failures respectively.
- `npm run typecheck` remains blocked by four errors in channel-information
  files and stale hardware Stats fixtures. No clean-baseline comparison or
  browser/visual/keyboard verification was possible. No live copy operation,
  API/backend change, or embedded-panel asset rebuild occurred.
- Handoff remains `VERIFYING` pending clean frontend typecheck/regression
  verification and browser review. Preserve unrelated dirty files.

## 2026-12-01 — Prepare Channel History Copy dialog UX refactor

- Graphify reported 12,408 nodes, 57,031 edges and 32 communities; its report's
  build commit is stale against HEAD, so relevant facts were checked in source.
  Inspected the dialog, canonical account selector, send-capability channel
  loader, UI primitives, Persian date formatting, and existing API/backend range
  contracts.
- Added two test-only assertions for concise ID-safe description and Tabs/
  user-facing range fields, and registered them with the existing panel runner.
  Both focused tests fail on the old dialog as expected. The panel runner reports
  252/260: two intended Reds plus six unrelated dirty-tree failures (four
  channel-information-dialog, one message action-position, one lifetime-network
  total).
- No production source, API/backend contract, or generated asset changed.
  Preparation handoff
  `.agents/handoffs/refactor-channel-history-copy-dialog.md` is
  `AWAITING_APPROVAL`; implementation requires explicit approval naming it.

## 2026-12-01 — Implement workflow destination validation and error toasts

- On approval of
  `.agents/handoffs/fix-workflow-destination-validation-and-toasts.md`, added
  `workflowDestinationsField()` so each destination keeps its selected
  `accountID` through FormData serialization. The canonical completeness checks
  and API mapping remain unchanged.
- Client-side validation now reports through the existing toast utility.
  Backend/action failures are toasted on the submission transition, while
  connection failures remain on the root API connection-error bridge. Removed
  the repeated form-level alert, retained field guidance and conflict
  navigation, and guarded submits while pending.
- Focused workflow form tests pass 53/53; the full automation suite passes
  220/220. Web production build, UI package typecheck, scoped Prettier, and
  scoped `git diff --check` pass. Web app typecheck remains blocked by four
  unrelated existing channel-information dialog/test and stale hardware Stats
  fixture errors; it reports no changed workflow-file errors.
- Browser toast timing/deduplication and duplicate-submit interaction remain
  unverified; the available SSR/action tests do not exercise those interactions.
  Existing unrelated publishing/database/webhook work and generated panel
  assets were preserved; no embedded asset sync was run. Handoff remains
  `VERIFYING`.

## 2026-12-01 — Implement webhook event delivery fix (verification pending)

- Approved `.agents/handoffs/fix-webhook-event-delivery.md`. Corrected
  `Manager.buildUpdatesManager()` to use the configured profile/server key for
  update observations while retaining account ID for owner binding and
  account-scoped update state.
- Expanded the regression into an injected Telegram update → automation RPC →
  real SQLite source resolution → durable webhook job → local HTTP receiver →
  persisted delivery report test. It verifies media and text payloads, unrelated
  channel exclusion, replay idempotency and successful report visibility.
- Duplicate event processing now rechecks idempotent fan-out. This closes the
  persisted-event/failed-enqueue gap: a gotd replay can recover a failed
  scheduling attempt without creating duplicate durable jobs. Added regressions
  for replay recovery and per-webhook enqueue failure isolation.
- Added lifecycle logs for Telegram receipt/ingest outcome, source resolution,
  matched webhook IDs, scheduling, request attempt/result/status/duration and
  report persistence. Logs include safe identifiers/outcomes only; they omit
  connection/backend keys, URLs, raw errors, payload text and credentials.
  Payload preparation failures update the existing delivery row with a retryable
  status and error.
- Passing: full `internal/automation/events`, `internal/automation/webhooks`,
  `internal/rpc`; focused `internal/gotdclient` integration/update tests;
  `cmd/telesync` package tests; scoped `go vet`; `go build ./...`; scoped gofmt
  and `git diff --check`.
- Not green: `go test ./...` and `go vet ./...` encounter unrelated existing
  dirty-tree hardware API/test compile drift; full tests also fail docs
  OpenAPI assertions, workflow fixtures missing names, and gotd sticker
  readback. No clean-baseline comparison, live Telegram test, or deployed DB
  inspection. Handoff remains `VERIFYING`; preserve unrelated dirty work.

## 2026-12-01 — Prepare webhook event delivery fix

- Graphify located the gotd update handler, daemon ingest bridge, event
  subscription fan-out, queue, webhook service and delivery history. Source
  verification found that `Manager.buildUpdatesManager()` uses account-scoped
  `scopeKey()` as the update observation's client key, but
  `ManagedChannelForAccount` matches the persisted channel's server key.
- Added `TestAccountUpdateResolvesManagedChannelByServerKey` to
  `internal/gotdclient/updates_test.go`. It injects a representative new channel
  update through the actual update normalizer and daemon ingest backend against
  a real SQLite account/channel registration. The focused test compiles and
  fails because no event is persisted, confirming the early unmanaged exit
  before webhook fan-out.
- No live Telegram, app database, or configured webhook endpoint was available
  for this run. No production code changed. Handoff
  `.agents/handoffs/fix-webhook-event-delivery.md` awaits explicit approval;
  preserve existing unrelated dirty files.

## 2026-11-28 — Implement Telegram account identity resolution (partial)

- On explicit approval of
  `.agents/handoffs/telegram-account-identity-resolution.md`, added migration
  34 for separate name fields, photo reference and profile-sync timestamp.
  `Store.UpdateProfile` persists only same-session Telegram identity, rejects a
  changed Telegram user ID, and keeps last-known optional identity fields when
  a successful response omits them.
- Added immediate post-login and startup/one-minute worker-profile sync. It reads
  the existing per-account worker, so Statistics requests remain read-only and
  existing eligible sessions can be backfilled without login. Statistics now
  serializes safe Telegram ID/name/profile time and uses a per-connection
  pseudonym rather than a generic account label. Updated OpenAPI/type contract
  and used one shared identity component in Overview and Telegram.
- Focused channelstore, telemetry and docs tests pass with a temporary overlay
  excluding unrelated untracked hardware test files. `go build ./...`,
  `npm run build`, and scoped `git diff --check` pass. `npm run typecheck` still
  fails on pre-existing channel-information props and stale hardware fixture
  types. Gateway stats tests compile only after excluding another untracked
  hardware test, then fail unrelated existing permission assertions.
- Not complete: same-session self-avatar retrieval, account-scoped avatar cache
  and permission-checked route, photo sync, and dedicated shared identity UI
  tests/screenshots remain outstanding. Handoff remains `IMPLEMENTING`; no full
  suite or live Telegram verification is claimed.

## 2026-11-28 — Fix account Runner startup scan after profile migration

- Deployment logs exposed a startup crash: `runnerAccountColumns` still returned
  19 columns after `scanAccount` gained four profile destinations. Added the
  four profile columns in the shared scan order and extended the Runner listing
  test to verify the persisted profile fields are read back.
- The focused test first reproduced `expected 19 destination arguments in
  Scan, not 23`, then passed after the projection fix. The focused channelstore
  Runner/profile tests pass with the existing hardware-test overlay, and
  `go build ./...` passes.

## 2026-11-28 — Prepare WordPress statistics and health monitoring dashboard

- Graphify and source reads located the count-only WordPress tab, Telegram
  monitoring collector/sample store, WordPress Basic Auth client and credential
  boundary, publish-operation status records, and runtime background-runner seam.
- Added a table-driven health-precedence test covering healthy despite ICMP
  failure, invalid auth, permission denial, REST failure, site outage precedence,
  and unknown observations. The unfiltered telemetry package test is blocked by
  existing dirty hardware API/test drift. A temporary overlay excluding only
  that unrelated test reaches the intended compile-time Red on the documented
  health classifier API.
- No production code changed. Handoff
  `.agents/handoffs/wordpress-statistics-health-dashboard.md` is
  `AWAITING_APPROVAL`; preserve extensive existing dirty/untracked statistics,
  telemetry, hardware and generated-asset work.

## 2026-11-28 — Implement Statistics Overview dashboard

- Implemented current Telegram health summary, range-labelled KPIs, account
  status preview, send-status and available activity charts, WordPress count
  with an explicit monitoring limitation, sampled CPU/memory/disk indicators,
  compact active issues, and detail links retaining the selected range.
- Added a rendering test for measured vs. unavailable hardware and send activity.
  All three new Overview behavior tests pass in the full panel run.
- The panel runner exits 1 with eight failures outside the new Overview tests:
  five channel-information/message-action failures, two existing Telegram
  overview refactor expectations, and one hardware lifetime-network assertion.
  Typecheck is blocked by unrelated channel-dialog type errors and two existing
  Stats fixture fields absent from `HardwareResourcePoint`.
- Production build, scoped Prettier, and scoped diff checks pass. No API,
  backend, permission, polling, dedicated-tab, or embedded-asset changes; no
  browser/live verification. Handoff remains `VERIFYING`.

## 2026-11-28 — Implement removal of account statistics from details dialog

- User approved `.agents/handoffs/remove-account-statistics-from-details-dialog.md`.
  Removed the dialog's statistics action, view, range/fetch implementation,
  statistics-only imports, and token prop/call-site argument. Profile details
  and logout remain.
- Replaced the two statistics-presence assertions with checks for absence of
  the stats view/fetch and retention of profile/logout. Both focused tests pass;
  the Red-phase run failed on the intended stats references.
- `npm run build` passes. The full account test script remains red in unrelated
  profile/selector/login assertions. `npm run typecheck` fails on unrelated
  channel-dialog and stats fixture errors. Prettier flags the touched files and
  their HEAD versions also fail; `git diff --check` reports existing trailing
  whitespace in `account-option.tsx`.
- No browser verification was done. Preserve all other dirty files/assets.

## 2026-11-28 — Prepare removal of account statistics from details dialog

- Graphify stats returned 12,408 nodes, 57,031 edges, and 32 communities.
  Targeted traversal located `AccountDetailsDialog` and its contained
  `AccountStatisticsContent` flow in `account-list.tsx`.
- Existing account UI tests assert the statistics back action and range
  controls. The desired implementation removes that dialog flow but preserves
  account profile and logout behavior.
- Created `.agents/handoffs/remove-account-statistics-from-details-dialog.md`.
  No production or test files were changed. Red-phase tests were not written or
  run under the session instruction prohibiting tests unless requested.
- The component and test files, as well as the broader worktree, already have
  local changes; preserve them during implementation.


## 2026-11-28 — Prepare action-oriented channel information dialog

- Graphify stats returned 12,408 nodes, 57,031 edges, and 32 communities;
  freshness is unverified because the affected worktree is heavily modified.
  Source inspection traced view gating, category editing through the existing
  route editor, and history copy through the existing exact-identity/read gate
  into `ChannelCopyDialog`.
- Updated channel information SSR tests to require the compact identity-only
  profile, remove secondary metadata, and show the three requested equal-width
  actions/icons/order. No production code changed.
- `node scripts/test-panel.mjs` exits 1: new assertions fail against the old
  dialog. The run also has unrelated message-action-positioning and
  lifetime-network-total failures. No full suite pass is claimed.
- Handoff `.agents/handoffs/redesign-channel-information-dialog.md` is
  `AWAITING_APPROVAL`, `approval: not_requested`.

## 2026-11-28 — Prepare shared category visibility and manage-all

- Graphify stats: 12,408 nodes, 57,031 edges, 32 communities. Source inspection
  verified owner-scoped category reads/writes, `categories.view` as the
  category-list gate, the permission registry/editor, shared-category assignment
  checks, and user-scoped category member listings.
- User clarified to keep `categories.view` as the read gate and expand its
  visibility scope to all categories. The plan adds `categories.manage_all`,
  still requiring category view, preserves member-channel isolation, and
  returns per-row `can_manage` for UI authorization.
- Added behavior-first Red tests. Gateway tests fail because lists remain
  owner-scoped, the new permission is unknown, and assigning another owner's
  category returns 404. Frontend administrator tests fail because the
  permission is not offered or normalized. No production code changed.
- Handoff `.agents/handoffs/shared-category-visibility-and-manage-all.md` was
  approved by name and implemented; see the implementation entry below.

## 2026-11-28 — Implement shared category visibility and manage-all

- Registered `categories.manage_all` with a required `categories.view`
  dependency. Shared category reads now use the global category collection;
  category view-denies still win, category writes require view plus ownership
  or manage-all, and channel visibility remains independently filtered.
- Added `can_manage` to category responses and use it for per-row edit/delete
  controls. Added the permission to the Persian administrator editor/report and
  documented the authorization and capability in OpenAPI.
- Focused gateway regressions pass with the narrow overlay; administrator
  tests pass 32/32, the category responsive test passes 6/6, focused OpenAPI
  tests pass, `go build ./...` and scoped `git diff --check` pass.
- Broad checks remain blocked by unrelated dirty-tree failures: missing
  hardware APIs in untracked Go tests, stale local-channel/hardware OpenAPI
  assertions, unrelated frontend type errors, and one unrelated responsive
  dashboard-heading assertion. Handoff remains `VERIFYING`; no full-suite pass
  is claimed.

## 2026-11-28 — Prepare Persian duplicate-category error

- Graphify stats returned 12,408 nodes and 57,031 edges. A targeted call query
  located `categoryWriteError()` shared by category create/update.
- Added an exact Persian-message assertion to the duplicate-create test. The
  standard command is blocked by a pre-existing untracked hardware test's
  missing APIs; a temporary overlay excluding only that test reaches the
  intended Red: status/code remain conflict, but the message is English.
- No production code changed. Handoff
  `.agents/handoffs/persian-category-duplicate-error.md` is
  `AWAITING_APPROVAL`, `approval: not_requested`.

## 2026-11-28 — Prepare Persian digit normalization for Telegram login

- Graphify reported 12,408 nodes, 57,031 edges, and 32 communities. Targeted
  queries located the login attempt handler, account-auth service, phone config
  normalizer and CLI login flow; source inspection confirmed those paths.
- Added HTTP, direct account-auth, and config normalization tests. Each focused
  test compiled and failed because Persian digits were unchanged. The gateway
  test required a temporary overlay excluding only the unrelated untracked
  hardware test that references missing types.
- No production or OpenAPI code changed. Handoff
  `.agents/handoffs/normalize-telegram-login-phone-digits.md` is
  `AWAITING_APPROVAL`, `approval: not_requested`.
- Extensive existing source/docs/generated work and Graphify output were
  preserved.

## 2026-11-28 — Implement Persian digit normalization for Telegram login

- User approved `.agents/handoffs/normalize-telegram-login-phone-digits.md`.
  Added one shared Persian-to-ASCII digit mapper and applied it at the login
  HTTP boundary, shared account-auth service, and config phone normalization.
  Config continues stripping its existing separators; API/service paths retain
  formatting characters.
- Updated the login request OpenAPI description. Focused appconfig,
  account-auth, gateway login/account (narrow overlay), and OpenAPI tests pass.
  `go build ./...`, scoped `gofmt`, scoped `go vet`, and task-scoped diff check
  pass.
- Full `go test ./...` is not green: unrelated dirty-tree hardware test APIs
  fail compilation; workflow fixtures lack required names; docs assertions
  disagree on local-channel/hardware contracts; gotd sticker readback fails.
  Full `go vet ./...` is blocked by the hardware test compile failures.
- Repository-wide `git diff --check` flags existing whitespace in unrelated
  UI files. No unrelated work or generated assets were changed. Handoff remains
  `VERIFYING`.

## 2026-11-28 — Prepare category name owner isolation

- Graphify stats returned 12,408 nodes, 57,031 edges, and 32 communities.
  Targeted category-handler/store queries and source reads confirmed owner-
  scoped listing with a remaining global SQLite `UNIQUE(name)` constraint.
- Added `TestCategoryNamesCanBeReusedAcrossOwners`; the normal focused command
  is blocked by unrelated untracked hardware-test references to missing store
  types. A temporary Go overlay excluded only that test file, and the new
  assertion failed as expected: the second owner sees no category but receives
  409 creating the same name.
- No production or schema code changed. Existing dirty category ownership
  changes, graph outputs, and all other user work were preserved.
- Handoff `.agents/handoffs/category-name-owner-isolation.md` is
  `AWAITING_APPROVAL`, `approval: not_requested`.

## 2026-11-28 — Implement category name owner isolation

- User approved `.agents/handoffs/category-name-owner-isolation.md`.
  Added migration 31 to rebuild `categories`, retaining IDs and all child
  references while replacing global name uniqueness with a case-insensitive
  `name_scope_user_id` + name index. The immutable scope prevents user deletion
  (`owner_user_id` becomes NULL) from moving retained categories into a
  conflicting operator namespace. Owner-scoped rename checks use the same scope.
- Added tests for cross-owner create, same-owner 409, cross-owner rename,
  migration preservation of category permissions/channel assignments/WordPress
  links, foreign-key integrity, owner deletion, and the OpenAPI description.
  Focused category gateway/store and OpenAPI tests pass. Full channelstore tests
  pass with an overlay excluding only the unrelated untracked hardware test.
- `go build ./...` passes. Full gateway tests, `go test ./...`, and
  `go vet ./...` remain blocked/red on unrelated dirty-tree fixtures and
  missing hardware test APIs; the broad results are not proven clean-baseline
  failures. Full docs tests fail existing local-channel path and hardware-total
  contract assertions. Scoped gofmt is clean; repository `git diff --check`
  reports existing trailing whitespace in `account-option.tsx`.
- Handoff remains `VERIFYING`; all unrelated dirty source and generated files
  were preserved.

## 2026-11-28 — Implement global backend CORS

- User approved `.agents/handoffs/global-backend-cors.md`. Added a standard
  library middleware around the handler returned by `gateway.New`, before
  `Server.ServeHTTP`. It sets wildcard origin, methods, explicitly allowed
  Authorization plus requested header names, exposed response headers, and
  handles valid OPTIONS preflight with 204/max-age 86400. It does not enable
  credentials or change authorization for ordinary requests.
- Added global behavior coverage for arbitrary origins, preflight on login,
  protected and `/admin` paths, bearer/unauthorized requests, 400/404/405,
  panel/docs 200s, panel 403/429/500, and media streaming. Updated
  `docs/openapi.yaml` and added a focused documentation assertion.
- Focused gateway CORS/Scalar tests pass with a temporary Go overlay replacing
  only unrelated untracked `internal/gateway/stats_hardware_expanded_test.go`;
  focused CORS OpenAPI test passes. The standard combined docs/gateway command
  fails on missing hardware-test APIs and existing canonical local-channel and
  hardware totals OpenAPI assertions.
- `go test ./...` also finds pre-existing dirty-tree compile failures in
  untracked channelstore/telemetry/gateway tests, workflow fixtures missing
  names, docs route/total assertions, and gotd sticker readback. `go vet ./...`
  is blocked by missing test APIs. `go build ./...`, scoped gofmt, and
  `git diff --check` pass. No reverse-proxy CORS directives were found in repo
  configs; external proxy behavior is unknown. Handoff remains VERIFYING.

## 2026-11-28 — Prepare global backend CORS

- Graphify stats returned 12,408 nodes, 57,031 edges, and 32 communities.
  Targeted gateway call-context query plus source reads identified
  `gateway.New`/`Server.ServeHTTP` as the global handler seam; runtime installs
  that handler on `http.Server`. Saved-graph freshness is unverified.
- Added `internal/gateway/cors_test.go` for global OPTIONS, no-auth preflight,
  arbitrary origins, allowed methods/headers, Bearer requests, authorization
  preservation, errors, and streamed media. Standard focused tests fail during
  compile because a separate untracked hardware test references missing
  channelstore types. A temporary `-overlay` isolated that unrelated test and
  confirmed expected CORS assertion failures; no existing file was modified.
- No production or OpenAPI changes. Repository config search found no CORS or
  reverse-proxy header directives; separately managed proxy behavior is unknown.
  Handoff `.agents/handoffs/global-backend-cors.md` is
  `AWAITING_APPROVAL`, `approval: not_requested`.

## 2026-11-28 — Prepare admin-panel localStorage endpoint

- Graphify stats first: 12,408 nodes, 57,031 edges, 32 communities. Targeted
  results plus source reads confirmed the API client and direct login, avatar,
  message-media and cached-media fetch paths.
- Added configured-host and missing-setting fallback tests. `node
  scripts/test-panel.mjs` reports 249 pass / 2 fail: the endpoint assertion is
  the intended Red; an unrelated existing lifetime-network-totals assertion
  also fails. No production code changed.
- The worktree is extensively dirty; existing edits to `api.ts` and the panel
  test runner, plus generated assets, were preserved.
- Handoff `.agents/handoffs/admin-panel-localstorage-endpoint.md` is
  `AWAITING_APPROVAL`, `approval: not_requested`.

## 2026-11-28 — Implement admin-panel localStorage endpoint

- User approved `.agents/handoffs/admin-panel-localstorage-endpoint.md`.
  Added shared `apiURL()` resolution from `localStorage.endpoint`; configured
  HTTP(S) hosts receive `/api/v1` plus the original route, missing/blank values
  use the panel origin, and invalid configured values reject without fallback.
- Routed shared API requests, login, channel avatars, message media/downloads,
  and cached media through the helper. Endpoint configured/absent/empty/invalid
  tests pass.
- Panel suite: 252 pass / 1 unrelated lifetime-network-totals test fails.
  Production build passes; typecheck is blocked by the pre-existing
  `total_rx_bytes` fixture errors in `stats.test.tsx:300,373`. Focused
  Prettier/diff checks pass.
- No live CORS check or embedded asset synchronization. Existing dirty source
  and generated assets were preserved; handoff remains `VERIFYING`.

## 2026-11-28 — Build and launch workflow/webhook settings in Telesync

- Confirmed the documented `make build` pipeline is the panel build/embed plus
  `go build -o bin/telesync ./cmd/telesync`. The earlier frontend-only build
  left the host binary and embedded tree stale. Ran `make build`; 170/170 client
  files now match `internal/panel/files`, and the rebuilt binary contains the
  workflow metadata and settings-layout markers.
- The configured Docker container was stopped. A plain `docker compose up
  --build` restarted its existing container; `docker compose up -d --build
  --force-recreate telesync` replaced it. The running container image ID now
  matches `telesync:local`; `/healthz` returns 200 and served workflow/webhook
  assets byte-match the embedded assets. The prior Docker image already carried
  the updated UI, so it was not stale.
- The configured DB was schema v30 before startup and remains v30. SQLite
  online-backup comparisons show unchanged counts (9 managed channels, 1
  workflow, 1 destination, 20 runs, no webhooks/deliveries/sources); migration
  30 had already run.
- Isolated headless Chrome visited all four create/edit URLs, but each route
  redirected to login without an authenticated session. Safari WebDriver could
  not be enabled without the macOS administrator password, and Chrome
  AppleEvents JavaScript is disabled. No user credentials were read and no
  authenticated form screenshots or responsive visual checks are claimed.
  Handoff remains VERIFYING pending authenticated browser verification.

## 2026-11-28 — Prepare WordPress responsive filter grid

- Graphify stats returned 12,408 nodes, 57,031 edges and 32 communities.
  Targeted queries plus source reads confirmed the WordPress toolbar uses flex
  layout and `lg:max-w-sm`; categories/admins have only a search field, while
  automation's compact tabs/search is a distinct composition.
- Added a WordPress SSR responsive test requiring a one-column mobile / two
  equal-column `md` grid, full-width/min-width controls, and no max-width/flex
  constraints. `cd web/apps/web && node scripts/test-responsive.mjs` gives
  69 pass / 1 expected fail at the missing grid assertion.
- No production changes or browser viewport checks. Handoff
  `.agents/handoffs/wordpress-responsive-filter-grid.md` awaits explicit
  approval by name. Existing dirty source/test files and generated assets were
  preserved.

## 2026-11-28 — Implement workflow and webhook settings forms

- Implemented workflow metadata persistence/API/OpenAPI/frontend support and
  migration 30 backfill; omitted workflow `enabled` defaults to true, explicit
  false remains supported, and active-destination validation is unchanged.
- Reworked both forms with shared responsive RTL settings sections, removed
  source-server inventory requests/controls, kept source selection scoped to the
  chosen account, and made Cancel independent of save eligibility.
- Verification: automation tests 216/216; focused channelstore/migration and
  gateway workflow tests pass using buildable source-file selections; focused
  OpenAPI contracts pass; production web build, scoped Go formatting, and
  `git diff --check` pass.
- `npm run typecheck` remains blocked by two `total_rx_bytes` fixture errors
  in `_panel/stats.test.tsx`. Broader gateway regression checks still fail in
  dirty-tree legacy route/account/authorization assertions; full package tests
  also encounter unrelated untracked hardware-network test compile blockers.
  These failures were not checked against a clean baseline.
- No browser responsive/RTL verification or embedded panel sync was performed;
  existing generated assets were preserved. Handoff
  `.agents/handoffs/workflow-webhook-settings-forms.md` remains VERIFYING.

## 2026-11-28 — Prepare workflow and webhook settings forms

- Graphify stats returned 12,408 nodes, 57,031 edges and 32 communities; queries
  located automation form, workflow store/gateway and account/channel nodes, but
  graph freshness against dirty working-tree source is unverified. Source reads
  confirmed workflow records have no name/description; webhook metadata and
  write-only secret semantics already exist; workflow migration history is at
  version 29; HTTP create currently seeds `enabled` false; both form routes
  share create/edit components and use unsaved-change blockers.
- The existing six server-picker frontend tests run as genuine Red:
  `node scripts/test-automation.mjs` reports 210 pass / 6 fail. Added a workflow
  metadata migration-preservation test and gateway metadata/blank-name/default
  tests. Focused Go test runs are blocked before execution by pre-existing
  untracked hardware-network tests referencing missing store methods/types.
- No production code, migration, API contract or frontend form was changed.
  Handoff `.agents/handoffs/workflow-webhook-settings-forms.md` awaits explicit
  approval. The overlapping `.agents/handoffs/remove-automation-telegram-server-picker.md`
  remains unapproved. Existing dirty source, generated panel assets and
  Graphify outputs were preserved.

## 2026-11-28 — Prepare lifetime network traffic totals

- Graphify stats reports 12,408 nodes / 57,031 edges / 32 communities, but
  targeted queries did not locate the current hardware path; the relevant source,
  channelstore, gateway and Stats page are untracked in this worktree, so graph
  freshness against the baseline is unverified. Source reads confirmed Linux
  `/proc/net/dev` currently yields aggregate in-memory rate baselines only,
  migration 29 stores rates in retained samples, and current API has no durable
  totals. The existing Collector runs independently and the existing current
  UI polls every five seconds.
- Added tests for same-collector snapshot forwarding, interface-separated
  counters, SQLite lifetime accumulation/restart/pruning/reset/scope changes,
  concurrent duplicate observations, current API fields, OpenAPI schema, and
  shared responsive metric cards. Focused new Go tests fail at compile time on
  absent snapshot/storage contracts; OpenAPI contract fails on missing lifetime
  fields; panel suite reports 248 pass / 1 new expected failure. `git diff
  --check` passes; scoped Prettier was applied to the test file.
- Exact historical totals cannot be recovered from retained derived rate
  samples, so the proposed truth is to begin on the first valid baseline and
  not backfill. No production code, API, schema or UI behavior changed. Handoff
  `.agents/handoffs/add-lifetime-network-traffic.md` is
  `AWAITING_APPROVAL`; preserve all existing dirty/untracked work.

## 2026-11-28 — Implement hardware network dashboard follow-up

- Implemented Linux `/proc/net/dev` parsing and nullable RX/TX bytes-per-second
  from counter/time deltas across non-loopback interfaces. First samples,
  resets, invalid intervals and invalid counters remain null. Runtime live reads
  and background collection use distinct source instances to keep baselines
  independent.
- Added migration 29 and nullable SQLite insert/read support; network rates now
  flow through current/history/summary hardware APIs and the OpenAPI contract.
  Added tests for persistence after reopening the database and aggregation from
  multiple historical samples.
- Hardware UI now keeps only the history-local range selector, independent
  live-refresh behavior, distinct shared chart colors and Network RX/TX charts;
  removed the available-memory card and raw sample table without removing API
  or storage.
- Focused telemetry/channelstore/gateway and OpenAPI contract tests pass.
  `node scripts/test-panel.mjs`, web app and UI package typechecks, web build,
  `go vet ./...`, `go build ./...`, `go test ./cmd/telesync`, scoped Linux/arm64
  cross-compilation, scoped Prettier and `git diff --check` pass. Broader
  OpenAPI run fails on canonical local-channel route assertions. Full Go
  regression exceeded the 120-second timeout and was terminated (SIGTERM); it
  reported those docs failures before termination, while `cmd/telesync` and
  numerous packages passed.
- No browser or live Linux/container metric check was performed. The embedded
  panel was not regenerated because `internal/panel/files` contains extensive
  dirty/untracked generated work. Handoff remains `VERIFYING`; broad failures
  cannot be attributed to a clean baseline in this heavily dirty tree.

## 2026-11-28 — Prepare hardware network dashboard follow-up

- Graphify stats returned 12,408 nodes / 57,031 edges / 32 communities; targeted
  results and source reads confirmed hardware metrics flow from
  `SystemHardwareSource` through a daemon collector, SQLite v28, protected
  hardware APIs and the Stats route. Current Linux source has no network
  counters; current dashboard contains two history controls on the hardware tab,
  an available-memory card and a sample table.
- Added tests only for nullable network RX/TX rates, source counter parsing and
  monotonic deltas, collector/store persistence, hardware API/OpenAPI shape,
  and UI expectations. Collector/store/gateway Go tests fail to compile on the
  intentionally missing new fields; OpenAPI test fails on four missing
  contract phrases. Panel test run is 246/247, failing at the missing Network
  label. `git diff --check` passes.
- No production code, migration, API or generated assets changed. The graph's
  alignment with HEAD is unverified because hardware sources and many other
  project files are untracked/dirty. Handoff
  `.agents/handoffs/refine-hardware-network-dashboard.md` is
  `AWAITING_APPROVAL`; prior approval does not cover it. Preserve all existing
  work.

## 2026-11-28 — Implement hardware monitoring dashboard redesign

- User approved
  `.agents/handoffs/redesign-hardware-monitoring-dashboard.md`. Added shared
  runtime live reads, cgroup logical CPU/available memory fields, 60s/30d
  defaults and validated runtime overrides. Added separately authorized
  current/history/summary/paged-sample endpoints and safe SQL sort allowlisting;
  summary values use original rows and preserve nulls.
- Replaced the hardware panel with five-minute live charts/status, independent
  preset/custom history, historical charts, raw-sample summary and shared
  paginated/sortable table. Added shared Recharts chart primitives and updated
  OpenAPI/configuration docs.
- Focused telemetry/store/config/gateway/OpenAPI tests pass; so do the three
  handoff Red tests, web typecheck, panel 247/247, UI typecheck, production web
  build, Go vet/build, scoped Prettier and `git diff --check`. Full Go test and
  broad OpenAPI runs expose dirty-tree docs/channel OpenAPI, gateway
  authorization/routes, automation and gotdclient failures; baseline comparison
  unavailable. The full run found an accidental 12h change in the unrelated
  connection-telemetry enum. It was reverted; targeted connection and hardware
  OpenAPI contract tests now pass, while the broader docs suite still fails
  canonical local-channel path assertions. `gofmt -l .` reports unrelated
  existing files. No live browser/container verification or embedded-panel
  mirror was performed. Preserve dirty/generated work; handoff remains
  VERIFYING pending regression reconciliation.

## 2026-11-28 — Prepare simplified Telegram server selection UI

- Graphify stats returned 12,408 nodes, 57,031 edges and 32 communities; targeted
  queries located server config → runtime → gateway list and My Accounts wizard
  paths. Source verification found no existing server `name`; enabled servers
  are already filtered by the runtime/gateway.
- Added test-only Red cases for optional configured/fallback names, distinct
  enabled server response names, account table labels, type-specific icons and
  the requested dialog prompt. Focused appconfig and gateway tests fail on the
  missing names; account test run has 154 passes and the 3 intended failures.
- `git diff --check` passes. No production, OpenAPI or embedded asset change.
  Handoff `.agents/handoffs/simplify-telegram-server-selection-ui.md` awaits
  explicit approval. Preserve extensive existing dirty/staged work and generated
  panel assets; no browser or live Telegram verification was performed.

## 2026-11-28 — Prepare Telegram account statistics completion

- Graphify stats returned 12,408 nodes, 57,031 edges and 32 communities; key
  findings were verified in source. The Stats page calls
  `/local/stats/telemetry`, whose operational DTO omits send, RTT-series,
  availability and detailed error-history fields consumed by the UI.
- The 30-second daemon collector persists samples, but measures the private
  worker Health RPC, not Telegram RTT. Durable account-scoped send operations
  exist, but this Statistics response does not join them. Existing sample
  storage/uptime is sampled and gap-clipped; no synthetic historical backfill.
- Added test-only frontend and gateway Red regressions. Both UI SSR assertions
  fail; the gateway integration reaches SQLite and fails for missing scoped
  detail fields. `git diff --check` passed for the added tests.
- No production source, API contract or schema changed. Handoff
  `.agents/handoffs/complete-telegram-account-statistics.md` is
  `AWAITING_APPROVAL`; live Telegram, browser and durable restart checks were
  not available. Preserve extensive dirty/untracked work and generated assets.

## 2026-11-28 — Prepare hardware monitoring dashboard redesign

- Verified existing migration-28 persisted hardware observations, daemon-owned
  30s/90d collector, Linux cgroup-v2 metrics and Telesync data-directory
  filesystem capacity, the protected historical API, and the current Stats
  cards/sample list. No official shadcn Chart wrappers exist; Recharts is
  already an app dependency.
- Added test-only Red cases for requested 60s/30d collector defaults, distinct
  live/history/summary/paged-sample API routes, and the dashboard's separate
  live/history UI. The telemetry and gateway tests fail on current behavior;
  panel test has 246 passing and the new assertion fails.
- `git diff --check` passes. No production code or schema changed. Handoff
  `.agents/handoffs/redesign-hardware-monitoring-dashboard.md` is
  `AWAITING_APPROVAL`; no browser, daemon/container or live host metric was
  verified. Preserve the extensive pre-existing dirty/untracked work and
  generated assets.

## 2026-11-27 — Replace hardware configuration message with automatic monitoring

- The previous copy implied users needed to configure server monitoring. That
  was misleading because collection did not exist. Added a daemon-owned,
  30-second hardware collector with 90-day retention, SQLite migration 28 and
  storage, plus a protected range-history API requiring only
  `stats.view_hardware`.
- Linux source reads cgroup-v2 CPU/memory and filesystem capacity at the daemon
  data directory. Unsupported or inaccessible readings stay null; the UI now
  explains automatic collection and distinguishes waiting from unavailable
  metrics. No page read triggers a system or external probe.
- Hardware persistence/collector/auth/OpenAPI tests pass; hardware responsive
  tests 4/4, full focused panel 246/246, responsive 68/68, app typecheck/build,
  `go vet ./...`, `go build ./...`, and `git diff --check` pass. Linux source was
  cross-compiled but not live-verified in the deployment container. Broader
  Stats work remains incomplete (WordPress history/publish rollups). Handoff
  remains `VERIFYING`.

## 2026-11-27 — Prepare corrective Statistics account dashboard

- Graphify reports 12,408 nodes, 57,031 edges, 32 communities; targeted queries
  located Stats UI, telemetry, account DTO and publishing paths. The graph is
  modified in this worktree and its freshness against HEAD is unverified; source
  files were checked for load-bearing facts.
- Confirmed the current Telegram tab still includes the global health banner,
  static non-expandable connection cards, global recent-problems section, and
  Technical Details. Existing telemetry is persisted worker Health RPC latency,
  not a Telegram-side response-time measurement; current DTO has no actual
  Telegram identity or message activity.
- Added test-only dashboard assertions. Focused responsive run fails 0/2 as
  expected: the forbidden success banner is rendered and requested KPI/expand
  labels are absent. No production code changed.
- Handoff
  `.agents/handoffs/correct-statistics-dashboard-accounts-and-telemetry.md`
  is `AWAITING_APPROVAL`; implementation, backend audit completion, browser
  interactions, builds and live Telegram verification remain outstanding.
  Preserve the heavily modified worktree and generated panel assets.

## 2026-11-27 — Admin UI shared toolbar/identity adoption and verification

- Migrated the remaining identified toolbar consumers (administrators,
  WordPress, automation, Channel Explorer search/filter rows) to `DataToolbar`,
  keeping URL/query ownership in routes and preserving filter-before-search
  order where the automation tabs require it. Dashboard and channel-information
  account labels now reuse `TelegramAccountIdentity`.
- Added/updated toolbar and responsive regression assertions. Fixed two stale
  `WorkflowDraft` test fixtures by moving `sourceChannels` to the form-props
  override; web typecheck now passes.
- Panel tests pass 246/246, responsive tests 68/68, accounts tests 155/155,
  web production build passes, scoped Prettier and `git diff --check` pass.
  Automation remains 210/216: its six remaining source-server-picker assertions
  are in the separate, unapproved
  `.agents/handoffs/remove-automation-telegram-server-picker.md`.
- Corrected outdated remediation notes: `nav.ts` and the stats route tests make
  `/stats` intentionally ungated, rather than requiring `stats.view`. No
  navigation behavior was changed.
- Browser visual, keyboard, portal/dialog interaction, and full responsive
  matrix remain unverified; independent QA and complete route/error-state
  inventory are still open. Embedded asset mirror/prune was not run.

## 2026-11-27 — Comprehensive admin UI/UX remediation (verification update)

- Completed typed `DataTable` adoption for automation runs/deliveries and
  `AccountList`; preserved action columns and opaque account IDs with a typed
  `getRowProps` extension. Replaced Stats' native range select with shared
  Select and made stats collection failures visible with retry.
- Added visible retry states for failed collection reads on categories,
  administrators, WordPress, automation lists/histories, and My Accounts.
  Restored fail-closed `stats.view` navigation visibility and updated
  contradictory navigation expectations.
- Panel suite passes 246/246, responsive 67/67, accounts 155/155, UI package
  typecheck, production web build, and `git diff --check`. Automation suite is
  210/216; the six remaining webhook/workflow server-picker assertions are
  covered by the separate removal handoff. App typecheck reports two
  `WorkflowDraft.sourceChannels` fixture errors at
  `workflow-form.test.tsx:278,297`.
- Source scans found no native `<select>` in app TSX and no route-owned raw
  table markup. DataToolbar and canonical identity adoption remain incomplete;
  independent QA and browser visual/keyboard/portal verification remain
  unverified. Updated the active handoff inventory and STATE.md; no generated
  panel mirror/prune was run.

## 2026-11-27 — Prepare Statistics monitoring dashboard redesign

- Verified the active dirty-tree Statistics route, account/WordPress ownership,
  permission model, daemon telemetry runner, publishing operation stores,
  WordPress authenticated probe, and available UI primitives. Current stored
  telemetry is Telegram worker-health status and daemon→worker RPC latency,
  not Telegram RTT; no WordPress or hardware metric history was found.
- Graphify could not satisfy `graph_stats` (no MCP tool; `graphify stats`
  unsupported). Saved graph has 12,408 nodes and zero edges; report is dated
  2026-11-09. Source is authoritative; graph files were not rebuilt.
- Added two test-only Red cases for independent new permissions, cross-resource
  page labels/tabs, and authenticated access without existing `stats.view`.
  Focused Go test fails on absent `stats.view_all_resources`; focused responsive
  tests fail on missing «آمار» page/tab content and current permission gate.
  No production code changed.
- Handoff
  `.agents/handoffs/statistics-monitoring-dashboard-redesign.md` is
  `AWAITING_APPROVAL`. Broad collection, authorization, persistence, UI and
  build work is not implemented. Preserve existing dirty Stats work and
  generated assets.

## 2026-11-27 — Implement Statistics access and dashboard shell (partial)

- Added independent `stats.view_all_resources` and `stats.view_hardware` global
  grants, `/auth/me` access summaries, and administrator-editor labels. The
  legacy `stats.view` remains recognized for compatibility but is not grantable
  in the editor or required for Statistics. Navigation is ungated.
- Added `/admin/stats` title «آمار», URL-backed tab/range state, default
  overview/24h, overview/Telegram/WordPress/hardware tabs, and hardware tab
  gating. Existing Telegram telemetry scopes to owned accounts unless
  all-resource Statistics access is granted; samples are filtered before
  aggregation. Existing dashboard counts can count WordPress sites for the
  Statistics permission without changing management routes.
- Updated OpenAPI access summaries and telemetry semantics. Focused responsive
  tests (16/16), navigation/permission tests (25/25), focused gateway/
  channelstore tests, focused operational OpenAPI contract, `go vet ./...`,
  `go build ./...`, web production build, and `git diff --check` pass.
- Feature remains partial: no persisted WordPress or hardware monitoring,
  publish-outcome rollup, or hardware API. Authorized hardware shows a clear
  unavailable state; no values are fabricated. Web typecheck retains dirty-tree
  `sourceChannels` and `className` fixture errors. Full `go test ./...` fails in
  numerous dirty-tree docs/channel/account/automation/gotdclient/dashboard
  tests; no clean baseline was available. Handoff remains `VERIFYING`.

## 2026-11-27 — Expand canonical DataTable adoption

- Migrated administrators, WordPress, automation workflows, and webhooks to the
  typed `DataTable`, preserving row actions, write permissions, per-cell
  direction, and physical-left pinned action columns. Categories remains the
  only `DataToolbar` route consumer so far. Channel Explorer selector and
  channel-copy primitive changes are unchanged.
- Responsive suite passes 67/67; panel suite passes 245/245; UI package
  typecheck, production web build, focused Prettier, and `git diff --check`
  pass. Automation suite is 210/216 with six workflow/webhook server-picker
  assertions associated with a separate handoff. App typecheck remains blocked
  by two `WorkflowDraft.sourceChannels` fixtures.
- Automation run/delivery tables, remaining toolbars and error surfaces,
  complete adoption inventory, independent QA, and browser verification remain
  open. Browser/keyboard behavior was not inferred from markup tests.

## 2026-11-27 — Comprehensive admin UI/UX remediation (active)

- Reviewed the shared `DataTable`, `DataToolbar`, states, token mappings, account
  selector/identity, and navigation contracts. Tightened the typed table with
  stable actions slots and a `data-component` marker; it retains data during
  refresh/errors, uses row-shaped initial skeletons and canonical compact
  `EmptyState`, and shares tokenized 44px row/cell sizing.
- Migrated categories to the shared typed table and toolbar without changing
  route-owned data/query behavior. Channel Explorer now imports the canonical
  account selector directly; channel-copy uses canonical account selection and
  the shared channel Select. Updated the admin UI Skill and handoff inventory.
- Responsive tests pass 67/67; panel tests pass 245/245. Production build
  passed before the final channel-copy substitution; rerun is required.
  `npm run typecheck` is still blocked by the two
  `WorkflowDraft.sourceChannels` fixtures. Browser verification remains
  unavailable; complete table migrations, adoption scans, independent QA, and
  full regression are outstanding.
- A channel-copy dialog SSR assertion was removed after confirming Base UI
  Dialog portals produce empty server markup; no live interaction pass is
  inferred from that limitation.

## 2026-11-27 — Prepare account statistics dialog header fix

- Verified the current stats view uses a text Back button and an `h3` within
  content; shared `DialogContent` always renders its absolute close button.
  Account dialog state already preserves the selected account when switching
  profile/stats and resets to profile on full close.
- Added two test-only UI assertions in
  `web/apps/web/app/components/accounts/accounts.test.tsx`. The focused account
  runner produced the expected Red failures. No production source was edited.
- No reusable dialog navigation header was found in inspected dialog
  components. The shared Dialog primitive may need a default-preserving option
  to suppress its built-in close only for this dialog.
- Handoff `.agents/handoffs/fix-account-statistics-dialog-header.md` is
  `AWAITING_APPROVAL`. Browser visual inspection remains required and unverified.

## 2026-11-27 — Global server-connection error refactor (partial)

- Implemented selected portions of the explicitly approved
  `.agents/handoffs/standardize-server-connection-errors.md`: shared API
  classification/toast bridge, page-error handling, and selected route/form/
  dialog handling. Kept inventory rows open because global coverage and browser
  scenarios are not verified.
- `cd web/apps/web && node scripts/test-panel.mjs`, `cd web/apps/web && npm
  test`, `cd web && npm run build`, and `git diff --check` passed.
- `cd web && npm run typecheck` is blocked by two pre-existing
  `WorkflowDraft.sourceChannels` test fixture errors in
  `app/components/automation/workflow-form.test.tsx`. Browser verification was
  not run. The provisional message-based suppression map and remaining
  connection-capable surfaces need follow-up.

## 2026-11-27 — Independent comprehensive admin UI audit

- Ran seven independent read-only audit assignments plus route inventory and a
  future-Skill simulation. Findings verified against source: shared
  `DataPagination` is adopted by five route files, but standard tables remain
  route-composed from primitives; the canonical account selector is adopted
  broadly, but `channel-list.tsx` still consumes the compatibility facade;
  design-token typography/density and navigation grouping are undocumented/
  absent; portal RTL and open responsive-drawer interaction coverage are sparse;
  `PageError` suppresses connection feedback and renders only a page header.
- Navigation filtering is centralized and deny-by-default for guarded entries;
  account-selector components are unified, though some internal controls remain
  bespoke. The existing Skill is linked from `AGENTS.md`, but future list-page
  examples/filter and form conventions are incomplete.
- Route files and major list/pagination consumers were enumerated. Graphify is
  stale (2026-11-09); stats unavailable. The dev server actually mounted at
  `/admin/`; a prior `/dashboard` 404 probe used the wrong base path. Browser
  automation is not installed, so running-page visual and viewport checks are
  blocked. The title implementation is recorded below.

## 2026-11-27 — Simplify shared admin header titles

- Implemented the shared-header slice: `_panel/layout.tsx` retains the existing
  deepest route title resolution but supplies only that title to `Breadcrumbs`;
  `page-header.tsx` bolds the current item. The header wrapper dimensions,
  responsive classes, and RTL behavior are unchanged.
- The regression in `page-header.test.tsx` was Red before production changes and
  is now Green. `node scripts/test-panel.mjs` passes 231/231; `npm run build`,
  focused Prettier, and `git diff --check` pass.
- `npm run typecheck` remains blocked by two existing
  `WorkflowDraft.sourceChannels` fixture errors at `workflow-form.test.tsx:278,297`.
  No browser visual verification. The full embed mirror/prune was avoided due to
  dirty user assets; only the corresponding existing layout and page-header
  chunks were surgically updated, leaving other generated assets untouched.
  Handoff is VERIFYING; comprehensive audit remediation remains in progress.

## 2026-11-27 — Remove shared admin top header

- User clarified they wanted the global top header removed entirely, rather than
  only its breadcrumb title. Removed its render and component from
  `web/apps/web/app/routes/_panel/layout.tsx`, and removed the now-unused
  breadcrumb-only export while preserving in-content `PageHeader`.
- Updated the focused regression to assert the panel layout does not render the
  global top header. Panel suite passes 231/231; web production build and
  `go test ./internal/panel` pass; focused Prettier and `git diff --check` pass.
- No browser used, as requested. Embedded build artifacts were already dirty;
  avoided the full mirror/prune and changed only the generated shared layout
  chunk, while the web build updated the HTML asset references. Typecheck still
  has the two existing workflow test fixture errors. Broad UI remediation is
  still incomplete.

## 2026-11-27 — Prepare simplified admin header titles

- Confirmed shared title resolution lives in `_panel/layout.tsx`; breadcrumb
  presentation is in `components/page-header.tsx`.
- Added a focused SSR test for a bold single title without prefix/separator.
  `node scripts/test-panel.mjs` reports 226 pass and the new test fails on the
  missing `font-bold` class, as expected.
- No production code changed. Graphify stats is unavailable and graph freshness
  is unverified. Handoff
  `.agents/handoffs/simplify-admin-header-page-titles.md` awaits explicit
  approval by name; extensive unrelated worktree changes were preserved.

## 2026-11-27 — Implement borderless admin empty states

- User approved `.agents/handoffs/borderless-admin-empty-states.md` by name.
  Added the responsive regression test first; the initial run failed because
  the shared `EmptyStateSurface` export was absent, as expected.
- Added the shared state-aware surface and applied it to category,
  administrator, WordPress, automation overview, automation-run, and
  automation-delivery bordered list surfaces. Empty branches are borderless;
  loading and populated surfaces retain the card border, and table children are
  unchanged.
- Focused responsive surface/table/page tests pass 26/26; panel suite passes
  226/226; web production build, scoped Prettier, and `git diff --check` pass.
- Full responsive suite is 61/62 due to an unrelated My Accounts
  logout-confirmation assertion. Typecheck reports two
  `WorkflowDraft.sourceChannels` test-fixture errors. These wider failures are
  not established against a clean baseline. Embedded generated assets were not
  synchronized; they already contain user-owned dirty changes.
- Handoff remains VERIFYING pending green wider checks; pre-existing changes
  were preserved.

- WordPress filter alignment: fixed the shared picker’s blank heading slot and
  set its chips field to the shared input’s 32px height. Added a responsive
  SSR markup assertion; WordPress checks pass. Responsive suite is 62/63 due
  to an unrelated My Accounts test failure. No browser automation/Chromium was
  available, so DOM computed styles and bounding rectangles are unverified.
- Graphify query located WordPress, category-filter and shared component
  relationships; saved graph has 12,408 nodes but `graphify stats` is
  unsupported. Existing worktree is extensively modified; unrelated work and
  generated bundles were preserved.

## 2026-11-27 — Prepare borderless admin empty states

- Graphify targeted query located shared `EmptyState`, `Table`, route usages, and
  responsive tests; saved graph stats: 12,408 nodes/57,031 edges. CLI stats is
  unsupported; currentness is unverified.
- Verified `EmptyState` itself has no border. Several pages wrap both their
  empty branch and populated table in `rounded-xl border bg-card`, so removing
  the wrapper unconditionally would violate populated-table border retention.
- Existing responsive tests render populated tables and do not assert route
  empty-state ancestors. No genuine Red regression test was established; no
  tests or production code were changed and no checks were run.
- Handoff `.agents/handoffs/borderless-admin-empty-states.md` is BLOCKED pending
  a reliable route-level rendering/assertion seam. Extensive user-owned changes
  and dirty generated panel assets were preserved.

## 2026-11-27 — Prepare standard admin pagination

- Graphify stats first: saved graph has 12,408 nodes and zero edge entries;
  targeted queries were noisy, so source findings were verified directly.
- Confirmed one current `DataPagination` is used by the five numbered,
  server-paged lists (administrators, categories, automation overview, runs,
  deliveries). It still renders a native select and route page size is fixed at
  20. API `rpc.MaxPerPage` is 100.
- Added a regression test requiring shared shadcn Pagination/Select primitives.
  `node scripts/test-panel.mjs` reports 221 pass / 1 expected fail on missing
  `data-slot="pagination"`; existing pagination behavior tests pass.
- No production code changed. Existing user modifications, dirty embedded
  assets, and Graphify-generated untracked artifacts were preserved.
- Handoff `.agents/handoffs/standardize-data-pagination.md` is
  `AWAITING_APPROVAL`, `approval: not_requested`.

## 2026-11-27 — Implement standard admin pagination

- Implemented shared shadcn-style Base UI Pagination and Select compositions;
  `DataPagination` now uses them, keeps Persian RTL/accessibility labels, honors
  known/unknown total boundaries, and does not fabricate a displayed page count
  when API `total_pages` is absent.
- Wired bounded URL `per_page` through administrators, categories, automation
  overview, runs, and deliveries. Page-size/search/filter changes reset page and
  retain unrelated query state. Updated the admin UI skill and added URL/helper,
  primitive, metadata and empty-state regression coverage.
- `node scripts/test-panel.mjs`: 226/226 pass. Administrator suite: 30/30.
  UI package typecheck, web production build, scoped Prettier, and
  `git diff --check` pass.
- Automation suite: 208/214; its six failures are the separate
  `.agents/handoffs/remove-automation-telegram-server-picker.md` tests. App typecheck still reports two
  `WorkflowDraft.sourceChannels` test fixture errors. These are not claimed as
  clean-baseline failures.
- The web build output was not mirrored into the Go embedded panel. The existing
  generated assets and broader dirty worktree are user-owned; browser and
  assistive-technology verification remain outstanding.
- Handoff `.agents/handoffs/standardize-data-pagination.md` is VERIFYING.

## 2026-11-26 — Prepare canonical automation account scope

- Graphify queries located the gateway automation DTO/mapping, store validation,
  event account resolution, workflow execution guards, payload source and UI
  forms. `graph_stats` is unavailable and graph freshness against HEAD is
  unverified; source and tests were used to confirm findings.
- Verified the webhook store already has `AccountID` persistence and owner
  checks on create, but skips source-account validation for empty account IDs
  and preserves its existing account on every update. Workflow storage already
  derives its account from its source registration and validates a supplied
  claim; the gateway does not currently decode or expose that account.
- Added four gateway tests for explicit webhook account creation, cross-account
  source rejection, explicit account change, and workflow source-account claims.
  Focused gateway tests compile and fail on the new assertions because
  `account_id` is currently an unknown field. Added a payload assertion; it
  fails because the serialized webhook source has no `account_id`.
- Focused webhook and workflow form runs each report 45 pass / 1 fail; only the
  new submit-without-explicit-account assertion fails. Existing webhook
  body-builder compatibility assertion still passes with an empty account ID,
  and is preserved as serialization-only behavior.
- `git diff --check` on the related test files passes. No production code,
  OpenAPI contract, migration or embedded assets changed by this preparation.
  Existing dirty-tree changes were preserved.
- Handoff `.agents/handoffs/canonical-automation-account-scope.md` is
  `AWAITING_APPROVAL`; `approval: not_requested`.

## 2026-11-26 — Implement admin-panel shared application state

- Implemented `app-state.ts`: keyed snapshots, per-key in-flight deduplication,
  configurable TTL, forced refresh, targeted invalidation, subscriptions,
  reset, and request-version/generation guards against late results. Mounted the
  shared store under the persistent root and added focused React resource hooks.
- Added `app-resources.ts` to centralize authenticated API reads and TTLs. Route
  loaders now share account/server/channel/local-channel/category/site/admin/
  dashboard/automation option reads while retaining page, search, filter, and
  account keys. Existing `/auth/me` token+generation caching remains unchanged.
- Token changes, logout and active-token 401 reset protected resource state.
  Successful account login/lifecycle, channel, category, admin, WordPress and
  workflow writes invalidate their dependent cached collections. Tests cover
  caching, request deduplication, canonical query keys, freshness, invalidation,
  token isolation, failed refresh retention and stale-response races.
- `npm test --workspace web` passes all 801 tests, `npm run typecheck`, `npm run
  build`, focused Prettier checks and `git diff --check` pass. The first full-web
  test attempt found an old webhook-form test stub reusing the new shared cache;
  the test harness now clears cache between its isolated stub sessions, and the
  full rerun passes.
- No browser/network initiator trace or manual authenticated logout check was
  available. No backend/API contract or embedded bundle changes were made for
  this task. The extensive pre-existing worktree changes were preserved.
- Handoff `.agents/handoffs/admin-panel-shared-state.md` is `DONE`.

## 2026-11-25 — Prepare Telegram account/login API redesign

- Verified account lifecycle handlers still use
  `/api/v1/me/telegram-accounts`; account-scoped channel operations already use
  `/api/v1/telegram/accounts/{account_id}/...`. `accountauth.Service` supplies
  the real login state machine and owner checks; authorized attempts complete a
  stable account row and expose its `account_id`.
- Inspected lifecycle semantics: disconnect stops the Runner but preserves the
  local session; logout stops it, sets `authentication_required`, and clears
  local session material (no remote Telegram logout call); DELETE soft-retires
  the row, pauses pending jobs, and clears session material.
- Added the route contract test
  `internal/gateway/telegram_lifecycle_routes_test.go`. Its focused command
  compiles and fails as expected: new routes return 404/wrong resource errors,
  while legacy routes remain registered.
- No production/frontend/OpenAPI changes. The saved Graphify graph is stale
  and `graphify stats` is unsupported; source findings were verified directly.
  Extensive existing worktree changes were preserved.
- Handoff `.agents/handoffs/redesign-telegram-account-login-apis.md` is
  `AWAITING_APPROVAL`; implementation must wait for explicit approval naming
  the handoff.

## 2026-11-25 — Telegram account/login API implementation preflight

- User explicitly approved `.agents/handoffs/redesign-telegram-account-login-apis.md`.
  Reran the focused Red test; it still fails as recorded.
- Preflight found uncommitted overlapping changes in gateway routing/handlers/
  tests, frontend account types/tests, `docs/openapi.yaml`, docs embed/tests, and
  embedded panel assets. These were not modified or overwritten.
- Implementation is paused at the required dirty-tree safety gate pending user
  direction on how to proceed. Handoff status is `BLOCKED`; approval is recorded.

## 2026-11-25 — Investigate redundant current-user request on channel selection

- User reports an additional `GET /admin/api/v1/me` on each channel switch.
  Current source and served bundle instead compose current-user lookup as
  `/admin/api/v1/auth/me`; frontend search found no bare `/me` caller (the
  distinct account API uses `/me/telegram-accounts`).
- Traced the source path: channel row `<Link>` →
  `channel-messages.clientLoader` → `requireSession()` → `currentUser()` cache
  → `loadChannel()` → `/local/channels/{id}`. Parent workspace
  `shouldRevalidate()` suppresses reloading for ordinary channel navigation.
  No channel-selection invalidator was found.
- The live daemon is serving the current embedded cache bundle and healthz
  returns 200. Existing panel test command passes 189/189, including its direct
  ten-loader cache regression; it does not reproduce the reported browser
  request and is not proof of runtime behavior.
- Runtime tracing is blocked: Chrome's CDP port 9222 is closed, AppleScript
  JavaScript execution is disabled, and Playwright is not installed. No
  authenticated browser request initiator or ten-switch measurement was
  obtained. No root cause or production fix is claimed.
- Handoff `.agents/handoffs/trace-me-request-channel-selection.md` is BLOCKED
  pending authenticated runtime initiator evidence. No production/frontend
  source was changed. Existing dirty-tree work was preserved.

## 2026-11-25 — Prepare admin/API routing separation

- Verified the root cause in `gateway.ServeHTTP` / `serveAPI`: both trim the
  same `Config.BasePath`, which runtime forwards as a shared API/panel mount.
  Frontend API construction prefixes Vite `BASE_URL`; the development proxy,
  webhook media URL builder and OpenAPI `servers.url: ..` likewise preserve the
  `/admin` prefix.
- Added `TestAdminAndAPIRoutesAreIndependent` for canonical API authentication,
  rejected `/admin/api` variants, admin SPA paths and unknown API isolation.
- RED: `go test ./internal/gateway -run
  '^TestAdminAndAPIRoutesAreIndependent$' -count=1` compiled and failed only
  because `/admin/api/v1/...` currently enters API dispatch (401/415 instead
  of 404). Canonical API, panel route and API fallback assertions passed.
- No production, frontend, OpenAPI or embedded asset changes were made.
  Handoff `.agents/handoffs/decouple-admin-api-routing.md` awaits explicit
  approval. Graphify remains stale/incomplete (11,333 nodes, zero edges;
  `graph_stats` unavailable); source inspection verified findings. Preserved
  extensive existing dirty-tree changes.

## 2026-11-25 — Implement admin/API routing separation

- Renamed gateway/runtime mount configuration to `AdminBasePath` and limited
  it to panel routes/assets. API, `/healthz`, and `/docs` dispatch at the
  origin root. Admin-prefixed API-shaped requests return 404 before SPA
  fallback; added route and alternate-admin-mount regressions.
- Removed the panel mount from webhook media URL construction. Updated
  frontend API base, login/avatar fetches and Vite proxy to use root `/api/v1`;
  OpenAPI server URL is `/` and Scalar points to root `/docs/openapi.yaml`.
- Rebuilt the embedded panel (153 files); added a test that inspects embedded
  JavaScript for root API paths and rejects `/admin/api/`.
- PASS: focused gateway namespace/panel/docs/automation/publish tests;
  `go test ./internal/automation/... ./internal/apiref ./internal/panel`;
  runtime and command tests; OpenAPI structural test; web panel tests (189/189);
  `npm run typecheck`; `node scripts/build-panel.mjs`; `go build ./...`;
  `git diff --check`.
- `go test ./... -count=1` remains red in existing dirty-tree gateway
  authorization/account/automation/channel fixtures, gotd sticker readback,
  and OpenAPI local-channel contract expectations. Webhook delivery integration
  URL tests stop on an `automation_owner_mismatch` fixture before URL assertion;
  webhook unit tests pass. `go vet ./...` passes after correcting a compile
  issue found in its first run.
- Current `/admin/api` references are negative tests; stale occurrences remain
  in historical memory/handoff records only. No live browser or deployed daemon
  verification was performed. No commit/push.
- Handoff `.agents/handoffs/decouple-admin-api-routing.md` is VERIFYING.

## 2026-11-25 — Implement current-user cache across channel navigation

- Implemented a token- and generation-bound in-memory `/auth/me` cache with
  single-flight behavior. Token replacement/logout and explicit invalidation
  reset it; rejected requests are not cached. Stale loader results retry against
  the current identity rather than returning data from a previous session.
- All API 401s notify the session layer and clear the matching active token.
  A 401 for a stale token cannot clear a newer token. Successful self-profile
  and password updates call `invalidateCurrentUser()`.
- Expanded the channel loader regression to ten channel IDs: one
  `/auth/me` request and ten matching local channel-detail requests. Added or
  retained coverage for explicit invalidation, token replacement, and channel
  detail 401 redirect/session cleanup.
- PASS: `cd web/apps/web && node scripts/test-panel.mjs` (189/189);
  `cd web/apps/web && npm test` (all reported suites passed, including panel
  189/189); `cd web && npm run typecheck`; Prettier check on changed frontend
  files; `git diff --check`; `cd web && node scripts/build-panel.mjs`.
- No API/backend contract change. No browser/DevTools run or actual ten-channel
  navigation was performed; the loader test verifies request counts. Extensive
  unrelated working-tree changes were preserved. No commit/push.
- Handoff `.agents/handoffs/cache-current-user-between-channel-navigation.md`
  is DONE.

## 2026-11-25 — Prepare current-user cache across channel navigation

- Traced the request path: channel route selection reruns
  `channel-messages.clientLoader`, which calls `requireSession()`; that helper
  unconditionally GETs `/auth/me`. Panel layout and channel workspace loaders
  use the same helper. No React Query/TanStack dependency, channel-scoped `me`
  key, or broad query invalidation exists in the frontend.
- Added a behavior regression in `channel-messages.test.tsx`: loading channel
  IDs 2 and 3 with one token expects one `/auth/me` request and both channel
  detail requests.
- RED: `cd web/apps/web && node scripts/test-panel.mjs` ran 186 tests; 185
  passed and the new test failed because it observed 2 `me` requests instead
  of 1. Both channel detail requests were made.
- No production code changed. Handoff
  `.agents/handoffs/cache-current-user-between-channel-navigation.md` awaits
  explicit approval. Existing dirty-tree work was preserved.
- Graphify is stale/incomplete (11,333 nodes, 0 edges); graph_stats is
  unavailable. Source inspection verified the findings.

## 2026-11-25 — Implement administrator resource ownership

- Removed resource-specific permission arrays from the admin user permission
  DTO and frontend state/payload; global permissions remain, and legacy
  assignment tables/rows are retained but ignored by persistence and authz.
- Added migration 24 with nullable category and WordPress owner IDs. New
  categories/sites are attributed to the authenticated administrator; ordinary
  list/detail/write operations are owner-scoped. Telegram channels continue to
  derive ownership from Telegram accounts. Legacy unowned records are not
  assigned by guesswork. Category-channel membership is checked against both
  owners.
- Updated tests for global-only permission persistence, preserved/dormant
  legacy rows, category and WordPress owner isolation, and removed frontend
  resource selectors. A category owner can update/delete their owned category
  without a retired per-resource grant.
- PASS: `go test ./internal/channelstore -count=1`; focused gateway ownership
  and permissions tests; focused category CRUD tests; full
  `internal/automation/publishing` and `internal/automation/workflows` tests;
  focused OpenAPI structural/security tests; administrator frontend tests
  (30/30); web typecheck; `go build ./...`; `go vet ./...`; changed Go-file
  formatting and `git diff --check`.
- NOT PASS: `go test ./internal/gateway -count=1` still has many failures,
  including legacy assignment-based authorization assertions plus independent
  dirty-tree route/identity/automation/send/publish fixtures. `go test ./docs
  -count=1` fails the separately pending canonical local channel DELETE/leave
  test; focused OpenAPI schema/reference tests pass. No full-suite pass or live
  Telegram/WordPress verification is claimed. Handoff remains VERIFYING.
- Graphify remains incomplete/stale: 11,333 nodes, zero edges; `graph_stats`
  unavailable. Preserved the extensive unrelated working-tree changes.

## 2026-11-25 — Prepare local API channel route normalization

- Confirmed the API already routes local channels, categories, users, WordPress,
  and automation under `/api/v1/local/...`; repository search found no existing
  `/api/v1/managed-channels` route or reference. Internal `managed_channels`
  persistence naming was left alone.
- Verified the current local channel detail path accepts GET only and deletion
  is POST `/{id}/leave`. Frontend channel deletion uses that POST; OpenAPI uses
  `{id}` path parameters and requires a body despite the handler accepting no
  body.
- Clarified with the user that DELETE replaces POST `/leave` while preserving
  its optional Telegram leave flag and current side-effect/partial-failure
  semantics.
- Added `TestLocalChannelDeleteUsesCanonicalRouteWithoutLeaveAlias`; focused
  gateway test fails as expected because DELETE currently returns 405 instead
  of 200. Added `TestOpenAPILocalChannelsUseCanonicalResourceRoutes`; focused
  docs test fails as expected because `{channel_id}`/DELETE are absent and the
  old leave path remains.
- `git diff --check` passed. No production route, frontend, OpenAPI source, or
  active route documentation changed. Handoff
  `.agents/handoffs/normalize-local-api-channel-routes.md` awaits explicit
  approval.
- Graphify stats tool is unavailable; saved graph has 11,333 nodes and zero
  edges and is known stale/incomplete. Targeted Graphify query was broad; source
  and targeted search confirmed the relevant relationships. Existing working
  tree changes were preserved.

## 2026-11-25 — Prepare administrator resource ownership refactor

- Traced user CRUD and the separate `/local/users/{id}/permissions` API, the
  administrator permissions UI, channel account ownership, and WordPress/
  category persistence. Existing user profile create/update payloads already
  contain no resource IDs; the separate permissions dialog/API is where
  per-resource assignments are edited and returned.
- Verified current legacy tables and behavior:
  `user_channels_permission`, `user_categories_permission`, and
  `user_wordpress_permission`; `PermissionsOf`/`ReplacePermissions` read/write
  all three. User responses expose channel/category/WordPress assignment
  arrays. WordPress site CRUD/list is globally scoped and sites have no owner.
  Channels already use `telegram_accounts.owner_user_id`; categories have no
  owner. Existing migrations and any assignment data were left intact.
- Added Red tests for user response cleanup, cross-user WordPress site
  isolation, no resource pickers, and no resource IDs in permission form
  serialization. Focused gateway tests fail on resource arrays and the other
  user's WordPress listing. Administrator test suite: 53 pass / 2 fail.
- No production code, API schema, or database changes. Handoff
  `.agents/handoffs/v0.0.5-resource-ownership-admin-assignments.md` awaits
  explicit approval. Category and legacy-row ownership policy remain open.
- Graphify is stale against HEAD and its JSON has zero edges; CLI does not
  provide the required `graph_stats`. `git diff --check` passed on test edits.

## 2026-11-14 — Implement Add Telegram Account dialog UX

- User approved `.agents/handoffs/v0.0.5-add-account-dialog-ux.md`.
- Reworked the add-account wizard into a compact Persian RTL dialog with one
  shared X close control, friendly nonwrapping server rows, concise step titles,
  selected-server context, and stacked full-width actions for phone, code, and
  2FA. Kept API calls/contracts, reducer semantics, cancellation cleanup,
  deferred validation, countdown, password visibility, and safe back behavior.
- Added focused regression assertions covering cancel absence/shared close,
  row structure/labels, validation/actions, and code/2FA layout.
- Validation from `web/apps/web`: account suite 140/140; `npm test` passed
  (panel suite reports 183 tests); `npm run typecheck`, `npm run build`,
  Prettier check, and `git diff --check` passed.
- No browser/mobile visual verification was performed; real viewport and
  keyboard behavior remain unverified. No backend/API/session changes,
  dependencies, commits, or pushes. Preserved unrelated dirty worktree changes.
- Handoff marked DONE.

## 2026-11-14 — Prepare Add Telegram Account dialog UX redesign

- Verified the login wizard, shared Dialog X close control, login reducer, and
  account API helpers. Current UI has a 520px width, footer cancel, technical
  server-row text, and horizontally arranged actions; API/state contracts are
  already implemented and must remain unchanged.
- Added four focused SSR assertions. `node scripts/test-accounts.mjs` reports
  135 pass / 4 expected fail; failures match the missing requested width, row
  layout, phone action/validation, and code/2FA action layout.
- No production code changed. Graphify stats is unavailable and the existing
  graph (11,333 nodes, 0 edges) is stale. Handoff
  `.agents/handoffs/v0.0.5-add-account-dialog-ux.md` awaits explicit approval.

## 2026-11-14 — Implement account-scoped copy destination resolution

- The publishing resolver now verifies ownership of the explicitly selected
  account, then resolves registered channels with `GetForAccount(accountID,
  remoteChannelID)`. It does not inspect another account's same-server row.
  Unregistered destinations remain valid candidates, but must pass app
  visibility and the selected Runner's live channel/send-right check. Legacy
  unscoped publishing retains its prior keyed lookup.
- Extended the real-gateway regression to assert HTTP 200, destination message
  10/channel 5002, no send through account A, and same-key retry replay without
  a duplicate send. The test was observed Red before the production change and
  Green afterward.
- Focused gateway regression and publishing/channelstore tests pass; `go vet`,
  daemon binary build, frontend tests, typecheck and production build pass.
  `go test ./... -count=1` still fails in numerous gateway identity/permission
  legacy fixtures and one gotd sticker readback test. `gofmt -l .` lists
  unrelated existing files.
- No frontend or public API contract changed. At implementation close no live
  daemon restart or authorized Telegram/Cat send had been performed; see the
  follow-up below. Handoff remains VERIFYING; no commit/push.

## 2026-11-14 — Restart daemon for account-scoped copy verification

- Restarted the running daemon from the freshly built `./bin/telesync daemon`.
  Live `/healthz` returned HTTP 200 and the reported account's worker process
  restored.
- The mounted account-scoped channel-list request without credentials returned
  HTTP 401. No authenticated browser/API credential or authorized test
  destination was available, so no real message was published.
- The destination regression now registers remote peer 5002 under both A and B
  and verifies selected-account resolution; it returns HTTP 200 and replays
  idempotently without a second send. Live authenticated copy remains
  unverified. No commit/push.

## 2026-11-14 — Account-scoped publish idempotency and final restart

- Migration 23 changes publish operation uniqueness to user/account/key. It
  preserves existing attempts, binds only legacy Telegram rows whose
  destination prefix identifies an account owned by the same user, and leaves
  unresolved rows unbound. `BeginPublishOperation` now scopes lookup/replay to
  the destination account; unscoped legacy lookup only returns unscoped rows.
- Added a store Red/Green for same-user/same-key operations on two accounts,
  migration preservation/backfill coverage, and a real-gateway test proving
  distinct sends and retries for two owned accounts. The collision bug was
  observed Red as `created=false, err=nil` before the scope change.
- Added explicit source-account/destination-account separation coverage and
  integrated discovery-to-copy in the primary regression: the copy body uses
  the remote peer ID returned by the selected account's send-capable channel
  list.
- Rebuilt and restarted the daemon after the final code. Live DB schema is 23
  and has the account-scoped publish-key index; `/healthz` is 200 and both
  account workers launch. Unauthenticated mounted discovery returns 401.
- Targeted gateway/channelstore/publishing tests, `go vet ./...`, daemon build,
  frontend test/typecheck/build pass. Full Go suite retains the previously
  observed gateway fixture failures and gotd sticker readback failure. No
  authenticated live copy was attempted because no API credential and
  authorized test destination are available.

## 2026-11-14 — Prepare account-scoped copy destination resolution

- Confirmed the exact rejection in `internal/automation/publishing/resolve.go`:
  `resolvePublishDestination` calls `Channels.Get(ctx, key, destID)`, so the
  first server-key/remote-ID registration can belong to another personal
  account. The account mismatch is raised before the selected account Runner
  revalidates access or `Permissions.New`.
- Added
  `TestAccountScopedPublishDoesNotResolveDestinationByServerKeyFirst` to the
  real account gateway suite. It uses source account B and a destination peer
  registered under A but independently accessible to B. Focused test is
  genuinely Red: HTTP 409 with the exact misleading `invalid_input` message.
- No production changes. Handoff
  `.agents/handoffs/v0.0.5-account-scoped-copy-destination-resolution.md`
  awaits explicit user approval. The dirty graph snapshot is stale and its CLI
  has no `stats` command. No corrected HTTP response or live destination send
  was verified.

## 2026-11-14 — Implement account-scoped publishing destinations

- Fixed account route dispatch for `GET .../{account_id}/channels` and
  account-scoped `POST .../{account_id}/messages/copy`.
- Added mounted-HTTP, ownership/isolation, send-filter, empty/error, pagination,
  and selected-account unregistered-peer regressions. The publisher revalidates
  account ownership and send rights; it does not fall back to a shared session.
- The dialog loads all pages, fails closed on absent send permission, and
  displays Persian empty/error/retry states while preserving the publish and
  WordPress flows.
- Verified focused gateway/publishing tests; full frontend test suites,
  `npm run typecheck`, `npm run build`, panel embedding (152 files), daemon
  binary build, `go vet ./...`, apidocs tests and docsgen `--check`.
- `go test ./... -count=1` fails in numerous gateway identity/fixture cases and
  one gotd sticker readback test; these failures are untriaged and not proven
  baseline. `gofmt -l .` reports unrelated files. No authenticated live browser,
  daemon, or Telegram send was tested. No commit/push.

## 2026-11-14 — Prepare account-scoped publishing destination list fix

- Traced the exact mounted URL through the real gateway dispatch. `/admin` is
  stripped correctly, frontend URL is canonical, and the request reaches
  `accountsResource`.
- Exact cause: `accountsResource` requires at least three suffix segments, but
  `{account_id}/channels` has two. The generic 404 occurs before account
  discovery; it is not route-prefix mismatch, account-not-found, or legacy-route
  shadowing.
- Added `TestAccountScopedChannelListIsRegisteredOnMountedAdminMux` using the
  authenticated registered handler, SQLite account store, selected-account
  worker, send/read-only channels and pagination. Focused command fails as
  intended: actual 404, expected 200.
- No production changes. Handoff
  `.agents/handoffs/v0.0.5-account-scoped-publish-destinations.md` awaits
  explicit approval. Graphify stats unsupported and graph stale versus HEAD;
  browser/live daemon verification and docs/build checks were not run.

## 2026-11-14 — Approved v0.0.5 account refactor integration update

- Integrated the personal-account Explorer selector/filter and legacy
  `server=` translation (matching-account union, never arbitrary first match),
  account-aware Create/Join and manual publishing, offline cached-channel
  rendering, account-specific discovery errors, and account-keyed message
  operations.
- Migration 22 now stores destination account identity for workflow
  destinations/publications and category assignments; ambiguous category
  assignments are quarantined and unresolved legacy workflow destinations stay
  NULL/paused. Category-channel queries are owner-scoped and account-keyed;
  local avatar cache entries are account-keyed. Workflow retry and dispatch use
  the exact persisted destination account. Account-scoped send/edit/delete
  results carry `account_id`, keeping `client_key` informational.
- Fixed the channel category filter comparison to compare textual Telegram IDs
  consistently with the account-scoped assignment table. The gateway category
  test fixture now assigns under `account_id`.
- Fixed the docs probe to use an authenticated owner token for `/api/v1/local/*`
  examples; moved the example channel-leave request after examples which use
  that channel. `go test ./internal/apidocs` and docsgen checks pass.
- Fixed four panel failures by giving message-pane test fixtures the now-required
  account identity; `node scripts/test-panel.mjs` passes 183/183 and `npm test`
  passes all configured suites. Typecheck and production build pass; the
  embedded panel reports current.
- `go test ./...` remains failing in many gateway tests whose fixtures or
  expectations still assume global/server-key identities, plus one
  `internal/gotdclient` sticker send/readback failure. A focused gateway account,
  category, delete, workflow, and avatar run passes. These failures have not
  been proven pre-existing and remain a completion blocker. `go vet ./...`,
  `go build ./...`, full channelstore/avatarcache suites and `git diff --check`
  pass. No browser/live Telegram/Cat verification, commit, or deployment.

## 2026-11-14 — Migration 22 workflow/category/account avatar slice (partial)

- Appended migration 22 without changing earlier migrations. It adds Telegram
  destination account identity with runtime-enforcing triggers, rebuilds
  publication history with NO ACTION account FK and COALESCE-based uniqueness,
  and rebuilds category assignments keyed by account while quarantining
  ambiguous/unmapped assignments under `legacy_<server>`.
- Account-scoped category write/list/count and channel filter operations were
  updated, and `CategoryChannelsForOwner` filters to the requesting owner's
  active, non-quarantined account registrations. Local avatar cache calls now
  use the persisted account ID; direct cache test covers two accounts and one
  remote channel independently.
- Passed focused migration 21→22 and direct avatar isolation tests. Existing
  category package tests still fail because old fixtures pass server keys, and
  owner-scoped membership behavior still needs its two-owner regression. Gateway
  package compilation is blocked by a dirty-tree `LocalChannelStore` interface
  mismatch in `publish.go`. Account-scoped route avatar identity is not yet
  verified; no full suite or live integration was run.

## 2026-11-14 — Automation destination account-identity audit

- Rechecked workflow destination persistence and publishing resolution. The
  current store joins Telegram destinations to `managed_channels` to infer
  `AccountID`; neither destination configuration nor durable workflow
  publication rows persist that account identity. A retry/reopen therefore
  cannot prove it is using the account originally selected.
- No migration, gateway/API, or other out-of-scope file was changed. Exact
  durable Telegram workflow destination identity remains blocked pending a
  schema/integration decision.
- `go test ./internal/automation/... ./internal/staging ./internal/sending
  -count=1`, webhook tests, targeted channelstore ownership tests excluding the
  known-broken `list_test.go`, and `git diff --check` pass. No live Telegram/Cat
  verification was performed.

## 2026-11-14 — Implement Accounts/Categories table parity

- User approved `.agents/handoffs/v0.0.5-accounts-categories-table-parity.md`.
- AccountList now matches the Categories table shell (`rounded-xl border
  bg-card`), relies on shared row sizing, removes the unnecessary 760px table
  minimum, and aligns physical-left sticky Actions with `w-12 text-end`.
  The row uses a 32px avatar and inline account name/username to bring its
  content-driven height close to Categories. Friendly server label, real
  status, formatted date, existing vertical-ellipsis actions, and no dash for a
  missing username are retained.
- `node scripts/test-accounts.mjs`: 135/135 pass;
  `node scripts/test-responsive.mjs`: 55/55 pass; `npm run build` and
  `git diff --check` pass.
- Headless Chromium rendered the actual CategoriesTable and AccountList
  components with production CSS at 1440×900 and 390×844. Shell/headers match,
  row heights are visually close, and mobile retains horizontal scrolling
  without card conversion or visible overlap. This is not a live authenticated
  route session.
- `npm run typecheck` fails on unrelated contract/type mismatches in
  `create-channel-form.test.tsx` and `publish-workspace.test.tsx`.
  Focused TypeScript check of `account-list.tsx` passes; route-level focused
  compilation still hits unrelated channel-message/publish errors. `npm test`
  stops in the panel suite at 171/179; eight failures are in unrelated channel
  explorer/message/create/account-action tests.
- No backend changes, commits, or pushes. Handoff remains VERIFYING because
  workspace-wide typecheck and panel-suite failures are unrelated and out of
  scope.

## 2026-11-14 — Accounts/Categories table parity preparation

- Verified Categories' shared Table structure, outer `rounded-xl border
  bg-card` wrapper, and default shared row styling against the actual route and
  shared UI component. AccountList uses the same primitives and sticky,
  opaque physical-left Actions cells, but has a fixed `h-[68px]` row and no
  matching outer wrapper on the Accounts route.
- Added an SSR assertion against the account-only row-height override.
  `node scripts/test-accounts.mjs` reports 125 pass / 1 intended failure.
- No production source changed. Graphify stats command is unsupported and
  graph freshness remains unverified. Handoff
  `.agents/handoffs/v0.0.5-accounts-categories-table-parity.md` awaits explicit
  approval; frontend typecheck/build and browser comparison were not run.

## 2026-11-14 — Account table/profile polish preparation

- Added focused SSR assertions for a five-column account table, physical-left
  sticky actions, horizontal overflow, retained DropdownMenu trigger, secondary
  ID Copy action, and missing optional values.
- Red phase: `node scripts/test-accounts.mjs` reports 121 pass / 4 fail; all
  failures are the expected absent table/profile behavior. No production code
  changed.
- Handoff `.agents/handoffs/v0.0.5-account-table-profile-polish.md` is
  `AWAITING_APPROVAL`. Graphify stats is unavailable in the installed CLI and
  graph freshness against HEAD is unverified. Typecheck, build, and browser
  viewport behavior remain unverified.

## 2026-11-14 — Account table/profile polish implementation

- Implemented the My Accounts RTL table using existing table primitives,
  scroll overflow, sticky physical-left Actions, account identity/avatar,
  server/status columns, formatted last-connection timestamps, and the original
  per-account DropdownMenu handlers.
- Redesigned account details as a compact centered profile with Avatar, status,
  server, compact details, masked phone, unavailable-value placeholders, and a
  secondary account-ID Copy button. Added a small dependency-free shared Avatar
  primitive because the UI package had none.
- Updated dashboard account rows to use the shared Avatar, name, server label,
  and status Badge without changing its compact layout.
- `npm test` passes all 736 frontend tests; focused accounts tests (126) and
  responsive tests (55), `npm run typecheck`, `npm run build`, Prettier check,
  and `git diff --check` pass. No browser viewport verification was performed.
- Handoff `.agents/handoffs/v0.0.5-account-table-profile-polish.md` is `DONE`.

## 2026-11-14 — Account worker-process lifecycle slice

- Added strict account worker CLI parsing and the worker-side `WorkerOptions` /
  `RunWorker` identity branch. The account service is built only from trusted
  `AccountIdentity`, and startup checks the configured server and manager
  account/remote-user binding before opening the private RPC socket.
- Made account supervisor retries idempotent for identical trusted metadata,
  rejected conflicting metadata, closed account admission on `StopAll`, and
  required an identity-aware readiness probe. Account startup/readiness metadata
  mismatches fail closed rather than being treated as an ordinary socket retry.
- Bound gotd account managers to their persisted account and remote user.
  `Self` is checked before setting the account ready; a mismatch clears the
  exposed user and prevents update-manager startup. Worker Health/Profile and
  authorized operations also reject a ready transport whose user differs from
  the account record.
- Red evidence included worker tests accepting malformed session paths and
  mismatched remote users, RPC accepting noncanonical IDs, and missing account
  seams in CLI/runtime/gotd/supervisor. Focused supervisor/worker/RPC/CLI tests,
  account `RunWorker` tests, focused gotd identity tests, relevant `-race`
  tests, `go vet ./...`, `go build ./...`, and `git diff --check` pass.
- `go test ./... -count=1` remains red in the lead-owned `cmd/telesync` socket
  path test, gateway legacy/account fixtures, one gotd sticker readback test,
  and three legacy runtime daemon health tests. The isolated sticker test also
  fails; it does not touch the worker identity/send changes in this slice.
- Lead-owned cmd code now has account material loading and CLI dispatch, but
  daemon account restoration/Runner registration and login-time `Add` are not
  wired. Its concrete socket prober is still socket-only and must implement the
  account identity check before `RunAccounts` can start accounts. No live
  Telegram/Cat, multi-daemon lease/fencing, or browser verification is claimed.

## 2026-11-14 — Daemon lock and account session handoff

- Wired the process-level lock beside `runtime.data_dir` before SQLite opens.
  The daemon regression first failed because a second process could start,
  then passed after the lock; it also verifies reacquisition after shutdown.
- Added a login account-store adapter that reads the account-bound sealed
  AccountBox, re-seals its session under the same account/key-version AAD into
  SQLite, and only then completes the pending account. Its regression first
  found DB session version/key version zero and no Runner-eligible account,
  then passed with the adapter.
- Focused tests for both changes pass. The adapter is not yet connected to the
  daemon login service; account Runner startup/restore and runtime lifecycle
  integration remain incomplete. Full Go tests are not claimed green.

## 2026-11-14 — Gateway identity routing integration follow-up

- Separated account/session identity, configured server key, and URL route
  selector through gateway resource dispatch. This keeps account-scoped workers
  and channel registrations isolated while durable channel destinations retain
  their global server key and media/status links remain on the caller's route.
- Added the account-scoped media URL regression and corrected its assertion to
  the established `/telegram/...` form. Focused route/media/edit tests pass.
- Rebuilt docs after the final gateway route changes. Verified `go build ./...`,
  `go vet ./...`, apidocs tests, docsgen `--check`, and web `npm run typecheck`.
- Re-ran the full Go suite: it remains failing in gateway, runtime, publishing,
  and daemon tests. Failures include missing account-bound fixtures/workers,
  background owner/account mismatches, account-unaware automation rows, and
  unimplemented production account restoration. No compatibility fallback was
  introduced. Live Telegram/Cat and browser checks were not performed.

## 2026-11-14 — Account runtime/auth lifecycle blocker confirmed

- Rechecked the account execution path before attempting more runtime wiring.
  `supervisor.RunAccounts` launches `worker --account <id>`, but
  `internal/cli/runtime.go` accepts only `--key`; `cmd/telesync.runWorkerProcess`
  always builds a legacy configured-client profile. There is no account-aware
  process loader that binds the DB record, custom server definition, sealed
  `AccountBox`, and worker identity together.
- Confirmed no `internal/gotdclient` account-auth adapter source exists. The
  persisted login state machine needs a live MTProto client across phone-code
  and 2FA requests. A sealed session needs a stable account ID before the
  remote identity is confirmed, but the binding decision explicitly forbids a
  provisional login/session identity. Did not invent an attempt-ID or
  server-key session workaround.
- Marked the handoff `BLOCKED` pending an owner-approved identity/lifecycle
  decision. The full Go suite remains failing; prior focused/static/doc/web
  results remain as recorded. No live Telegram/Cat or browser verification was
  performed.

## 2026-11-14 — R9 pending-account lifecycle resumed

- The owner approved R9: allocate the permanent opaque account id at login
  start, persist an owner/server-bound `connecting` row, keep it unroutable,
  and complete that same row only from Telegram-confirmed authorization.
- Changed `accountauth` to create pending accounts before MTProto, carry the
  stable ID through authorization, and conditionally release incomplete rows
  on failure/cancel/recovery. Changed `channelstore` to create, complete, and
  release pending records without deleting completed accounts.
- Added behavior coverage proving the attempt ID remains stable and the store
  only promotes the row with server-confirmed remote identity. Fixed the
  gateway regression URL to address a channel resource and verified explicit
  pending-account routing returns unavailable rather than routing.
- Verified `go test ./internal/accountauth ./internal/channelstore -count=1`
  and three focused gateway account-routing tests pass. A full
  `internal/gateway` run remains red across numerous ownership/authorization,
  automation/publishing, and legacy fixture expectations; this run does not
  establish whether those failures predate the current work.
- Account-aware gotd login/session sealing and production account worker
  startup/restoration remain unfinished. No live Telegram/Cat or browser
  verification was performed.

## 2026-11-14 — Continue approved v0.0.5 personal-account integration

- User authorized continuing the named personal-accounts handoff despite its
  former blocked status. Preserved the existing dirty worktree and recorded
  focused agent evidence and unresolved seams in the handoff.
- Verified focused work reported: migration/account persistence (A), accountauth
  service security fixes (B), account worker/RPC regression coverage (C),
  account ownership/login route fixes (D), and frontend account capability,
  scoping and pagination changes (F). These are focused checks, not a full
  release verification. Agent B could not safely implement the real gotd login
  adapter because session identity, persisted code hash and terminal cleanup
  contracts are incomplete.
- Added account-routing context to the hand-written API overview and Telegram
  component; docs generation remains pending route/integration completion.
- Attempted the account API route tests while Agent E's staged-media changes
  were in progress. Compilation failed on missing `Staging.OpenFor`, `ReadFor`,
  and `ReconcileOwnedKeeping` interface methods. Recorded as integration in
  progress, not a docs/test pass.
- Agent E completed: bound job reopen/retry, actor/account-bound sends and
  guarded staged reads, plus ownership-scoped cleanup that retains ambiguous
  sidecars. Focused channelstore, staging and sending tests passed with Red
  evidence. Orphan uploads without a send-operation record remain retained;
  rerun the previously blocked integration/docs checks now that the interface
  changes are complete.
- Completed the edit-staging interface integration: editing cleanup/execution
  now use owner/account-guarded file reads. Focused editing/sending/staging/
  channelstore tests pass. Updated the docsgen probe with stable account-bound
  fixtures, documented the safe personal-account listing example, generated and
  embedded API docs, and verified `go test ./internal/apidocs -count=1` plus
  docsgen `--check`.
- Full `go test ./... -count=1` was attempted and failed across gateway,
  runtime, publishing and daemon tests. Among the verified failures, account IDs
  are used in fields/URLs that require server keys, and the production daemon
  still does not start account workers. The suite is not green; no broad test
  fixture migration or runtime fallback was applied.
- `go build ./...`, `go vet ./...`, and `git diff --check` passed. The web panel
  was rebuilt with `node web/scripts/build-panel.mjs` and 150 files embedded;
  browser verification was not performed.
- Still outstanding: production account-worker/auth startup wiring, adapter
  lifecycle contracts, legacy configured-session quarantine, backend
  `login_methods` advertisement, QR encoding without an existing dependency,
  generated API docs, embedded panel refresh, and consolidated Go/docs/web
  verification. No live Telegram/Cat behavior was tested; no commit, push or
  deployment was made.

## 2026-11-11 — Implement floating chat footer and message actions

- User approved `.agents/handoffs/v0.0.4-floating-message-composer-layout.md`.
- Moved existing message action menu into its bubble and anchored it at physical
  bottom-right, reserving lower bubble space. Moved the existing shared composer
  into a pane-local translucent blurred overlay; ResizeObserver measures full
  footer height and synchronizes timeline bottom clearance and jump-button offset.
  Existing scroll/follow/anchor/paging behavior was retained.
- Validation: panel 160 tests pass; `npm test`, `npm run typecheck`,
  `npm run build`, and `git diff --check` pass.
- Browser verification unavailable (no Chromium/Chrome/Playwright executable
  found); desktop/mobile visual checks remain unverified. No backend changes or
  dependencies added. Handoff marked `DONE`.

## 2026-11-11 — Prepare native media semantics and Telegram albums

- Graphify queries located media classification, publishing, gotd send and
  automation event paths. `graphify stats` is unsupported; graph freshness is
  unverified and the graph outputs were not rebuilt because they have user edits.
- Verified source videos are classified as video by gotd, but
  `publishing.sendKind` has no video case and maps it to document before worker
  RPC. Existing update/event path carries `grouped_id`; message history/API and
  native album send aggregation are not present in inspected contracts.
- Changed the existing publishing regression table to expect video. Focused test
  compiles and fails as intended: got `document`, want `video`.
- No production code changed. Handoff
  `.agents/handoffs/v0.0.4-native-media-semantics-and-albums.md` is
  `AWAITING_APPROVAL`; no live destination was available or attempted.

## 2026-11-11 — Implement native media semantics and partial album flow

- User approved `.agents/handoffs/v0.0.4-native-media-semantics-and-albums.md`.
- Preserved source-native video/round-video classification and metadata through
  history/API, worker, RPC and destination MTProto attributes. Added native gotd
  album upload/preparation/sendMultiMedia and ordered multipart RPC/worker
  forwarding; protocol-shaped gotd tests verify sequencing and preparation
  failure behavior.
- Manual publishing accepts source member IDs, validates same-group membership,
  preserves per-member captions/entities, and requires confirmed native grouped
  destination results. Explorer groups adjacent messages and offers album
  publishing. Workflow idempotency includes source album identity, but events
  are not yet collapsed into a single workflow publication.
- Verification: `go test ./... -count=1`, `go vet ./...`, `go build ./...`,
  docsgen `--check`, apidocs tests, web typecheck and diff check pass. Panel suite
  is 163/164; the lone footer markup assertion appears unrelated and the expected
  class is absent from current worktree output. Live Telegram/Cat not verified.
- Remaining: durable Direct Send multi-file support, Workflow album aggregation,
  completeness proof/recovery for source member IDs, and live destination check.

## 2026-11-11 — Prepare floating message composer layout

- Graphify query located `ChannelMessageItem`, `ChannelMessagesPane`, timeline,
  bubble and scroll-anchor areas; installed CLI has no `stats` command and graph
  freshness versus HEAD remains unknown. Source inspection confirmed top-left
  action placement and normal-flow composer outside the pane-local scroll region.
- Added focused SSR tests for bottom-right physical action placement and
  pane-local blurred overlay with dynamic scroll-clearance wiring. `node
  scripts/test-panel.mjs` reports two intended failures; 158 existing tests pass.
- No production source changed. Handoff
  `.agents/handoffs/v0.0.4-floating-message-composer-layout.md` awaits explicit
  approval. Browser verification not run.

## 2026-11-11 — Prepare shared composer edit mode

- Traced the separate `ChannelMessageEdit` form through the existing pane and
  confirmed `ChannelMessageComposer` owns an independent draft and the shared
  attachment Sheet. The pane already owns safe PUT/status/history reconciliation
  and the target bubble already displays in-progress edit status.
- Added two SSR regression assertions for compact shared Edit mode and
  media-only context; `node scripts/test-panel.mjs` compiles and reports those
  two expected failures (161 other assertions pass). No production code changed.
- Handoff `.agents/handoffs/v0.0.4-shared-chat-composer-edit-mode.md` is
  `AWAITING_APPROVAL`. Browser verification was not run.

## 2026-11-11 — Implement shared composer edit mode

- User approved `.agents/handoffs/v0.0.4-shared-chat-composer-edit-mode.md`.
- Implemented Send/Edit mode in the existing composer with parked Send draft,
  message-ID-keyed edit drafts, compact context and media previews, transactional
  file replacement through the existing Sheet, keep/remove controls, and one
  mode-specific primary action. The pane now keeps the shared composer mounted
  and retains PUT/idempotency/status polling; confirmed success refreshes and
  replaces the existing timeline message. Removed the obsolete separate edit
  form and its tests.
- Validation: focused panel tests pass (158); `npm test` passes all suites;
  `npm run typecheck`, `npm run build`, and `git diff --check` pass.
- Browser and live Telegram verification were not available/performed. Existing
  server payload semantics were retained; no backend changes made. Handoff is
  `DONE` with exact checks and limitations recorded.

## 2026-11-11 — Redesign channel message composition and send feedback

- Replaced the media-kind Select plus file label with a single Paperclip and a
  shared bottom Sheet, direct Photo/Video/Audio/Voice/Document actions, compact
  attachment preview, and cancellation-safe draft behavior. Voice selection is
  limited to Ogg/Opus formats and retains `voice` media semantics.
- Send acceptance adds a content-free pending bubble to the timeline. Operation
  polling stays scoped to connection/channel/local identity; sent operations
  refresh actual history up to five bounded attempts, then remain in a compact
  handled synchronization state if the real message is still unavailable.
  Failure offers draft restoration and never automatically retries. Removed
  send-success footer/notice output; other edit/delete notices remain.
- Verified: `npm test`, `node scripts/test-panel.mjs` (161/161), `npm run
  typecheck`, `npm run build`, and `git diff --check`. No browser or real Telegram
  verification was performed.

## 2026-11-11 — Replace channel-create page with explorer Dialog

- The explorer menu opens Create Channel in-place through `?create=1`; Join
  remains a separate dialog. The former `/channels/new` route redirects to the
  explorer, opening the dialog and retaining existing filters.
- Reworked the shared creation form into a compact RTL dialog with an accessible
  circular avatar picker, MIME/size/decode validation, removable preview,
  Private/Public radio tiles, and conditional, debounced username availability.
  Existing multipart creation, idempotency, partial-result handling, and
  navigation to the created channel remain wired through the same API.
- Verified `npm run typecheck`, `npm run build`, `node scripts/test-panel.mjs`
  (151/151), and `git diff --check`. No browser visual verification or remote
  Telegram mutation was performed.

## 2026-11-11 — Prepare channel information dialog profile redesign

- Focused graph queries found the channel/detail/avatar relationships; `graphify
  stats` is unsupported and graph freshness against HEAD is unknown.
- Verified dialog detail uses remote Telegram ID, row/view/avatar use local
  managed-channel ID, and the clicked row is stored before fetching detail.
  `ChannelDetail` has no authoritative public link/domain field, so link support
  remains constrained to existing verified data.
- Added a profile-loading skeleton assertion to the focused SSR test. The panel
  suite reports the intended Red (138 pass, 1 fail); the baseline before the
  assertion was 138/138. No production code changed. Handoff awaits explicit
  approval: `.agents/handoffs/v0.0.4-channel-information-dialog-profile.md`.

## 2026-11-11 — Native channel creation, availability and explorer UX (DONE)

- Added gotd broadcast-create, username assignment/check and bounded avatar
  primitives; focused `internal/gotdclient` tests pass. Added migration 20 and
  durable channel-creation idempotency/recovery store; focused channelstore tests
  pass. Reusable creation and information components were added; their owner
  reports component tests and typecheck passed.
- Completed private RPC DTOs/client/server multipart routes, authorized worker
  services, exact-key gateway routes, bounded image validation, durable
  idempotency/replay/conflict handling, partial outcomes and automatic local
  registration. The UI now has a permission-gated Create/Join menu, `/channels/new`
  form, advisory username debounce and per-channel Information dialog.
- Generated route docs and examples; added access summary for `channels.create`.
- Validation passed: `go test ./... -count=1`, `go vet ./...`, `go build ./...`,
  docsgen `--check`, apidocs tests, web typecheck, panel tests (138/138) and
  production build. No browser or live Telegram/Cat mutation was performed.

## 2026-11-11 — Integrate channel message send/edit/delete UI (DONE)

- Implemented `.agents/handoffs/v0.0.4-channel-message-management-ui.md` after
  explicit user approval. The viewer now has a Persian composer, permission-
  filtered edit/delete controls, native voice kind support, typed JSON/multipart
  mutation calls and bounded status polling. Mutations use the selected
  `client_key` and Telegram channel ID; history keeps the managed-channel ID.
  Stale requests are aborted/ignored on identity changes, and changes are
  reconciled only after confirmed results.
- Added the narrow edit-only `keep_media: true` contract across gateway, durable
  edit service, RPC, worker and gotd adapter. Omitted-media replacement
  semantics remain unchanged; the native request omits Telegram's media field
  and same-ID readback verifies the media descriptor.
- Verified: forced-uncached `npm run typecheck`, `npm run build`, focused new
  frontend SSR/API/permission tests, focused edit gateway tests, editing/
  publishing/worker Go tests, docsgen `--check`, API docs/docsgen/docsite tests,
  and `git diff --check`.
- Rechecks initially observed unrelated concurrent channel-creation failures,
  then that handoff's implementation settled without changes to its files. Final
  verification passed: `go test ./... -count=1`, `go build ./...`, `go vet ./...`,
  forced `npm run typecheck`, `npm run build`, `npm test` (609 tests across eight
  suites), docsgen `--check`, apidocs/docsgen/docsite tests, and `git diff --check`.
- Browser/live Telegram/Cat verification was not performed. Changes remain
  uncommitted alongside other work in the shared tree.

## 2026-11-11 — Implement Telegram channel message deletion API (in progress)

- User approved the named delete-message handoff. Implemented the selected
  gateway route, local channel delete authorization, private RPC method, worker
  same-channel message preflight, and gotd `channels.deleteMessages` call with
  exactly one message id. Added typed Telegram refusal/not-found handling and
  source API documentation.
- `go test ./internal/rpc` passed. Isolated gotd adapter tests and worker
  deletion tests passed with explicit file lists excluding incomplete,
  concurrent message-edit compile paths.
- Gateway tests and docs generation are blocked by the concurrent message-edit
  code importing an `internal/editing` package with no non-test source files.
  Package-wide gotd tests also hit an unused variable in concurrent `edit.go`.
  No live Telegram operation was attempted.

## 2026-10-30 — `make version v1.0.2`; Docker Hub production/development images

- Release command: `make version v1.0.2` -> `node web/scripts/version.mjs v1.0.2`
  writes `1.0.2` into `web/apps/web/package.json` and runs `git tag v1.0.2` at
  HEAD (an existing tag is left alone; `--no-tag` skips the tag). The Makefile
  passes the argument through `VERSION_ARG = $(filter-out
  version,$(MAKECMDGOALS))`, `version:` is in `.PHONY`, and a catch-all `%:`
  rule stops make refusing the argument as a target.
- `make build` = `panel` -> `docs` -> `go build`; it no longer stamps anything.
  The panel imports `web/apps/web/package.json`; the file wins, the nearest git
  tag (`git describe --long --match 'v[0-9]*'`, the `v` dropped) is only the
  fallback when the file has no version; the placeholder `0.0.1` means
  unreleased and shows nothing. `make test-panel` runs `node --test
  web/scripts/version.test.mjs` (11 tests) and `make check` includes it.
- Shown in two places: below the sign-in form (`نسخه v1.0.2`) and in the
  sidebar header under the logo, where "پنل مدیریت" used to be
  (`web/apps/web/app/routes/_panel/layout.tsx`). Vite emits one shared
  `app-version-*.js` chunk that both import.
- Panel module: `web/apps/web/app/components/app-version.tsx` exports
  `appVersion` from that package.json import (`resolveJsonModule` is on).
- `Dockerfile` takes `ARG VERSION` in the panel stage and writes it into
  package.json before the panel build; `compose.yaml` passes `VERSION:-`
  (default empty; `VERSION=1.0.2 docker compose build`).
- `.github/workflows/docker.yml` (new; the repo had no workflows): push to any
  branch -> `:development`; push of tag `v*` -> release checks
  (gofmt/vet/test/version.mjs tests/docsgen --check/no uncommitted diff) then
  `:production`, `:<v>`, `:<major.minor>` (not for prereleases) and `:latest`,
  multi-arch amd64+arm64, then the pushed binary is copied out and grepped for
  `version:\`<v>\``. PRs build without pushing. Needs `DOCKERHUB_USERNAME` +
  `DOCKERHUB_TOKEN` secrets and optional `DOCKERHUB_REPOSITORY` variable.
- Earlier in the same day's work, added and then removed on the user's
  correction: `GET /api/v1/version`, `telesync version`, `-X main.version`
  stamps in the Makefile, Dockerfile and CLI. Only the panel shows a version.
- Also fixed at the start: `wordpress.go` had an unused `rec`/undefined `rec`
  pair (restored in `getWordPressSite`); a stale `docs/api` was regenerated.
- The working tree has no `.git`, so the tag step cannot run here; verified in
  a scratch checkout with node_modules linked: `make version v1.0.3` created
  `v1.0.3` and `make panel` built `r=\`1.0.3\`` into the shared chunk.
- Verified: `node --test web/scripts/version.test.mjs` 11/11, `go build ./...`,
  `go test ./... -count=1` and `docsgen --check` green, panel typecheck clean.
  Not verified: the panel in a browser, the daemon over a real listener (the
  sandbox denies bind), and the workflow (no Actions run here).

## 2026-10-30 — Product knowledge realignment (documentation only)

- The previous audit read the current scope (`PROJECT_BRIEF.md`, `AGENTS.md`)
  as the product and concluded that publishing was out of scope. The owner
  corrected that: telesync is a content management and distribution system
  (acquire → manage → read → select → prepare → publish to a Telegram
  destination or a WordPress site); the runtime built so far is the acquire /
  manage / read half.
- `PROJECT_BRIEF.md` rewritten as the canonical product definition: identity,
  problem, users, domain glossary, source vs destination roles (type ≠ role;
  Cat = the destination backend role; keys are configuration values), WordPress
  as destination, current workflows and the intended publishing workflow,
  three kinds of permission (application user / Telegram account / publishing
  authorization, with the report's `content.publish` as requirement only), the
  §9 status matrix, the required `POST /api/v1/content/publish` as PROPOSED
  DESIGN, open owner decisions, standing constraints.
- `AGENTS.md`: "what this product is" corrected; status-is-not-scope rule;
  the 8-question pre-implementation checklist; the report labels
  (VERIFIED IMPLEMENTATION FACT / EXPLICIT PRODUCT REQUIREMENT / PROPOSED
  DESIGN / UNKNOWN); rules added for id namespaces, the one visibility rule,
  reading-never-writes, `web/` vs `panel/`, WordPress safeguards.
- `ARCHITECTURE.md`: current state only (panel re-added, messages not stored,
  adapter operations listed, no send call, frontend under `web/`).
- `DECISIONS.md` D55 (product direction; supersedes the original brief's
  "publishing / web UI / database out of scope"), D56 (roles ≠ types), D57
  (`web/` is the frontend, `panel/` stale).
- Checked against the source, not assumed: no `content.publish`, no
  `clients[].role`, no `ForwardMessages`/`MessagesSendMessage`/`SendMedia`, no
  `wp/v2/posts` call, no message table in migrations 1–5; the root `panel/`
  tree is a shadcn scaffold that nothing builds; `web/` is React Router 8 /
  React 19 / Vite / `@workspace/ui`. `docs/CHANNELS.md` corrected (the local
  channel API exists; the members route is read-only). `README.md` intro
  corrected. `gotd-mtproto-connectivity` skill no longer calls messaging "out
  of scope".
- No source code, schema, route or schema change. `go run ./cmd/docsgen
  --check` run after the edits; see the entry's verification line below.

## 2026-10-30 — One channel object: the local channel detail answers the snapshot

- `GET /api/v1/local/channels/{id}` builds the canonical `channelView` from the
  `managed_channels` row (`localChannelDetail`): `id` is Telegram's id as a
  string, `is_managed` true, membership from the stored status, permissions and
  notices from the stored report, avatar URL on the local route. No worker call.
- Migration 6 adds the stored fields the object needs (`verified`, `scam`,
  `fake`, `notices_known`, the four permissions + `permissions_known`,
  `avatar_available` backfilled from `avatar_photo_id`) and a covering
  `(client_key, channel_id)` index. `Upsert` preserves notices/permissions a
  write did not report. `rpc.ChannelInfo.HasPhoto` added.
- Tests: `internal/channelstore/channel_notices_test.go` (fresh schema, upgrade
  from 5 with a hand-written pre-migration row, preservation, permissions
  round-trip, category/permission rows intact), `internal/gateway/
  channel_contract_test.go` (both routes' key sets and value types compared
  from the real handlers; local ids vs Telegram ids; no worker call; a join
  reads back through both routes). The docs probe and generator use the
  documented record with permissions, so the generated example shows
  `read: true`.
- Verification is in STATE.md. The two pre-migration tests seed rows with raw
  SQL, because `Upsert` writes every current column and an older schema lacks
  them.

## 2026-10-30 — panel: views, reactions, custom-emoji images

- Panel message card gained a footer (views, reaction pills). Asked to render
  custom emoji as their image: needed a route, because the browser cannot send
  the bearer token on `<img src>`, so every image goes through the API with the
  panel's own credential.
- TDD: `gotdclient/customemoji_test.go` (scripted `messages.getStickerSet` +
  `upload.getFile`; red: `DownloadCustomEmoji` undefined), rpc round trip,
  worker mapping, gateway stream/404/400, then the implementations.
- gotd v0.162.0 gotcha: `MessagesGetStickerSetRequest` has no `emoji`/`keyword`
  fields (older layer), so the keyword-indexed half of the reaction set cannot
  be requested; the general list is used and an absent document is a 404.
- `docsgen` cannot document the route (it looks for `writeJSON` and a direct
  worker call in a `switch` case); the generated page has an empty handler line
  but every probe row and the manual paragraph are written by hand.
- Concurrent edits again (gateway_test.go, servers.go, the panel sources) were
  merged by reading them first; one of my own edits briefly dropped
  `client={…}` from `MessageCard` and `tsc` caught it.
- Verified: gofmt clean, vet clean, build ok, `go test ./...` 21/21,
  `docsgen --check` up to date, `tsc --noEmit` clean, panel embedded. Not
  verified: the page in a browser; a live custom-emoji download.


## 2026-10-31 — Publishing (Telegram + WordPress)

Implemented the publish half of the distribution workflow: select → prepare →
publish. Backend (tgapi entity model + UTF-16 helpers, gotdclient send +
entity conversion, rpc multipart send, worker send, gateway publish routes,
idempotency store, WordPress post/tag/media client), authorization
(`content.publish`), frontend (publish dialog, content parser, Tabs component,
admin permission catalog), and generated API docs.

Red-phase notes: `tgapi` entity helpers were stubbed with
`panic("not implemented")` first (real red on behaviour, not compile);
`channelstore` publish-operation methods likewise. The `content.publish`
constant was declared without being registered in `globalPermissions` first, so
`Valid()` returned false and the tests failed for the right reason.

Finds during the work: `permissions.new` already computes the send capability
correctly (D30), so no normalizer change was needed. Entity offsets are UTF-16
code units — a Go rune or byte index is wrong for Persian and emoji, and the
tests pin it. `messageView` embeds `rpc.Message`, so `entities` had to be
shadowed explicitly like `reactions`, or it would have vanished from the public
message.

Not verified: live Telegram of any kind (sandbox denies binding and egress);
the custom backend `the-cat` end to end; a real WordPress site; the panel in a
browser. Official Telegram is deliberately untested — the owner asked that live
verification target the custom backend only.

## 2026-10-31 — release-readiness audit (prepare for GitHub)

Owner asked for a full repository audit and cleanup ahead of a first GitHub
push, with one hard constraint: GitHub Actions must build and validate the
Docker image and must never deploy or publish it.

Findings and changes (the working tree is not a git repository yet; nothing was
committed, tagged or pushed):

- **Stale `panel/` scaffold removed** (D57 addendum): verified it was the
  untouched shadcn template — its one route imports an `app-version` component
  that does not exist there, so the scaffold did not even typecheck; nothing
  referenced it. A tarball was kept outside the repository (`$TMPDIR`) first.
  Also removed `internal/gateway/zz_backup.txt` (a 3-line supersession note) and
  a 21 MB stray `docsgen` binary left in the repo root after a `go build`.
- **CI rewritten** (`.github/workflows/docker.yml` deleted, `ci.yml` added):
  the old workflow signed in to Docker Hub and pushed `production`/`development`
  image tags. The new workflow has three jobs (go, frontend, docker), all
  `permissions: contents: read`, `push: false` on the image build, no registry
  login, no deploy steps. README's "CI publishes the images" section replaced
  with an honest "builds and validates; does not deploy or publish".
- **version.mjs `--stamp` bug fixed**: the Dockerfile calls
  `node web/scripts/version.mjs --stamp "$VERSION"`, but `--stamp` was only
  ignored as a flag and was not treated as "write only, never tag" (which could
  crash or side-effect a tag inside a Docker build with no .git). Red
  phase: 4 new tests asserting the write-only rule failed against the old
  `main()`; green after the fix (`releaseCommand()` is the extracted, tested
  decision). 18/18 green.
- **Docs status claims realigned with the implemented publishing work** of the
  same day: README (publish path, join/leave/publish state-changing calls, CI
  behaviour, testing commands), AGENTS.md (product direction paragraph, rule 10
  now that publish is a third Telegram write, rule 12 pointing at removed
  `panel/`), PROJECT_BRIEF.md §2 intro, §4 glossary (WordPress site), §6
  (sites are written to now), §7.2 and §8.3 retitled IMPLEMENTED with the
  remaining owner decision kept, §9 WordPress row, §10.1 rewritten to name the
  two real publish routes instead of the never-an-envelope `content/publish`
  route, §10.2 `content.publish` confirmed present (D60).
- **.gitignore** extended for `/docsgen`, node/turbo/react-router build
  intermediates at the root, `*.tsbuildinfo`, `*.prof`. **.dockerignore**
  rewritten to also drop host build output, test artifacts and local runtime
  state. macOS `.DS_Store` files deleted; nested empty `.cc-writes`/`.claude`
  tooling stubs removed (the root `.claude/launch.json` is kept; its stale
  `panel-static` entry pointing at a nonexistent `server-static.mjs` dropped).

Sandbox limits this run (say so, do not gloss): `go test`, `go vet`, gofmt,
`go build`, `docsgen --check`, panel typecheck/tests/build all ran with
`GOCACHE` pointed at a writable path and `GOPROXY=off`; the two `worker.Listen`
socket tests skip (no binding allowed); Docker engine is not running so the
image was not built locally — the new `ci.yml` is the build verifier.

Not verified anywhere in this task: live Telegram, a real WordPress site, the
panel in a browser, the Docker image build.

## 2026-10-31 — local channel avatar 502: coded upstream errors classified

- Reported: `GET /api/v1/local/channels/1/avatar` answered
  `502 worker_error` ("The Telegram client failed to complete the request.").
- Root cause of the *message*: `gateway.classify` had no case for a coded
  `rpc.Error` with `CodePeerUnresolved` or `CodeNoAvatar`, and no case for the
  `rpc.ErrPeerUnresolved` sentinel (only the RPC-side `rpc.classify` had them),
  so both fell through to the 502 fallback that names nothing.
- `TestLocalChannelAvatarWithoutAPhotoIs404` was red before the fix (502), green
  after: a coded `no_avatar` from the worker now answers `404 not_found`
  "This channel has no avatar." on every avatar route.
- `peer_unresolved` now answers `400 peer_unresolved` on the public API, matching
  `docs/api/manual/components/errors.md` (it only documented the RPC side).
- `TestLocalChannelAvatarUpstreamFailureIsReportedWithItsCause` pins that a 502
  body never carries the upstream text and that `op=local_channel_avatar` is
  logged with the real error at gateway level.
- Not verified: the live cause behind the reported 502. The daemon was a manual
  foreground process, the sandbox cannot bind a listener or reach the custom
  backend, and the request needs an admin login.

## 2026-10-31 — worker log keeps the adapter error behind "internal"

- The live 502 reproduced after the classify fix; the daemon log showed
  `err=internal: The worker failed to complete the request.` — so the worker,
  not the gateway, had already erased the cause: `rpc.classify` maps any
  unclassified error to `internal` with a fixed message, and neither the RPC
  handler nor the worker logged the original.
- `worker.Service` now has `WithLogf` (wired from `runtime.RunWorker`, which
  already had a logger); `mapDiscoveryError`/`mapSendError` became methods and
  log `worker: client=<key> mapped error <err> -> <code>` before answering.
  The wire answer is unchanged; only the log gained the line.
- Red runs: `TestDiscoverFailuresAreLoggedBeforeTheyBecomeInternal` and
  `TestDiscoverErrorsStillMapToTheirCodes` both failed with `logged ""` before
  the change.
- `TestServiceSendMessageReportsAnUnresolvableDestination` then panicked on a
  nil `s.logf`: `mapSendError`/`mapDiscoveryError` are also reached from a
  service built with no `WithLogf`. The log call goes through `s.log`, which
  guards nil. Full suite green.
- Next live request should name the real cause (e.g. `PEER_ID_INVALID`,
  `CHANNEL_INVALID`, `FILE_REFERENCE_EXPIRED`) in the daemon log.

### Follow-up in the same audit (subagent verification passes)

- Three evidence passes ran in parallel — API contract consistency, a security
  review, and config-schema/doc consistency — plus a frontend type fix.
- **Fixed:** `.dockerignore` had `node_modules/`, which Docker matches only at
  the context root; `web/node_modules` (315 MB) would have entered the build
  context. Added `web/node_modules`, `web/apps/web/node_modules`,
  `web/packages/ui/node_modules`, and `run/`/`*.sock`.
- **Fixed:** `docs/CONFIGURATION.md` said `docs_dir` defaults to `docs/api`
  beside the file; the code defaults to the embedded copy, with a neighbouring
  `docs/api` only as an upward-search fallback.
- **Fixed:** `docs/RUNTIME.md` and `.env.example` now say that
  `docs/telesync.example.json` is container-shaped (its `/data` and
  `/run/secrets` paths do not exist on a host), and that
  `TELESYNC_API_TOKEN` is only a name until `api.auth_token_env` names it.
- **Checked, no change needed:** a reported frontend contract mismatch —
  `publish-dialog.tsx` types the channel listing's `id` as `number`. That is
  correct: `GET /telegram/{key}/channels` emits `rpc.Channel.ID int64` as a JSON
  number (documented in `docs/api/manual/legacy/telegram/channels.md:60`: "`id` is a
  **number** here (a dialog's id fits), unlike the channel object where it is a
  decimal **string**"); only
  the single-channel object, `find` and `join` use the string form, and those
  TypeScript types already say `string`. An `int64 → JS number` precision loss
  would need dialog ids above 2^53, which does not occur in practice.
- **Makefile:** new `web-install`, `web-typecheck`, `web-test`, `docker`
  (build only) and `verify` (everything CI runs, in CI's order) targets;
  `make check` now also runs the frontend typecheck and content tests.
- **Not fixed, reported:** the login route has no in-app rate limiting (a
  reverse proxy could; nothing in the app does), and `publishError` echoes raw
  store errors to the client where `upstreamError` sanitizes (no credential
  material found in those paths). An `ID`-accuracy note on publish responses
  stays open until the response shape is typed.

- **Observed once, did not reproduce:** on one whole-suite run,
  `TestWordPressCreateRejectsACategoryThatDoesNotExist` failed; it passed alone
  and in three further `internal/gateway` runs and two further whole-suite runs.
  Not reproduced, not explained, not fixed — watch it in CI. No test was changed.

## 2026-10-31 (later) — CI pushes the image to GHCR (owner's written request)

Owner, in Persian: every push/commit is a **development** build →
`ghcr.io/mirzawho/telesync:development`; a git tag `v*` → `ghcr.io/mirzawho/telesync:<tag>`
**and** `ghcr.io/mirzawho/telesync:production`. This reverses the audit earlier
the same day that made `ci.yml` build-only (that audit was also an owner request;
this one supersedes it).

- `.github/workflows/ci.yml` — `permissions: packages: write` added; docker job
  now logs in (`docker/login-action@v3`, `${{ secrets.GITHUB_TOKEN }}`) unless
  the run is a pull request, and `push: false` became
  `push: ${{ github.event_name != 'pull_request' }}` (PRs have no write token
  anyway; nothing is published by a PR). Tags: `ghcr.io/mirzawho/telesync:development`
  always; on a tag, the same build is **re-pushed** under `:`+tag and
  `:production` (second `build-push-action` step, a cache hit on rebuild).
  Retag instead of racing the branch run's `development` push. Two deliberate
  choices: no `latest` tag on purpose (`production` is the owner's name for it);
  `VERSION` build-arg is the tag on a tagged build and empty otherwise, so a
  development image shows no version rather than invented one.
- **Not yet verified:** the workflow has not run — first push to a branch will
  prove it. Not tested locally (no Docker daemon here; `make verify` covers the
  same Dockerfile build on a runner). No `deploy` was added: ghcr publish only.
- Docs moved with the change: README's CI section now has the trigger → tag
  table instead of "does not push"; `Makefile` `docker`/`verify` comments no
  longer claim CI never pushes; STATE.md records the inversion of the earlier
  build-only note (with both claims kept, dated).

## 2026-11-01 — Agent startup context reduction

- Audited Claude Code 2.1.289 with `/context`: `AGENTS.md` was the project
  instruction source; auto-memory loaded only its compact `MEMORY.md`; the
  repository `.agents/skills` were on-demand, while global built-in/plugin
  skill metadata was always present.
- Reduced `AGENTS.md` to project invariants and an on-demand index. Moved the
  dated 675-line state history to `STATE-history-2026.md` and replaced `STATE.md`
  with a compact current snapshot. Added path-scoped `.claude/rules/` for API,
  MTProto, frontend and WordPress details.
- Shortened all four repository skills and moved detailed dial, gotd and test
  seam material into skill references. Removed the stale auto-memory release
  snapshot; preserved the owner workflow preference.
- Follow-up review restored omitted authz, routing, gotd-diagnostic and API
  route-maintenance details in on-demand references, corrected stale publishing
  and migration facts in `ARCHITECTURE.md`, and labeled the retained state file
  as historical.
- Verified after edits: Claude root `/context` reported 767 project tokens,
  75 auto-memory tokens and 2k built-in skill metadata tokens (8.6k total),
  versus 2.8k, 72 and 4.4k (13k total) before. `git diff --check` passed.

## 2026-11-02 — The manage right deletes channels, and only the picked ones

- The owner reported that deleting a channel answered "شما مجوز حذف این کانال را
  ندارید" although the account held channel management. Traced it to the model:
  `POST /local/channels/{id}/leave` needs a per-channel `delete` assignment,
  which the administrators dialog never writes (it stores `view: allow` only),
  while the identical label "مدیریت" on `wordpress.create` already covered every
  write. The documented per-resource `update`/`delete` was unreachable from the
  product.
- The owner set the rule: a manage permission may delete channel, category and
  WordPress items, checking that the account has that item; in the panel a
  manager has either every item or the picked ones, and a limited manager may
  edit and delete only the picked ones.
- Implemented in `channelstore.Authorizer`: an explicit assignment of the
  action still decides first, and otherwise the kind's manage permission allows
  `update`/`delete` inside the caller's selection (D62). `siteViewer` now
  delegates to `visible()`, so WordPress is the same rule; the WordPress route
  still requires the global manage right, so a per-site grant alone never
  replaces a credential.
- The route-level test caught a real hole before it shipped: assignment rows
  cascade with their resource (D34), so a selection stored only as `view: allow`
  on the picked items evaporated when the last one was deleted — a scoped
  manager could delete their own channel and then every other one. Closed by
  having the dialog store an `update: deny` with a `delete: deny` on each item
  left out, which outlives the picked records. Documented residue: a manager
  scoped to every item in the inventory can manage replacements once those are
  all deleted.
- Also corrected the users paragraph that said per-item `allow` rows restrict a
  holder of the global view (they do not), and the leave route's test comment
  that gave the operator's lack of an assignment as the reason for its refusal
  (it has no account).
- Verified here: `gofmt`, `go vet`, `go test ./...`, `go build ./...`,
  `go run ./cmd/docsgen` and `--check`, `go test ./internal/apidocs`,
  `npm run typecheck`, `npm run build`, `make panel`. Not verified against a
  running daemon or a browser; the sandbox blocks the listener and the network.

## 2026-11-02 — dashboard counts endpoint + پیشخان row landed in this checkout

Both halves of the dashboard's four count cards are in `main`'s working tree now
(the backend had been done on a side branch and the panel in `web/` was still
counting off four list calls):

- `internal/gateway/stats.go` (new): `GET /api/v1/local/stats/dashboard` —
  one figure per collection, `null` when the caller may not see it at all and
  otherwise exactly the rows its list route would show. Wired through
  `serveAPI`'s local case and `serveLocal`; a missing local store answers
  `503 worker_unavailable` before the credential is read (without the account
  store none can be resolved).
- `internal/gateway/categories.go`: `visibleCategories` is now the one place the
  category visibility rule lives — the list **and** the count use it. This also
  fixes `GET /api/v1/local/categories`, which did not subtract an explicit
  `view:deny` from a global view.
- `internal/gateway/wordpress.go`: the site list reports `meta.total`, the number
  of sites the caller may see, so the dashboard's figure is checkable against it.
- `web/apps/web/app/routes/_panel/dashboard.tsx`: the row is drawn from that one
  call (`/local/stats/dashboard`); a null figure draws no card and the row takes
  as many columns as cards, or no row at all when there are none. A failed call
  is one card, never four invented zeros.
- Docs moved with the route (table.go, docsgen's handler table, the `dashboard`
  component, the example + index row, generated pages). `go run ./cmd/docsgen
  --check` clean, `go test ./internal/apidocs` green.

VERIFIED here: `gofmt -l .` empty, `go vet ./...` clean, `go test ./...` all
packages pass (2 worker socket tests skip — the sandbox denies binding),
`go build ./...` ok, `make build` produced `bin/telesync`, and a throwaway test
(since deleted) confirmed the route answers 200 at
`/admin/api/v1/local/stats/dashboard` while `/admin/api/v1/stats/dashboard`
stays 404. NOT verified: against a running daemon — binding a port is denied in
this sandbox, so the panel was never opened in a browser.

## 2026-11-03 — Handoff workflows: prepare/implement split

- Infrastructure only, no production code touched. Added
  `.agents/workflows/prepare-change.md` (Graphify-first discover → plan → Red →
  write handoff → stop, never edits production code) and
  `.agents/workflows/implement-handoff.md` (explicit approval gate → Green →
  Refactor → validate → record), plus `.agents/handoffs/_TEMPLATE.md` with the
  A–J sections and the status lifecycle
  (`DISCOVERING … AWAITING_APPROVAL/…/DONE/BLOCKED`). Task handoffs live in
  `.agents/handoffs/<task-id>.md` only when a real task exists.
- `AGENTS.md`: added two sections (Development lifecycle; token-efficient
  navigation); the pre-existing in-progress edits to it were left as found.
  `CLAUDE.md` already imports via `@AGENTS.md`; unchanged.
- VERIFIED here: graphify `graph_stats` at HEAD (5364 nodes, matches 4a23673),
  template contains sections A–J, `git status` shows these additions as only
  new files plus my AGENTS.md insert (the tree carries ~171 pre-existing
  modified paths from earlier work), no Go files written. NOT verified: an
  actual end-to-end prepare→approve→implement run — no real task went through
  the lifecycle yet.

## 2026-11-03/04 — Telegram media: original filenames, streaming delivery, player and download

Implemented the media-handling task in one pass (the user asked for the code
change to be completed and verified directly, so the prepare→handoff→implement
gate was not used for this task; behaviour-first tests still came first where
the seam allowed).

**Backend.** `gotdclient.MediaFileName` reads `documentAttributeFilename` and
nothing else; `tgapi.Media`, `rpc.Media`, `gateway.mediaView` carry `filename`
(`omitempty`, so a message Telegram never named reports no name rather than a
guessed one). `MediaSize` now also reports a photo's byte size. `DownloadMedia`
was rewritten as a streaming reader over 512 KiB `upload.getFile` parts with
`Precise(true)` and `CDNSupported(false)`, honouring `MediaSlice{Offset, Limit,
Tail}` and re-reading the message once on `FILE_REFERENCE_EXPIRED`. The worker
RPC returns `rpc.MediaStream` as raw bytes with `X-Telesync-Size/-Offset/
-Filename` headers instead of base64 JSON (decision D63); `gateway.media`
parses `Range`, answers `206`/`416` with `Content-Range`, sets
`Content-Disposition: attachment` with an RFC 5987 name, `X-Content-Type-Options:
nosniff` and `Accept-Ranges` that is only `bytes` when the size is known. The
32 MiB `maxMediaBytes` cap is gone for reads; it survives as
`maxSmallFileBytes` for custom emoji and avatars.

**Frontend.** `lib/media-view.ts` holds every presentational decision (kind,
title, download name, extension, size) as pure functions; `MediaAttachmentCard`
renders a real `<audio controls>` for audio and voice and a document card
(filename, label, extension, size, download) for documents, leaving photos,
videos and everything else as they were. Downloads fetch with the existing
bearer-token approach (`downloadMedia`) and save under the sender's filename —
no token ever appears in a URL. `types.ts` gained `filename`.

**Tests.** Go: `internal/gotdclient/media_filename_test.go`,
`media_stream_test.go`, `internal/gateway/media_delivery_test.go`, and new
cases in `rpc_test.go` and `worker_test.go`; existing fakes moved to the
streaming shapes. Frontend: `app/lib/media-view.test.ts` and
`app/components/message-media.test.tsx`, run by a new
`scripts/test-media.mjs` (esbuild bundle + `node --test`, since the workspace
has no test runner and none can be added offline) and wired into `npm test`.

VERIFIED here: `gofmt`, `go vet ./...`, `go test ./...` (21 packages, green),
`go build ./...`, `go run ./cmd/docsgen` and `--check` ("documentation is up to
date"), `go test ./internal/apidocs ./internal/docsite ./internal/docsgen`,
`npm run typecheck`, `npm run build`, `npm test` (40 frontend tests green).
Telegram-side behaviour is verified against tgtest's fake MTProto server over
`net.Pipe`, and the HTTP contract against the real gateway handler with a
scripted worker.

NOT verified: live Telegram (real `upload.getFile` offsets, real file-reference
expiry, real sizes for very large documents), a running daemon, and the panel in
a browser — this sandbox denies binding a port, so audio playback and the
download click were never exercised in a real browser. Also unverified: that the
reported `PhotoSize.Size` always equals the byte count the thumbnail download
returns (the fixtures model it that way).

Unrelated note while working: the disk was full (149 MiB free) and builds were
failing. Stale Go build caches under `/tmp/claude-501` (`gocache`, `go-build`,
`gocache2`, `go-build-cache`, `telesync-gocache`, ~6.8 GB) were deleted to
unblock this; they are pure caches and were rebuilt as needed.

## 2026-11-04 — Channel explorer and message timeline redesign (frontend only)

Replaced the table-based channel page with a Telegram-style two-pane workspace
in `web/apps/web`. `routes/_panel/channels.tsx` is now the workspace and
`routes/_panel/channel-messages.tsx` a child route at `channels/:id/messages`
(`routes.ts` nests them), so the channel list stays mounted across selection and
`/channels/{id}/messages` deep links, back and forward keep working. The old
standalone page chrome and the channels table are gone.

New: `components/channel-explorer/` (`channel-list.tsx`, `channel-list`'s
`ChannelCategoryChips`, `channel-delete-dialog.tsx`,
`channel-messages-pane.tsx`, `message-item.tsx`, `message-media.tsx`,
`message-text.tsx`), `lib/message-entities.ts`, `lib/channel-filter.ts`,
`lib/channel-actions.ts`, and thin Base UI compositions in
`packages/ui/src/components/` (`message`, `bubble`, `attachment`,
`alert-dialog`, `checkbox`, `scroll-area`, `empty`).

Behaviour changes worth recording:
- `use-infinite-messages.ts` now returns a **chronological** list (oldest first)
  and **prepends** older pages instead of appending; each API page is reversed
  on arrival. `MessagesStatus` carries `scope: "initial" | "older"` so the top
  of the timeline can show a loading line without blanking the list.
- Message text renders from the API's `entities` (`lib/message-entities.ts`,
  UTF-16 spans, nesting-aware, plain text kept intact) instead of the old
  regex-only `Linkified`. Bare URLs are still auto-linked, but only where no
  entity covers them. `Entity` moved from `lib/content.ts` to `lib/types.ts`
  (re-exported from `content.ts`, so `publish-dialog.tsx` is unaffected).
- Media renders inside the bubble: images are bare `<img>` with no attachment
  card, no `photo` label and no size badge; audio/voice get a real `<audio>`
  player; video gets `<video controls>`; only a true file uses the new
  `Attachment` with its filename and a download. `message-card.tsx` and its
  `MediaAttachmentCard` are left in place untouched — the publish workspace
  (`components/publish/`, another session's work) imports them.
- Deletion is one `AlertDialog` with an unchecked-by-default "همچنین از کانال
  در تلگرام خارج شوم" checkbox; the standalone Telegram-leave menu item is gone.
  `lib/channel-actions.ts` builds the payload, so unticked is `telegram:"false"`.
- `channels.tsx` exports `shouldRevalidate` returning true only for a form
  submission: switching channels or changing filters never refetches the list.
  The list is read whole through `listAll` (5 × 100 cap) and search + category
  chips filter client-side.
- `routes/_panel/layout.tsx`'s `<main>` and its inner wrapper became flex
  columns so a full-height workspace fits without page scrolling; ordinary
  pages are unaffected.
- Tests: `scripts/test-panel.mjs` (esbuild + `node --test`, its own output
  directory) runs `lib/message-entities.test.ts`, `lib/channel-filter.test.ts`
  and `components/channel-explorer.test.tsx`, and is wired into `npm test`.

Scope notes: no backend code changed — `filename` and `entities` were already
in the message response. The shadcn registry is unreachable from this sandbox,
so the published `Message`/`Bubble`/`MessageScroller`/`Attachment`/`Empty`
primitives could not be installed; the local compositions are the documented
fallback and no design-system upgrade was done.

VERIFIED here: `tsc --noEmit` clean; `node scripts/test-content.mjs` (21),
`test-media.mjs` (19) and `test-panel.mjs` (57) all green; `npm run build` in
`web/apps/web` passed earlier in the session.

NOT verified: the UI in a browser. RTL pane placement (list physically right,
messages physically left), bubble left-alignment, the publish action's physical
right, reaction placement, media rendering and the responsive breakpoints are
asserted from `renderToStaticMarkup` output and class names only — never seen
rendered. This sandbox cannot bind a local port (`EPERM`), so no dev server,
daemon or static preview could be started; the preview tool also refuses the
`panel` entry in `.claude/launch.json` because its `url` carries a path. Also
not verified: the delete flow against the live `POST /local/channels/{id}/leave`.
The user will build and test.

Collaboration: a second session is redesigning the publishing dialog in the same
tree. Ownership was agreed over cross-session messages — this session does not
touch `publish-dialog.tsx` or `components/publish/**`, and the publish call site
is stable at `components/channel-explorer/channel-messages-pane.tsx` with the
props shape `open` / `onOpenChange` / `localChannelId` / `message` / `onSuccess`.

2026-11-04 — publishing dialog redesign (three-column workspace + mobile wizard).
The desktop stepper is gone: `publish-dialog.tsx` is now a shell around
`components/publish/*`, still exporting `PublishDialog` with the same props
(`open` / `onOpenChange` / `localChannelId` / `message` / `onSuccess`) so the
call site in `channel-explorer/channel-messages-pane.tsx` needed no change.
One draft, two presentations; `lib/publish-draft.ts` holds every rule and is
proved by `publish-draft.test.ts`, the markup by `publish-workspace.test.tsx`,
both run by the new `scripts/test-publish.mjs`.

Backend: `POST /local/wordpress/{id}/posts` gained `slug`, `categories`,
`tag_ids` and `media.attachment_id`; `GET /local/wordpress/{id}/categories` and
`/tags` were added so the form reads the destination site's own terms through
this backend. `wordpress.Client.ListTerms` pages the taxonomy. Telegram
`media.attachment_id` now names which source attachment is sent or uploaded.

VERIFIED: gofmt/vet/build/test all green; docsgen and --check up to date;
apidocs tests green; frontend 156 tests green; typecheck clean; frontend build
passed. NOT verified: anything rendered in a browser — RTL column order, wizard
steps and both previews are asserted from rendered markup only, because the
preview tool refuses the `panel` launch entry and this sandbox cannot bind a
port. The user will build and test.

Collaboration: a parallel session redesigned the channel explorer in the same
tree. Ownership was agreed over cross-session messages — it does not touch
`publish-dialog.tsx` or `components/publish/**`, and its refactor is finished.
One of its forks also claimed the WordPress terms work; that work was already
done here and the fork is now archived, so nothing was overwritten.

## 2026-11-04 — Channel workspace: full-bleed, no page header

Layout-only change to the already-approved channel explorer. Three edits:

- `lib/page.tsx` — `SectionHandle` gains `fullBleed?: boolean` and
  `fullBleedSection(name)`, so a route can ask the layout for the whole content
  area instead of the centered page column.
- `routes/_panel/layout.tsx` — `PanelLayout` reads the flag from
  `useMatches().some(...)` and renders `<Outlet />` either in the existing
  `mx-auto w-full max-w-6xl flex-1 flex-col px-4 py-6 sm:px-6 lg:px-8` column
  (unchanged for every other page) or in a bare
  `flex min-h-0 w-full flex-1 flex-col`. Global header, breadcrumbs and sidebar
  are untouched.
- `routes/_panel/channels.tsx` — `handle` is now `fullBleedSection("کانال‌ها")`;
  the `PageHeader` ("کانال‌ها" + "کانال‌هایی که برای پایش و خواندن محتوا…") and its
  `gap-4` are removed; the workspace's `bg-card rounded-xl border` wrapper is
  removed so it is not a floating card. The "کانال جدید" action moved into the
  channel-list toolbar.
- `components/channel-explorer/channel-list.tsx` — the toolbar's add control is
  now a compact labelled "کانال جدید" button (`size="sm"`) beside the search
  field, replacing the icon-only "افزودن کانال".

Nothing else changed: channel list, search, category chips, selection, actions,
bubbles, media, reactions, footer, "ارسال این پیام", the publishing dialog,
pagination and the API are all as they were. The only `max-w`/`mx-auto` left in
the workspace is the message column inside the messages pane
(`max-w-3xl mx-auto` in `channel-messages-pane.tsx`), which caps bubble width
for readability the way Telegram Desktop does; the workspace and both panes have
no width cap and no centering.

VERIFIED: `react-router typegen` + `tsc --noEmit` clean;
`node scripts/test-content.mjs` 21/21, `test-media.mjs` 19/19, `test-panel.mjs`
57/57, `test-publish.mjs` 59/59; `npm run build` in `web/apps/web` succeeds.

NOT verified in a browser: the workspace meeting the breadcrumb bar with no gap,
independent pane scrolling, and the mobile single-pane switch. No local port can
be bound in this sandbox (`EPERM`) and there is no authenticated backend here to
log into, so no route was rendered — these are code-level conclusions only.

Follow-up: the local `Checkbox`/`Textarea` in `components/publish/publish-primitives.tsx`
were swapped onto `@workspace/ui`. The checkbox is now Base UI's, so its change
API is `onCheckedChange` rather than `onChange`; `packages/ui` had no textarea,
so `packages/ui/src/components/textarea.tsx` was added beside `input.tsx` and is
the shared multiline control from now on. Verified after the swap with
`npm run typecheck` and `node scripts/test-publish.mjs` (59 green). The heavier
`npm run build` and the Go suite were deliberately not re-run — the user runs
those.

## 2026-11-04 — "ارسال این پیام" becomes a pill attached to its bubble

Single-purpose visual polish in `components/channel-explorer/message-item.tsx`
plus three tests. The action moves out of the message row (where it was an
outlined `Button` with a paper-plane icon in its own column) and onto the
bubble's own wrapper.

New shape: `data-slot="message-bubble"` wrapper (`relative flex flex-col
pb-4`) → `Bubble` → a `flex justify-start` row holding the pill with
`relative z-10 -mt-3.5`. The pill is shadcn `Button variant="secondary"` styled
as `h-7 rounded-full px-3 text-xs shadow-none ring-2 ring-background`, icon
removed. Under RTL `justify-start` is the physical right; `-mt-3.5` straddles
the bubble's bottom edge (14px in, 14px out), matching the shadcn "Yes, run it"
reference without its destructive colours.

Two robustness decisions worth keeping:
- The pill is **in flow** rather than absolutely positioned. A bubble narrower
  than the action grows to hold it, so the action can never overflow the
  message pane or be clipped, and it always sits inside its bubble's footprint.
- `actionBand = "pb-2"` goes on whichever of `BubbleContent` /
  `BubbleReactions` is last, and only when `onPublish` is set. It is the clear
  band the straddling control may cover, so text, images, attachments and the
  reaction chips are never obscured. It is on the last child rather than on
  `Bubble` because `cn` (a tailwind-merge engine) does not resolve `py-2.5`
  against `pb-5`, so overriding the bubble's padding would have been
  cascade-order dependent.

`SendIcon` is no longer imported. Reactions (physical bottom-left, `justify-end`),
the footer, the bubble's own look, the channel list, the media renderer and the
publishing dialog are untouched.

Tests: three added to `components/channel-explorer.test.tsx` — the pill is
inside the bubble wrapper and `rounded-full`, it straddles the bottom edge on
the physical right with a `ring-2` separation and no coloured border or icon,
and the reserved band appears on the right child for both text-only and
reacted messages. The old "publish before bubble in the DOM" assertion is gone:
DOM order no longer decides the side.

VERIFIED: `tsc --noEmit` clean; `test-content` 21/21, `test-media` 19/19,
`test-panel` 60/60, `test-publish` 59/59. The rendered markup was inspected via
a throwaway SSR render to confirm the class/DOM contract. NOT verified in a
browser: the visual comparison against the reference and responsive behaviour —
this sandbox cannot bind a port and has no authenticated backend.

## 2026-11-04 — Bidirectional message scrolling and scroll anchoring

Scroll/pagination work on the already-approved channel timeline; no interface
redesign. Started by verifying the API rather than assuming it, which changed
the design: `GET /local/channels/{id}/messages` is **not** offset paging.
`internal/worker/worker.go` keeps a per-channel message-id cursor
(`cursorFor`/`setCursor`) and `internal/gotdclient/dialogs.go` calls
`messages.getHistory` with `OffsetID`, so page 1 is the newest edge, page N
continues below the cursor, each page is newest-first, and `has_more` is
`len >= limit`. That means `page + 1` cannot skip or duplicate when new
Telegram messages arrive — but it does mean the frontend must never mix an
upward walk with a downward one on the same cursor.

New: `lib/message-timeline.ts` (pure state machine), `lib/scroll-anchor.ts`
(pure anchor maths), `hooks/use-message-timeline.ts` (fetching, generation
guard, single flight). Rewritten: `components/channel-explorer/channel-messages-pane.tsx`.
Removed: `hooks/use-infinite-messages.ts` (only the pane used it).

Behaviour: opening a channel renders the newest page chronologically and puts
the reader at the bottom once; scrolling up loads the next older page and keeps
their place by naming the message they are on; scrolling down reveals what is
loaded and fetches only when something above is genuinely missing; the jump
control fills that range and returns to the newest message; auto-follow turns
off the moment the reader scrolls away and back on at the bottom. Per-direction
loading and error state, inline retry, end-of-history stops, and a known hole is
said out loud rather than drawn as continuous history.

Two focused fixes worth naming: anchoring is by message id and re-measured
offset rather than a `scrollHeight` delta, so late media cannot drag the
reader's message; and the first render shows a skeleton rather than the empty
state, so a channel is not briefly claimed to have no messages.

Tests: 40 added (`lib/message-timeline.test.ts`, `lib/scroll-anchor.test.ts`)
covering initial load, ordering, prepending, dedupe, chain break, newer walks,
single-flight, error preservation, follow rules, jump visibility and channel
reset.

VERIFIED: `tsc --noEmit` clean; `test-content` 21/21, `test-media` 19/19,
`test-panel` 97/97, `test-publish` 59/59; `npm run build` succeeds. NOT
verified in a browser (no port binding here, no authenticated backend):
wheel/touch/keyboard scrolling and long-history smoothness.

Backend deliberately untouched: `before_id`/`after_id` would make traversal
cleaner, but the existing cursor is already id-based and stable against message
arrival, and the brief asked for minimal backend change. The one real cost is
that filling a large newer gap re-walks from the newest edge over several page
requests.

## 2026-11-04 — Fix: selecting a channel fetched nothing

Regression from the scrolling rework: opening a channel made no `/messages`
request at all. Cause — `lib/message-timeline.ts`'s `nextRequest(state,
"older")` gated on `state.hasOlder`, and `emptyTimeline` has `hasOlder: false`
because nothing is known about history before the first answer. The initial
load was routed through that same gate, so it was refused before it could
start. The old `useInfiniteMessages` called `load(1)` directly; the rewrite
sent it through the "may I ask for more?" gate by mistake.

Three fixes in `lib/message-timeline.ts` and `hooks/use-message-timeline.ts`:
- `nextRequest(..., "older")` now allows page 1 whenever nothing is loaded yet
  (`page === 0`), because that answer is what says how much history exists;
  only later pages are gated on `hasOlder`.
- The hook asks for the first page in its own effect on channel change instead
  of waiting for the top sentinel to be on screen. Opening a channel must
  fetch regardless of layout.
- The channel-reset effect writes `stateRef` synchronously, so a request made
  in the same commit cannot read the previous channel's state; and the
  single-flight lock is released before the `aborted` early-return, so an
  aborted request cannot leave the timeline unable to ask again.

Test: `the first page is asked for before anything is known about history` —
`nextRequest(resetTimeline(7), "older")` is page 1. The channel-reset test's
last assertion changed to match: a fresh timeline asks for its own page 1 and
nothing else.

VERIFIED: `tsc --noEmit` clean; `test-content` 21/21, `test-media` 19/19,
`test-panel` 98/98, `test-publish` 59/59; `npm run build` succeeds. NOT
verified: the request actually leaving the browser — no port binding and no
authenticated backend in this sandbox, so the user confirms that.

2026-11-04 — BUG FIX (mine, from the user's report: "The source attachment could
not be read; publish without media or retry."). The publish routes decoded the
media id into `photoIndex`. Two mistakes in one: the media id is **opaque** —
`internal/worker/worker.go` writes `"%d:%d" % (channelID, messageID)` into it,
and the API documents it as something to hand back, not to read — and
`photoIndex` is not an attachment selector at all, it picks which of a *photo's
sizes* is wanted (`rpc.Backend.Media`: 0 = largest). So an id like `7:42` asked
the worker for photo size 42, which does not exist, and every publish carrying
media failed with the source-attachment error.

Fix: `mediaIndexOf` is gone. Both `buildSend` and `runWordPressPublish` read at
`largestPhotoSize = 0`, exactly as the gateway's own `media()` route does, and
`attachment_id` is now an identity check (`namedAttachment`) that compares the
opaque id against `source.message.Media.ID` and refuses a mismatch instead of
quietly sending the wrong file. The frontend no longer invents `"media-0"`:
`SourceAttachment` now separates `id` (draft identity) from `mediaId` (the API's
opaque string), and `media.attachment_id` is only sent when the API actually
reported one.

Lesson worth keeping: `TestWordPressPublishUploadsTheNamedAttachment` asserted
`lastMediaIndex == 2` and **passed while the behaviour was wrong**, because the
fake worker accepts any index. A test over a stub proves the plumbing, not the
contract. The corrected tests assert `lastMediaIndex == 0` against the real
meaning of the parameter, and add two refusal cases.

VERIFIED: `go test ./internal/gateway/` green (incl. 4 new/changed attachment
tests), `gofmt -l` clean on the touched packages, `npm run typecheck` clean and
`scripts/test-publish.mjs` 59 green. NOT re-run: the full `go test ./...`,
`npm run build` — the user runs those.

## 2026-11-04 — Administrators management UX redesign (create / edit / password / six-tab permissions)

The administrator dialogs were rebuilt against a three-page product brief: create
loses its paragraph and its status switch, edit loses its password field and
gets the status on one compact row, password changing moves to its own dialog,
and the flat permissions list becomes six tabs over one shared draft with a
read-only report first.

The interesting part was the resource scope. The old dialog stored a selection
as `view: allow` on the picks plus `update: deny, delete: deny` on the rest, and
only when the kind's global viewing permission was checked. Read against
`channelstore.Authorizer`, that means the *view* was never scoped at all: an
unpicked row has no `view` assignment, so it fell through to `channels.view` and
the account saw every channel it had just been narrowed away from — while the
picker told the reader "دسترسی فقط به همان موارد". The redesigned report tab has
to say what access actually results, and under that shape the honest sentence
was "all of them". The rows now carry `view: deny` on the items left out
(D64), which is the only stored form that outranks the global grant.

Nothing about D62's write rule moved: the write denies are still there, so
`marksASelection` still marks a selection and the manage right is still narrowed
to the picks. Dropping the write denies to shorten the rows would have been the
real regression — a lone `view: deny` is an exclusion over the whole, not a
selection, and would have let a scoped manager write anything.

Second finding: `withViewDependencies` in the old route could never drop a
manage right, because it added the missing view back in the same pass. Turning
"مشاهده دسته‌بندی‌ها" off while "مدیریت دسته‌بندی‌ها" was on therefore did
nothing. It is now `toggleGlobal` that reconciles: taking a viewing permission
away takes its managing permission with it. Loaded data is still reconciled the
other way (a manage without its view gets the view added), which is what
`requireViewForManage` demands of the API.

Tests: 49 new ones in `app/lib/admin-permissions.test.ts`,
`app/lib/admin-users.test.ts` and
`app/components/administrators/administrators.test.tsx`, run by
`scripts/test-administrators.mjs` over the existing esbuild + node:test harness.
They are SSR and pure-logic only — there is no DOM runner in this workspace and
none can be added offline — so "the eye toggle flips the input type" and "the
status text follows the switch" are pinned as rendering and reducer rules rather
than as clicks. One focused Go test,
`TestAPickedScopeNarrowsWhatMayBeSeenUnderAGlobalPermission`, proves the body the
dialog now writes really does narrow what the API serves.

The third finding is older than this change and only surfaced because the tests
render the forms: `@workspace/ui`'s `FieldError` shows its message only while the
control is *natively* invalid, so a refusal the control knows nothing about —
the 409 "That username is already in use." above all — was computed, passed to
`FieldError`, and dropped on the floor. `login`, `categories`, `channels` and
`wordpress` all gate `FieldError` on their own error and were affected the same
way. The wrapper now passes `match`, which tells the primitive to render what
its caller rendered; nothing about who decides there is an error moved.

VERIFIED: `make check` green (gofmt, vet, `go test ./...`, panel version tests,
web typecheck, five web test suites 246 in total, docsgen --check, build),
panel re-embedded, `bin/telesync` built. NOT verified in a browser: the sandbox
denies local port binding, so nothing was clicked through.

One open product question left deliberately unresolved: `content.publish` has no
editor under the six-tab layout the brief specifies (the عمومی tab is to hold the
server-status permission alone). It is preserved in the draft and round-trips
unchanged so a save never deletes a permission it was not asked about, and the
report tab shows it read-only. If the owner wants it editable, the عمومی tab is
where it belongs.

## 2026-11-04 — responsive panel: bottom navigation and scrollable tables

- Shell: `SidebarProvider`'s mobile gate moved from `<md` to `<lg` (1024px) and
  the desktop `<aside>` from `md:block` to `lg:block`; the panel layout no longer
  renders `SidebarTrigger`, its header is `hidden … lg:flex`, and the floating
  `BottomNav` holds the five destinations with icons only. It is a sibling of
  the content column, so it is viewport-fixed and not relative to the
  breadcrumb bar. Below `lg` the header is gone, so the breadcrumb now exists
  only on desktop — flagged for the owner.
- Tables: the shared `Table` table is `min-w-max` inside its single
  `overflow-x-auto` container, so narrow viewports scroll the table and never
  the document. Actions cells are `sticky left-0` (physical left in RTL); the
  inset edge shadow the primitives first carried was removed because the
  saw it as an extra border the other tables do not have.
- WordPress: card list removed, one table at every width, toolbar stacks below
  `lg`, search full width.
- Tests: `apps/web/scripts/test-responsive.mjs` bundles `*.responsive.test.tsx`
  (esbuild + node:test) and runs them; it is not yet wired into `npm test`.
  `scripts/woff2-cmap.mjs` (a WOFF2 cmap reader) was started to check the
  bundled Vazirmatn glyphs and is not used by any test yet.
- Not verified: no browser (Chromium cannot start in this sandbox).

## 2026-11-05 — media downloads were being cut off part-way

- Reported as `curl: (18) transfer closed with 145091 bytes remaining to read`
  on `GET /api/v1/telegram/official/channels/{id}/messages/{id}/media`. Not an
  HTTP error: `Content-Length` was announced and the connection closed first.
- Diagnosis, prepared under `.agents/handoffs/media-download-cut-short.md`
  (Discover → Plan → Red → Handoff, then implement on the owner's approval).
  Two mechanisms were reproduced standalone on Go 1.27.3 before any code moved:
  a request context deadline cut a 20-byte body to 2 bytes with `context deadline
  exceeded`, and a 100ms `WriteTimeout` cut the same body to 2 bytes with
  `unexpected EOF` — the exact shape of the report. Clearing the write deadline
  delivered all 20 bytes.
- Fixes: `gateway.media` streams on
  `context.WithCancel(context.WithoutCancel(ctx))` so `RequestTimeout` bounds the
  setup but not the body, clears the write deadline before the first byte the way
  `rpc.writeMediaStream` already does, and logs any transfer that delivered fewer
  bytes than it promised with both counts. `gotdclient.mediaReader` now fails
  instead of returning `io.EOF` when Telegram sends 0 bytes before the size it
  reported. Publish paths keep their bound; the HTTP contract is unchanged
  (`docsgen --check`: 0 created, 0 updated, 0 stale).
- Tests: five added, red against the old code and green after —
  `TestMediaDownloadOutlivesTheRequestTimeout`,
  `TestMediaDownloadOutlivesTheServerWriteTimeout`,
  `TestMediaDownloadReportsATruncatedStream`,
  `TestMediaDownloadReportsAShortBodyThatDidNotFail`,
  `TestDownloadMediaFailsWhenTelegramSendsFewerBytesThanItReported`. One
  assertion was tightened mid-task (it accepted unrelated digits in the log
  line) and recorded in the handoff.
- Verified: `go test ./...` green apart from two pre-existing
  `internal/worker` socket-path failures (`bind: invalid argument`, the
  `$TMPDIR` path exceeds macOS's `sockaddr_un` limit — environmental), plus
  `gofmt`, `go vet`, `go build`, `docsgen --check`, `go test ./internal/apidocs`.
- **Live verification named the real cause, and it was not the deadlines.** The
  owner's rerun produced `truncated after 0 of 145091 bytes`, `0 of 114566`,
  `0 of 138858`, `0 of 184453` and `1572864 of 1756960`. Every figure fits one
  rule: `upload.getFile` is served only in parts whose `limit` is a multiple of
  4 KiB, and `mediaReader.Read` asked for "what is left". 145091, 114566,
  138858, 184453 and the 184096-byte tail of 1756960 are none of them multiples
  of 4096 — five for five, and 184096 is exactly the count `curl` reported as
  remaining. gotd's own downloader always asks for `defaultPartSize` (512 KiB)
  and learns the end from a short chunk; `precise` relaxes an arbitrary offset,
  not an unaligned limit. Fixed: `mediaReader.Read` asks for a limit that is
  always a `chunkAlign` (4 KiB) multiple and never more than `mediaPart`, and
  drops the bytes a part carries past the slice. The `downloadServer` test
  double now refuses an unaligned limit (`LIMIT_INVALID`), which is what made it
  visible; `TestDownloadMediaServesAByteRange`'s "only asks for the bytes it
  needs" assertion is replaced by "never asks for more than one part", since
  Telegram will not serve a part below 4 KiB. Red: five tests `LIMIT_INVALID`;
  green after. `gofmt`/`go vet`/`go build`/`docsgen --check` clean.
- Review named three further truncation producers in the gotd reconnect
  lifecycle (per-part `apiClient` during a reconnect, watchdog generation
  cancel, one file reference refresh per stream) that are now logged rather than
  fixed — see D65 and the handoff.
- **Owner's live test: the problem is completely solved.** Rebuilt and reran the
  originally failing download; it completes with no truncation. This is now
  live-verified, not just tested. Uncommitted at the owner's request.
- Graph: refreshed with `--code-only` (matches HEAD); the semantic pass over 183
  non-code files could not run for want of an LLM API key.
- 2026-11-05: the message timeline (`/channels/:id/messages`) names the route
  handle `hiddenNavSection`, and the shell slides `BottomNav` down
  (`translate-y`, `opacity`, 300ms, `motion-reduce` off) instead of unmounting
  it, with `inert`/`aria-hidden` while away; the full-bleed padding that clears
  the bar is dropped for that route and animates back on other pages.
- 2026-11-05: Telegram-to-other-connection media publishing fixed (D66). Reported
  as one bug — the publish dialog showed `دریافت عکس ناموفق بود` and the publish
  returned `publish_partial_failure` / "The source attachment could not be read" —
  but the two had unrelated causes. The dialog drew
  `MediaAttachmentCard status="ready" url=""`, which the card renders in its
  failure branch, so a fetch that was never attempted was shown as one that
  failed; the WordPress path fetched and the Telegram path did not. The publish
  read the source attachment through `buildSend`'s `worker` parameter, which
  `serveTelegram` resolves from the URL path key — the **destination** connection
  the caller chose. The red tests reproduced the production error verbatim with
  `official` as the source and `cat` as the destination. Fixed by carrying the
  source worker in `sourceMessage` (it was already resolved in
  `resolvePublishSource` and discarded) and reading through it on both routes;
  `publishWorkerFor`, which returned a nil `Worker` for an unknown key, is gone.
  New `publish_source_media_unavailable` / `publish_media_upload_failed` codes
  separate the two stages; `sendFailureOf` classifies a bare `*rpc.Error` and a
  `rpc.Err*` sentinel the same way. Frontend: `lib/media-blob-cache.ts` (one
  shared download and one refcounted object URL per attachment, never caching a
  failure), `components/publish/source-attachment-media.tsx` (loading / picture /
  gone / failed with `تلاش مجدد` and `حذف پیوست`, attachment stays attached),
  `lib/publish-errors.ts` (codes → Persian, the backend's English never shown).
  14 gateway tests red → green; web suites 283 green. Not live-verified: no
  daemon configuration, Telegram credentials or `cat` endpoint in this checkout.

2026-11-05 — the publishing dialog gained a third managed field: **links**,
beside the hashtags and the mentions. Requested as "extract the links of the
message with their anchor text and their link, in a list I can edit, delete and
add to; one I add goes to the end of the message".

The design decision worth keeping: a link is **not** lifted out of the body the
way a hashtag is. A hashtag is a standalone token, so `parse` removes it and
`compose` appends the chips at the end. A link's anchor text is a word of a
sentence — "read our report" depends on "report" staying where it is — so
`ParsedContent.links` reports the links while their text stays in `main`. Only a
link the user adds is appended, on its own line, so it can never merge into the
text or the URL before it.

`LinkItem { id, anchorText, url }` is the model; `locateLinks(text, links)` is
the one function that says where each anchor text sits, matching links in listed
order so two links sharing an anchor text are never confused. `addLink`,
`editLink` and `deleteLink` rewrite the body through it — renaming a link
rewrites its own span, deleting takes the anchor text with it, and editing the
target leaves the text alone. `setTelegramText` reconciles the list with the
body: a link whose anchor text is gone goes with it, and a bare URL the text
gained becomes a link of its own, so the list never shows fewer links than the
message carries. Rows commit on blur, not per keystroke, so the body is never
rewritten under a half-typed word.

Outgoing: `composeTelegramOutgoing` writes the link spans from the list and
every other source of them stands down. A link whose anchor text is the URL is
Telegram's `url`; one drawn on other words is `text_url` carrying `url`. **No
backend change was needed** — `rpc.Entity` already carries `url` and
`internal/gotdclient/inputEntity` already maps `text_url` to
`tg.MessageEntityTextURL`, so the target survives the whole way to Telegram.

VERIFIED: `npm test` green — 306 tests across the five runners (content 26,
media 19, panel 109, publish 103 incl. 12 new link tests, administrators 49);
`npm run typecheck` clean. No Go change, so no Go run was needed. NOT verified:
the interface in a browser (the preview tool still cannot start the panel) and
the links arriving on Telegram from a live send.

2026-11-05 — follow-up: the links carry into the WordPress article as well.

The list moved off the Telegram draft onto `PublishDraftState.links`: one draft,
one list, and the post and the article are two renderings of the same message.
Both bodies keep the anchor text, both are rewritten by `addLink` (appended at
the end of each), `editLink` and `deleteLink`, and `reconcileLinks` now drops a
link only when **neither** body shows its words — erasing a URL from the post
must not take it out of the article.

`composeWordPressContent` is what turns the body into the request's
`post.content`: it wraps each located anchor in `<a href="…">` and leaves
everything else byte-for-byte as the user wrote it. Only the link's own two
values are escaped (`escapeAttribute`/`escapeText`), so a target or a label
cannot close the tag it is written into and markup the user typed themselves is
never reinterpreted. The wire name is unchanged (`post.content`), so no API docs
changed; the value now matches what WordPress's content field has always
expected.

VERIFIED: `npm test` 311 green (content 26, media 19, panel 109, publish 108
including the new article-link tests, administrators 49); `npm run typecheck`
clean. NOT verified: in a browser, and a live WordPress publish with links.

## 2026-11-06 — v0.0.3: background automation, webhooks and AI publishing

- Added the durable automation subsystem. One shared ingestion path normalizes
  new channel messages into `automation_events` (identity derived from type,
  network, channel and message, so a replay is the same event and two accounts
  on one network are one event) and fans out to a SQLite job queue.
- `automation_jobs` claims work in a transaction with a lease, retries with
  bounded backoff that honours a provider's own delay, and preserves per-target
  chronological order. A job that failed for good is recorded and does not block
  the ones behind it.
- Webhooks deliver a CloudEvents envelope with media as metadata plus a
  URL — never bytes — to an SSRF-restricted transport, with four authentication
  modes and Standard-Webhooks-compatible HMAC. Every request and response is
  stored, redacted and truncated, and a retry extends the same delivery.
- One workflow per managed channel publishes to Telegram and WordPress through
  the extracted v0.0.2 publisher. AI polishing is optional, off by default, and
  blocks publication on failure unless the workflow opted into fallback.
  Images are excluded from the AI by default and still reach the destination.
- Loop prevention records every publication this installation makes and
  suppresses it on the way back in.
- A workflow publishes under the authority of the account that created it,
  re-read at every execution. The operator token is not an account, so a
  workflow created through it cannot be switched on.
- Fixed `internal/docsgen`'s permission extraction: it scanned
  `internal/gateway` for permission constants that live in
  `internal/channelstore`, so `facts.json`'s `permissions` had been `null` and
  no permission was documented at all.
- Fixed a permission drift in the panel: the desktop sidebar iterated the raw
  `navItems` and so ignored access, while the bottom nav filtered correctly.
- Added three global permissions: `automation.view`, `webhooks.manage`,
  `workflows.manage`.
- **Verified:** `gofmt -l .`, `go vet ./...`, `go test ./... -count=1`,
  `go build ./...`, `go run ./cmd/docsgen --check`, `go test ./internal/apidocs`,
  `cd web && npm run typecheck`, `cd web/apps/web && npm test` (426 passing).
  **Not verified:** no live Telegram, WordPress, AI provider or webhook
  receiver; no browser session. `internal/worker`'s socket tests fail on this
  machine because the Unix socket path exceeds `sun_path`; the package is
  untouched by this release.

## 2026-11-06 — v0.0.3 integration: the UI was unreachable and the listener was silent

- **Why the automation UI was invisible.** Two independent causes, both confirmed:
  the embedded panel (`internal/panel/files`, folded into the binary at build
  time) had been built before the automation UI existed — `go build` embeds that
  directory and never rebuilds the frontend — and the v0.0.3 source was
  uncommitted in one worktree, so `main` and every CI-built image
  (`ghcr.io/mirzawho/telesync`) carried none of it. Rebuilt with
  `node web/scripts/build-panel.mjs`; the served bundle now contains nine
  automation routes.
- **The MTProto listener is wired.** `internal/profile/profile.go:180`'s no-op
  `UpdateHandler` is now a seam filled by gotd's `updates.Manager`. A worker
  normalizes one bounded observation per new channel message and sends it over a
  private `automation.sock` to the daemon, which persists it and fans out to the
  queue. Media crosses as metadata only.
  **Ordering:** gotd advances pts/qts/seq only after the handler returns, and
  the handler returns only after the daemon has committed the event, so the
  stored counter can never run ahead of the stored event. A crash between the
  two replays the message, which deduplication turns into a no-op.
- Fixed in `internal/gateway/automation.go`: the webhook test-send needed only
  `automation.view` though it dispatches a real signed request; a delivery retry
  never re-checked the caller could see the webhook; `validAuthHeader` accepted
  `Webhook-Anything` rather than refusing the whole `webhook-` prefix.
- Fixed: `ListWebhooks`/`ListWorkflows` ignored the visibility restriction and
  so listed other accounts' rows and counted them in `total`; `ListWebhooks`
  never loaded `source_channel_ids`.
- Fixed: a malformed `whsec_` secret was sealed happily and only failed at the
  first delivery. It is now refused where it is typed.
- Fixed: `serveLocal`'s default answered 405 to an unknown sub-path instead of
  404, so a mistyped address read as a wrong method.
- **Found by a real browser, missed by every test:** the status screen read the
  response envelope as the record, so a live subsystem rendered as "اتوماسیون
  غیرفعال است" with zero workers. `statusRecord` unwraps it; pinned by a test.
- Verified in a real authenticated browser against a running daemon built from
  this worktree: the sidebar entry `اتوماسیون`, the overview, the webhook list
  and its create form at `/automation/webhooks/new`, the workflow list, and the
  mobile overflow (`بیشتر`, 44px rows, anchored above the pill, active on nested
  routes).
- **Verified:** `gofmt -l .`, `go vet ./...`, `go test ./... -count=1`,
  `go build ./cmd/telesync`, `go run ./cmd/docsgen --check`,
  `go test ./internal/apidocs`, `npm run typecheck`, `npm test` (477 passing).
  **Not verified:** nothing was exercised against a live Telegram account,
  WordPress site, AI provider or webhook receiver; no credentials exist in this
  checkout. `internal/worker`'s two socket tests still fail because the temp
  path (112 bytes) exceeds macOS's `sun_path` (104) — pre-existing,
  environmental, and `internal/worker` is unchanged by this release.

## 2026-11-07 — the automation overview is the management screen

The overview at `/automation` was a status strip and two doors: queue counters,
a five-row preview per collection behind "همه …" buttons, and a recent-failures
list. The two real tables lived on screens of their own. It is now one screen —
header with a single Add button, a fit-content tab list beside a search field,
and the open collection's full paginated table — and it reads the open
collection only.

- Removed: `وضعیت صف` (all five counters), `شکست‌های اخیر`, both preview lists,
  and both "همه وب‌هوک‌ها" / "همه ورک‌فلوها" doors. The loader no longer calls
  `GET /local/automation/status` at all; the queue, its API and its workers are
  untouched and still run. `readStatus`/`statusRecord`/`StatusCount` stay in the
  vocabulary because their own tests read them, but nothing on this page uses
  them.
- Added: a `clientAction` for the row intents (webhook toggle/test/delete,
  workflow toggle/delete) that answers by redirecting back to the view the row
  was on, so the table is re-read from the server rather than flipped in place.
  A refused workflow switch is shown on its own row and keeps the stored state.
- Tab, query and page are three separate facts in the address bar, and each tab
  remembers its own — switching collections cannot carry a query over. A typed
  search is sent after 300 ms and starts at the first page. Only the open
  collection is fetched, so no stale rows of the other one can show under its
  heading.
- `WebhooksTable` and `WorkflowsTable` are reused as they are; the editor
  screens and the standalone list routes are unchanged.

**Verified** in a real browser against the dev server with a stub gateway, at
1440×900 and 390×844: title/subtitle on the physical right and the one Add
button on the left; the tab list is 174 px wide (fit-content, `w-fit shrink-0`)
and shares one row with the search at both sizes; `?tab=workflows` swaps the
Add button to `افزودن ورک‌فلو` → `/automation/workflows/new` and the placeholder
to `جستجو در ورک‌فلوها...`; typing `خبر` on the workflows tab went out as
`/local/automation/workflows?page=1&per_page=20&q=…` and never touched the
webhooks endpoint; `صفحه بعد` landed on `?page=2` with `صفحه ۲ از ۲ · ۲۳ رکورد`
and the way on disabled; no `/local/automation/status` request in the whole
session; no horizontal document scroll on the phone, the table scrolls inside
its own container with the actions column pinned, and the bottom navigation
does not cover the pagination.

**Verified:** `npm run typecheck`, `npm run build`, `npm test` (575 passing
across the eight suites).
**Not verified:** nothing ran against a live daemon — the browser pass used a
stub gateway, so no row action, delivery or run was exercised against real
data. The panel bundle under `internal/panel/files` was not rebuilt
(`node web/scripts/build-panel.mjs`), so a binary built today still serves the
old overview until it is.

## 2026-11-08 — the forms are pages, and `isCreation` was not defined

Two things: the dialog-based create/edit of webhooks and workflows became
dedicated full-page forms, and a white-screen crash in the shipped bundle was
found and fixed.

**The crash.** `isCreation is not defined` in the browser, with a build that
finished green. The route module exported `isCreation`/`validID`, and Vite's
per-route split put the client-loader and the client-action in their own chunks
while the exported helper landed in neither — so the chunk referenced it as a
free variable. It builds, it typechecks, it passes every test, and it throws on
first navigation. **Fixed** by keeping those helpers module-private (the tests
never imported them). A scanner now walks every emitted chunk for an identifier
that is neither declared nor imported, and the sweep over every function the app
declares comes back clean.

**The forms.** `/automation/webhooks/new`, `/automation/webhooks/:id/edit`,
`/automation/workflows/new`, `/automation/workflows/:id/edit` — one form
component per collection, one shared shell (`AutomationFormLayout`,
`AutomationFormActions`). The old bare addresses redirect, so a bookmark lands
where it always meant to; an id that was never a record is reported, not turned
into an editor. `webhook-dialog.tsx`, `automation-webhooks.tsx`,
`automation-workflows.tsx` and `automation-workflow-editor.tsx` are gone.

**The polish.** Advanced settings (the webhook's timeout and retry) sit in a
Base UI accordion under the shadcn `Accordion`/`AccordionItem`/`AccordionTrigger`
/`AccordionContent` names, shut until opened and kept mounted so a collapse costs
nothing typed into it. Source selection is connection first, channel second: the
list is the chosen connection's own channels, read off the managed row's
`client_key`, so it is a filter over the record and not a new field. A saved
channel from another connection is preserved rather than trimmed; a deliberate
connection change drops what it cannot reach. Both forms are `max-w-4xl`, and
Cancel then Save in the DOM puts Save at the outermost physical left in RTL.

**Verified** in a real browser at 1440×900 and 390×844: Save at x=144 and Cancel
at x=212 on both forms (identical), the accordion open and shut with `12345`
still in the timeout field after two toggles, the `custom` connection offering
only `کانال فناوری`, and the switch to `official` clearing it with Save going
disabled again. No horizontal overflow on the phone.

**Verified:** `npx tsc --noEmit`, `npm test` (573 across eight suites),
`npm run build`.
**Not verified:** against a live daemon — the browser pass ran against a stub
gateway, so no write reached real data. The workflow form takes no accordion
because it has no advanced-only settings: source, destinations, the AI stage and
the status are all essential and stay on the page.

## 2026-11-08 — `publish_forbidden`: the background publisher had no account to run as

A workflow run published nothing and reported
`publish_forbidden` — "This deployment cannot resolve the account a background
publication runs under."

That sentence is `publishing.actorFor`'s `s.Actors == nil` branch. A background
publication is recorded against the account it runs under — the idempotency
record names one, so a retry with the same key cannot post twice — and the
account's permissions are read again at execution time, so a withdrawn grant
stops the next publication. `ActorResolver` is what does that reading.

`cmd/telesync/runtime.go` built its `publishing.Service` without `Actors`. The
interactive route never showed it, because that path passes its own actor and
does not need the resolver; only the background engine calls `actorFor`. Every
workflow publication was therefore refused before anything was sent.

- Fixed: `newBackgroundPublisher` now sets `Actors: store`, the same
  `channelstore.Store` the rest of the pipeline reads. Extracted as a function
  of its own precisely because the field is load-bearing and was dropped once.
- Pinned by `cmd/telesync/runtime_test.go`: it fails without the field ("the
  background publisher cannot resolve the account it publishes under") and
  passes with it — checked both ways.

**Verified:** `gofmt -l`, `go vet ./...`, `go build ./...`, `go test ./...`
(28 packages green). `internal/worker`'s two socket tests still fail on the
pre-existing macOS `sun_path` limit — unchanged by this fix.
**Not verified:** against a live Telegram account or a real WordPress site; no
credentials in this checkout.

## 2026-11-08 — AI polishing reported success and returned the source unchanged

A workflow whose operator asked for a friendlier, longer, more detailed edit
consumed 580 input and 26 output tokens, reported `AI: Successful`, published,
and the run showed the polished text identical to the original.

**Root cause: prompt composition, not the provider and not the plumbing.** Every
stage after the model was traced and is correct — the prompt is persisted, the
worker reads it (`engine_test.go` asserts `Prompt == "polish it"`), it is sent
in the system turn, `DecodeOutput` has no fallback to the original, `result.Text`
is what is published, and `polished_content` is stored and read back distinctly
(`TestPolishedContentIsPublishedAndTheSourceIsUnchanged` already pins all of
that).

What was wrong is the system prompt. `DefaultPrompt` said
"Never invent facts... **If the source does not contain something, you do not
add it.**" and `customPromptHeader` said "where anything below conflicts with
the rules above, **the rules above win**". Read together, "make it longer and
add detail" is a conflict and loses — so a compliant model returns the source
unchanged and reports a successful polish. 26 output tokens is exactly that:
the source inside the JSON envelope.

- Fixed in `internal/automation/ai/polish.go`: the no-invention rule is now
  about **facts**, and a new rule states that how the facts are said is an
  editing choice the operator directs — "Expanding on what the source already
  says is not inventing a fact; inventing one is." The header now scopes its
  precedence to the SECURITY RULES and OUTPUT FORMAT ("not negotiable, they
  always win") and makes the EDITING RULES "the default, not a ceiling... they
  govern the edit".
- Bounded second attempt in `client.go`: only when the workflow has an operator
  prompt **and** the answer is byte-identical to the source, one extra call with
  a nudge. Identical output is **never** a failure: a message that already reads
  as the operator wants is a legitimate no-op and is published as it stands.

**Verified:** `gofmt -l`, `go vet ./...`, `go build ./...`, `go test ./...`
(28 packages), and the frontend suite plus `tsc` — no frontend change was
needed, the run page already reads `originalContent` and `polishedContent`
correctly. Both the retry tests and the composition tests were checked to fail
without the fix and pass with it.
**Not verified:** against a real provider — no credentials in this checkout, so
the reported case is proven against a mock, not against `openai/gpt-5.4-mini`.
`internal/worker`'s two socket tests still fail on the pre-existing macOS
`sun_path` limit.

## 2026-11-08 — the AI "polish" was our own prompt telling the model to stop

The previous fix did not work, and this time the real provider was called to
find out why. Three calls against `sadgpt.ir` with the deployment's own
credentials and the reported Persian prompt settled it.

**What the model actually returns.** Not the original: the answer differs from
the source in exactly two characters — two ASCII spaces become Persian ZWNJ
(U+200C). `finish_reason: "stop"`, 39 output tokens. The model was doing
Persian orthographic normalisation and nothing else, which reads as "the
original message" because ZWNJ is invisible.

**Why the previous fix had no effect.** Two reasons, both now fixed.

1. The bounded retry compared byte-for-byte, and a normalised answer is never
   byte-identical to the source — so the retry never fired once. `sameEdited`
   now compares after collapsing the invisible joiners and whitespace, which is
   the only thing a rewrite is allowed to move without changing anything.
2. `DefaultPrompt` told the model the job was a light copy-edit. It opened with
   "Your only task is to edit one source message" and led the editing rules with
   "Improve spelling, punctuation, readability, and formatting" — which is
   precisely what the model delivered. The operator's instruction sat behind a
   "supplementary" header at the end of a 2800-character system message.

**Proof that the model can do it.** A minimal prompt with the same source and no
`DefaultPrompt` produced a warm, expanded rewrite (69 → 468 characters). So the
model was capable and ours was suppressing it. Moving the operator's instruction
to the user turn changed nothing; the constraint was the framing.

- `DefaultPrompt` now opens with HOW MUCH TO CHANGE: with operator instructions
  those are the brief and a copy edit does not do the job; without them, the
  edit is a copy edit and the wording stays alone. The copy-edit rule moved out
  of the lead position.
- `customPromptHeader` calls the operator's instructions THE BRIEF and says they
  govern the edit. The security and output rules keep their absolute precedence.
- `finish_reason` is now read: an answer cut off at the output limit is refused
  as `ai_invalid_output`, never taken as a completed edit.
- A workflow with an operator prompt whose answer is still the source after the
  bounded second attempt fails with `ai_unchanged`, so the workflow's own
  fallback policy decides — the run never claims a rewrite that did not happen.
  Unchanged output stays a legitimate success for a workflow with no
  instructions of its own: this rule is not universal.

**Verified against the real provider** (`TELESYNC_AI_LIVE=1`), two independent
calls, both genuinely rewritten and meaning preserved — 64 and 88 output tokens.
`bin/telesync` rebuilt from this source; the daemon needs a restart to pick it up.

**Verified:** `gofmt -l`, `go vet ./...`, `go build ./...`, `go test ./...`
(28 packages), frontend suite (573) and `tsc`. Retry, orthographic-comparison
and truncation tests all checked to fail without their fix.
**Not verified:** a live Workflow run against a real Telegram destination — the
provider was called directly, not through a publication.

## 2026-11-08 — webhooks may reach localhost, on two keys

The webhook engine refused localhost outright: the SSRF rules treat loopback as
"not a public address" and the URL validator required https everywhere. A
receiver on the same machine could not be used. This adds a loopback exception
as an explicit, two-key opt-in and leaves every other address exactly as it was.

`TELESYNC_WEBHOOK_ALLOW_LOCALHOST` (off by default) is the deployment's half; a
webhook's own `allow_localhost` (off by default, new column in migration 16) is
the other. Both, never either. With both on, `http://localhost`, `http://127.0.0.1`
and `http://[::1]` are delivered over plain http.

**The exception is a list of three, not a range.** `isLoopbackHost` compares the
literal host, so `127.1`, `0x7f000001`, `2130706433`, `::ffff:127.0.0.1` and
`127.0.0.2` are refused, as is any name that merely contains "localhost". A
loopback target must resolve to loopback and nothing else, so a DNS rebind
cannot carry a permitted request elsewhere. Redirects are still not followed
and no proxy is consulted. A policy refusal is recorded as `invalid_target`,
non-retryable; a connection that simply fails keeps the ordinary retry policy.

**Two real bugs the tests caught.** An update that named only `name` reset
`allow_localhost` to false, because the update seed did not carry it — now it
does. And `NewClient`'s test options overwrote the production defaults with nil,
so a `webhooks.Config` with no transport or dialler produced a client with
neither: the first real delivery panicked. A nil option is now ignored.

**Verified** with real `httptest` servers and the production client: a permitted
loopback webhook is delivered (POST, bearer token, payload, `202` and `thanks`
recorded), and refused — without contacting the receiver — when either key is
off. The form's switch is in `تنظیمات پیشرفته`, disabled with a reason when the
deployment forbids it, and the form's URL rule now mirrors the server's.

**Verified:** `gofmt -l`, `go vet`, `go build`, `go test` (appconfig,
channelstore, automation/…, gateway, runtime, apidocs), frontend `npm test`
(678) and `tsc`; `go run ./cmd/docsgen --check` after regenerating.
**Not verified:** a delivery to a real receiver outside this machine.
**Unrelated:** `internal/webhooktest/` appeared in the worktree mid-task while
this was being written and did not compile yet. It is not this change and was
left alone; it is now complete and passing (see the next entry).

## 2026-11-08 — `telesync serve-webhook`, a receiver for the delivery engine

The webhook engine had no way to check its own deliveries without pointing them
at somebody else's server. This adds a receiver to the same binary: `telesync
serve-webhook` runs an independent HTTP server with exactly four paths, one per
authentication mode (`/webhook/hmac`, `/webhook/bearer`, `/webhook/header`,
`/webhook/none`), each verifying the credential that mode uses and then
answering with the request it received.

**It reuses the sender's contract rather than reimplementing it.** Verification
is `webhooks.Verify` over the raw bytes that arrived; the secret is decoded by
`webhooks.SigningKey`, so `whsec_<base64>` and a literal passphrase behave as
they do on the sending side; and the custom header name is validated with the
sender's own `validAuthHeaderName`, now exported as `ValidAuthHeaderName` — a
receiver that accepted `Authorization` or a `webhook-` name would be waiting on
a header the sender never sets. Nothing in the delivery path changed.

**The replay window is the receiver's to choose,** because none exists on the
sending side: `Verify` takes the timestamp as given and the Standard Webhooks
scheme does not fix a tolerance. `TimestampTolerance` is five minutes in each
direction; a timestamp outside it is `expired_timestamp`, distinct from a
malformed one. A request whose body was not whole is never authenticated at all
— a signature covers bytes this receiver did not keep.

**Four paths, one handler.** The path picks the mode and the method changes
nothing, so there is no `/webhook/hmac/post` and no way for the verb to decide
how a request is checked. HEAD carries the headers of the reply it would have
had and no body. Everything else is 404. A body over 2 MiB is refused with 413
without being read.

**The echo is deliberately unguarded**, which is the point: headers come back
including the authentication ones, bodies keep their exact bytes (valid JSON is
also parsed; anything not valid UTF-8 is base64 rather than converted). That is
why it binds loopback by default and warns loudly if asked not to, why its
records are `0700`/`0600`, and why the console prints the method, path, verdict
and status and never a credential or a body.

**Verified** end to end against the real sender: `internal/automation/webhooks/
receiver_compat_test.go` runs `Service.TestWebhook` and `Service.Handle` through
the production transport into a running receiver in all four modes (and refuses
a mismatched secret in each), asserting the body the engine signed is the body
the receiver echoed, byte for byte. Run live against `./bin/telesync`: the four
endpoints on 8091, a computed Standard-Webhooks signature accepted and the same
signature refused after the body was changed, bearer and custom-header both
valid and invalid, HEAD, 404, 413, 16 records written under
`temp/webhook-responses` with their absolute paths on the console and no secret
or body in it, and SIGINT exiting 0 after `stopping`.
**Not verified:** a delivery from a live Telegram event (the queue and the
ingest socket are not involved here), and anything beyond loopback.
**Unrelated and pre-existing:** `internal/worker`'s two socket tests fail in
this environment (`bind: invalid argument` at the default macOS temp path
length, and a second-listener assertion with a short one). Nothing in this
change touches that package.

## 2026-11-09 — the loopback exception had three places it could fail to take

Three separate faults, each of which looked like "localhost is still refused":

1. `automation.webhooks.allow_localhost` had no field on `rawWebhooks`, and the
   loader decodes with `DisallowUnknownFields`, so a deployment that set the
   knob where every sibling `automation.webhooks.*` setting lives failed to
   start. The knob is now one value with two homes — the configuration file, and
   `TELESYNC_WEBHOOK_ALLOW_LOCALHOST` overriding it whenever the environment
   says anything. An unrecognised environment value still fails closed rather
   than being ignored.
2. The form's `clientAction` re-checked the URL with `urlErrorOf(draft.url)` —
   one argument, so the per-webhook opt-in defaulted to false and every loopback
   address was refused at the door whatever the switch showed. The check is the
   same one the field runs and must carry the same inputs.
3. The refusal named only the webhook's own switch, which is disabled when the
   deployment forbids the exception — pointing an operator at a control that
   cannot move. The two causes now say which setting can.

`urlErrorOf`'s `allowLocalhost` is now **required**, not defaulted: dropping it
is a type error rather than a silent policy change. That is the fix for the
class, not just the instance.

**Verified:** the real `~/.telesync/config.json` loads and reports
`webhooks.allow_localhost=true`; 580 frontend tests pass; `make panel` and
`bin/telesync` rebuilt. **Not verified:** an end-to-end save through the browser
behind the admin login.

## 2026-11-09 — the webhook payload names the channel, not only its row ids

`data.source` carried three identifiers and nothing a receiver could show. It
now also carries `type`, `title` and `username`, so a feed can be read without
calling back into this installation.

The labels are read through a `ChannelSource` seam — the same shape as the
existing `EventSource`, so the orchestrator wires whichever store holds the
managed channels without that store knowing about webhooks. They are resolved at
delivery time and not snapshotted at ingestion: this is what the channel
messages API reports about the channel, and the request body is already frozen
per delivery.

Labels are labels and never keys: the two id fields are what a receiver matches
on, because a title is renamed and a username is taken away. A channel row that
is gone leaves them empty and the delivery still goes; a lookup that *fails* is
reported, because an incomplete payload is not the same thing as an absent name.

**Verified:** `go test ./...`, docsgen `--check`, `internal/apidocs`, and the
exact JSON keys pinned by test so the contract cannot drift from the struct
tags.

## 2026-11-09 — v0.0.3 release preparation

Prepared and published v0.0.3. Three release-side fixes came out of the review:

- **The AI retry no longer hides a provider failure.** When the second,
  bounded attempt broke (cut off, unparsable, empty answer), the code fell back
  to the first unchanged answer and the run failed with `ai_unchanged` — "the
  model declined" — when the truth was a provider error with its own retry
  decision. The second attempt's own error is now returned. Pinned by
  `TestABrokenSecondAttemptFailsAsTheProviderError`.
- **A live worker socket is no longer stolen.** `worker.Listen` removed any
  existing socket file before binding, so a second worker started on the same
  path took it away from the one already serving. It now dials first: a socket
  that accepts connections is refused as in use; only a dead socket is replaced.
  This also fixes the long-known `internal/worker` test failures, whose test
  harness was hiding the sandbox's `EINVAL` instead of skipping it.
- **CI checks the embedded panel is current.** `go test` never noticed that
  `internal/panel/files` was older than `web/`; a new frontend job rebuilds it
  and fails when a tracked file changes.

Also: the `allow_localhost` API refusal names both the configuration key and the
environment variable, and the README describes v0.0.3.

**Verified:** `gofmt -l`, `go vet ./...`, `go test ./...` (all packages green,
`internal/worker` included with both the default and a short `TMPDIR`),
`go build ./...`, `docsgen --check` (84 pages), `internal/apidocs`, web
typecheck + build, and all eight web suites (26 + 19 + 109 + 108 + 50 + 202 +
18 + 48). **Not verified:** anything against live Telegram, WordPress, an AI
provider or an external webhook receiver; the panel in a browser.

## 2026-11-09 — prepare: `POST /messages` becomes `/messages/copy` (not implemented)

Preparation session only. Handoff
`.agents/handoffs/telegram-messages-copy-route.md` is `AWAITING_APPROVAL` at
baseline `887910f`; no production code was edited. Changes on disk are one new
test file (`internal/gateway/publish_route_test.go`), the path literals in
`publish_test.go` / `publish_media_test.go`, and a refreshed `graphify-out/`.

- **The rename is a correction, not a rebrand.** `publishing.Validate`
  (`publishing/request.go:113`) refuses any request whose `source.local_channel_id`
  or `source.message_id` is not positive, so the route can only ever copy an
  existing message. The name promised a free-text send the body has no way to
  express, and left no room to add one beside it.
- **`publishing/` is untouched and stays live.** `PublishTelegram` has exactly
  two production callers: `gateway/publish.go:131` and
  `publishing/automation.go:32` (the workflow engine, via
  `workflows/publish.go:172`). Nothing in `publishing/` imports the gateway.
- **Idempotency is path-independent, confirmed at the source, not assumed.**
  `requestHash` is `sha256(json.Marshal(Request))` with `IdempotencyKey` marked
  `json:"-"`; the operation key is `clientKey+":"+destination.channel_id`. A
  stored attempt survives the move unchanged.
- **Deleting the route arm does not produce a 404.** `POST /messages` would fall
  to the GET-only gate at `gateway.go:396` and answer `405` with `Allow: GET`.
  The plan places a `404 not_found` arm before that gate naming `/messages/copy`
  — the shape `gateway.go:462-468` already uses for a misspelled resource. The
  brief's option B (405 + `Allow: POST`) is unimplementable: RFC 9110 §15.5.6
  requires `Allow` to list methods the resource supports.
- **Two gaps the brief missed.** `docs/api/examples/README.md:27` names the old
  route and is enforced by `TestIndexCoversEveryRoute` plus
  `TestExamplesAreValidAndIndexed`. And `componentOf`
  (`internal/docsgen/render.go:297`) picks the `publishing` paragraph by
  `HasSuffix(pattern, "/messages")`, which also wrongly gives it to the read
  route `GET .../channels/{channel_id}/messages`; the predicate must become
  `"/messages/copy"`, which fixes both.
- **`publish_media_too_large` is live on this route**, contrary to the brief —
  `publishing/send.go:59-62` and `publishing/errors.go:192-193`. Also confirmed
  there is no `publish_source_missing`; the values are `publish_source_unavailable`
  and `publish_source_forbidden`.
- **Graph was 447 files stale.** `graphify-out/` had been built at `45db19d`,
  missing the entire v0.0.3 automation series. Rebuilt code-only to `887910f`
  (8803 nodes / 36886 edges / 236 communities) and reclustered. A full
  `--update` is blocked in this sandbox for want of an LLM API key, so 212
  doc/paper files keep stale semantic edges.

**Verified:** baseline before any edit — `go test ./...` 30 packages ok,
`docsgen --check` up to date, `gofmt -l .` empty, `go vet ./...` clean. Red
captured afterwards: 29 failing in `internal/gateway` (7 new + 22 retargeted),
every one at `405`/`404`/`200` exactly as recorded in handoff §F. All 14
`TestWordPressPublish*` and all `TestBackgroundPublishing*` green and unedited.
**Not verified:** live Telegram behavior; no handshake against a real client was
performed.

## 2026-11-09 — `POST /messages` is now `/messages/copy`; the old path is gone

Implemented on the user's instruction, after the prepared handoff
(`.agents/handoffs/telegram-messages-copy-route.md`, now `DONE`).

- **The route moved.** `POST /api/v1/telegram/{key}/messages/copy` does exactly
  what `POST /api/v1/telegram/{key}/messages` did. The handler is
  `Server.copyTelegramMessage`; its body is unchanged (permission → decode →
  `Validate` → `Idempotency-Key` → `PublishTelegram` → `Idempotent-Replay`).
- **The old address answers 404 on every method**, naming the copy route —
  the same shape `gateway.go` already uses for a misspelled resource. No alias,
  no redirect, no shim. The arm sits before the GET-only gate: without that,
  `POST /messages` would have answered `405` with `Allow: GET`, claiming GET
  works at a path where GET also 404s.
- **`GET /messages/copy` is `405` with `Allow: POST`** — the route's own method
  rule, as before.
- **`componentOf` was wrong twice.** `HasSuffix(pattern, "/messages")` gave the
  `publishing` paragraph to the read-only listing
  `GET .../channels/{channel_id}/messages` as well as to the publish route, and
  would have given the new `/messages/copy` neither. The predicate is now
  `"/messages/copy"`. Docsgen output confirms both corrections: the copy page
  carries `telegram` + `publishing`, the read page carries `telegram` alone.
- **Idempotency is untouched and proven, not assumed.** `requestHash` is
  `sha256(json.Marshal(Request))` with `IdempotencyKey` as `json:"-"`, and the
  operation key is `clientKey+":"+destination.channel_id`. `TestIdempotencySurvivesRouteRename`
  asserts `Idempotent-Replay: true` and `sendCalls == 1` across the new path.
- Panel path updated in `publish-dialog.tsx` and the bundle rebuilt
  (`channel-messages-main-BLaX3XW9.js` → `channel-messages-main-D_qgOEFd.js`).
  Hand-written docs updated: `docs/api/examples/{api.http,README.md}`,
  `docs/api/manual/components/publishing.md`, `PROJECT_BRIEF.md`,
  `docs/VERIFYING-MEDIA-PUBLISH.md`.

**One test bit back and was right.** `TestLinkedRoutesExist` failed on the first
`publishing.md` wording — `manual/components/publishing.md: /api/v1/telegram/{key}/messages
matches no route` — because the prose named the retired path in a code span,
which that test reads as a claim that a route exists. Reworded to describe the
behaviour instead of the path. The test was not weakened; no route was added to
`table.go` to satisfy it.

**⚠ Concurrent, unrelated work in the same tree.** A voice-message feature
appeared mid-implementation — `publishing/send.go` (`sendKind`, `Duration`,
`Waveform`), `rpc/rpc.go`, `worker/{send,worker}.go`, `tgapi/{send,tgapi}.go`,
`gotdclient/{channel,dialogs,send,updates}.go` and four new `voice_test.go`
files (~236 insertions over 11 files). It is **not** this change and does not
overlap its source files, but it does edit the package this handoff forbade
touching — through no act of this implementation, whose diff there is empty.
Nothing is committed; HEAD is still `887910f`. Separate the two diffs before
committing.

**Verified:** `gofmt -l .`, `go vet ./...`, `go build ./...`, `go test ./...`
(30 packages, with the voice work present), `docsgen --check` (84 pages,
unresolved items still 23), `go test ./internal/apidocs`, `npm run typecheck`,
`make web-test` (48 tests), `make panel`. All 14 `TestWordPressPublish*` and all
`TestBackgroundPublishing*` green and unedited by this change.
**Not verified:** live Telegram — no handshake against a real client; the codes
`publish_destination_unavailable` and `publish_media_too_large` are unchanged by
construction (their producing code is outside this diff) rather than re-proven
by a test.

## 2026-11-09 — Voice messages stop being published as documents

- **Bug.** A real Telegram voice message republished to another channel arrived
  as a generic downloadable file named «پیام صوتی» instead of a playable voice
  message. Bytes crossed intact; only the media semantics were lost.
- **Where it was lost** — a chain, not one point. Source classification was
  already correct (`gotdclient.documentType` reads `DocumentAttributeAudio.Voice`
  and returns `"voice"`). It died in `publishing/buildSend`, which set
  `kind := "document"` for anything that was not a photo and named the outgoing
  attachment from `Label` (hence «پیام صوتی» as a *filename*). And the
  destination had no way to hear about it either way: `gotdclient/send.go` built
  `inputMediaUploadedDocument` with one attribute, `documentAttributeFilename`,
  and never wrote `documentAttributeAudio` at all.
- **Fix.** `Duration` + `Waveform` added to `tgapi.Media`, `rpc.Media`,
  `tgapi.SendMedia`, `rpc.SendMedia`, and `SendMediaAudio`/`SendMediaVoice`
  kinds. New `gotdclient.MediaDuration`/`MediaWaveform` read the source
  attribute and are wired through `normalizeMessage`, the `updates.go` DTO and
  `worker.messageDTO`. New `publishing.sendKind` maps the *source* type
  (photo/voice/audio pass through; everything else stays `document`, unchanged).
  New `gotdclient.sendMediaInput` writes
  `documentAttributeAudio{voice, duration, waveform}` for voice and audio with
  `ForceFile` **false**, and gives a recording a filename attribute only when
  the sender actually named it. Music stays audio, uploads stay documents,
  photos stay photos; video/sticker/gif shaping untouched; nothing re-encoded;
  no schema change.
- **TDD.** Tests written first. Red captured in `internal/automation/publishing`:
  `kind = "document", want voice` across seven cases (manual, workflow,
  cross-connection, no-downgrade, media-kind table). The `gotdclient`/`worker`
  contract tests could not compile at red time because `Duration`/`Waveform` did
  not exist yet — recorded as such rather than implied to have been behavioural.
- **Verified.** `gofmt -l internal/ cmd/` empty, `go vet ./...` clean,
  `go build ./...` ok, `go test ./...` all packages ok,
  `docsgen --check` up to date, `go test ./internal/apidocs` ok, `web`
  typecheck + build ok. The outgoing MTProto request is decoded from a fake
  MTProto server (`tgtest`) and its `Voice`/`Duration`/`Waveform`/`ForceFile`
  asserted — not a filename check.
- **Not verified.** Live Telegram: no MTProto credentials here, so nothing was
  sent to a real channel and the play button was never seen. `cat` shares the
  one `gotdclient.SendMessage` path with the official profile and is sent the
  same attribute; whether a backend honours it is a destination property. A
  refusal fails with `publish_unsupported` and is never retried as a document.
- **Docs.** `docs/api/manual/components/telegram.md` gains `duration` and
  `waveform` (base64 in JSON) and a note that `type` comes from the source
  attributes alone. Mirrored via `go run ./cmd/docsgen`.
- **Record.** `.agents/handoffs/telegram-voice-message-publishing.md` (DONE).
- **Coordination.** A peer session moved the publish route to
  `POST /messages/copy` in this same tree while this ran; untouched here. The
  new `internal/gateway/publish_voice_test.go` resolves the live publish path at
  run time so it does not depend on which address wins.

## 2026-11-09 — v0.0.4 direct asynchronous sending

`POST /api/v1/telegram/{key}/channels/{channel_id}/messages/send` sends a
message a caller composed and one file they uploaded, with **no source message**
behind it. It is accepted and delivered in the background: the answer is
`202 Accepted` with an operation id and a `Location`, and
`GET .../messages/send/{operation_id}` reports the outcome. Nothing about the
copy route changed.

**What was added.** `internal/staging` (durable attachment staging: streamed,
hashed, 0700/0600, server-owned names, crash reconcile),
`internal/channelstore/send_operations.go` (migration 17, `message_send_operations`),
`internal/sending` (the asynchronous pipeline: accept, execute, status, cleanup),
`internal/automation/publishing/direct.go` (the shared outgoing sender),
`internal/gateway/send.go` (the two routes). Migration 18 rebuilds
`automation_jobs` so one queue carries a direct send beside webhook deliveries
and workflow runs; the automation-event reference is now a trigger that applies
to the automation kinds only.

**Voice is a voice message.** `gotdclient.sendInputMedia` gives each kind its
own MTProto construction. A recording goes out as a document whose
`documentAttributeAudio` carries `voice=true`, `duration` and `waveform`, and
**no filename attribute** — a name is what turns a recording into a file a
client offers to download. Music stays `audio` with its name; a photo is a
photo; a video carries `documentAttributeVideo`; a document keeps the sender's
file name. A kind that cannot be represented is refused, never downgraded.

**`ForceFile` corrected mid-task.** The first version set `ForceFile: true` for
voice and audio; that is backwards, and the effect is the downloadable-document
bug this work exists to prevent. gotd's `telegram/message` settles it:
`File(file)` is the only helper that sets `ForceFile(true)` and its comment says
"plain file, **not media**", while `Voice(file)` never touches it and adds no
filename attribute. The construction now matches that reference shape and is
pinned against `message.DefaultVoiceMIME` and the encoded flag bits.

**Duplicate sends.** One MTProto `random_id` is issued per operation, written
before the first attempt and reused by every retry. Idempotency is scoped to the
account exactly as `publish_operations` scopes it, and the request fingerprint
covers the destination, text, entities, options, media kind and the **digest of
the attachment's bytes** — never its file name. A failure nobody confirmed is
`unknown`, terminal, and never retried.

**Verified:** `gofmt -l .`, `go vet ./...`, `go test ./... -count=1` (all
packages), `go build -o ./bin/telesync ./cmd/telesync`, `go run ./cmd/docsgen
--check`, `go test ./internal/apidocs`. 106 new tests across `internal/staging`
(13), `internal/sending` (26), `internal/channelstore` (15), `internal/gateway`
(25), `internal/automation/publishing` (12), `internal/gotdclient` (7),
`internal/appconfig` (7) and `cmd/telesync` (1).

**Not verified:** anything against live Telegram or the `cat` backend — this
checkout has no credentials and none may be invented. Live delivery, a real
flood wait, a real restart mid-send and the panel in a browser are unexercised.
The source-based publisher's own voice handling landed with the merge above and
is not part of this entry.

## 2026-11-11 — Prepare v0.0.4 channel message deletion API

- Created `.agents/handoffs/v0.0.4-channel-message-delete.md` with verified
  gateway, permission, worker RPC, gotd and docs-generator seams and an ordered
  implementation plan. Status is `AWAITING_APPROVAL`; this follows the
  repository's prepare/implement handoff workflow.
- Added `internal/gateway/delete_message_test.go` first. The focused run
  `go test ./internal/gateway -run '^TestDeleteTelegramMessage' -count=1`
  failed on the expected missing DELETE route (405), method Allow header,
  validation and delete authorization; its missing-auth check passed (401).
  This is a genuine Red. No production behavior or API docs changed.
- Graphify's existing graph was behind HEAD, so it was refreshed for discovery.
  This Graphify install has no `graph_stats` CLI or exposed MCP tool; node/edge
  counts were read directly from graph JSON as a fallback. No live Telegram/Cat
  deletion was attempted.

## 2026-11-11 — Prepare asynchronous Telegram message edit API

- Created `.agents/handoffs/v0.0.4-telegram-message-edit.md` at baseline
  `d07e319`, with the verified direct-send, staging, queue, persistence, RPC,
  gotd and API-doc paths; the handoff is `AWAITING_APPROVAL`.
- Added `internal/gateway/message_edit_test.go` before production code. The
  focused command
  `go test ./internal/gateway -run '^TestMessageEditPUTIsAcceptedAsynchronously$' -count=1`
  compiles and fails as expected: the current router returns `405` instead of
  accepting the new PUT with `202`. No source behavior or API docs changed.
- Graph stats: 11,333 nodes, 45,611 edges and 41 communities. The installed
  Graphify MCP tool is not exposed and its CLI has no stats subcommand; stats
  were computed directly from the saved graph, with targeted CLI query/explain
  used for discovery. No live Telegram/Cat operation was made.
- Open implementation decisions recorded in the handoff: the app-level,
  channel-scoped edit grant and verified native media-removal support.

## 2026-11-11 — Implement asynchronous Telegram message replacement

- Added `PUT /api/v1/telegram/{key}/channels/{channel_id}/messages/{message_id}`
  for complete asynchronous replacement and read-only status polling at
  `/edit/{operation_id}`. JSON and multipart bodies share direct-send
  validation/staging; each edit has a distinct durable record and queue kind,
  idempotency fingerprint, target ordering, restart recovery and retention.
- The worker rechecks the account's current channel `ActionUpdate`, applies
  Telegram author/admin preflight on the selected connection, calls native
  `messages.editMessage`, and reads back the original ID before recording
  success. There is no send/delete fallback. Ambiguous mutations become
  `unknown`; server media/group refusal and unverified media removal are
  explicit failures. Shared staging cleanup retains attachments held by both
  sends and edits.
- API docs, examples, probes and the implementation handoff were updated using
  `go run ./cmd/docsgen`. Product status matrix now records Telegram message
  replacement as implemented; decision D68 captures the full-replacement and
  permission boundaries.
- Verified: `go test ./...`, `go build ./...`, `go vet ./...`,
  `go run ./cmd/docsgen --check`, `go test ./internal/apidocs`, and
  `git diff --check` pass. `gofmt -l` is empty for feature-owned Go packages
  and changed files. Repository-wide `gofmt -l .` reports an unrelated file in
  the nested `.claude/worktrees/full-message-replacement-api-b6e9bd` checkout;
  it was left untouched.
- Not verified: live Telegram account rights, edit windows, or backend support
  for media removal. The concurrent, separately approved message-delete task
  remains in progress and was preserved; no live Telegram operation occurred.

## 2026-11-11 — Prepare channel message management UI

- Added `.agents/handoffs/v0.0.4-channel-message-management-ui.md` for the
  frontend send/edit/delete integration. It remains `AWAITING_APPROVAL`; the
  user must explicitly name it before implementation.
- Added a viewer composer-permission SSR test. `cd web/apps/web && node
  scripts/test-panel.mjs` compiled and ran: 109 passed; the new expected
  composer assertion failed (genuine Red). No production UI code or remote
  Telegram/Cat action was performed.
- Verified the active route maps local managed-channel ID to channel detail's
  Telegram ID and `client_key`; history still uses local ID. The edit API has
  no keep-existing-media mode, so caption-only media edits need an explicit
  backend retention extension before UI exposure.
- Graphify query reported 11,333 nodes; `graphify stats` is unsupported and
  graph/HEAD currentness remains unverified. Existing uncommitted work was
  preserved.

## 2026-11-11 — Prepare native channel creation and explorer UX

- Added `.agents/handoffs/v0.0.4-native-channel-creation-availability-explorer.md`
  separately from message send/edit/delete. Status is `AWAITING_APPROVAL`; no
  approval was inferred.
- Added gateway route-contract tests for create and static username availability,
  plus an explorer toolbar SSR assertion. No production code was changed.
- Frontend panel tests compiled; 109 passed and 2 failed. The new menu assertion
  is a genuine Red against the current Plus button. The composer assertion
  belongs to the separately pending message-management task.
- First gateway test attempt hit a transient concurrent-edit compile error and
  then a test-package mismatch. After fixing only the new test package, targeted
  gateway tests compile and fail on the expected missing routes (create returns
  405; availability is parsed as a dynamic channel reference).
- Graphify returned relevant gateway/worker/channelstore/explorer nodes, but its
  stats command is unavailable and graph freshness against HEAD is unverified.
- No remote Telegram/Cat request was made.

## 2026-11-11 — Implement Channel Explorer server multi-select

- Implemented `.agents/handoffs/v0.0.4-channel-server-multiselect.md` after the
  user approved that handoff by name. The selector uses configured Telegram
  connection keys, sits in the same RTL row immediately right of scrolling
  category chips, supports searchable multi-selection, and stores repeated
  `server` query params. No query means all servers.
- Channel matching combines server key, category and search filters. Channel
  listing follows all paginated `/local/channels` results rather than the former
  500-row cap. Query updates preserve unrelated parameters and channel links;
  an excluded selected channel is hidden and navigates back to the explorer.
- Added focused filter, selection/URL and toolbar markup tests.
- Verified: `npm run typecheck`, focused `node scripts/test-panel.mjs`
  (150/150), full `npm test` (all suites passed, including 151 panel assertions),
  and `npm run build` in `web/apps/web`.
- Not visually verified at 1440×900 or 390×844; no browser session was
  available. No backend changes, live Telegram action, commit, or deployment.

## 2026-11-11 — Implement channel information dialog profile (DONE)

- Implemented the approved `.agents/handoffs/v0.0.4-channel-information-dialog-profile.md`.
  The existing dialog now has a muted profile header, authenticated managed-row
  avatar/fallback, real title/count/verified and scam/fake status, and responsive
  RTL action tiles. View uses the local managed-channel route only with actual
  `permissions.read`; copy uses the remote Telegram ID with toast feedback.
- Reused the existing category-edit and delete flows in More. Description and
  real metadata/permissions are grouped under a collapsed details Accordion.
  Detail results are matched by exact client key + remote ID and stale requests
  remain canceled/ignored.
- No public URL/domain or safe server display value is in the detail response;
  these were omitted, not inferred. No backend/API or unrelated explorer,
  message, or publishing behavior was changed.
- Verified: full frontend `npm test` passes 626 tests, forced frontend typecheck,
  production build, and `git diff --check`. No browser viewport or live channel
  verification was performed. Work remains uncommitted with concurrent changes
  in the shared tree.

## 2026-11-11 — Preserve Telegram permissions for newly created channels

- Root cause: the gateway discarded the `rpc.ChannelInfo` Telegram permissions
  when registering a created channel (`PermissionsKnown: false`) and omitted
  permissions when rebuilding the idempotent replay response. The shared
  normalizer already resolved `Creator` separately from `admin_rights`.
- Fixed persistence and replay; added regression coverage for all four booleans
  in the create response, stored record, replay, and local detail. Added gotd
  regression coverage for a broadcast channel with `Creator=true` and no
  `admin_rights` constructor.
- Verified: focused tests, `go test ./... -count=1`, `go vet ./...`, `go build
  ./...`, executable build to the approved temporary location, changed-file
  gofmt, and `git diff --check`. Repository-wide gofmt reports only the existing
  nested checkout file noted in the handoff. Frontend was unchanged; its current
  create flow revalidates and routes using the selected client key.
- No live MTProto/database verification. The actual connection key, Telegram
  account ID, and whether that account owns channel 98 remain unknown. Handoff
  `.agents/handoffs/v0.0.4-telegram-channel-permission-resolution.md` is DONE.

## 2026-11-11 — Prepare live Local Channel Detail permissions

- Added exact local-detail regressions for a row whose permission snapshot is
  unknown, same remote id on two fake connections, correct remote-ID routing,
  no SQLite mutation, and an unavailable selected worker.
- Focused test command fails on assertions against current production behavior:
  live booleans are ignored, the worker is not called, and a simulated worker
  outage still returns 200 with all-false permissions.
- No production code changed. Handoff
  `.agents/handoffs/v0.0.4-live-local-channel-permissions.md` awaits explicit
  approval. Live executable/database/connection identity remains unverified.

## 2026-11-11 — Implement live Local Channel Detail permissions

- After explicit approval, Local Channel Detail now performs an authorized,
  bounded `Worker.Channel` call using the local row's exact client key and
  remote Telegram ID; successful permissions replace only the response fields.
  Worker errors are classified and returned; no SQLite writes were introduced.
- Hardened the current-rights resolver so a failed `channels.getChannels` call
  cannot be converted into success using reconstructed dialog metadata. The
  legacy fallback remains for non-detail operations.
- Added/updated regressions for unknown snapshot, selected connection and remote
  ID, no DB/timestamp mutation, successive permission changes/revocation,
  unavailable worker, and incomplete resolver data. Focused gateway/gotdclient/
  tgapi tests, vet, docsgen check, apidocs tests, separate executable build, and
  diff checks pass.
- Read-only runtime check confirmed SQLite local row 2 maps to `cat`/remote 98
  with unknown all-false stored permissions. The endpoint returned 401 without
  credentials; the running process is the old `bin/telesync` (PID 53744). No
  restart, live rights verification, channel/message mutation, commit, or deploy.

## 2026-11-11 — Prepare Channel Explorer destination identity fix

- Traced the exact warning: local detail loader correctly reads
  `data.channel.permissions`, but expects `data.client_key`; the backend
  currently returns only `data.channel`. Its empty-key fallback makes pane
  `identityValid` false, suppressing independent actions and displaying the
  destination warning even when the API supplies all four true permissions.
- Added and ran a focused gateway API regression for local row 2 mapping to key
  `cat` / remote ID 98. It fails because `data.client_key` is absent, not due to
  test infrastructure.
- No production/frontend code changed. Handoff
  `.agents/handoffs/v0.0.4-channel-explorer-destination-key.md` awaits explicit
  approval. Active frontend/browser verification remains unavailable.

## 2026-11-11 — Implement Channel Explorer destination identity

- Confirmed exact failure: local detail's nested channel carried correct remote
  ID and permissions, but omitted sibling `data.client_key`; the route defaulted
  it to empty, so pane `identityValid` was false and all message controls were
  suppressed. Permission extraction was already correct.
- Added authorized row `client_key` to the local detail envelope without
  changing the canonical channel object. The pane now reports missing
  destination separately from a confirmed Send denial. Added API and route/UI
  regressions for local 2 → `cat` / remote 98, all true capabilities, composer
  availability, no warning, no load-time message calls, and missing destination.
- Verified gateway tests, 157 panel tests, frontend typecheck/build, `go vet`,
  docsgen/check, apidocs tests, separate executable build, formatting, and diff
  checks. Handoff
  `.agents/handoffs/v0.0.4-channel-explorer-destination-key.md` is DONE.
- Live display is not updated: PID 58331 serves embedded
  `channel-messages-main-DF75S9b3.js` with the old warning, while source build
  produced `channel-messages-main-C886CuXI.js`. API returned 401 without auth;
  direct deep link returned 404. No embedded asset replacement, restart, or
  deployment was done.

## 2026-11-12 — v0.0.4 release preparation

Prepared and tagged v0.0.4. The release surface is `make version v0.0.4`
(`web/apps/web/package.json` now holds `0.0.4`), the README describes the
Channel Explorer and asynchronous send/edit, and the tag is on the release
commit.

- **Two panel assertions were red at HEAD, and the tests were right.** Commit
  `5dad14c` ("before submitting version 4") landed an *older* copy of
  `message-item.tsx` and `channel-messages-pane.tsx` in the same tree as the
  *newer* `chat-layout.test.tsx`. The approved handoff
  `.agents/handoffs/v0.0.4-floating-message-composer-layout.md` (DONE
  2026-11-11) specified `absolute bottom-1 right-1` for the in-bubble action
  menu and a `bg-background/80 backdrop-blur-xl` floating footer; the landed
  components had `absolute -bottom-4 -right-8` and no translucent/blur layer.
  A history search found the approved classes in no commit or branch, so the
  handoff text is the only record of them and the implementation is restored
  to it. No test was edited.
- **Nothing else needed a release-side fix.** The `gofmt -l` hit is
  `.claude/worktrees/full-message-replacement-api-b6e9bd/internal/rpc/rpc.go`
  — an untracked nested checkout (`git ls-files .claude/worktrees` is empty),
  not a tracked file, and the same known skip v0.0.3 recorded.

**Verified:** `gofmt -l` (nested checkout only), `go vet ./...`, `go test ./...
-count=1` (all 30 packages ok), `go build ./cmd/telesync`, docsgen `--check`
(88 unchanged, 0 stale), `npm run typecheck`, `npm run build`, and all eight
web suites (26 + 19 + 164 + 108 + 50 + 202 + 18 + 48). **Not verified:**
anything against live Telegram, WordPress, an AI provider or an external
webhook receiver; the panel in a browser.

## 2026-11-14 — Media-only publishing and native stickers

- Implemented live-source media-only publication safeguards: unknown media and
  zero-byte transfers fail before send; supported captionless media with
  unknown cached size does not require `attachment_id`.
- Added native sticker classification and metadata propagation, including WebP,
  TGS, WebM, emoji, animation/video, mask and mask coordinates. Outgoing MTProto
  uploads use native sticker attributes and destination-compatible empty set
  identity; missing native result confirmation maps to an unknown outcome.
- Focused publishing, worker/RPC, apidocs, production build, docsgen check, and
  frontend media tests passed where recorded. Full Go suite/vet and latest gotd
  tests are blocked by unrelated in-progress account changes; frontend typecheck
  is blocked by account-login UI errors. No authorized live Cat check occurred.
  Details and remaining blockers are in the approved handoff.

## 2026-11-14 — Shared automation claims preserve account ownership

- Kept the queue as a shared claimant pool while requiring each claimed job's
  owner/account pair to match a connected account. Claims preserve per-account
  target ordering and skip ownerless, paused, and disconnected predecessors;
  legacy jobs remain quarantined.
- Added cross-account Runner coverage proving dispatch selection follows each
  job's durable account owner, plus claim, retry, recovery, and
  disconnect/resume regressions. Webhook retries now pass the delivery's owner
  through reopen/fallback enqueue and refuse unbound deliveries.
- Verified `go test ./internal/automation/queue ./internal/channelstore
  ./internal/automation/publishing ./internal/automation/webhooks -count=1`,
  targeted `gofmt`, and `git diff --check`. Production daemon Runner wiring and
  full-suite verification remain outside this slice; no live Telegram/Cat run.

## 2026-11-14 — Personal-account dashboard and My Accounts UI

- Replaced the dashboard's global server-health display with statuses from the
  authenticated user's personal account list; retained categories, channels,
  WordPress, and administrator metrics. Empty-state CTA routes to the existing
  accounts page (`/admin/accounts` under the panel basename).
- Polished My Accounts' compact empty state, identity cards, status-aware action
  policy, separate logout/removal confirmations, and RTL physical-left add
  button.
- Verified `node scripts/test-responsive.mjs` (55/55) and formatting. The
  account suite currently cannot bundle because the concurrent login-wizard
  edit no longer exports `MethodStep` and `WizardStepRail`; `npm run typecheck`
  reports wizard prop/export mismatches. No wizard code was changed. The
  backend endpoint's owner-safety and actual-status behavior remains an
  integration dependency, not verified by these frontend tests.

## 2026-11-14 — Gotd account-auth session slice

- `accountauth.Service.Start` now starts the first phone-code/QR operation
  before returning; the phone-code attempt reports `waiting_for_code` only
  after the server accepts the request. Per-attempt auth adapters are cached
  across HTTP requests, then closed on authorization or terminal cleanup.
- Added the concrete `gotdclient.NewAccountAuthFactory` and account-bound
  `AccountAuth` adapter using gotd v0.162.0. `sessionstore.AccountBox` stores
  the session encrypted and keeps the phone-code hash in a separate encrypted
  `.login` sidecar. The success path closes/flushes the temporary client before
  calling `CompletePending`, which is where the lead-owned adapter persists the
  sealed session for startup Runner discovery.
- Verified focused accountauth/sessionstore tests, gotd account-auth fake-server
  tests, accountauth/sessionstore race tests, gotdclient package build, focused
  vet, gofmt, and diff checks. Full repository and full gotdclient-suite success
  are not claimed; the wider gotdclient run includes an unrelated sticker
  readback failure. No live Telegram/Cat test was performed.
- Graphify has no installed `stats` command or available MCP `graph_stats`
  resource, and the existing graph lacks the new account-auth files. Preserved
  graph artifacts; relied on focused source/test verification for this slice.
- Lead wiring remains: pass the factory as `accountauth.Config.MTProto`, provide
  `newAccountSessionHandoff(...)` as `Accounts`, and after a code/password/QR
  operation returns `StateAuthorized`, resolve a trusted `supervisor.AccountRef`
  for `attempt.AccountID` and call `Supervisor.Add`. No `cmd/**` or `gateway/**`
  files were edited in this slice.

## 2026-11-14 — Personal-account login-start JSON contract

- **Red:** new HTTP route regressions sent both the exact phone-number payload
  and a browser-like request; each reproduced the reported `400` claiming the
  body did not contain exactly one JSON object. The browser sends
  `phone_number`, while the strict request type only recognized `phone`, so the
  field/type decode error was being mislabeled as a trailing JSON value.
- Updated the login request to recognize `phone_number`. The shared bounded
  decoder now accepts surrounding whitespace, refuses empty/malformed,
  non-object, extra/trailing JSON and invalid/unknown fields, and classifies
  oversized bodies separately without echoing request data. The gateway derives
  Telegram/custom network type from the selected enabled server and accepts an
  optional legacy type only when it matches.
- Focused login route and category/JSON decoder regressions pass, including
  browser headers, missing fields, official/custom selection, matching and
  mismatched legacy network types, no dispatch on invalid bodies, and method
  errors. `go test ./internal/apidocs -count=1`, docsgen `--check`, `go vet
  ./...`, `go build ./...`, and `git diff --check` pass.
- `go test ./... -count=1` remains red in broad gateway account-ownership and
  legacy fixture tests plus the gotd sticker readback test; focused login tests
  pass. Generated docs include the request schema/manual contract; docsgen still
  reports 24 unresolved entries, including the login route's probe/auth
  inference. Its broad generated probe-fact changes were retained because the
  worktree contains concurrent v0.0.5 API/probe changes.
- No frontend changes, database reset, live daemon restart, browser check,
  credential logging, or real login challenge was performed. No authorized test
  phone was supplied; no commit or push was made.

## 2026-11-14 — Account-scoped message operations frontend slice

- Message send/edit/delete/status requests now address the explicit
  `/telegram/accounts/{account_id}/...` routes and reject non-account values,
  rather than treating a server key as an authenticated identity. Channel
  Explorer write calls pass the local channel record's `account_id`; the server
  key remains available for presentation/reaction behavior.
- Red evidence: the focused message API assertions failed against the previous
  server-key paths. Green: the direct bundled `channel-message-api.test.ts`
  suite passes 4/4, and `git diff --check` passes for touched files.
- The requested shared `TelegramAccountSelector` is not present in the current
  worktree (only `AccountCombobox` with a different exported API exists); no
  shared selector was modified. No Join dialog/form exists under the allowed
  Explorer components, and its current trigger/route is excluded from this
  slice. Consequently Create/Join account selection and manual publishing
  destination-account selection remain unimplemented pending selector/Join
  ownership coordination. `scripts/test-panel.mjs` was also run: 172/176 pass;
  three API failures were the intended Red before implementation and one
  unrelated account+search+category filter assertion remains failing.
- No full web suite/typecheck, backend contract verification, browser, or live
  Telegram check was run. The existing `graphify-out/graph.json` reports 11,333
  nodes and 0 edges; it was preserved rather than rebuilt in the dirty tree.

## 2026-11-14 — Account-scoped Explorer and publishing frontend follow-up

- Create and Join use explicit connected personal accounts; Create and username
  availability post/read through `/telegram/accounts/{account_id}/...`. Join
  discovery and join no longer require a redundant server key. Account IDs are
  never inferred from server filters.
- Manual publishing loads personal accounts, selects the destination account
  before its channels, uses that account's channels/copy route, and keeps the
  source account identity/media URL independent when the destination changes.
- Send/edit accepted and status DTOs now represent `destination.account_id` and
  `target.account_id`, retaining optional server metadata as `server_key`.
  Focused API tests assert decoded nested identity. Delete-result identity
  typing remains pending Agent B's exact response nesting.
- The Explorer no-account gate now distinguishes zero accounts from accounts
  that are offline; cached rows remain rendered for the latter. Create/Join are
  unavailable without a connected account. Account-specific discovery errors
  cover disconnected, reconnecting, auth-required, unavailable-channel and
  denied cases; no global server status was added.
- `node scripts/test-publish.mjs`: 109/109 pass. `node scripts/test-panel.mjs`:
  178/182 pass; four failures are existing stale channel-message fixtures and
  footer assertions, outside this ownership. `npm run typecheck` remains blocked
  by unrelated automation accountID fixture/type mismatches. `git diff --check`
  passes. No browser or live Telegram verification was performed.

## 2026-11-14 — Created-channel account filter navigation correction

- Explorer navigation after successful Create now writes the created account ID
  with `writeAccountSelection`, rather than reusing `server_key` as an account
  filter. Existing query parameters are preserved and the dialog's `create`
  flag is removed; the legacy create URL compatibility route was not changed.
- Added a focused assertion for the exact account query value and absence of a
  newly introduced server query. Panel runner includes that test; four unrelated
  pre-existing channel/footer/detail failures remain. Typecheck and
  `git diff --check` pass.

## 2026-11-24 — Replace Markdown API docs with OpenAPI and Scalar

- User approved `.agents/handoffs/scalar-openapi-docs.md`. Added an embedded
  OpenAPI 3.1 YAML contract (97 operations) with Scalar served from the Go
  gateway at `/docs`; the spec is public at `/docs/openapi.yaml`. Relative
  spec/server URLs support `/admin` mounts without hardcoding origin or prefix.
  Some operation-specific data shapes remain generic and are called out in the
  spec; full field-level contract fidelity remains outstanding.
- Added public route, YAML/reference, security, and auth-isolation tests. The
  protected Telegram health route still returns 401 without credentials.
- Fixed the blank Scalar page reported after initial rollout: the current
  standalone bundle initializes from `<script id="api-reference" data-url="…">`;
  the former custom-element markup never mounted the app. Pinned the standalone
  bundle to `@scalar/api-reference@1.83.0` and added a focused markup regression
  assertion. Focused Scalar/OpenAPI tests and `go build ./cmd/telesync` pass.
- Removed Goldmark Markdown rendering/navigation, `cmd/docsgen`,
  `internal/docsgen`, `internal/apidocs`, `internal/docsite`, `docs/api`,
  `api.docs_dir`, and the docsgen Make/CI checks. Updated current README,
  configuration, architecture, developer guidance, and API documentation
  references. `go mod tidy` removed Goldmark and marked YAML test parsing direct.
- Passed focused OpenAPI/Scalar tests, appconfig/CLI/runtime tests,
  `go vet ./...`, `go build ./...`, and `git diff --check`. Full `go test ./...`
  fails in unrelated gateway authorization/automation/channel/send/publish
  cases and gotd media tests; baseline is not conclusively established. Global
  `gofmt -l .` reports six unchanged files; changed Go files are formatted.

## 2026-11-25 — Admin channel-message destination resolution preparation

- Verified the local detail response returns the canonical
  `data.channel` (whose `id` is the Telegram ID string) and outer
  `data.client_key`, but omits outer `data.account_id`. The Admin Panel needs
  that opaque account ID for the `/telegram/accounts/{account_id}/...`
  send/edit/delete routes; with it absent, `identityValid` is false and the
  pane reports destination information unavailable.
- Added an assertion in
  `internal/gateway/local_channels_test.go` for the mapped row account/client
  identity. Focused test fails as expected because account ID is empty. This is
  a preparation-only change; no production code was edited.
- Handoff `.agents/handoffs/fix-admin-channel-message-destination.md` awaits
  explicit approval. Existing unrelated worktree changes were preserved.
- Graphify graph was present but stale/incomplete (11,333 nodes, zero edges);
  CLI has no `graph_stats` command. Frontend suite, typecheck, build, full Go
  tests, and live Telegram integration were not run.

## 2026-11-25 — Admin channel-message destination resolution implementation

- Added `account_id` to the local channel detail envelope from the same
  authorized managed-channel row as `client_key`; `channel.id` remains the
  Telegram ID string. Added `LocalChannelDetailData`; the panel requires
  account/client identities and treats their absence as an invalid response.
- Documented the additive response contract in `docs/openapi.yaml`. Added
  gateway assertions for identity, permissions and large IDs; frontend tests
  cover nested identity mapping, missing account identity, and exact large-ID
  path preservation.
- Passed panel tests (185), publish tests (111), content tests (26),
  `npm run typecheck`, `npm run build`, `go test ./docs`, and scoped
  `git diff --check`. Full web tests stop at two unrelated administrator
  resource-picker assertions.
- Gateway handler/OpenAPI tests, `go vet`, and `go build` are blocked by
  existing signature/duplicate errors in `internal/gateway/wordpress.go` and
  an unused import in `internal/gateway/users.go`; unrelated dirty files were
  preserved. Full Go tests additionally report unrelated channelstore and gotd
  failures.
- Tests were mocked; no live Telegram send/edit/delete/publish was performed.
  Handoff remains VERIFYING pending gateway compilation and handler/API
  contract tests.
  No live reverse-proxy or browser verification was performed.

## 2026-11-25 — Legacy key-based Telegram API removal preparation

- Repository/source discovery found the public key route entry at
  `internal/gateway/gateway.go`: it resolves the caller and server key into an
  account, then invokes the same dispatcher used by explicit account routes.
  The account route already performs owner-scoped lookup and account-keyed worker
  selection. The server inventory `/api/v1/telegram` is separate and remains.
- Added `TestLegacyKeyedTelegramRoutesAreNotRegistered` to
  `internal/gateway/accounts_authz_test.go`. Focused run fails as intended:
  `/official/channels`, `/official/profile`, and
  `/official/channels/5001/messages` each returned 200 instead of 404.
- No production/API/frontend code changed. Handoff
  `.agents/handoffs/remove-legacy-keyed-telegram-api.md` is
  `AWAITING_APPROVAL`; implementation must wait for explicit approval naming it.
- `server_key`/`client_key` remain internal backend configuration, account
  metadata, persistence, worker identity, and routing concepts. Channelstore
  quarantine/adoption and `ResolveLegacy` preserve historical data and were not
  classified as public resolution.
- Remaining discovery risk: frontend custom-emoji URLs still use the legacy
  key, while current explicit-account dispatch does not accept custom emoji.
  Resolve before migrating/removing that consumer; do not infer a new contract.
- Graphify graph is stale/incomplete (11,333 nodes, zero edges); `graph_stats`
  is unavailable. A targeted query was broad/truncated. Existing working-tree
  changes were preserved. No broad Go or frontend test suite was run.

## 2026-11-25 — Legacy key-based Telegram API implementation preflight blocked

- User explicitly approved
  `.agents/handoffs/remove-legacy-keyed-telegram-api.md`.
- Re-ran its Red command. It could not compile the gateway test package:
  `internal/gateway/wordpress.go` has duplicate `getWordPressSite` /
  `listWordPressSites` declarations and call signatures inconsistent with
  existing call sites; `internal/gateway/users.go` has an unused
  `encoding/json` import.
- These are unrelated pre-existing dirty-tree changes. They were not modified;
  no production implementation began. Handoff status is `BLOCKED`, not Red.
- Resume after the current gateway compile errors are resolved or in an isolated
  buildable worktree.

## 2026-11-26 — Prepare admin-panel shared application state

- Verified React Router 8 client loaders/actions, React 19, the shared
  `apiRequest` client, and no existing global query/state library. Route loaders
  still independently fetch accounts, servers, channel/local-channel lists,
  WordPress sites, admins and categories.
- The current dirty-tree `session.ts` already caches `/auth/me` by token and
  session generation; preserve it and integrate it rather than replacing it.
- Added keyed resource-store behavior tests and registered them in
  `scripts/test-panel.mjs`. The focused command exits 1 at the expected missing
  `@/lib/app-state` module. The exact proposed `createResourceStore` contract is
  recorded in the handoff. Existing tests did not run because bundling stopped.
- No production code was changed. Handoff
  `.agents/handoffs/admin-panel-shared-state.md` is `AWAITING_APPROVAL`.
- Graphify reported 11,333 nodes and 0 edges; `graph_stats`/CLI stats are
  unavailable, so source findings were verified directly. Extensive existing
  worktree edits were preserved.

## 2026-11-26 — Prepare CLI database backup, restore, and clear commands

- Confirmed the SQLite file is `<runtime.data_dir>/channels.db`, WAL-backed, and
  owned by the daemon under `runtime.data_dir/daemon.lock`. The user clarified
  that delete should clear database rows while preserving the file/schema.
- Added eight real-database CLI tests for backup, restore safety, clear behavior,
  daemon-lock refusal, schema retention, and help. `go test ./internal/cli
  -run TestDatabase -count=1` compiles and fails on the
  missing `database` command as expected. No production code changed.
- Handoff `.agents/handoffs/database-cli-backup-restore-clear.md` is
  `AWAITING_APPROVAL`; explicit approval naming it is required before
  implementation. `gofmt` and scoped `git diff --check` pass.
- Refreshed Graphify code extraction in the current dirty worktree (12,408 nodes,
  57,031 links); `graph_stats` is unavailable and changed docs were not
  semantically re-extracted. The refresh generated `graphify-out/` working-tree
  changes; pre-existing changes were preserved.

## 2026-11-26 — Implement Telegram account/login API redesign

- Routed persistent accounts through `/api/v1/telegram/accounts` and temporary
  login attempts through `/api/v1/telegram/login-attempts`; old
  `/api/v1/me/telegram-accounts...` paths now return 404. Cancellation uses
  DELETE on the attempt resource. Added typed request/response DTOs and tests for
  creation, status, code, password, authorization `account_id`, cancellation,
  ownership, non-disclosure, and distinct disconnect/logout/delete semantics.
- Updated frontend route helpers and wire types; completion fetches exactly the
  account named by `attempt.account_id`. Account/login OpenAPI schemas, tags,
  operation IDs, descriptions, and explicit status responses were added. Rebuilt
  and embedded the panel (153 files).
- Passed targeted gateway lifecycle/ownership/account-channel tests, focused
  Telegram OpenAPI and Scalar tests, all web tests, web typecheck, `go vet ./...`,
  `go build ./...`, and `git diff --check`.
- Full `go test ./... -count=1` remains red on numerous unrelated dirty-tree
  gateway authorization, automation, channel, publish/send cases and a gotd
  sticker readback failure. Full `go test ./docs` remains red on the separate
  local-channel route assertions; focused Telegram OpenAPI tests pass. `gofmt
  -l .` lists unrelated existing files only. Wider failures are not proven
  baseline. No live Telegram/browser checks, commit, or push.
- Handoff `.agents/handoffs/redesign-telegram-account-login-apis.md` is
  `VERIFYING`; implementation scope is complete while broad regression checks
  remain blocked by those unrelated failures. Existing working-tree edits were
  preserved.

## 2026-11-26 — Prepare asynchronous Telegram send routing repair

- Added account-only registry, readiness, unauthorized, final-attempt,
  restart/RandomID, same-user cross-account idempotency, concurrent acceptance,
  and log-correlation regressions. Source confirms execution validates the
  durable owner but resolves `ActorFor(userID)` without carrying the operation's
  `AccountID`; runtime's publishing registry only resolves account IDs.
- RED: the account-only route test returns `worker_unavailable`; worker
  `Channel` errors collapse to `publish_destination_unavailable`; unauthorized
  stays retrying; an exhausted attempt leaves the send operation retrying; the
  same key on two accounts reuses one operation; supervisor liveness logs omit
  account ID; send execution emits no operation/account/attempt correlation line.
- Passing focused checks: concurrent same-key acceptance under `-race`,
  existing same-account idempotency, existing cross-user key isolation, and
  restart/RandomID when the account-bound actor seam is supplied. No live
  Telegram send was made. `git diff --check` passes.
- Graphify `stats` is unavailable; graph queries were locator-only and noisy.
  Source and assertions are the evidence. Existing dirty changes were
  preserved, notably the overlapping WordPress resolver edit and migration 24.
- Handoff `.agents/handoffs/repair-async-telegram-send-routing.md` is
  `AWAITING_APPROVAL`; no production code was changed.

## 2026-11-26 — Async send repair approval preflight

- User approved `.agents/handoffs/repair-async-telegram-send-routing.md`;
  approval is recorded in its frontmatter. Re-ran the §F Red commands; the
  recorded routing, readiness/auth, terminal-state, idempotency, and logging
  failures reproduce.
- Paused before production edits because required changes overlap existing
  uncommitted WordPress owner-scoping changes in `resolve.go` and administrator
  ownership migration 24 in `migrate.go`. Per the handoff and implementation
  workflow, requested direction before mixing changes. No existing changes were
  altered.

## 2026-11-26 — Implement CLI database backup, restore, and clear

- User approved `.agents/handoffs/database-cli-backup-restore-clear.md`.
  Implemented `telesync database backup <destination>`,
  `restore <backup> --yes`, and `delete --yes`, with `--config`, usage errors,
  help, daemon-lock refusal, and configured `runtime.data_dir/channels.db`
  resolution.
- Added SQLite-aware `VACUUM INTO` backups (including committed WAL state),
  private 0600/no-overwrite output, staged restore validation/migration and
  atomic replacement with stale sidecar handling, plus transactional clearing
  that preserves `schema_version` and external files. Documented the commands
  in README and `docs/RUNTIME.md`.
- PASS: focused database CLI tests; full `internal/cli` and
  `internal/channelstore` package suites; `go vet ./...`, `go build ./...`,
  changed-file gofmt, and `git diff --check`.
- `go test ./...` remains red in dirty-tree cmd/telesync direct-send, docs
  local-channel contract, webhook account-field, gateway authorization/routes/
  automation/channels/send/publish/stats, and gotd sticker readback tests.
  These failures are outside this change and not proven baseline. Repository
  `gofmt -l .` lists six unrelated existing files.
- Handoff is `VERIFYING` rather than `DONE` because the full suite is not green.
  Existing worktree edits and Graphify-generated files were preserved; no
  commit/push or live DB operation was performed.

## 2026-11-26 — Implement asynchronous Telegram send repair

- Implemented account-bound execution using the operation's persisted
  `AccountID`; the destination resolver still verifies account ownership and
  uses the account-only worker registry. Corrected direct-send test fixtures to
  supply the persisted queue owner instead of bypassing the owner contract.
- Preflight now keeps `not_connected`/unavailable/timeout retryable as
  `worker_unavailable`, while `needs_auth` remains actionable and terminal.
  Send-stage `not_connected` is retryable; unknown outcomes remain terminal.
  A failed final queue attempt also marks its send operation failed.
- Added migration 25 to scope send idempotency by `(user_id, account_id, key)`.
  NULL-account legacy rows retain their own per-user key scope and are not
  reused by account-bound sends. Persisted `RandomID` is unchanged on restart
  and retry.
- Send logs now carry opaque operation/account/attempt correlation; account
  supervisor liveness failures include the account ID.
- PASS: sending and publishing package tests; account-scoped idempotency and
  supervisor correlation regressions; daemon wiring and gateway direct-send
  owner fixture tests; concurrent acceptance under `-race`; `go vet ./...`,
  `go build ./...`, scoped `gofmt`, and `git diff --check`.
- NOT PASS: final `go test ./... -count=1` has failures in docs, webhook/account
  scope, channelstore webhook-update, gateway routing/authz/automation/
  publishing, and gotd sticker readback. The broader worktree is extensively
  modified; these failures are not proven baseline or all unrelated. The
  repository-wide formatting check reports six other dirty files; task files
  are formatted.
- No live Telegram send, authorization/readiness check, or supplied supervisor
  log attribution was performed. Handoff
  `.agents/handoffs/repair-async-telegram-send-routing.md` remains VERIFYING.

## 2026-11-26 — Implement canonical automation account scope

- Added account IDs to gateway webhook/workflow request and response DTOs.
  Webhook creation now requires a caller-owned account; PATCH omission preserves
  the binding, while explicit changes require an owned account and matching
  source registrations. Workflow account claims are checked against the source
  registration, whose account remains authoritative.
- Webhook storage tests cover explicit account moves, omitted-field
  preservation, cross-owner refusal, and legacy unbound preservation. Existing
  automation integration fixtures now submit account IDs and use an
  account-owning principal for ordinary writes.
- Added event source `account_id` to webhook payloads without replacing the
  local managed-channel ID, configured client key, or Telegram peer ID. Both
  forms require explicit source-account selection; Telegram workflow
  destinations remain independently scoped. OpenAPI documents request,
  response, and webhook event source fields.
- PASS: focused gateway/store/payload/OpenAPI tests; channelstore, events,
  workflows, and webhooks package tests; both form suites (46/46); full web
  tests; web typecheck; `go vet ./...`; `go build ./...`; `git diff --check`.
- NOT PASS: `go test ./... -count=1` fails in docs, gateway, and gotdclient in
  the heavily modified worktree. Failures include local-channel OpenAPI route
  assertions, broad gateway permission/ownership/route tests and webhook
  queued-owner mismatches, plus gotd sticker destination readback; they are not
  proven baseline. `go test ./docs ./internal/gateway -run
  'OpenAPI|ScalarDocs'` fails the separate local-channel route assertions; the
  focused automation OpenAPI contract passes. `gofmt -l .` lists six unrelated
  files; changed Go files are formatted.
- Graphify stats remains unavailable and the saved graph is locator-only. No
  live Telegram, receiver, browser session, commit, or deployment verification
  was performed. Handoff
  `.agents/handoffs/canonical-automation-account-scope.md` remains VERIFYING.

## 2026-11-26 — Prepare account-derived automation server choice

- Confirmed both workflow and webhook source forms render the shared
  `SourceServerField`, gate channel selection on a separate server key, and
  their route loaders fetch `/api/v1/telegram` for that field. `TelegramAccount`
  already carries `server_key`; owned source rows carry `account_id` and
  `client_key`, and both forms already have account-scoped source helpers.
- Added six behavior-first tests to the already-dirty form test files:
  remove the server selector, enable each channel picker from the selected
  account, and avoid the two unnecessary server-list reads. No production,
  route, API, OpenAPI, or embedded-panel code was changed.
- RED: `node scripts/test-automation.mjs` from `web/apps/web` compiles and runs
  210 tests; 204 pass and exactly the six new tests fail. Failures show the
  present server fields, server-gated channel pickers, and loader reads.
- The repository graph is stale for the modified form/test hashes; `graphify
  stats` is unsupported and no `graph_stats` tool is available. A fresh
  targeted AST graph (324 nodes, 652 edges) was built in temp, showing both
  forms call `SourceServerField` and `channelsForAccount`; dirty
  `graphify-out/` was not overwritten.
- No authenticated browser session was used. Handoff
  `.agents/handoffs/remove-automation-telegram-server-picker.md` is
  AWAITING_APPROVAL; no implementation approval has been granted.

## 2026-11-26 — Prepare admin stats operational telemetry

- Graphify query located the supervisor, gateway telemetry helper, health
  contract, and related tests, but the saved graph returned locator-only results
  for call-context queries. `graphify stats` is unsupported; graph freshness
  against `HEAD` is unverified. Source inspection verified the current call
  paths and contracts.
- Confirmed the existing dashboard route is collection counts only, the gateway
  owns SQLite, workers report health over private RPC, the account health helper
  is request-driven, and gotd transition callbacks currently write formatted
  logs rather than durable records.
- The user chose anonymous fleet-level telemetry under existing `servers.view`.
  Proposed defaults are 30-second health sampling and 90-day retention. Latency
  is the daemon-to-worker health RPC round trip; missing evidence is unknown,
  not downtime. Raw errors and account/server identifiers must not appear in
  telemetry responses.
- Added channelstore schema/persistence, gateway permission/range/empty-data,
  OpenAPI, and frontend route/navigation Red tests. Focused runs compile/run and
  fail on missing behavior: no sample table; API 404 instead of expected 403,
  400, or 200; OpenAPI path absent; frontend 19/21 pass with the two new
  route/navigation assertions failing. Scoped `gofmt` and `git diff --check`
  pass.
- No production source, migration, OpenAPI YAML, or embedded bundle changed.
  The existing heavily dirty worktree and user-owned untracked docs/OpenAPI
  files were preserved. Full regression checks were not run.
- Handoff `.agents/handoffs/admin-stats-operational-telemetry.md` is
  `AWAITING_APPROVAL`; approval is `not_requested`.

## 2026-11-26 — Prepare Telegram Channel History Copy

- Graphify `stats` is unsupported. Targeted Graphify queries located the
  history, account-route, publishing, RPC-message, and album areas but were
  broad/truncated; the saved graph report was built at `887910fd`, not current
  `HEAD` `053a0279`. The already-dirty graph output was not rebuilt. Relevant
  source and test seams were read directly.
- Verified existing history is cursor-based; the account-scoped single-message
  copy is synchronous; publishing already resolves a source through its exact
  account and supports media/native albums; durable sends are single-item
  operations. There is no channel-range copy operation or implementation.
- Wrote the proposed route, acceptance criteria, risks, and ordered
  implementation plan in `.agents/handoffs/telegram-channel-history-copy.md`.
  Added only test files for inclusive ranges/snapshot bounds, durable schema,
  gateway method/permission behavior, and protected OpenAPI operations.
- Focused store/gateway/docs tests ran and failed assertions on missing tables,
  route behavior, and paths. The range test package failed compilation only
  because its exact `Range` API is not implemented; §F records the required
  types/signatures as allowed by the preparation workflow. No environment
  failures were observed.
- No production source, migration, OpenAPI YAML, frontend, or embedded asset was
  edited by this task. Existing user changes—including dirty gateway/runtime/
  migration files and untracked `docs/openapi.yaml`/Graphify outputs—were
  preserved. No broad tests or live Telegram behavior were run. Handoff
  `telegram-channel-history-copy.md` is `AWAITING_APPROVAL`,
  `approval: not_requested`. Scoped gofmt, diff, and whitespace checks are clean.

## 2026-11-26 — Implement admin stats operational telemetry

- User approval for `.agents/handoffs/admin-stats-operational-telemetry.md` was
  verified. Added migration 26 and SQLite sample record/query/prune APIs, a
  daemon-owned 30-second health collector with safe fixed error categories,
  fleet aggregation with unknown gaps, runtime lifecycle wiring, and the
  `servers.view`-protected anonymous telemetry route plus OpenAPI contract.
- Added the RTL `/admin/stats` route and shared desktop/mobile nav entry,
  permission-filtered by `access.servers`. The page supports five ranges,
  force-refresh, responsive metric/chart/incident/error panels, and explicit
  loading, empty, unknown, forbidden, and error states. A forbidden view omits
  the range and refresh controls.
- Focused channelstore/telemetry/runtime/daemon tests, gateway telemetry tests,
  the telemetry OpenAPI contract test, stats UI tests (6/6), navigation/route
  tests (21/21), panel tests (204/204), `go vet ./...`, `go build ./...`, web
  production build, scoped formatting, and `git diff --check` pass.
- Full `go test ./... -count=1` is red in docs (separate channel-copy and
  canonical local-channel contract expectations), gateway (authorization,
  route, and dirty fixture failures), and gotdclient (sticker readback). Full
  `npm test --workspace web` stops at automation: six unrelated dirty-tree
  source-server-picker tests fail (206/212 pass in that suite). Typecheck reports
  two unrelated `WorkflowDraft.sourceChannels` test errors. Global gofmt lists
  six files outside this task. These failures are not proven baseline; the
  broader OpenAPI/docs command is red although telemetry's contract test passes.
- Graphify `graph_stats` is unavailable and `graphify stats` is unsupported.
  Saved graph counts are 12,408 nodes, 57,031 links, 32 communities; freshness
  and call edges remain unverified. `web/scripts/build-panel.mjs` mirrors files
  over the embed tree and removes outputs absent from the new build. Since the
  dirty embedded assets are user-owned and there is no additive staging path,
  the embed was deliberately skipped; the daemon's current bundle does not yet
  include the stats page. No browser, live daemon, or Telegram verification was
  done. Handoff is `VERIFYING` pending a safe embed integration and green
  broader regression validation.

## 2026-11-26 — Implement durable Telegram channel-history copy

- Implemented migration 27 and durable owner/account/channel-bound copy
  operations and items, including persisted source payloads, stable Telegram
  random IDs, retry timing, per-message outcomes, and source/destination ID
  mappings. The service snapshots the source high-water ID at acceptance,
  discovers and persists selected history, and sends in ascending order with
  native ordered albums where available. Uncertain delivery remains terminal
  `unknown`; no automatic resend is made.
- Added exact-account worker resolution and shared durable-queue handling, with
  the copy service exposed only when automation or direct-send configuration
  starts a queue runner. Added authenticated account-scoped create/status/
  pause/resume/cancel routes with owner, local-channel visibility,
  `content.publish`, and Telegram destination-send checks. The existing
  single-message copy endpoint is unchanged.
- Added the Channel Explorer range-copy dialog and API client, offset-bearing
  RFC3339 date inputs, string-safe Telegram channel IDs, idempotent acceptance,
  long-running status polling, per-item mappings, and controls. Added OpenAPI
  paths/schemas and a strict discriminated-range marshaler/test.
- Focused channelcopy/channelstore, gateway, runtime/cmd, OpenAPI contract, and
  panel tests pass; `node scripts/test-panel.mjs` reports 207/207. `go vet
  ./...`, `go build ./...`, `git diff --check`, and scoped Prettier checks pass.
- Full `go test ./... -count=1` fails in docs canonical-local-channel contract
  assertions, numerous current-worktree gateway authz/route fixtures, and
  gotdclient sticker readback. Full `npm test --workspace web` stops in the
  automation suite with 206/212 passing and six source-server-picker failures.
  Web typecheck reports two `WorkflowDraft.sourceChannels` test errors. These
  failures are not proven baseline; no feature-focused test failed. Global
  gofmt lists seven files outside this task.
- `npm run build --workspace web` succeeds. This is the frontend production
  build only; it does not run the separate embedded-panel mirror.
- The embedded panel mirror was not run because it could overwrite/remove
  existing dirty user-owned assets. Static inspection finds the copy trigger and
  dialog in the already-dirty embedded channel-messages chunk, but that artifact
  predates the latest frontend production build and is not verified to match
  current source/API code. No browser, live daemon, MTProto handshake, or
  Telegram behavior was verified. Handoff
  `.agents/handoffs/telegram-channel-history-copy.md` is `VERIFYING`.

## 2026-11-26 — Prepare administrator-facing Stats redesign

- The user expanded the earlier anonymous fleet dashboard into a concise
  operator-facing page with a dominant overall status, per-connection status,
  plain-language outages/errors, readable quality, useful history, and a
  separately grantable/revocable `stats.view` permission. This scope requires a
  new handoff; approval of the earlier telemetry handoff does not cover it.
- Verified in source that the current Stats endpoint reads only persisted
  fleet aggregates and requires `servers.view`; `/auth/me`, nav, and permission
  editor have no `stats.view`. `accountRunnerStatus` provides current runtime
  status; the collector inventory deliberately excludes auth-required,
  disabled, removed, quarantined, and other non-runner accounts.
- The persisted latency is elapsed time around daemon-to-worker `Health` RPC,
  not Telegram network RTT. No production distribution was checked; quality
  labels and thresholds must not be fabricated. Existing Health/account DTOs
  contain identity and runtime fields that must not be returned wholesale.
- Added Go tests for the permission catalog, deny/grant/revoke, same-token
  authorization refresh, operator bypass, live status without history,
  per-connection history/transitions/errors/privacy, and OpenAPI. Added
  frontend tests for permission editor/navigation, Stats-only loader access,
  healthy and outage summaries, complete versus partial outage, insufficient
  history, and unavailable monitoring. No production files were changed.
- Focused channelstore/gateway/docs tests compiled and failed at expected
  assertions: no `stats.view`, `servers.view` still grants Stats, no live
  per-connection response, and old OpenAPI description. Responsive tests
  compiled and report 7/7 missing UX/permission behaviors; navigation and
  permission tests compiled and report 2/2 failures. Operator service access
  passed within the focused gateway run.
- Graphify statistics remain unavailable; existing graph data is a locator
  only and freshness/call edges are unverified. Source was used to validate
  load-bearing findings. The worktree remains heavily modified; all unrelated
  and generated user work was preserved.
- Handoff
  `.agents/handoffs/redesign-admin-stats-for-administrators.md` is
  `AWAITING_APPROVAL`, `approval: not_requested`. No browser, daemon, database,
  or live Telegram verification was performed.

## 2026-11-26 — Implement administrator-facing Stats redesign

- User explicitly approved `.agents/handoffs/redesign-admin-stats-for-administrators.md`.
  Implemented separate global `stats.view` grants and enforcement, `/auth/me`
  `access.stats`, the administrator permission editor, and permission-filtered
  desktop/mobile navigation. The configured-server listing remains on
  `servers.view`.
- Added a curated operational account inventory and per-connection live,
  monitoring, history, transition, outage/recovery, and safe-error data. Updated
  the Stats UI to lead with Persian status text, distinguish no history and
  unavailable monitoring from Telegram outages, show outage recovery/duration,
  and keep engineering details out of the primary view. The separate dashboard
  count handler and background collector were not intentionally changed.
- Added the OpenAPI response/permission contract and regressions. Review found
  that an all-authentication-required fleet was being summarized as a Telegram
  outage; updated the aggregate to return a separate
  `authentication_required` state and added Go/UI coverage.
- Focused channelstore, telemetry, gateway Stats/permission, and OpenAPI
  contract tests pass. Responsive Stats/editor/navigation tests pass 34/34;
  permission/navigation tests pass 23/23; panel suite passes 207/207. `go vet
  ./...`, `go build ./...`, web production build, scoped gofmt/Prettier, and
  `git diff --check` pass.
- `go test ./... -count=1` remains red in the heavily modified worktree: docs
  canonical local-channel path assertions, numerous gateway route/authz and
  dashboard fixture failures, and gotd sticker readback. `npm test --workspace
  web` reaches the automation tests with 206/212 passing; six source-server
  picker regressions fail. `npm run typecheck` reports two
  `WorkflowDraft.sourceChannels` errors in automation tests. These broader
  failures are not proven against a clean baseline.
- Inspected `internal/panel/files/assets/stats-CzrN1oDc.js`: it still guards
  Stats with `servers.view` and contains the old page copy. The production web
  build has the updated page, but `web/scripts/build-panel.mjs` mirrors and
  prunes generated files. Because existing embedded outputs are dirty user
  work, the mirror was not run and the daemon bundle is not yet synchronized.
- No authenticated desktop/mobile browser, live daemon/database, or Telegram
  behavior was verified. Handoff remains `VERIFYING` pending safe embed
  synchronization and UI review; no unrelated worktree changes were discarded.

## 2026-11-27 — Prepare admin UI design-system refactor

- Read the existing Graphify output before source exploration. Direct JSON stats
  report 12,408 nodes, 57,031 links, and 32 communities; the `graph_stats`
  tool is unavailable and `graphify stats` is unsupported. The report is dated
  2026-11-09 and graph freshness against current HEAD is unverified; graph
  artifacts were not refreshed because they are user-owned dirty/untracked work.
- Spawned five read-only audit agents for frontend architecture, design
  system/shadcn, responsive UX, RTL/accessibility, and data/pagination/state.
  All completed without edits. Findings and the shared implementation contracts
  are recorded in `.agents/handoffs/admin-ui-design-system.md`.
- Verified current shared foundations and gaps: Base UI-backed `@workspace/ui`,
  semantic CSS tokens, `PageShell`, `EmptyState`, route resource cache, and one
  navigation config exist; no canonical `DataPagination`/`DataTable` exists.
  Pagination links are duplicated across four routes plus a separate automation
  pager. Account selection has separate single and multiple public components.
- Added `web/apps/web/app/components/data-pagination.test.tsx` with known-total,
  unknown-total, empty-collection, and boundary behavior cases, plus an
  additive test entry in the already-dirty `test-panel.mjs`. Focused esbuild
  fails as expected because `@/components/data-pagination` is absent. Prettier
  checks passed. No production UI, API, dependency, or embedded asset changed.
- WordPress navigation cannot yet accurately hide users with no site access
  while preserving per-site grants from only `/auth/me`; the API's existing
  permission summary limitation is documented in the handoff, not solved by a
  backend/API change.
- No full test/typecheck/build or browser/assistive-technology verification was
  run. The handoff is `AWAITING_APPROVAL`, `approval: not_requested`; no
  implementation or independent post-implementation QA agents were started.
  All unrelated user work remains preserved.

# 2026-11-27 — Prepare Telegram account profile/statistics/logout redesign

- Verified profile/menu/action behavior, owner-scoped account endpoints,
  soft-delete/session cleanup, and durable account-keyed telemetry and send
  records available in this dirty worktree.
- Added frontend and gateway behavior-first tests for settings profile,
  elimination of the separate removal action, unified confirmation,
  account-scoped statistics, and logout retirement. New expectations fail
  against unchanged production behavior (2 new account UI failures, 1
  responsive failure, 2 focused gateway failures). No production/API/schema
  code was changed.
- Findings, plan, risks and Red evidence are recorded in
  `.agents/handoffs/redesign-telegram-account-profile-management.md`
  (`AWAITING_APPROVAL`).
- Known data limits: migration 26 telemetry is account-keyed internally but
  current fleet API is anonymous; sends are account-scoped and retries update
  one operation; incoming Telegram reads are not generally stored. Current
  worker contract has no personal avatar or typed Telegram logout method.
- Graphify stats is unavailable and saved graph freshness is unverified.
  Preserved unrelated dirty files and embedded/generated panel assets.

## 2026-11-27 — Implement admin UI design system

- Implemented the approved `.agents/handoffs/admin-ui-design-system.md`.
  Reused shared UI primitives and route-owned URL/API state; introduced no
  dependencies or backend/API changes. Added `DataPagination` and known-total
  stale-page correction across categories, administrators, automation
  overview, runs, and deliveries; added/migrated the canonical Telegram account
  selector and safe shared identity; and made standard table scrolling named,
  keyboard-focusable, and focus-visible.
- Gated WordPress write controls on `wordpress.create`. The WordPress nav link
  remains visible because `/auth/me` cannot distinguish a user with per-site
  view access from one without it. Added the permanent
  `.agents/skills/telesync-admin-ui/SKILL.md` and the `AGENTS.md` load-on-demand
  reference.
- Verified panel tests 221/221, account tests 142/142, responsive tests 60/60,
  automation overview-route tests 30/30, `@workspace/ui` typecheck, production
  web build, scoped Prettier, and `git diff --check`.
- The full automation suite reports 207/213: six deliberate test-only Red
  cases belong to `.agents/handoffs/remove-automation-telegram-server-picker.md`
  (`AWAITING_APPROVAL`) and were not implemented here. The full web test script
  stops in that suite. App typecheck reports two `WorkflowDraft.sourceChannels`
  fixture errors at `workflow-form.test.tsx:278,297`, from the same unapproved
  tests. Do not treat these as clean-baseline failures or alter that scope
  without approval.
- No browser/assistive-technology geometry check was available. Did not run the
  embedded-panel mirror/prune script because its generated targets are dirty
  user work. No live daemon, Telegram/WordPress action, commit, or deployment
  was verified. Handoff remains `VERIFYING` pending safe embedded integration,
  browser/accessibility review, and resolution/acceptance of the separate
  frontend blockers.
- Graphify MCP `graph_stats` is unavailable and the CLI has no `stats`
  subcommand. Existing graph counts are 12,408 nodes/57,031 links; it is dated
  2026-11-09 and freshness remains unverified. Graph artifacts were preserved.
## 2026-11-27 — Prepare global server-connection error refactor

- Audited shared API/error propagation, the root Toast provider, cached resource
  behavior, route boundaries/loaders/actions, section-level states, and
  connection-capable errors in forms, dialogs, polling, publishing and Channel
  Explorer. The handoff inventory distinguishes transport failures from
  validation, authz, operational, business and historical errors.
- Confirmed `apiRequest` maps fetch/timeouts to status-0 `ApiError`, and the
  existing Toast system deduplicates identical text over 2.5 seconds.
  Graphify has 12,408 nodes and zero edges; source was verified directly and
  existing graph artifacts were preserved.
- Added a focused `PageError` SSR regression. It fails on the existing
  destructive card/title/message/retry markup as expected. No production code
  changed. Handoff
  `.agents/handoffs/standardize-server-connection-errors.md` is
  `AWAITING_APPROVAL`; frontend-wide tests/build/typecheck and browser checks
  were not run.
- The repository is already heavily modified, including frontend source and
  generated embedded assets. All unrelated work was preserved.

## 2026-11-27 — Prepare Docker build memory/cache optimization

- Graphify-first review confirmed the current multi-stage Node 24 → Go 1.27 →
  distroless non-root flow, panel mirror/version stamping, and Compose build
  args. The Node stage currently copies the whole repository before building
  the panel; Go download/build have no cache mounts or resource controls.
- Added `web/scripts/docker-build.test.mjs`. Red run: 6 tests, 4 expected
  failures for missing resource arguments/cache mounts/stage separation and
  Compose forwarding; 2 runtime/context invariants pass.
- `docker compose config --quiet` passed and Docker Engine 29.9.3 is present.
  Did not run an image build or claim cache/memory improvements before approval.
- Handoff `.agents/handoffs/optimize-docker-build-caching.md` is
  `AWAITING_APPROVAL`. No production configuration was changed; extensive
  unrelated dirty files and generated assets were preserved.

## 2026-11-27 — Implement Docker build memory/cache optimization

- User explicitly approved `.agents/handoffs/optimize-docker-build-caching.md`.
  Added npm and Go BuildKit cache mounts, configurable conservative Go compile
  settings, and Compose forwarding. Panel build no longer copies the full
  repository; Go stage replaces stale embedded assets with the fresh panel.
- Contract tests pass 6/6; Compose config and scoped whitespace/syntax checks
  pass. `docker compose build --progress=plain` succeeded for native ARM64
  (`GOGC=30`, `GOMAXPROCS=2`, `-p 1`); panel embedded 168 files and image
  inspection reports `linux/arm64`, `nonroot:nonroot`.
- In an isolated copy, a no-op Go source addition left npm install, panel build,
  and `go mod download` cached. Go build reran against its persistent compiler
  cache and finished in 1.9s (cold compile was 163.6s).
- AMD64 target build could not finish because the configured registry mirror
  returned EOF while downloading the Go base image, before compilation.
- User's `docker compose up --build` built the ARM64 image and created the
  container, but startup found `./telesync.json` was a directory. Converted the
  Compose bind to long syntax with `create_host_path: false`, and added a
  seventh passing test to guard against implicit directory creation. The
  already-existing empty directory must still be replaced with a real config
  file using the documented example; no valid-config startup was tested.
- Memory reductions are applied and the ARM64 compiler succeeded, but no
  peak-memory measurement was made and these settings are not a hard ceiling on
  one compiler process. Existing unrelated dirty work was preserved.

## 2026-11-27 — Implement account profile/statistics/logout slice

- Implemented the profile settings list without opaque ID/copy or duplicated
  status; account API now includes creation and last-disconnection timestamps.
  Kept the neutral avatar fallback because no verified personal-photo retrieval
  contract exists.
- Added owner-checked account statistics (`24h`, `7d`, `30d`) from durable
  per-account send outcomes and sampled connection telemetry. UI includes range
  controls, send-outcome summaries, connection sample coverage, loading,
  retry/error, and no-sample messaging. It does not invent inbox-message
  counts. Activity pagination, time-series charts and channel/automation
  metrics remain unimplemented.
- Unified the profile/menu retirement confirmation and POST `/logout` with the
  same selected-account soft-retirement path as DELETE: stop only its Runner,
  clear local session material, then retire/pause pending account work. Tests
  verify another account and the retired account's managed channel history are
  preserved. Remote Telegram logout is not called and not claimed.
- Passed focused gateway/account-store/OpenAPI tests, account and responsive UI
  suites, `go build ./...`, `go vet ./...`, `npm run build`, formatting and
  `git diff --check`. `npm run typecheck` remains blocked by two
  `WorkflowDraft.sourceChannels` fixture type errors elsewhere.
- `go test ./... -count=1` fails in docs, broad gateway authorization/resource
  tests and a gotdclient sticker/readback test. `go test ./docs` additionally
  fails the canonical local-channel-path contract in the dirty OpenAPI file;
  focused account/lifecycle and OpenAPI checks pass. Exact dirty-tree baseline
  for the broad failures is unavailable.
- Worktree contains concurrent/user changes, including embedded panel asset
  modifications. They were not intentionally edited or pruned; no panel mirror
  script was run. Handoff remains
  `.agents/handoffs/redesign-telegram-account-profile-management.md`
  (`VERIFYING`, partial—not complete).

## 2026-11-27 — Implement Statistics account-card corrective slice

- Implemented the Telegram Statistics UI slice: removed global health/recent
  problems/technical sections, added six compact KPIs and stable independently
  collapsible account cards, safe Telegram display identity/username/masked
  phone, truthful response-chart empty states, account detail sections, and a
  status timeline with an explicit oldest-to-newest legend.
- Operational telemetry now includes safe display identity and account creation
  time; updated its OpenAPI description/schema and added a schema assertion.
  Corrected the account summary test's range endpoint to account for the store's
  real timestamp clock.
- Focused Statistics UI/responsive/permission tests pass 18/18; focused
  telemetry/gateway tests and relevant OpenAPI contract pass; `npm run
  typecheck`, `npm run build`, `go vet ./...`, `go build ./...`, changed-file
  gofmt, and `git diff --check` pass.
- Full `go test ./... -count=1` remains red in dirty-tree OpenAPI route contract,
  gateway authorization/resource, and gotdclient sticker/readback suites;
  baseline classification is unavailable. No browser executable or automation
  was found. No embed mirror/prune was run.
- This is a partial implementation, not completion: authenticated Telegram
  RTT collection, durable send/activity series, account-specific paginated
  errors, browser interactions, and full Overview/WordPress/Hardware audit
  remain outstanding. Handoff
  `.agents/handoffs/correct-statistics-dashboard-accounts-and-telemetry.md`
  remains `VERIFYING`; preserve all unrelated dirty source and generated assets.

## 2026-11-27 — Prepare zero-client Docker Compose bootstrap

- User selected the no-client mode so `docker compose up --build` can run
  without a host config or Telegram credentials. This does not claim Telegram
  connectivity or create credentials.
- Graphify and targeted source review confirmed `appconfig.Load` currently
  rejects `clients: []`; `runtime.Registry` creates no workers for an empty
  list, and `RunDaemon` can pass an empty list to the supervisor.
- Added a focused appconfig test and Docker/Compose contract assertion. Red is
  verified: appconfig rejects the empty list, and Compose still binds the host
  `./telesync.json`. Node reported 6 existing Docker assertions passing and the
  new assertion failing.
- Handoff `.agents/handoffs/compose-empty-bootstrap.md` is
  `AWAITING_APPROVAL`. No production files or the existing host config directory
  were changed; extensive unrelated worktree changes were preserved.

## 2026-11-27 — Implement zero-client Docker Compose bootstrap (verifying)

- User explicitly approved `.agents/handoffs/compose-empty-bootstrap.md`.
  `appconfig.Load` now accepts an empty client list; added an image-provided
  loopback config, removed the host config bind, made `.env` optional, updated
  Docker docs, and arranged nonroot ownership for newly initialized `/data`
  volumes.
- Targeted appconfig/runtime/CLI tests passed; Docker contract tests pass 7/7.
  `docker compose config --quiet` passed in-repo and in an isolated directory
  lacking both `.env` and `telesync.json`. Image build and in-container
  `config validate` also passed.
- Startup first exposed the session-encryption key requirement. User chose
  account login/session restore disabled without a key. The daemon now skips
  login recovery and account Runner restoration only when no clients and no key
  are configured; the missing-key refusal remains for configured clients. Added
  a gateway contract test proving login attempts answer 503
  `login_not_configured`.
- The existing `telesync_sessdata` volume contained only its root-owned mount
  directory; changed that directory's owner to 65532:65532 without deleting
  data. New image volumes initialize `/data` as nonroot.
- `docker compose up -d --build` now runs as nonroot, restart count 0, with
  loopback listener and no published ports. No Telegram worker/connectivity was
  tested; host `telesync.json` and unrelated worktree changes were preserved.
- `go vet ./...` and `go build ./...` pass. Full `go test ./... -count=1`
  remains red in dirty-tree docs canonical-route, gateway authorization/resource,
  and gotdclient sticker/readback tests; repository-wide `gofmt -l .` reports
  unrelated files. The handoff remains `VERIFYING` on repository-wide checks.

## 2026-11-28 — Investigate Compose stop after attach

- Inspected the stopped container: it exited 0, was not OOM-killed, and had
  restart count 0. Its prior start timestamp showed it had run for nearly 13
  hours, so the reported output was not an immediate startup failure.
- Docker events showed Compose attaching and later issuing a stop signal. The
  event does not identify why the attached Compose process stopped; an attached
  foreground reproduction was not performed.
- Restarted with `docker compose up -d --build`; follow-up showed `running`,
  restart count 0, and the expected daemon startup logs. `docker compose
  config --quiet` passed. No changes were made to Compose behavior or the
  running configuration; detached startup is verified, foreground shutdown
  cause remains unknown.

## 2026-11-28 — Publish the empty-bootstrap panel on localhost

- Corrected the earlier diagnosis: the stopped service had no published ports
  (`ports={}`), listened only on container loopback, and `curl
  http://127.0.0.1:8080` failed. The user clarified they were pressing Ctrl+C
  because there was no accessible UI.
- The user approved a no-login panel bound only to host loopback. Added the
  explicit `api.allow_localhost_port` opt-in, accepted only with an empty client
  list; configured-client authentication rules stay intact. Compose now binds
  `127.0.0.1:8080:8080`; no key or credential is generated.
- Behavior-first tests first failed on appconfig remote-listener validation,
  runtime WordPress listener guard, and the old Docker bootstrap contract.
  Focused appconfig/runtime tests now pass; Docker contract tests pass 7/7.
- `docker compose build` passed. Ran `docker compose up --build` attached; it
  remains running, reports `listening on 0.0.0.0:8080`, publishes only
  `127.0.0.1:8080->8080/tcp`, and `/admin` returns HTTP 200 with the Persian RTL
  panel HTML. `/` returns 404 as expected; open `/admin`.
- `docker compose config --quiet`, focused `go vet` and `go build`, and
  `git diff --check` passed. Full Go suite was not rerun; prior dirty-tree
  failures remain documented. Telegram connectivity was not tested.
- Handoff `.agents/handoffs/compose-empty-bootstrap.md` remains `VERIFYING`
  pending broader regression validation.

## 2026-11-28 — Use the host config for Docker login

- Read `~/.telesync/config.json` without printing secret values. It contains a
  JWT literal, two enabled clients, and references existing key/session/data
  paths. The Compose service had still been using the image's empty config,
  explaining `login_not_configured`.
- Added tested environment overrides `TELESYNC_API_LISTEN_ADDR` and
  `TELESYNC_RUNTIME_RUN_DIR`; listener overrides retain the normal JWT checks.
  Added a local, git-excluded `compose.override.yaml` that mounts the user's
  existing `~/.telesync` directory and points Compose at that config. The
  original config file was not changed or copied.
- First launch exposed a macOS bind-mount limitation: `chmod` on a Unix socket
  under the host `run/` directory fails with `invalid argument`. The local
  override now keeps runtime sockets under `/data/run` in the named Docker
  volume while sessions/database/key paths resolve relative to the mounted
  config directory.
- `docker compose config --quiet` and non-network `config validate` with the
  actual mounted config pass. Appconfig tests, focused vet/build, and Docker
  contract tests (7/7) pass; image rebuild passes.
- `docker compose up --build` now runs with the host config, restart count 0,
  and publishes only `127.0.0.1:8080`. `/admin` returns 200. The login API
  returns 401 for a deliberately empty credentials request rather than the
  previous `login_not_configured` response. Configured Telegram workers became
  ready; live Telegram authorization was not verified. No admin credentials
  were read or changed.

## 2026-11-28 — Review configured worker disconnects

- The attached run later showed a configured worker disconnecting and
  reconnecting, a supervisor probe reporting it was not authorized/ready, and
  gateway RPC timeouts for that client. These indicate a worker/backend
  readiness or connection problem, not the earlier missing-JWT condition.
- The worker then stopped and the daemon exited 0, consistent with a graceful
  Compose/terminal stop rather than an application crash. The exact stop sender
  was not established from the reported output.
- At follow-up, a fresh container was running with restart count 0 and the
  loopback port mapping intact. Worker stability and Telegram authorization
  remain unverified; no credentials or backend addresses were recorded here.

## 2026-11-28 — Implement configured Telegram server names

- Approved handoff `.agents/handoffs/simplify-telegram-server-selection-ui.md`.
  Optional `clients[].name` now falls back to `key`; `runtime.Servers` and
  `/api/v1/telegram` carry the safe presentation name. The standalone OpenAPI
  schema adds the response field.
- The account wizard now displays server names with Send/Server icons selected
  by type and the concise Persian prompt. My Accounts passes the already-loaded
  server definitions into table and profile details; selection and login remain
  keyed by `server_key`.
- Focused config/runtime/gateway selector tests pass; `TestServerList*` passes;
  `node scripts/test-accounts.mjs` passes 158/158. `npm run build`, `go vet
  ./...`, `go build ./...`, scoped formatting and `git diff --check` pass.
- `npm run typecheck` reports existing unrelated errors in
  `web/apps/web/app/routes/_panel/stats.tsx` (nullable values and missing
  `AreaChart`/`Area`). `go test ./...` fails across dirty-tree docs/gateway and
  other unrelated permission, route, automation, stats and gotdclient tests.
  OpenAPI contract tests fail on missing local-channel/hardware schemas and
  stale paths in the current pre-existing untracked `docs/openapi.yaml`; this
  task's `name` schema update is present. Failures were not compared to a clean
  baseline. No browser/live Telegram verification or embedded asset build;
  existing generated assets and unrelated changes were preserved.

## 2026-11-28 — Telegram account statistics implementation and verification

- Implemented the approved `.agents/handoffs/complete-telegram-account-statistics.md`
  partially: shared metric card, responsive Telegram summary, safe account
  reference, footer detail control, scoped send outcomes/activity, bounded
  safe send/collector error history, visible-channel count, monitoring sample
  count/known coverage, and API/OpenAPI/frontend type updates.
- Deliberately did not present worker Health RPC duration as Telegram RTT.
  `response_series` remains empty until a real worker Telegram probe exists;
  no synthetic/backfilled measurements were added.
- Focused gateway/storage/telemetry tests, OpenAPI component-reference and
  Scalar docs tests passed. Focused Telegram UI tests passed 2/2; dashboard
  responsive tests passed 6/6. Web workspace typecheck/build, `go vet ./...`,
  `go build ./...`, changed-file gofmt and `git diff --check` passed.
- Full `go test ./... -count=1` completed with broad failures in the dirty tree,
  including docs Hardware range enum/local-channel route contract mismatches,
  gateway route/authz/dashboard/automation failures, and gotdclient failures.
  No clean-baseline comparison was performed, so these are reported as
  unclassified repository failures, not attributed to this change or asserted
  pre-existing. The full panel script previously had one unrelated Hardware
  text assertion failure.
- Remaining product gaps are recorded in the handoff: actual Telegram RTT
  probe/series, paginated errors, requested KPI/detail completeness, shared
  shadcn chart wrappers, and live/restart/browser verification. Handoff remains
  `VERIFYING`; preserve the heavily dirty worktree and generated assets.

## 2026-11-28 — Implement WordPress responsive filter grid

- On approval of `.agents/handoffs/wordpress-responsive-filter-grid.md`,
  replaced `SitesToolbar`'s flex/max-width composition with a full-width grid:
  one column on mobile, two equal columns from `md`, and `w-full min-w-0` on
  both filter wrappers/components. Search submission, category filtering, URL
  state and clear-filter behavior were preserved.
- Responsive suite passes 70/70; production web build, focused Prettier and
  `git diff --check` pass. `npm run typecheck` remains blocked by existing
  `total_rx_bytes` fixture errors at `stats.test.tsx:300,373`.
- No Chromium/Playwright executable was available; desktop/tablet/mobile
  computed geometry remains unverified. Other management pages reviewed did
  not share this equal-width search/category layout. Handoff remains
  `VERIFYING`; dirty/generated user work was preserved.
## 2026-11-28 — Prepare move of history copy into channel row menu

- Graphify stats returned 12,408 nodes, 57,031 edges, and 32 communities.
  Neighbor traversal located `ChannelListPane`/`ChannelListItem`; source
  inspection verified the current header trigger and dialog owner.
- `ChannelListItem` receives a `Channel` list row; the type has account and
  Telegram-channel identity but no `permissions.read`. The current header
  control is gated by the loaded `ChannelDetail` read permission. Preserving
  that gate when exposing the action from arbitrary rows is an implementation
  constraint and open ownership question.
- Created `.agents/handoffs/move-channel-history-copy-to-channel-menu.md` with
  requirements and an implementation path. No production source was changed.
- Tests were not written or run under the session instruction prohibiting
  testing unless requested. Red evidence is explicitly outstanding, not
  reported as a pass.
- The two affected components are already modified and the copy dialog is
  already untracked; no existing edits or generated assets were changed.

## 2026-11-28 — Implement move of history copy into channel row menu

- On approval of `.agents/handoffs/move-channel-history-copy-to-channel-menu.md`,
  added the history-copy menu action for rows with explicit account, client and
  Telegram-channel identity. The route refreshes the local detail, verifies the
  exact account/client/Telegram-channel identity and `read` capability, and
  opens the durable-copy dialog without navigating. In response to the user's
  clarification, the channel header now also offers the same action using its
  freshly loaded account-bound detail; API and dialog behavior are unchanged.
- Added assertions for header availability when readable and scoped,
  account-scoped row eligibility, and legacy rows without an account. The
  revised header assertion failed before implementing the header menu and now
  passes. The panel suite exits 1 on unrelated message-action positioning and
  lifetime-network-total assertions.
- `npm run build` passes. `npm run typecheck` remains blocked by unrelated
  errors at `channel-information-dialog.tsx:376` and `stats.test.tsx:300,373`.
  Prettier check reports already dirty UI files; repository-wide `git diff
  --check` reports unrelated trailing whitespace in `account-option.tsx` and
  `permissions-dialog.tsx`, while the task-scoped check passes.
- Preserved pre-existing edits and generated assets. No API/backend,
  permission-policy, or embedded-asset changes were made. Handoff remains
  `VERIFYING` while the unrelated validation failures are outstanding.
# 2026-11-28 — Telegram source-edit propagation discovery

- Queried Graphify first; graph stats returned 12,408 nodes, 57,031 edges,
  32 communities. Graph freshness is unverified.
- Confirmed exact drop point: `gotdclient.forEachUpdate()` filters to
  `UpdateNewChannelMessage` and drops `UpdateEditChannelMessage` before RPC.
- Added `TestAnEditedChannelMessageReachesTheIngestSink`; focused test fails
  because it receives zero observations. This is a genuine Red reproduction.
- Confirmed Channel Copy persists message mappings. Worker error translation
  drops the original Telegram error for classified errors; queue logs omit the
  failure message and untyped failures are retryable. No runtime log attributes
  the observed retry loop to a specific error.
- No live Telegram verification or production changes. Handoff
  `.agents/handoffs/fix-telegram-source-edit-propagation.md` awaits explicit
  approval by name; preserve existing dirty files and graphify output.

# 2026-11-28 — Telegram source-edit propagation implementation

- User explicitly approved `.agents/handoffs/fix-telegram-source-edit-propagation.md`.
- `UpdateEditChannelMessage` now reaches ingest as an edit observation. Edit
  event identities include a content revision; schema migration 32 adjusts the
  unique key while preserving created-message deduplication.
- Edit ingestion routes only to confirmed Channel Copy mappings and accepts
  existing-message durable edits with a stable idempotency key per mapping and
  revision. Replays retry propagation without re-running create subscribers.
- Focused gotd/event/editing/worker/RPC/channelcopy tests, `go build ./...`,
  scoped `go vet`, and `cmd/telesync` compile check pass.
- Channelstore tests are blocked before execution by unrelated dirty
  `hardware_network_traffic_test.go` compile errors. Full gotd tests have an
  unrelated sticker readback failure. Diff check sees unrelated existing
  whitespace in account-option.tsx. Error detail preservation, edit-correlated
  logs, source media replacement and live Telegram verification remain open.

# 2026-11-28 — Prepare Statistics Overview dashboard redesign

- Graphify stats returned 12,408 nodes, 57,031 edges and 32 communities; queried
  Statistics route/handler symbols and verified findings against source. No open
  PRs target the detected base branch.
- Reviewed the Overview, Telegram, WordPress and Hardware tabs. Existing APIs
  provide scoped Telegram operational telemetry, WordPress site counts, and
  sampled/current hardware metrics. They do not provide WordPress connectivity
  or publish outcomes; overview must not fabricate these or run external checks.
- Added behavior-first overview health/link/unknown-hardware assertions; both fail
  on the current count-only overview. Panel test run also reports unrelated
  channel-information, message-action positioning, and hardware lifetime-network
  failures.
- No production or API code changed. Handoff
  `.agents/handoffs/redesign-statistics-overview-dashboard.md` awaits explicit
  approval by name. Preserve all existing dirty source and generated assets.

## 2026-11-28 — Telegram Accounts Statistics UI refactor preparation

- Queried Graphify first (12,408 nodes, 57,031 edges, 32 communities); graph
  freshness is unverified against the heavily modified worktree.
- Verified the sent-total defect: successful zero-operation aggregates leave
  `sends.*` null because gateway DTO pointers are only populated when
  `SendOperations > 0`; the UI total then requires every account to have a
  non-null `sent` value.
- Verified current operational DTO includes remote identity but omits configured
  server display name; existing gateway configuration contains safe server
  names. Account avatar availability for this route is still unknown.
- Added two frontend behavior assertions and a gateway zero-count assertion.
  Both frontend assertions fail on the current implementation; the Go test
  genuinely fails on null zero counts after a focused run with a temporary
  overlay for an unrelated broken untracked hardware test.
- Full panel runner remains red on unrelated dirty-tree message-action and
  pre-existing stats expectations. No production code changed.
- Handoff `.agents/handoffs/refactor-telegram-account-statistics-ui.md` awaits
  explicit approval by name. Preserved existing dirty files and generated work.

## 2026-11-28 — Implement Telegram Accounts Statistics UI refactor

- User approved `.agents/handoffs/refactor-telegram-account-statistics-ui.md`.
  On successful `AccountStatistics` reads, the gateway now serializes observed
  zero send outcomes as zero. It additively attaches a configured `server_name`
  to the already owner-scoped telemetry row using its stored key; the key and
  backend settings remain private. Updated the telemetry OpenAPI contract and
  focused contract assertions.
- Simplified the Telegram tab to five KPIs; identity/server-forward account
  summaries; rounded uptime, send/error counts, last check and status timeline;
  six supplementary details; and a responsive send-state donut with counts,
  percentages, centered total and empty/unavailable treatment. Removed Telegram
  RTT charts, expanded stability history and error-history UI while retaining
  telemetry collection/storage and preserving Overview chart behavior.
- Both new UI Red tests pass; updated the existing stats success assertion that
  expected the removed RTT KPI also passes. Focused gateway operational tests
  pass under a temporary overlay excluding the unrelated untracked
  `stats_hardware_expanded_test.go`. Focused telemetry OpenAPI test passes.
  `npm run build`, `go build ./...`, changed-file gofmt, scoped Prettier and
  scoped `git diff --check` pass.
- Full panel suite remains red on unrelated channel-information,
  message-action-position and hardware lifetime-total expectations. Full Go
  tests/vet are blocked or red on worktree hardware API drift and unrelated
  workflow/docs/gotd failures. Web typecheck reports pre-existing channel-dialog
  and stale hardware fixture errors; none point to the changed Stats route.
  Broad docs tests fail on existing local-channel/hardware contract drift;
  repository-wide diff check catches existing trailing whitespace.
- Did not run the embed/prune script because `internal/panel/files` contains
  existing user-dirty assets. No live daemon/browser/Telegram verification.
  Handoff remains `VERIFYING` pending broader validation; all unrelated dirty
  work and generated assets were preserved.
# 2026-11-28 — Prepare automation tabs/search same-row layout

- Graphify returned 12,408 nodes, 57,031 edges and 32 communities. Source
  inspection traced the layout from `AutomationToolbar` to shared
  `DataToolbar`; `WorkflowsTable` owns only the table rows.
- A focused SSR test compiled and failed on the existing `w-full` filters
  wrapper, confirming the reported row break as a genuine Red. No production
  code changed.
- Handoff `.agents/handoffs/automation-tabs-search-same-row.md` is
  `AWAITING_APPROVAL`; preserve unrelated dirty files and generated assets.

# 2026-11-28 — Implement automation tabs/search same-row layout

- User approved `.agents/handoffs/automation-tabs-search-same-row.md` by name.
  The shared filters wrapper now uses `w-fit shrink-0` when search follows
  filters; other toolbar modes retain their full-width filters wrapper.
- Focused toolbar + automation route + shared toolbar tests pass 35/35; the
  responsive automation suite passes 5/5. Production build and scoped
  Prettier pass. Typecheck remains red on four unrelated channel-information
  and Stats errors. No browser geometry check; no generated embedded assets
  changed. Handoff remains `VERIFYING`.


## 2026-11-28 — Implement WordPress statistics and health monitoring dashboard

- User approved `.agents/handoffs/wordpress-statistics-health-dashboard.md`. Added independent sanitized probes, composite health precedence, append-only migration 33, curated per-site sample persistence/pruning, and range-based idempotent publication aggregation.
- Wired a bounded background collector with injected DNS seam, configurable sampling/auth/retention, per-site timeout and fault isolation, in-memory auth cadence cache, cancellation, overlap prevention, and runtime credential decryption. DNS answers are recorded as DNS answers, permission remains unknown absent evidence, and ICMP is unsupported.
- Added `/api/v1/local/stats/wordpress`, returning caller-visible sites, only fresh current status, capped history points, and publication outcome counts without URLs/credentials or remote checks. Documented path/schema in `docs/openapi.yaml`. WordPress tab now shows status cards, site check details/history, publication donut; Overview reuses the aggregate for WordPress status and issues.
- Focused health/collector/client/store/publish aggregation/gateway/config and OpenAPI parsing tests pass (hardware overlays exclude only unrelated tests with absent APIs). `go build ./...` passes. Full Go tests/vet remain blocked by pre-existing dirty hardware API drift plus unrelated workflow/docs/gotd failures. Web typecheck and panel suite still fail only at existing channel-dialog/hardware UI/type assertions. No focused WP UI test, live WordPress check, browser check, or embedded bundle sync. Handoff remains `VERIFYING` pending focused frontend and dirty-tree regression verification.
- Follow-up verification: added and ran a dedicated SSR rendering assertion for independent WordPress checks and publish outcomes; it passes. The Stats suite has 11 passes and one unrelated existing hardware lifetime-traffic failure. Reconfirmed docs OpenAPI parse, `go build ./...`, and focused gateway/config/telemetry tests after runtime freshness and bounded-concurrency configuration wiring. Broader dirty-tree regressions remain unresolved; no browser/live-site/embed verification.

## 2026-11-28 — Telegram account identity resolution prepared

- Graphify stats: 12,408 nodes, 57,031 edges, 32 communities; graph freshness
  against this heavily modified worktree could not be verified. Source tracing
  confirmed gotd `Self` identity is validated and exposed by worker `Profile`,
  initial identity is saved by `CompletePending`, and Statistics reads stored
  account metadata without issuing Telegram requests.
- Root cause: the stats model has only persisted display name/username/masked
  phone and omits Telegram ID/avatar/profile refresh time; its
  `accountDisplayName` fallback and the current stats UI use the generic
  `حساب تلگرام`. No profile-update persistence or account-avatar route was found.
- Added `TestOperationalDashboardUsesDistinctConnectionFallbackWhenIdentityIsMissing`;
  it fails as expected on the current generic fallback. The normal package test
  compile is blocked by unrelated untracked hardware test/API drift; a narrow
  Go overlay replacing only that test with an empty package declaration verified
  a genuine assertion failure.
- Prepared `.agents/handoffs/telegram-account-identity-resolution.md` with the
  backend/RPC/persistence/backfill/avatar/API/frontend plan and acceptance tests.
  Status is `AWAITING_APPROVAL`; no production code changed. Preserve existing
  dirty source and generated panel assets.

## 2026-11-28 — Persistence redesign baseline and publish reservation Red

- Replayed v1–34 through `channelstore.Open` in a private fixture. Collected
  catalog/FK details, migration ledger, 355 SQL/transaction sites, 225 static
  query plans and measured hot queries/pool sizes. See `docs/database-redesign/`.
- A two-handle concurrency test returned 16 execution rights for one failed
  publish retry. Same-scope uniqueness exists; wrong transaction boundaries
  cause the bug. Distinct-body and existing cross-account replay controls pass.
- Tested category preflight (including unregistered, malformed and quarantined
  selections), historical upgrades and backup/restore. Documented v22 fixture
  and unrelated baseline test-build failures. No deployment data available.
- Prepared `.agents/handoffs/persistence-redesign.md`; `AWAITING_APPROVAL`.
  No production code, schema, retention or pool settings changed.

## 2026-11-29 — Atomic account-scoped publish reservation implemented

- Named approval of `.agents/handoffs/persistence-redesign.md` was given;
  frontmatter set to `IMPLEMENTING`. Red reproduced first on the prepared
  overlay: identical bodies reported `ErrIdempotencyConflict`, and 8 of 24
  callers took execution rights on one failed retry (counts are scheduling
  dependent; the prepared run recorded 16).
- `BeginPublishOperation` is now write-first: one transaction, `INSERT ...
  ON CONFLICT(user_id, COALESCE(account_id,''), idempotency_key) DO NOTHING`,
  `RowsAffected` decides, and `created=true` is returned only after `Commit`.
  A conflict is resolved by reading the stored row through that same
  transaction — different hash is a conflict, a non-failed row replays, and a
  failed row is reopened by a guarded `UPDATE` on id/scope/key/hash with its
  own count checked. A busy database is never reported as a different body.
- The scanner/lookup moved onto the package's existing `queryer`/`scanner`
  seams so the same query runs on `*sql.DB` and `*sql.Tx`; nothing touches
  `s.db` inside a transaction, which would deadlock under `MaxOpenConns(1)`.
  The account scope is trimmed once and reused for write and read. The lookup
  now carries the unique key's own `COALESCE` plus the residual `account_id IS ?`,
  so NULL (WordPress/unresolved legacy) stays distinct from an empty account.
- Repaired the v22 fixture in `publish_operations_internal_test.go` to seed
  `telegram_accounts` with v22 columns directly. It had been calling the modern
  `Create` writer, which names `remote_first_name` (added in migration 34) and
  so failed before the upgrade it was meant to exercise. No preservation
  assertion was weakened.
- Two tests added beyond the prepared inventory for gaps against §B:
  `TestAPublishKeyInTheLegacyNamespaceDoesNotShareAReservationWithAnAccount`
  pins the WordPress/unresolved-legacy NULL namespace on the write path (a
  characterization test — it passes pre-fix too), and
  `TestAFailedAttemptIsNotReopenedForADifferentRequest` pins that a failed row is
  not reopened for a different body. The second had real teeth: removing the body
  comparison from both the read-back and the reopen guard makes it fail with
  `err = <nil>, want ErrIdempotencyConflict`.
- An adversarial review (21 agents, five lenses, two verifiers per finding) raised
  8 findings; 2 survived. Both were addressed: the in-tree test binary does not
  build (pre-existing phantom hardware-network API), so the exactly-one-executor
  evidence is overlay-only and is now labelled as such; and the test gap above is
  closed.
- Review found, and we confirmed empirically, a PRE-EXISTING and out-of-scope
  defect: `finishPublish` runs `FinishPublishOperation` on the request's own ctx
  and discards the error, so a cancelled/expired request leaves the row
  `in_flight` forever and every retry of that key is refused. `FinishPublishOperation`
  is untouched by this change and the `in_flight`-not-reopenable rule is
  byte-identical before and after; the fix belongs in
  `internal/automation/publishing`, not in this store contract.

## 2026-11-29 — Stranded publish key fixed

- User approved fixing the defect the review found. Three tests were written
  first and each ran red: an outcome left `in_flight` when the caller went away,
  an abandoned send was classified retryable, and a failed outcome write was
  dropped in silence.
- `Service.finishPublish` now records the outcome on
  `context.WithTimeout(context.WithoutCancel(ctx), 10s)` — values kept,
  cancellation not — and logs a residual failure through the existing `Logf`
  seam instead of `_ =`.
- `classifySend` classifies `context.Canceled` / `context.DeadlineExceeded` as
  `PublishUnknown`. This is what keeps the fix safe: making the record durable
  without it would hand a possibly-delivered post back for a retry. Note that
  `rpc.requestError` already maps a dead context to `rpc.ErrTimeout`, so this
  closes a seam gap (`Worker` is an interface) rather than a live one.
- Verified: full `internal/automation/publishing` passes; `go test ./...` shows
  the same 24 failures as the pre-change baseline, byte-identical; `go build`
  and `gofmt` clean. `telegram.go` was already unformatted at HEAD and is now
  clean. No route, field, status or schema changed, so no OpenAPI pass.
- Surfacing, added after the user chose the shape: when the content went out but
  the record did not, the answer keeps the created message and carries
  `recorded: false` plus `record_error_code: "publish_partial_failure"`. The
  payload handed to the store is built first and never touched, so a stored
  result — what a replay returns — can never carry a flag saying the opposite.
  Chosen over returning a `publish_partial_failure` *error*, which would discard
  the created message id and invite the very re-publish this work prevents.
  `SuccessEnvelope.data` is free-form `JSONValue`, so no OpenAPI edit was needed;
  `go test ./docs` shows the same two pre-existing failures as before.
- Workflow path, added when the user asked for it: `TelegramResult` and
  `WordPressResult` now carry `Recorded`/`RecordErrorCode` as values,
  `publishing.Publish` copies them into `automation.PublishResult`, and
  `workflows/publish.go` names an unrecorded outcome in the run log. A replay
  reports `Recorded: true`, because the record it replays is the proof.
  `recordState` derives both the payload marking and the typed value in one
  place so they cannot disagree. Two more tests ran red first
  (`RecordErrorCode = "", want "publish_partial_failure"`).
- Reclaim, added when the user chose it: a key whose attempt is abandoned is
  unblocked. `BeginPublishOperation` reopens an `in_flight` row older than
  `channelstore.AbandonedAttemptAfter` (24h) and marks the reservation
  `Reclaimed`; `beginPublish` names the take-over in the log. `succeeded` and
  `unknown` are never taken over, whatever their age.
- The guard is a compare-and-swap on `status` **and** `updated_at`. A take-over
  writes `in_flight` back, so a status-only guard would match twice and hand two
  callers the same attempt; `TestATakeoverIsGivenToExactlyOneCaller` (24
  goroutines, two Store handles) pins exactly one, and passed `-count=20` and
  `-race -count=5`.
- Caller warning, added when the user asked for it: a take-over carries
  `reclaimed: true` in the answer. `reclaimedAttempt` writes it into the payload
  *before* the store takes it, so it survives an idempotent replay and says
  where that key's first finished attempt came from — unlike `recorded: false`,
  which can never be stored because a payload carrying it is by construction one
  the store refused. Applied to the Telegram and WordPress answers alike.
  `newWorld` gained the same variadic clock option `publishStore` has, so the
  take-over can be driven in a test.
- **The residual risk is real and recorded.** Unblocking an abandoned key trades
  a lost publication for a possible double post: nothing can tell whether the
  abandoned attempt reached the destination before its outcome was lost. The
  24h window only prevents racing a *live* attempt (the gateway bounds one
  upstream call at 30s). A take-over is now marked three ways —
  `PublishOperation.Reclaimed`, an operator log line, and `reclaimed: true` in
  the answer and the stored result — and the panel now shows those caveats too.
- Panel, added when the user asked for it: `app/lib/publish-outcome.ts` turns
  the response's `reclaimed`/`recorded` flags into the Persian sentences shown
  beside a destination that published. Caveats on a success, so they are not in
  `publish-errors.ts` (the failures). `PublishReport`/`PublishStatus`/
  `DestinationResult` moved from `publish-dialog.tsx` into
  `components/publish/publish-report.tsx`, beside the rest of the publishing
  workspace, with a `renderToStaticMarkup` test; nothing outside the dialog
  referenced them.
- The web `*.test.ts(x)` suite has **no runnable entry point in this checkout**:
  the `@/` alias is unresolved under `node --test` and under
  `node --import jiti/register`, and `.tsx` needs a JSX transform. True of the
  32 pre-existing test files too. Rather than skip it, the behaviour was proved
  directly: `publish-outcome.test.ts` ran 6/6 via Node with its one import
  rewritten to a relative path, and the four assertions of
  `publish-report.test.tsx` were run against the real component compiled by
  `tsc` (4/4). `npm run typecheck` is byte-identical to the pre-change baseline
  (4 pre-existing errors, none in touched files), measured by stashing and
  re-running.
- Not fixed: `recorded`/`reclaimed` are not persisted on `WorkflowPublication` —
  its only caveat column is `LastErrorCode`, and a partial-failure code on a
  `published` row is a reading the panel has not been designed for.
- Process note recorded in that handoff: the named-task approval gate was not
  exercised (the user's "Yes, fix it" named the defect, not a task id) because
  there was no preparation phase.
- Verified: full `internal/channelstore` passes (overlay excludes only the
  unrelated `hardware_network_traffic_test.go`); contention tests pass at
  `-count=20` and under `-race`; the whole publish set passes `-race -count=3`;
  `go test ./internal/automation/publishing` passes; `go build ./...` and
  `gofmt -l` on touched files are clean. `go vet ./...` still fails on the
  pre-existing hardware-network type drift in three test files.
- Full-suite failures are byte-identical before and after the change: the same
  24 tests in `docs`, `internal/automation/workflows` and `internal/gotdclient`,
  plus the three hardware-API build failures. Established by stashing the one
  production file and re-running, not by assumption.
- Catalog inspector on a private fixture is unchanged (v34, 40 tables, 101
  indexes, 8 triggers, `PRAGMA foreign_key_check` empty) — no migration or
  index was added. The reservation lookup now seeks
  `publish_operations_user_account_key_idx (user_id=? AND <expr>=? AND idempotency_key=?)`;
  the pre-fix lookup used `publish_operations_account_idx` only. Bench measured
  the full reservation through the real entry point (new key, in-flight replay,
  failed retry) rather than a standalone SELECT. The experimental queue index
  was not shipped.

## 2026-11-29 — Adversarial audit; five real defects found and fixed

- 44 agents over six lenses (atomicity, transactions, semantics, contract,
  tests, panel) raised 19 findings; 8 survived two independent verdicts and 5
  were real. Two of them were introduced by this very change, which is the
  argument for auditing it at all.
- **A take-over could overwrite its predecessor's outcome** (major, introduced
  here). Reclaim hands one row id to two generations of caller, and
  `FinishPublishOperation` wrote by bare id — the later write silently replaced
  the earlier, so the record could contradict the destination and a retry could
  publish a third time. Reproduced against the real store. Fixed with a
  `reserved_at` ownership stamp (migration 35) that `FinishPublishOperation`
  matches on, returning `ErrPublishReservationLost` to the loser. The reopen
  CAS moved to the same stamp: unlike `updated_at` it is not rewritten by Finish.
- **Marking an answer rounded Telegram's 64-bit ids** (major, introduced here).
  `unrecordedOutcome`/`reclaimedAttempt` decoded the payload into
  `map[string]any`, where every number becomes a float64; `5389472394572394572`
  came back as `…4572394000`. Fixed by splicing the key into the raw JSON.
  `reclaimed` is no longer written into the stored payload at all — the row
  records it — so only the spliced answer can ever be marked.
- **WordPress timeouts were recorded as retryable `failed`** (major), so a retry
  created a duplicate post while the code's own message said "the outcome is
  unknown and is not retried". `wordPressOutcome` now maps a timeout or a
  caller-cancellation to `PublishUnknown`.
- **The reclaimed marker was lost when a take-over's own attempt failed**,
  because a failed attempt stores no result. It is now `reclaimed_attempt` on
  the row, so every later attempt under the key carries the warning.
- **The panel's caveats were unreachable on a full success**: the dialog closed
  and unmounted before `PublishReport` could draw. It now stays open when a
  caveat is present, and the toast carries it.
- Smaller: the web test could not tell the two Persian caveats apart (a swapped
  implementation passed all six); it now asserts a phrase only one of them uses.
  The unrecorded note promised the key could never be retried — untrue after 24h
  — and was reworded.
- Every fix's teeth were checked by breaking it on purpose: dropping the
  `reserved_at` guard, restoring the `map[string]any` round trip, making
  `wordPressOutcome` always `failed`, and swapping the two caveats each fail the
  test that is supposed to catch it.
- Re-verified after: full `internal/channelstore` and `internal/automation/
  publishing` pass; contention and takeover tests pass at `-count=20` and
  `-race -count=5`; `go test ./...` is still byte-identical to the pre-change
  baseline (24 failures); `npm run typecheck` still matches its baseline (4
  pre-existing errors). Nothing committed.

## 2026-11-29 — Workflow publications carry the outcome caveat

- The last open item: a background run's publication row said only whether it
  published. It now also says whether the outcome reached the idempotency
  record (`outcome_recorded`) and whether its key was taken over from an
  abandoned attempt (`reclaimed_attempt`) — migration 36, no index. Both change
  what a retry is safe to do, so both live on the row a retry reads rather than
  only in a log line.
- Deliberately two columns, not a partial-failure code in `LastErrorCode`: that
  column sits on a row whose `Status` is `published`, and a failure code there
  would make a successful publication read as a failure.
- `outcome_recorded` is only computed for a success — the one outcome written
  after the fact and the one a replay would answer from. A failure or an unknown
  outcome is on record by virtue of being written, and the code says so rather
  than trusting `PublishResult.Recorded`, which is undefined for those paths.
- One new test, `TestAWorkflowPublicationKeepsWhatThePublisherSaidAboutItsOutcome`,
  teeth-checked by refusing to persist the flags: it fails with
  `a published row whose outcome is not on record must say so`.
- Verified: migration 36 applies on a fresh fixture (v36, 40 tables, 101
  indexes, 8 triggers, `foreign_key_check` empty); full `internal/channelstore`
  and `internal/automation/publishing` pass; `go test ./...` is byte-identical to
  the pre-change baseline. One full-suite run showed a 25th failure,
  `TestDeleteMessageRejectsUnsupportedIDsBeforeCallingTelegram` in `gotdclient`,
  which took 28s against its usual 3.5s and did not reproduce — it passes alone
  at `-count=3` and in a full re-run. Recorded as an observed flake, not a
  regression; nothing in this change touches that package.

## 2026-12-01 — Workflow destination validation and error toasts prepared

- Graphify and source inspection traced the reported rejection to a missing
  `accountID` in `WorkflowForm`'s JSON serialization. `clientAction` normalizes
  the absent field to empty, then correctly refuses it; the backend independently
  requires the exact account. The shared component and route cover create/edit.
- Confirmed existing notifications are provided by `ToastProvider`/`useToast`
  in the UI package, mounted once by the app root. No dependency/provider is
  needed.
- Added a multiple-channel serialized-destination regression and a regression
  against duplicate inline form-level API errors. The focused runner compiled
  and ran 51 tests: 49 passed, and the two new assertions failed for their
  intended behaviors. No production source changed.
- Handoff `.agents/handoffs/fix-workflow-destination-validation-and-toasts.md`
  is `AWAITING_APPROVAL`; implementation requires explicit approval by name.
- The worktree already contains unrelated publishing/database edits and dirty
  generated embedded-panel assets. Preserve them; no panel asset build was run.
## 2026-12-01 — Channel copy pagination and queue dashboard preparation

- Graphify reported 12,408 nodes / 57,031 edges / 32 communities. Its local
  provenance is stale (`887910f` vs HEAD `384afb0`); queries were treated as a
  map and conclusions verified against source.
- Verified the range-copy flow already persists operation/item rows and uses the
  SQLite automation queue. The defect is that channelcopy calls numbered pages,
  while the Telegram worker translates later page numbers through a volatile,
  shared per-channel cursor. Discovery does not detect repeated pages and can
  interpret an empty response as genuine exhaustion.
- Added `TestCopyDiscoveryDoesNotCompleteAfterRepeatedHistoryPage`; targeted
  command fails on the intended assertion: repeated newest page then empty
  response results in `completed`, total=2, copied=2. No production code changed.
- Verified current operation API is source/channel-scoped and the UI has no
  Copy Queues listing/details route. Handoff
  `.agents/handoffs/channel-copy-pagination-and-queue-dashboard.md` is
  `AWAITING_APPROVAL`; implementation requires explicit approval naming it.

## 2026-12-01 — Prepare safe Channel Copy continuation after unknown outcomes

- Graphify reports 12,408 nodes, 57,031 edges, and 32 communities; saved
  provenance is stale against HEAD. A targeted traversal was noisy, so source
  paths and call behavior were verified directly. The attempted semantic graph
  refresh could not process changed non-code files without a configured
  backend; its incidental cache change was restored.
- Confirmed `copyItemBatch` stops the queue after an unknown publish and
  recovery of an in-flight item marks the whole operation unknown and returns.
  The existing resume path accepts only paused operations, so an unknown
  operation with later pending items cannot currently be resumed.
- Added three queue tests for continuing after unknown/failed items, recovering
  in-flight items while processing pending work, and resuming an existing
  unknown operation without resending sent/unknown items. Focused tests compile
  and fail on those missing behaviors (genuine Red).
- Added document preservation assertions and deterministic source-read,
  destination-refusal, and timeout classification tests; both focused publishing
  tests pass. Existing gotd document-name test was found but not run.
- The exact supplied document's underlying unknown cause remains unverified:
  no worker/RPC/publish detail or live destination observation was provided.
  No production code, database, or Telegram destination was changed or used.
  Handoff `.agents/handoffs/channel-copy-unknown-continuation.md` is `BLOCKED`
  until sanitized lower-level evidence is available for document diagnosis.
# 2026-12-02 — Durable media transfer preparation

Implemented approved queue lease/fencing handoff; targeted queue, queue race,
isolated Go migration runner and focused copy/sending/publishing/webhook suites
passed. Broad Go tests/vet remain blocked by existing unrelated failures;
handoff is VERIFYING, not DONE. No production database or Telegram was touched.

Prepared six focused queue lease/migration test contracts. Tagged queue tests
need the not-yet-existing API; isolated actual Go migration upgrade test is Red
at version 39 and rollback test passes. Eight existing regression assertions
remain Red. Focused handoff now awaits explicit named approval; broad vet is
blocked by unrelated existing test API drift.

Full `go test ./...` failed on expected queue Reds and unrelated existing
hardware/runtime compilation, OpenAPI, workflow fixture and sticker tests.

For focused queue handoff, validated additive columns on isolated populated v39
and tested rollback; documented conservative expired-claim quarantine. Added
queue replay, identity-contract and lease-loss cancellation Red tests. Eight
targeted tests fail as expected; remaining focused tests and approval are open.

Split media work into five handoffs; prepared focused queue-fencing candidate
and added expiry tests for release and failure. Five Red assertions failed
as expected and two existing claim/enqueue tests passed. Discovered that
domain writes and 24-hour publish takeover need explicit safety contracts;
focused handoff remains BLOCKED pending local preparation.

Prepared and isolated-tested a queue-only rebuild candidate against six
same-kind version-39 jobs; prior trigger/index names and row data were retained.
Full migration, ownership trigger, related-record and rollback tests remain.

Started ordered Phase 1: validated partial lease-column and transfer-table SQL
on an isolated actual v39 database; foreign-key and integrity checks clean.
Full migration and populated upgrade validation remain in the handoff checkpoint.

Extended the proposal with chunk/RPC and default settings, added an expired
claim completion Red, and ran a preflight audit. Three Red queue assertions
fail as intended, two existing queue tests pass; schema SQL and acceptance tests
remain incomplete. No production changes.

Continued preparation: refreshed the code graph, documented deployment and a
proposed publication permit/fencing/recovery design, and added an ABA lease
regression. Both targeted queue regressions fail against unchanged production.
The companion handoff lists remaining contract and test gaps; do not claim
implementation readiness.

The user approved the handoff. Implementation preflight reproduced the Red but
is BLOCKED because required discovery, design contracts and tests are incomplete.

Recorded initial cross-cutting findings and a genuine failing SQLite lease
regression in `.agents/handoffs/durable-media-transfers.md`. Existing focused
RPC, channel-copy, publishing and automation-queue suites passed before the new
test. Graphify is stale; full discovery and comprehensive tests remain open.
No production code or live Telegram data changed.
# 2026-12-03 — Document copy deadline investigation

Refreshed the code graph at `3994f63`; identified distinct manual gateway,
RPC client and worker socket deadlines. Added a partial real-uploader multipart
RPC Red: `go test ./internal/rpc -run '^TestProgressingMediaUploadOutlivesOrdinaryRPCBudget$' -count=1 -v`
failed after eight acknowledged parts with HTTP Client.Timeout. The synthetic
uploader size/name matrix passed with
`go test ./internal/rpc -run '^TestPinnedUploaderDocumentSizesAndNames$' -count=1 -v`.
The end-to-end production path, incident timer and actual APK remain unverified;
handoff `.agents/handoffs/fix-document-copy-rpc-deadline.md` is BLOCKED.
# 2026-12-03 — Connected publishing deadline preparation

Added a real publishing → RPC → worker → gotd/tgtest regression: short-budget
case fails after eight part responses, long-budget control succeeds. Four
exact-28,023,134-byte synthetic MIME/name cases passed through big-file upload
and persisted result; actual APK not tested. A delayed sendMedia response is
unknown and does not replay; worker upload rejection invokes no sendMedia.
Misleading failed-upload telemetry is independently Red. Explicit RPC
cancellation and isolated response-header/write-socket deadline controls passed.
Gateway tests fail to compile on existing hardware test API mismatch. Handoff
remains BLOCKED pending stall, shutdown and real manual/bulk entry-point tests
and a finalized bounded-progress contract; no production code changed.
# 2026-12-03 — Document-copy remaining boundaries

Specified worker progress/inactivity, flood-wait, media-RPC and context/server
contracts in `.agents/handoffs/fix-document-copy-rpc-deadline.md`. Actual
account manual route is Red after two simulated progress events; explicit
request cancellation passes. Bulk copy handler progress/cancellation and
existing queue lease-loss controls pass with synthetic collaborators. Actual
worker Serve shutdown is Red for in-flight media cancellation. Tagged proposed
guard/worker server and stalled-upload integration tests await missing APIs and
have not run. Test-only gateway hardware fixture now skips the unavailable
network-counter feature; account gateway test compiles and passes. Original
RPC and connected regressions still fail as expected. No production behavior
changed; handoff remains BLOCKED pending connected lifecycle and safety tests.
# 2026-12-03 — Document-copy handoff readiness audit

Separated executed Reds/controls, missing-API contract tests, unwritten tests,
environment failure and skipped hardware coverage in the existing handoff.
Confirmed current synchronous manual route does not satisfy accepted background
work surviving disconnect; current durable records lack manual edited request
payload. Connected queue ownership-loss cancellation passed, connected worker
shutdown failed as intended, ordinary health timeout passed, unsupported media
deadline controller failed as intended, and real socket pre-acceptance
disconnect control passed. `-gcflags=all=-e` exhaustive diagnostic could not
write harness output due to no space; no passing result claimed. Handoff remains
BLOCKED on the specific durable manual acceptance contract and unwritten safety
tests, not on missing APIs by themselves. No production code changed.
# 2026-12-03 — Scope active upload deadline repair

User deferred durable manual acceptance; current synchronous API retains
disconnect cancellation. Recorded future edited-request persistence gap in
the durable-media design. Connected queue-parent shutdown cancellation passed;
ordinary worker-server deadline contract test is written behind existing missing
seam. Old RPC client passed newly added unresponsive-worker and stalled-body
bounded-wait controls by its existing short total timeout. Exact replacement
stall detection remains an in-scope gap: removing both timeouts without an
alternative can hang, but keeping generic response timeout kills healthy uploads.
No production behavior changed; focused handoff remains BLOCKED pending this
contract and connected daemon/watchdog cleanup coverage.

## 2026-12-03 — Proportionate agent workflows

- Updated agent instructions for authorized bounded Direct Change, proportionate
  discovery and TDD, and the separate high-risk preparation/approval path.
- `git diff --check` passed; application tests and build were not run for this
  instruction-only amendment. No application behavior or live data changed.

## 2026-12-03 — Document-copy Direct Change, incomplete

- Reproduced connected upload timeout after eight of 24 parts, manual request
  deadline, unsupported response controller and connected worker-shutdown reds.
  Corrected upload logs to use gotd acknowledged progress and tied worker HTTP
  request contexts to server shutdown. Telemetry and simulated shutdown
  regressions now pass; connected shutdown and both deadline regressions remain
  red. The required progress watchdog, media transport policy, FLOOD_WAIT
  handling and final-send bound are not implemented.
- `go build ./...`, worker package tests and focused race tests pass.
  `go test ./...` fails with the above regressions and unrelated existing test
  failures; runtime, channelstore and telemetry tests fail to compile.
  `go vet ./...` fails on the same compilation issues. The tagged watchdog
  contract fails to compile due to missing implementation APIs.
- No historical unknown operation was retried and no live Telegram transfer
  was performed. Synchronous manual operations remain non-durable.
# 2026-12-03 — document-copy Direct Change continuation

The connected ordinary-budget upload remains red at eight of 24 parts; no
media RPC timeout was removed. Account manual copy now preserves the request
lifecycle past lookup; focused progress and disconnect tests pass. A
worker-owned two-minute unique-ack watchdog and flood-wait interception are
wired into gotd single-media sends, with a private pre-publication inactivity
code and focused/connected tests. Controlled shutdown was diagnosed using an
HTTP-context observer and a goroutine dump: the test server's blocked part
handler prevented gotd's dropRPC write over net.Pipe. The fixture now withholds
the response without blocking reads and the original 400ms assertion passes.
Focused race tests and production build pass; full suite and vet fail as
described in STATE. No live copy or production data change.
# 2026-12-03 — media execution deadline repair

The private single-media RPC now uses a dedicated immutable transport and
tracked framed liveness, independent acknowledged-part inactivity, and a
bounded final-publication acknowledgement. Added gateway copy write-deadline
handling and daemon lifecycle parent; ordinary control deadlines remain.
Connected ordinary-budget upload now passes all 24 acknowledgements; stalled
worker/body/upload, supported and unsupported deadline control, shutdown,
ownership loss, no-send and no-replay controls pass. Full connected document
fixture matrix passes, as do focused races and production build. Full suite and
vet retain previously observed failures, with no new named failing tests in
comparison. Live APK copying has not been verified.
# 2026-12-03 — document-copy final validation

Connected explicit sendMedia rejection demonstrated a shadowed error could be
returned as success. Fixed the shadow and preserved specific classifications
only for recognized directly received Telegram rejections; uncertain transport
and malformed/no-message-ID media results remain unknown. Converted the
flaky short watchdog progress test to Go synctest virtual time. Watchdog suite
passed 20 repetitions; connected deadline/safety/lifecycle set passed three;
focused race sets passed three. Adjusted three fake successful RPC send results
to carry message IDs. Build, targeted vet, formatting and diff checks pass.
Prior full-suite artifacts remain the baseline; no new full suite run in this
finalization. Manual copy lacks bulk attempt trace IDs, so exact stage and
acknowledged-byte evidence is not guaranteed for a manual live attempt. No live
copy, deployment, commit, push or production database operation was performed.
# 2026-12-04 — Manual copy unknown replay and browser timeout

- Traced account-scoped manual idempotency, preserved unknown replay, and added
  local exact-payload replay/conflict and known pre-publication failure tests.
- Removed the generic browser deadline only for synchronous manual account
  copy; retained caller cancellation and deterministic keys. Focused tests,
  connected gotd deadline controls, UI package typecheck, and web build pass.
- Panel suite and app typecheck report unrelated errors; baseline not rerun.
  Channelstore tests are compile-blocked on missing hardware-network APIs.
  Embedded assets and live systems were untouched. Original delivery and
  message 2934 metadata remain unknown; distinct identical panel intents still
  cannot be distinguished safely by the existing deterministic key.
# 2026-12-04 — Manual-copy panel packaging

- Ran `make build` to regenerate the embedded panel and build the local macOS
  arm64 binary. Confirmed relevant generated files occur byte-for-byte in the
  binary and followed index → manifest → channel-message → account API.
- Focused manual-copy frontend and gateway replay/conflict tests pass. The app
  typecheck and broader panel suite fail; no clean baseline was established.
  The generated mirror includes replacements for unrelated hashed chunks; some
  normalize to the same content and others are not fully attributed.
- Documented historical unknown safety and an authorized isolated verification
  procedure. No deploy, live database changes or publishing were performed.
# 2026-12-04 — Explicit separate copy after unknown

- Added machine-readable unknown replay indication and a per-destination,
  explicitly confirmed separate-copy action with browser-persisted identity.
  New-copy IDs include the new key; existing send-ID derivation is unchanged.
- Focused local gateway, idempotency, Telegram-ID and frontend tests pass.
  App typecheck, broader panel and OpenAPI checks retain reported failures.
  No live operation records or deployment timestamps were inspected.
