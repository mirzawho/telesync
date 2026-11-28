---
task_id: redesign-telegram-account-profile-management
title: Redesign Telegram account profile, statistics, and logout lifecycle
status: VERIFYING
created: 2026-11-27
updated: 2026-11-27
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-27)
---

# Redesign Telegram account profile, statistics, and logout lifecycle

## A. Metadata

Implementation is partial and in verification. The worktree contains extensive
unrelated user changes; only the task's source/tests/OpenAPI were edited.

## B. Requirements

### Problem

`/admin/accounts` currently repeats username/server/status in the profile,
exposes the opaque account ID with Copy, and offers separate logout and removal
actions. Logout leaves an authentication-required account visible; removal uses
a separate lifecycle. There is no account-scoped operational statistics API or
dialog.

### Desired behavior

- Show a compact Telegram-inspired profile with centered name/avatar and a
  Settings List for username, masked phone, server display name, Telesync-added
  date, and last successful connection. Hide technical identifiers/raw errors.
- Reuse shared UI, APIs, permissions and app-resource patterns. One dialog flow
  replaces profile with statistics and returns to the same profile; every
  logout entry point shares one confirmation and operation.
- Provide real account-scoped statistics, backend aggregation and time ranges.
  Preserve unknown vs zero vs error; do not count retries as sends or claim all
  Telegram messages were read/stored by Telesync.
- Confirmed logout removes the account from the active list, stops only its
  worker, clears Telesync-owned session material and pauses dependent work while
  preserving channels/history and other accounts.
- Preserve owner checks, truthful partial failures, OpenAPI, RTL, keyboard
  access, responsive/dark mode, and existing table layout.

### Acceptance criteria

- [ ] Profile has centered name/avatar with fallback, accurate settings values,
      no duplicated data, and no technical details.
- [ ] Statistics use real durable data, account/owner scoping, backend
      aggregation, pagination and honest loading/empty/error/unknown states.
- [ ] Profile→statistics→back and confirmation work without stacked overlays;
      focus and context are preserved.
- [ ] One confirmed logout lifecycle removes only the selected account from the
      active list and safely handles dependencies, partial failure and retry.
- [ ] OpenAPI, UI, store, gateway, worker/runtime and authorization tests cover
      the new behavior; relevant regression checks pass.

### Out of scope

- Redesign of unrelated account-list columns, channel management, global stats,
  or introduction of parallel channel-management infrastructure.
- Replacing existing telemetry/domain records without evidence they are
  insufficient.
- Mirroring/pruning dirty embedded assets without a safe synchronization plan.

## C. Code discovery

### Relevant files

| Path | Role today |
| --- | --- |
| `web/apps/web/app/components/accounts/account-list.tsx` | Account table, actions, current details content/dialog. Repeats identity/status/server and exposes ID/Copy. |
| `web/apps/web/app/routes/_panel/my-accounts.tsx` | Account route, action dispatch, separate logout/remove requests and confirmation dialogs. |
| `web/apps/web/app/lib/account-api.ts` | Account list/detail and lifecycle helpers. |
| `web/apps/web/app/lib/types.ts` | Frontend Telegram account DTO. |
| `internal/gateway/telegram_accounts.go` | Owner-scoped GET/DELETE and POST disconnect/logout routes. |
| `internal/gateway/accounts.go` | Public account DTO; currently omits created-at and last-disconnected-at, returns server key and raw error code. |
| `internal/channelstore/telegram_accounts.go` | Account, timestamps, sealed session, owner scope, soft-delete; Delete pauses pending jobs and preserves referenced data. |
| `cmd/telesync/runtime.go` | StopAccount removes only selected Runner; ClearAccountSession clears SQLite session then discards that account's local AccountBox. |
| `internal/rpc/rpc.go`, `internal/worker/worker.go` | Profile has name/username but no photo. Worker has channel avatar support, no account avatar/logout operation. |
| `internal/channelstore/connection_telemetry.go`, `migrate.go` | Dirty migration 26 stores account-keyed sampled connection observations; collector uses a 90-day retention policy. |
| `internal/channelstore/send_operations.go` | Durable account-bound send operation with terminal sent/failed/unknown, retry count and timestamps. Retry updates one operation. |
| `internal/channelstore/automation_events.go`, `workflow_runs.go`, `channel_copy*.go` | Selected durable automation/workflow/copy records; not a generic inbox or error log. |
| `web/packages/ui/src/components/*` | Shared shadcn-style primitives over Base UI; `web/` is the real frontend. Build mirror prunes generated embedded files. |
| `.agents/skills/telesync-admin-ui/SKILL.md` | RTL, state, permission, table, UI, and generated-asset contracts. |

