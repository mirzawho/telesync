---
task_id: telegram-account-identity-resolution
title: Resolve, persist, synchronize, and display Telegram account identity
status: IMPLEMENTING
created: 2026-11-28
updated: 2026-11-28
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-28)
---

# Resolve, persist, synchronize, and display Telegram account identity

## A. Metadata

Prepared under `.agents/workflows/prepare-change.md` and explicitly approved by
the user on 2026-11-28. Implementation is in progress; the account-avatar
download/cache/authorization path remains outstanding.

## B. Requirements

### Problem

Statistics uses persisted account metadata, but older or incomplete records have
no display name or username. `internal/telemetry/operational.go` turns that case
into the literal `حساب تلگرام`; the stats page uses that value as the card and
overview-row title and derives its avatar fallback from the same text.

### Desired behavior

- Read the authenticated Telegram identity from the same active account
  session; never infer it from the panel user, connection owner, server, or
  channel member.
- Persist the latest valid profile per opaque connection/account identity,
  retaining the previous snapshot when a refresh fails or the worker stops.
- Refresh after successful authorization/connection and periodically or on a
  supported self-profile update, never per statistics page request.
- Backfill existing eligible sessions without a new login. Keep historical
  identity available while disconnected.
- Add a permission-checked, cached account-avatar response; no credentials or
  session material may cross the API boundary.
- Provide one frontend identity resolver/component used by Overview and
  Telegram statistics. It shows real profile details where available and a
  distinct connection fallback otherwise; never title an individual account
  with a generic Telegram label.
- Keep stats identity joins on the authoritative opaque account/connection
  relation; retain current per-owner and `stats.view_all_resources` scoping.
- Preserve the current masked-only phone contract unless an explicit
  authorization policy for unmasked phone display is established.

### Acceptance criteria

- [ ] Name, username, Telegram user ID, masked phone, server and connection are
  associated with the correct account and returned additively by statistics.
- [ ] A failed refresh never clears the last valid identity or avatar.
- [ ] Existing authorized sessions can populate missing identity without
  login/session recreation.
- [ ] Avatar downloads are session-isolated, cached, lazy in the UI and
  permission-checked.
- [ ] Overview and Telegram tabs render identical account identity through one
  shared component; duplicate names and same-server sessions remain distinct.
- [ ] Missing profile information falls back to Telegram ID or opaque
  connection pseudonym, not a generic account label.
- [ ] No per-page profile requests, N+1 stats lookup, or secret leakage.
- [ ] Tests, API contract checks, Go build/tests, and frontend typecheck/build
  pass; browser screenshots are captured if a browser session is available.

### Out of scope

- Redesign of the existing Statistics page beyond its account identity area.
- Changing Telegram login/session authorization policy.
- Exposing unmasked phone numbers or backend endpoints/keys as secrets.
- Changing account visibility or statistics permission semantics.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `internal/gotdclient/manager.go` | `refreshAccount` calls `api.Self` on the manager's live session; `acceptRemoteUser` verifies `RemoteUserID` before setting ready/account state. |
| `internal/worker/worker.go` | `Profile` returns authorized ID, first/last name and username from worker status. |
| `internal/rpc/rpc.go` | RPC `Account`/`Profile` DTO currently carry user ID, first name, last name and username, but no phone/photo/profile timestamp. |
| `internal/channelstore/telegram_accounts.go` | Existing account record stores remote ID, username, combined display name and masked phone; login completion writes them. No profile-update method or photo/profile-updated field was found. |
| `internal/telemetry/operational.go` | Builds statistics rows from the account inventory; `accountDisplayName` falls back to the generic Persian label. Uses hashed `connection_id`; does not return Telegram user ID or avatar URL. |
| `internal/gateway/stats.go` | Reads account inventory and telemetry, scopes inventory by owner or `stats.view_all_resources`, joins samples by `account.ID`, and emits stats without querying Telegram. |
| `internal/gateway/accounts.go` | Existing account API exposes remote ID, remote username/display name, masked phone, status and server key to the owner-scoped account endpoint. |
| `internal/avatarcache/` and `internal/gateway/channels.go` | Existing persistent avatar cache and authenticated channel-avatar pattern; its current key/ref contract is channel-oriented and must not be assumed to be account-safe without a test. |
| `web/apps/web/app/components/accounts/account-option.tsx` | Existing shared `TelegramAccountIdentity` is for owned-account selectors, but currently has only name/username/server/status and a generic option-label fallback; no photo or initials resolver. |
| `web/apps/web/app/lib/telegram-account.ts` | Existing account labels/status helpers; `accountTitle` currently falls back to server label and is distinct from stats telemetry identity. |
| `web/apps/web/app/routes/_panel/stats.tsx` | Current untracked worktree version renders Overview and Telegram account identity independently; generic fallbacks remain in several places and card avatar is a text initial only. |
| `web/apps/web/app/lib/types.ts` | `TelemetryConnection` has display name, username, masked phone and server name, but no Telegram ID, avatar URL, or profile-updated timestamp. |
| `docs/openapi.yaml` | Telemetry contract documents generic fallback and omits the Telegram ID/avatar fields. Additive contract change requires update and contract tests. |
| `internal/telemetry/telemetry_test.go` | Existing identity serialization test; a new behavior-first fallback test was added and fails against current code. |

### Symbols and contracts

- `Manager.refreshAccount(ctx)` calls `api.Self` using the active gotd client.
- `Manager.acceptRemoteUser(user, dc)` fails closed unless Telegram's user ID
  matches the persisted expected ID.
- `Service.Profile(ctx)` returns the authorized account as `rpc.Profile.User`.
- `Store.CompletePending` saves initial auth identity. `Store.Ensure` does not
  overwrite an already-authorized account on later login, and no identity
  refresh/update API was found.
- `telemetry.OperationalDashboard(accounts, samples, ...)` associates data by
  account ID. `safeConnectionID` hashes the database account ID for stats
  responses.
- `GET /api/v1/local/stats/telemetry` already returns only the caller's accounts
  by default; `stats.view_all_resources` widens this to all accounts.
- `GET /api/v1/local/telegram/accounts` returns per-owner account identity and
  masked phone; it is separate from statistics.
- gotd avatar retrieval currently has a channel-photo path; no self-user
  profile-photo downloader or account-avatar endpoint was found.

### Dependencies and call paths

- Authorization: `gotd Self` → accountauth authorized identity →
  `CompletePending`/`telegram_accounts` → owner-scoped account API.
- Live worker status: `Manager.refreshAccount` → `acceptRemoteUser` →
  `tgapi.Account` → `worker.Service.Profile` → RPC.
- Statistics: SQLite account inventory + persisted telemetry samples →
  `gateway.statsTelemetry` → `telemetry.OperationalDashboard` →
  JSON telemetry endpoint → frontend `TelemetryConnection` →
  `OverviewSummary` / `ConnectionCard`.
- Important gap: worker profile data is available over RPC, but statistics
  doesn't read it and identity updates after initial authorization are not
  persisted. Statistics must remain read-only with respect to Telegram and
  must not call `Self` per request.
- Existing channel avatar: authenticated local/channel route → worker RPC
  `Avatar` → persistent `avatarcache`; user-account avatar needs its own
  account-scoped permission/cache key and must not reuse a channel reference.

### Graphify findings

- `graph_stats` reports 12,408 nodes, 57,031 edges, 32 communities (92%
  extracted, 8% inferred).
- Targeted queries located `Manager.refreshAccount`, worker `Profile`, account
  storage, stats gateway and UI identity helpers. The graph's exact build commit
  and freshness against this heavily modified worktree could not be verified;
  code facts above were checked against current source instead.

### Constraints that apply

- Use behavior-first Go tests, real store and `tgtest.Server`/existing worker
  seams; no mocking framework.
- Keep official/custom MTProto isolation; account profile/avatar requests use
  the existing account's session only.