### Symbols and contracts

- `AccountDetailsContent()` / `AccountDetailsDialog()` — current profile UI.
- `clientAction()` and `confirmationForAccountAction()` — separate logout and
  removal intents.
- `accountAction()` — owner-loads, stops Runner, then logout sets
  `authentication_required` and clears session; DELETE soft-deletes/pauses work,
  then clears session.
- `ClearAccountSession()` — clears persisted session and discards the
  account-specific local session file; cleanup failure currently returns 503.
- `AccountStore.ByID/ListByOwner/Delete/SetStatus/ClearSession()` — scoped record
  access and active-list lifecycle.
- `ConnectionTelemetrySamples()` — account-keyed internal connection samples;
  current fleet telemetry API does not expose account IDs.
- `SendOperation` — durable operation identity/status; `unknown` means delivery
  is unconfirmed, not failed.

### Dependencies and call paths

- Table action → `MyAccounts.act` → client action → account API → gateway owner
  checks → selected Runner stop + SQLite/session-file operation.
- Statistics should resolve authenticated owner and account before querying
  account-keyed durable records; no frontend log download or Telegram polling.
- Current profile/avatar contract has no personal photo URL or worker retrieval
  operation; channel avatar functionality is not interchangeable.
- Current logout is local worker/session cleanup; source search found no Telegram
  current-session `auth.logOut` call.

### Graphify findings

- Saved graph: 12,408 nodes and 57,031 links, but no graph commit metadata;
  freshness against current HEAD is unverified.
- `graph_stats` is unavailable and `graphify stats` is unsupported. Targeted
  Graphify queries located account details/routes/store, worker lifecycle,
  telemetry and send operations, but yielded broad/noisy locator results rather
  than dependable call edges. Load-bearing facts were source-verified.

### Constraints that apply

- Preparation workflow requires test-first Red, no production edits, and stop
  at `AWAITING_APPROVAL`; implementation requires explicit approval naming this
  handoff.
- Preserve all dirty/untracked user work, especially schema 26/27, telemetry,
  docs/OpenAPI and embedded assets.
- Ownership is enforced in the backend; foreign accounts must remain
  indistinguishable from nonexistent accounts.
- Do not affect another account/shared worker or delete channel registrations,
  Telegram channels, messages, or activity history.
- Route changes require OpenAPI and contract tests; schema changes append a new
  migration after the actual latest version.
- Use shared RTL UI, app-resource/session architecture and meaningful
  loading/empty/error states.
- Update STATE.md and append LOG.md before stopping.

### Unknowns / risks

- A real personal Telegram avatar is absent from current RPC/API. Verify a
  supported gotd/custom backend retrieval and cache/privacy path before
  promising it.
- User asks for Telegram-side logout/revoke, but source currently only stops the
  worker and removes local Telesync session material. Decide/verify use of the
  current-session logout operation per supported backend; never revoke other
  devices or claim remote success based solely on local deletion.
- The database stores account creation/last-disconnect dates, but account DTO
  omits them. Do not confuse Telesync-added time with Telegram authorization.
- Telemetry begins only when collector deployment starts. It is sampled every
  30 seconds, not an exact event stream; public fleet telemetry is anonymous.
- Sends are durable and account-scoped. Incoming reads are live/not stored;
  automation events are a subset, not all incoming messages.
- Send `unknown` is distinct from failure; retries update one operation.
- “Accessible channels” and “active automations” need verifiable definitions
  against the current dirty schema. Existing account channel count is managed
  local registrations, not every Telegram dialog.
- Logout can partially succeed between stopping the worker, soft-delete,
  clearing SQLite session and discarding the local file. Retry/idempotency and
  user-facing state need explicit tests.
- Full test suites have unrelated dirty-tree issues; do not attribute them to
  this work without proof.

## D. Implementation plan

1. **`internal/channelstore`** — add account-scoped range aggregations and
   paginated queries over existing telemetry, send, automation/workflow/copy and
   managed-channel records. Count one send operation once, preserve unknown and
   missing data, use suitable indexes and expose collection-start time. Add a
   migration only if existing sources cannot provide required durable coverage.
2. **`internal/rpc`, `worker`, `gotdclient`, runtime/session** — verify support
   for current-session Telegram logout and personal avatar retrieval. If
   supported, add typed account-isolated operations; remote confirmation must
   precede any success claim. Define a truthful failure/partial-cleanup contract.