- Keep reads side-effect-free, deny-by-default authorization, and account
  ownership scoping. Never expose session strings, auth keys, API hashes,
  passwords, OTP, tokens or raw free-text errors.
- Additive API contract changes update `docs/openapi.yaml` and contract tests.
- Use the shared panel account component/helpers; preserve RTL and mixed-script
  directionality. Do not rebuild embedded panel assets without inspecting the
  dirty generated directory.
- The worktree already contains extensive untracked/modified work, including
  Statistics backend/frontend files and generated panel assets. Preserve all of
  it; the only preparation test edit is appended to the existing untracked
  `internal/telemetry/telemetry_test.go`.

### Unknowns / risks

- The current account schema contains a combined display name, masked phone,
  username and remote user ID but not separate first/last name, profile photo
  metadata, or a profile-updated timestamp. Decide whether to add these fields
  or keep a normalized identity snapshot without duplicating existing data.
- `ListOperationalAccounts` and legacy/quarantined-account lifecycle need
  inspection before defining which old sessions can be safely backfilled.
- Worker/supervisor/runtime have no verified profile-update callback in this
  discovery. Choose a bounded refresh hook that survives reconnects, is
  configurable, and does not block readiness or stats reads.
- gotd self-photo location/download semantics and update events for the
  authenticated user's own profile need confirmation with gotd v0.162.0 and
  `tgtest.Server`; don't assume channel-photo code works for a user photo.
- Existing `accountView` exposes `server_key` while stats deliberately omits it.
  The request asks for server key, but the stats API contract says it is not
  returned. Treat exposure as additive and permission-scoped; confirm no
  deployment-specific key contains sensitive material before changing this.
- The Graphify snapshot freshness is uncertain and the worktree is heavily
  dirty; implementation preflight must inspect status and avoid mixing existing
  changes.
- Normal `go test ./internal/telemetry` is currently blocked at compile by the
  pre-existing untracked `internal/telemetry/hardware_test.go`, which references
  hardware symbols absent from current source. A narrow Go overlay excluding
  only that unrelated test was used to establish the Red below.

## D. Implementation plan

1. **`internal/channelstore/telegram_accounts.go` + migration and tests** — add
   an owner/account-scoped profile update operation that validates the remote
   user ID against the account, updates only fields present in a successful
   profile, stores a profile-updated timestamp and avatar version/reference,
   and preserves the last valid snapshot on failed/partial refresh. Add restart,
   changed-username/name, user-mismatch, disconnected and rollback/preservation
   tests. Do not edit an applied migration.
2. **`internal/gotdclient/` + `internal/tgapi/`** — extend the active-session
   self profile to include Telegram ID, first/last/full name, username, phone
   where Telegram returns it, and self-photo metadata. Download a user photo
   through the same manager/session. Use tgtest for no-photo, changed-photo,
   failure and identity-mismatch behavior.
3. **`internal/rpc/`, `internal/worker/`, `internal/supervisor/`,
   `internal/runtime/`, `cmd/telesync/runtime.go`** — carry the safe profile
   across RPC and synchronize it after successful connection/reconnect and on a
   bounded configurable interval (plus a self-update event only if supported).
   Backfill existing eligible accounts from active sessions. Profile failure
   must not fail an otherwise healthy connection or erase stored identity.
   First establish the narrow lifecycle callback/runner seam; don't fetch on
   the stats route.
4. **`internal/avatarcache/` + `internal/gateway/` + tests** — add an
   account-scoped cached avatar route using the authenticated account session
   and opaque account ID/cache key. Check the same owner/all-resources policy as
   statistics, return not-found for inaccessible accounts, and never include
   credentials. Test cache hits, profile-photo changes, missing photo, errors,
   ownership, all-resources permission and no worker/session fallback.
5. **`internal/telemetry/operational.go`, `internal/gateway/stats.go`,
   `docs/openapi.yaml`, contract tests** — expose one additive account identity
   shape per stats row, including stable connection identity, profile fields,
   masked phone, avatar URL, server name/key as approved, profile-updated time
   and connection status. Preserve account-ID joins, avoid N+1 queries, and use
   connection/Telegram-ID fallbacks with no generic identity label. Add tests
   that prove owner scoping and no secret/private-field exposure.
6. **`web/apps/web/app/lib/types.ts`, account identity helper/component, and
   `stats.tsx`** — extend the shared `TelegramAccountIdentity` (or a
   presentation adapter to it) with Default/Compact/Detailed modes, initials,
   lazy avatar loading/error fallback and distinct Connection-ID fallback.
   Use exactly that identity data/component in Overview and Telegram cards.
   Test Persian/English names, username/phone fallbacks, duplicate names,
   duplicate sessions, no photo, photo failure, no identity, and matching
   rendering in both tabs.
7. **Validate and record** — run changed package tests, focused gateway/API
   contract tests, frontend panel tests/typecheck/build, `gofmt`, `go vet`,
   `go test ./...`, `go build ./...`, and `git diff --check`; report pre-existing
   dirty-tree failures accurately. Capture both tab screenshots only if browser
   tooling/session is available. Update STATE/LOG and this handoff after
   explicit approval and implementation.

### Must not change

- Do not call Telegram from Overview/Statistics loaders or per card render.
- Do not match stats to accounts by username, phone or server key.
- Do not map a new profile to a different account when Telegram user ID changes;
  fail closed and preserve mismatch protection.
- Do not replace the existing masked-phone policy with a raw number.
- Do not alter custom-backend endpoint/key isolation, account visibility, or
  stats permissions.
- Do not edit other dirty/untracked source or generated panel files except
  specific implementation files authorized by this handoff.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `internal/telemetry/telemetry_test.go` | `TestOperationalDashboardUsesDistinctConnectionFallbackWhenIdentityIsMissing` | Assert a profile-less account gets a unique connection identity, not the generic label. | FAIL (genuine Red, with narrow overlay) | `go test -overlay=/private/var/folders/bf/3vs5mcfd79b4gpgd0qxln7dw0000gn/T/opencode/telemetry-test-overlay/overlay.json ./internal/telemetry -run '^TestOperationalDashboardUsesDistinctConnectionFallbackWhenIdentityIsMissing$' -count=1` |
| `internal/channelstore/telegram_accounts_test.go` | `TestAccountProfileRefreshPersistsOnTheSameSessionAndRejectsIdentityChanges` | Durable profile refresh, partial-value retention and mismatch protection. | PASS with hardware-test overlay | `go test -overlay=... ./internal/channelstore -run '^TestAccountProfileRefreshPersistsOnTheSameSessionAndRejectsIdentityChanges$' -count=1` |
| `internal/gotdclient/*_test.go` | New self-profile/photo tgtest cases | Same-session GetSelf/profile photo download and failure behavior. | Not written | `go test ./internal/gotdclient -run 'SelfProfile|SelfAvatar' -count=1` |
| `internal/gateway/*_test.go` | New identity/avatar stats authorization cases | API identity fields, privacy, cache and account-level authorization. | Not written | `go test ./internal/gateway -run 'Stats.*Identity|AccountAvatar' -count=1` |
| `web/apps/web/app/routes/_panel/*stats*.test.tsx` | New shared identity assertions | Identical identity and correct fallbacks across Overview/Telegram. | Not written; production build passes | `node scripts/test-panel.mjs` |

## H. Implementation progress (2026-11-28)

- Implemented schema migration 34, account profile persistence, optional-field
  retention, Telegram user-ID mismatch protection, and initial/periodic syncing
  through the existing account worker `Profile` RPC. Statistics remains read-only
  and now emits Telegram user ID, first/last name and profile synchronization
  time. The generic identity fallback is now a hashed connection pseudonym.
- Updated the OpenAPI/type contract and rendered Overview/Telegram through one
  shared Statistics identity component. No avatar URL is emitted yet.