3. **`internal/gateway`** — add owner-checked statistics/range and paginated
   activity/error API (reuse existing API conventions); safe status mapping,
   null/empty semantics and partial errors. Unify logout with active-account
   retirement, dependent-job pause, Runner stop and local cleanup; preserve
   channels/history and retry safety.
4. **`docs/openapi.yaml` and contract tests** — document endpoints, ranges,
   pagination, collection coverage, metric definitions, privacy and logout
   partial failures.
5. **`web/apps/web`** — replace details with profile Settings List; add avatar
   fallback; centralize profile/statistics/back/logout dialog flow; add
   account-scoped stats with range, chart/cards/table/channel overview, and
   independent loading/empty/error/retry states. Reuse current list, UI and
   cache; no parallel channel manager.
6. **Tests/validation** — extend store, gateway, runtime/session, API contract,
   and frontend tests for aggregation, idempotency, account isolation,
   navigation, keyboard/RTL/mobile/dark mode, states and logout failures. Run
   targeted checks and full required regressions; inspect embedded assets before
   any mirror operation; update memory records.

### Must not change

- Never expose IDs, session/worker paths, credentials, full phone numbers, raw
  errors or JSON in profile/statistics UI.
- Never count retries as messages, classify unknown delivery as failure, infer
  all incoming Telegram messages, or replace missing values with zero.
- Do not call Telegram merely to render statistics.
- Do not stop shared workers, leave channels, delete local channel/history data,
  affect other accounts, or claim remote logout without confirmation.
- Do not edit applied migrations or overwrite/prune dirty generated assets.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `web/apps/web/app/components/accounts/accounts.test.tsx` | `the account profile is a clean settings list with no technical identity` | Settings values and technical-detail removal. | FAIL (expected Red) | `node scripts/test-accounts.mjs` from `web/apps/web` |
| `web/apps/web/app/components/accounts/accounts.test.tsx` | `the account menu offers only actions appropriate to its real status` | No separate `remove` action. | FAIL (expected Red) | Same |
| `web/apps/web/app/routes/_panel/my-accounts.responsive.test.tsx` | `logout is the only account-removal confirmation; disconnect stays separate` | One confirmation and required Persian copy. | FAIL (expected Red) | `node scripts/test-responsive.mjs app/routes/_panel/my-accounts.responsive.test.tsx` |
| `internal/gateway/account_statistics_test.go` | `TestAccountStatisticsAreOwnerScopedAndValidateTimeRange` | Account scope, default/7-day range, invalid-range rejection and foreign 404. | FAIL (expected Red) | `go test ./internal/gateway -run '^TestAccountStatisticsAreOwnerScopedAndValidateTimeRange$' -count=1` |
| `internal/gateway/accounts_authz_test.go` | `TestLogoutRetiresOnlySelectedAccountAndLeavesOtherAccountsAvailable` | Logout retires only selected account and preserves the same user's other account. | FAIL (expected Red) | `go test ./internal/gateway -run '^TestLogoutRetiresOnlySelectedAccountAndLeavesOtherAccountsAvailable$' -count=1` |

## F. Red-phase evidence

- Before test changes: account suite 142/142 passed; existing focused gateway
  lifecycle/owner tests passed.
- `node scripts/test-accounts.mjs`: 141/143 passed; exactly two new assertions
  failed. Current profile lacks “نام کاربری” and contains technical ID/Copy;
  action model includes `remove`.
- `node scripts/test-responsive.mjs app/routes/_panel/my-accounts.responsive.test.tsx`:
  1/2 passed; the new assertion fails because `remove` still has its own
  confirmation.
- `go test ./internal/gateway -run 'Test(AccountStatisticsAreOwnerScopedAndValidateTimeRange|LogoutRetiresOnlySelectedAccountAndLeavesOtherAccountsAvailable)' -count=1`:
  both new tests fail on behavior assertions and compile successfully. Stats
  subresource returns 405; logout returns `authentication_required` and leaves
  the account active.
- These are genuine Reds against unchanged production code. No environment
  failures occurred. No production code was edited. Scoped `git diff --check`
  passed.

## G. Implementation instructions

1. Verify explicit user approval names this exact handoff; otherwise stop.
2. Read `AGENTS.md`, implement workflow, this handoff, `tdd-go` and
   `telesync-admin-ui` skills.
3. Recheck the extensive dirty worktree. Preserve migration 26/27, telemetry,
   OpenAPI and embedded assets.
4. Rerun §F. Resolve avatar/remote-logout/data-coverage questions before claims
   or production changes.