- Deployment surfaced a Runner startup scan mismatch because the account query
  still selected 19 columns after `scanAccount` added four profile destinations.
  Added those columns to `runnerAccountColumns`; the Runner listing test
  reproduced the exact error before the fix and passes afterward.
- Focused channelstore/telemetry/docs tests pass with a temporary overlay for
  unrelated hardware-test compile drift; `go build ./...` and `npm run build`
  pass. Typecheck and broader gateway tests remain blocked by unrelated dirty
  channel-dialog/hardware/permission assertions.
- Still required before completion: same-session self-photo metadata/download,
  account avatar cache/permission-checked route and API contract, tests for that
  path and shared UI fallbacks, focused full regression checks, and optional
  browser screenshots. Do not mark acceptance complete until these are verified.

## F. Red-phase evidence

- Command:
  `go test -overlay=/private/var/folders/bf/3vs5mcfd79b4gpgd0qxln7dw0000gn/T/opencode/telemetry-test-overlay/overlay.json ./internal/telemetry -run '^TestOperationalDashboardUsesDistinctConnectionFallbackWhenIdentityIsMissing$' -count=1`
- Exit code: `1` (expected: new identity fallback assertion fails).
- Failure excerpt:
  ```
  identity fallback = "حساب تلگرام" / "حساب تلگرام",
  want distinct connection label "Connection: connection-fda9afbd4ef8d424e387a9f23673458e"
  ```
- Why this is a genuine Red:
  - The added test compiles and executes the current stats identity mapping; the
    assertion fails because production currently emits the generic label where
    an account-specific fallback is required.
- Environment/unrelated failures:
  - Without overlay, package test compilation fails in the pre-existing
    untracked `internal/telemetry/hardware_test.go` due unknown
    `HardwareReading.NetworkCounters`, `channelstore.NetworkCounterSnapshot`
    and `channelstore.NetworkInterfaceCounter`. The overlay replaces only that
    unrelated test file with an empty package declaration; no production source
    or the new identity test is excluded.

## G. Implementation instructions

1. Verify explicit approval names
   `.agents/handoffs/telegram-account-identity-resolution.md`; otherwise stop.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this handoff,
   `.agents/skills/tdd-go/SKILL.md`, and
   `.agents/skills/telesync-admin-ui/SKILL.md`.
3. Inspect `git status` and preserve the extensive existing worktree. Confirm
   each implementation/test target still exists and rerun the §F Red command.
4. Implement §D in order; extend tests behavior-first, without weakening the
   Red assertions. Resolve §C unknowns against actual gotd/runtime seams.
5. Update the OpenAPI contract and contract tests for response additions.
6. Run §H and record actual results in §J and `.agents/memory/STATE.md` /
   `.agents/memory/LOG.md`.

## H. Validation

- Targeted: the §E package commands, Go avatar/gateway and worker/RPC tests, and
  `node scripts/test-panel.mjs`.
- Regression: `go test ./...`; `npm run typecheck` and `npm run build` in
  `web/apps/web`.
- Static/contracts: changed Go `gofmt`, `go vet ./...`, `go build ./...`,
  OpenAPI contract tests, and `git diff --check`.
- Done when: §B acceptance criteria are checked, targeted and regression
  outcomes are recorded accurately, and both statistics tabs have browser
  evidence if a browser session is available.

## I. Progress

- [x] Discovery completed
- [x] Plan written
- [x] Tests written (§E; one behavior test)
- [x] Red verified (§F)
- [x] Approved by user
- [x] Implementation started
- [ ] Targeted tests passed
- [ ] Regression tests passed
- [ ] Validation complete → status `DONE`

## J. Final notes

Preparation only. No production code, database migration, API, frontend, or
generated asset was changed. The new test is in the existing untracked telemetry
test file. Full Red coverage for persistence, lifecycle refresh, avatar
authorization/cache and shared UI remains for the implementation phase; do not
claim those acceptance criteria are implemented.