5. Implement §D in order. Preserve tests unless a demonstrated test bug is
   documented in §J.
6. Update STATE.md/LOG.md with verified and unverified results.

## H. Validation

- Rerun §E and add focused channelstore aggregation/idempotency, RPC/worker/
  runtime/session, authorization, OpenAPI and UI navigation/state tests.
- Run targeted Go/frontend checks, then `go test ./... -count=1`, `go vet
  ./...`, `go build ./...`, OpenAPI tests, frontend panel tests/typecheck/build,
  scoped gofmt/Prettier and `git diff --check`.
- Inspect `web/scripts/build-panel.mjs` effects and git status before any
  embedded-panel build; do not prune dirty assets.
- No live Telegram, browser, or external backend result is claimed in this
  preparation.

## I. Progress

- [x] Discovery completed
- [x] Plan written
- [x] Tests written (§E)
- [x] Red verified (§F)
- [x] Approved by user
- [x] Implementation started
- [x] Targeted tests passed for the implemented slice
- [ ] Regression tests passed
- [ ] Validation complete → status `DONE`

## J. Final notes

This dirty checkout reaches migration 27. Migration 26 already stores account-
keyed sampled connection telemetry; use it as an internal source without
pretending it provides pre-deployment history or exact disconnect events.
Durable send and selected automation/copy records provide partial operational
history, not a complete inbox or generic error log. The main unresolved risks
are remote Telegram logout confirmation, personal account-avatar retrieval, and
truthful definitions/availability for accessible-channel and active-automation
metrics.

### Implementation progress and deviations (2026-11-27)

- Implemented the safe profile settings list, added `created_at` and
  `last_disconnected_at` to the account DTO/OpenAPI, and removed the technical
  ID/copy/status duplication from the profile. The avatar remains the existing
  neutral fallback: a real personal-photo fetch path is not established.
- Added `GET /api/v1/telegram/accounts/{account_id}/stats` with owner lookup
  before aggregation, `24h`/`7d`/`30d` ranges, durable per-account send outcome
  counts and sampled connection counts/coverage start. Unknown send outcomes
  remain a separate count; no retries are counted as sends. The UI has
  range-selection, loading/error/retry/empty-data states and shows the limited
  collection coverage. This is a summary only: no paginated activity/error
  feed, time-series chart, accessible-channel overview, or automation metrics
  have been implemented.
- Unified UI retirement entry points and made POST `/logout` use the
  owner-scoped soft-retirement lifecycle: stop selected Runner, clear its local
  session material, then soft-retire/pause dependent pending jobs. Channels and
  historical rows are retained. Cleanup failure leaves the record available
  for retry. This deliberately does not call Telegram's remote logout method
  and does not revoke other Telegram devices; confirmation and OpenAPI say this.
- Focused account, gateway, store, and selected OpenAPI checks passed; `go
  build ./...`, `go vet ./...`, frontend account/responsive tests, and frontend
  production build passed. Full Go suite and full web typecheck do not pass in
  this heavily modified checkout (details to be updated after full Go run).
- Full `go test ./docs` currently fails `TestOpenAPILocalChannelsUseCanonicalResourceRoutes`
  because dirty OpenAPI lacks several canonical local-channel paths; focused
  OpenAPI parse/lifecycle checks pass.
- Full `go test ./... -count=1` completed and failed in `docs`,
  `internal/gateway`, and `internal/gotdclient`. Gateway failures span legacy
  routes, authorization, local channels, automation, publishing, and dashboard
  stats; gotdclient fails the sticker/readback fixture. The new focused
  account-statistics/logout tests pass. No baseline full-suite run in this
  exact dirty checkout is available to attribute those failures.
- `go test ./internal/gateway -count=1` has numerous failures across existing
  unrelated authorization, local-channel, automation, and publishing tests.
  The focused new account/statistics/logout tests pass.
- `npm run typecheck` reports only the existing unrelated
  `WorkflowDraft.sourceChannels` test-fixture errors at
  `workflow-form.test.tsx:278,297`; the account route/component emits no TS
  errors.
- `npm run build` completed, but subsequent status showed concurrent
  modifications to `internal/panel/files` (old assets deleted/new assets and
  index changed). No build-panel mirror was run by this task. These generated
  assets are user-owned dirty work and were left untouched.
- Remaining acceptance items include a real avatar source, remote-session
  logout semantics decision, detailed time-series/activity feed, pagination,
  channel/automation metrics, richer charts, UI integration tests for the
  stats pane/flow, and full regression verification. Handoff remains VERIFYING
  and must not be marked DONE.
