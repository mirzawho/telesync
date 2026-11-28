---
task_id: redesign-telegram-account-login-apis
title: Redesign Telegram account and login-attempt APIs
status: VERIFYING
created: 2026-11-25
updated: 2026-11-26
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-25)
---

# Redesign Telegram account and login-attempt APIs

## A. Metadata

See frontmatter. Implementation is complete for the approved scope; regression
verification remains incomplete because the broader dirty-tree suite is red.

## B. Requirements

### Problem

Account lifecycle handlers currently register account listing, account detail,
disconnect/logout/delete, and temporary login attempts beneath
`/api/v1/me/telegram-accounts`. That conflicts with the existing
`/api/v1/telegram/accounts/{account_id}/channels` namespace. The OpenAPI
contract uses generic generated operation IDs, response defaults, and weak
schemas. The frontend centralizes the old routes in `account-api.ts`.

### Desired behavior

- Persistent accounts use `/api/v1/telegram/accounts`; login attempts use
  `/api/v1/telegram/login-attempts`.
- Old `/api/v1/me/telegram-accounts...` routes are not registered and return the
  normal API not-found response.
- Existing owner scoping is retained for accounts and login attempts.
- Login attempt state and account data are represented with concrete schemas;
  login completion identifies the account by its real `account_id`.
- Disconnect, logout, and delete retain their distinct actual semantics.
- Frontend account/login consumers, OpenAPI, Scalar `/docs`, examples/tests, and
  generated/embedded artifacts use the canonical contract.
- Account-scoped channel routes remain unchanged.

### Acceptance criteria

- [x] Canonical account and login-attempt paths/methods are registered; old
      paths return 404 without redirect/alias behavior.
- [x] Account and attempt access remains owner-scoped and foreign IDs do not
      reveal resource existence.
- [x] Start, state read, code, password, cancellation, and successful account
      completion are covered by route tests; secrets remain absent from output
      and diagnostics.
- [x] Disconnect preserves the session while stopping the Runner; logout stops
      the Runner and clears the local session; delete retires the account and
      applies the existing queued-work/session cleanup behavior.
- [x] The login completion UI loads/selects only the account identified by
      `attempt.account_id`, without selecting by list position or server key.
- [x] OpenAPI defines two tags, meaningful stable operation IDs, explicit
      supported status codes, concrete request/response schemas, and useful
      lifecycle descriptions; `/docs` renders that spec.
- [x] Frontend and contract tests use only the canonical routes; no unexplained
      old-route references remain.
- [x] Account-scoped channel operations continue to work.

### Out of scope

- Channel/local API redesign, API versioning, worker architecture, backend
  isolation, unrelated frontend screens, broad cleanup, and migrations unless
  discovery during implementation proves a schema change is required.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `internal/gateway/telegram_accounts.go` | Existing account, login, and nested account-resource HTTP handlers. |
| `internal/gateway/gateway.go` | Route dispatch and authentication boundary. |
| `internal/gateway/accounts.go` | Strong account response DTO and account lookup seams. |
| `internal/accountauth/accountauth.go` | Login attempt states, DTOs, and supported method vocabulary. |
| `internal/accountauth/service.go` | Login lifecycle, ownership, code/password, cancellation, expiry, and account completion. |
| `cmd/telesync/runtime.go` | Stops account Runner and clears encrypted local session material. |
| `internal/channelstore/telegram_accounts.go` | Owner-scoped account storage and soft-delete semantics. |
| `internal/gateway/accounts_authz_test.go` | Existing account ownership, login, account action, and account-scoped channel HTTP tests; assertions currently use old paths. |
| `internal/gateway/telegram_lifecycle_routes_test.go` | New route-contract Red test. |
| `web/apps/web/app/lib/account-api.ts` | Frontend account/login path construction and API wrappers. |
| `web/apps/web/app/components/accounts/account-login-wizard.tsx` | Login lifecycle UI and completion account resolution. |
| `web/apps/web/app/lib/types.ts` | Frontend account and attempt DTOs. |
| `web/apps/web/app/lib/account-api.test.ts` | Frontend canonical route contract tests. |
| `web/apps/web/app/routes/_panel/my-accounts.tsx`, `dashboard.tsx` | Account-list consumers and old-route comments. |
| `web/apps/web/app/components/automation/{webhook-form,workflow-form}.test.tsx` | Account-list endpoint fixtures. |
| `docs/openapi.yaml`, `docs/docs.go`, `docs/openapi_test.go` | Standalone contract, embedded source, and contract validation. |
| `internal/panel/files/` | Embedded production frontend build. |

### Symbols and contracts

- `Server.accounts()` parses `/api/v1/me/telegram-accounts`, derives the owner
  from the authenticated actor, then dispatches the account or nested login
  handlers.
- `Server.accountResource()` uses owner-scoped `Accounts.ByID`. GET returns
  `accountView`; DELETE stops the Runner, soft-deletes the row, clears session
  material, and returns `{deleted,id}`.
- `Server.accountAction()` uses owner-scoped lookup. Disconnect sets status to
  `disconnected` and stops the Runner without clearing session material. Logout
  sets `authentication_required`, stops the Runner, then clears the locally
  persisted session. Neither action currently calls Telegram's remote logout
  method.
- `accountauth.LoginAttempt` supports states `created`, `connecting`,
  `waiting_for_code`, `waiting_for_password`, `waiting_for_qr`, `authorized`,
  `failed`, `expired`, and `canceled`. The public gateway view includes state,
  `next_step`, and `account_id`, but excludes code/password/session state and the
  QR token itself.
- `accountauth.Service.Start()` reserves a stable account ID and immediately
  starts the code/QR challenge. SubmitCode/SubmitPassword transition to
  authorized or password/code-waiting states. Authorization completes the
  pending account before returning the attempt with its `account_id`.
- `accountauth.Service.Status()` and all mutations use `ownedAttempt`; foreign
  and missing attempt IDs map to not-found.
- Cancellation is terminal state `canceled`, closes the temporary auth adapter,
  and releases the pending account reservation; the current handler returns
  HTTP 200 with `{canceled:true,id}`.
- Account deletion is a soft retirement (`deleted_at`, `removed` status); it
  preserves account-linked rows and pauses pending work rather than cascading
  deletion.
- Frontend login completion currently receives `attempt.account_id` and polls
  the caller's account list for an exact ID match. It does not select a different
  account, but should use the canonical account detail operation rather than
  list-then-match.

### Dependencies and call paths

- HTTP → `Server.accounts()` → `accountauth.LoginService` → per-attempt MTProto
  adapter; authenticated user ID is the only owner input.
- HTTP account action → `Accounts.ByID(owner,id)` → `StopAccount`; logout/delete
  additionally call `ClearAccountSession`.
- Authorized login result → `accountauth.Service.applyResult()` →
  `CompletePending(owner,accountID,user)` → gateway callback → Runner handoff.
- Frontend account/login screens → `accountApi` path helpers → `apiRequest`.
- `/docs` serves the standalone `docs/openapi.yaml` embedded by `docs/docs.go`;
  OpenAPI tests validate the contract and references.

### Graphify findings

- `graphify stats` is unsupported by the installed CLI. The saved graph has
  11,333 nodes and is known stale/incomplete (0 useful edges in the repository's
  recorded audits); Graphify query located `internal/login`, frontend login,
  gateway route dispatch, and account-related source nodes. These findings are
  navigation hints only; all facts above were checked against source.
- Graph not refreshed: rebuilding Graphify artifacts in this already heavily
  modified working tree was not considered safe within this preparation.

### Constraints that apply

- `.agents/workflows/prepare-change.md`: tests first, no production edits, then
  handoff and stop. Implementation requires explicit approval naming this file.
- `.agents/skills/tdd-go/SKILL.md`: real behavior-first user-visible Go tests.
- `.agents/skills/api-documentation/SKILL.md`: OpenAPI must match handler
  contracts; test gateway/docs/Scalar.
- `AGENTS.md`: preserve client isolation, owner checks, masking, account-scoped
  channel hierarchy, and update memory state/log before stopping.

### Unknowns / risks

- The worktree already contains extensive user changes across gateway, runtime,
  OpenAPI/docs, frontend, generated assets, and unrelated test files. No changes
  to those existing edits were made. Preflight must review `git status` before
  implementation proceeds.
- Current backend logout is local-session clearing only; remote Telegram
  authorization revocation is not implemented in the inspected handler/service.
  Do not describe it as remote revocation unless an existing supported call is
  found and tested.
- DELETE currently soft-deletes the account before clearing local session
  material. A cleanup failure can therefore produce an error after the account
  is already retired; preserve/report this failure honestly unless a separately
  tested safe ordering is designed.
- The standalone OpenAPI source is currently untracked in this working tree and
  `docs.go` is untracked; preserve both and verify the embed/build generation
  workflow before changing them.
- Existing gateway package has unrelated dirty-tree test/compile failures noted
  in `.agents/memory/STATE.md`; the new focused test compiled and ran, so its
  observed Red is not an infrastructure failure.

## D. Implementation plan

1. **`internal/gateway/gateway.go`, `internal/gateway/telegram_accounts.go`** —
   register `/api/v1/telegram/accounts` and `/api/v1/telegram/login-attempts`
   separately behind the shared auth path; remove dispatch for the old prefix.
   Keep business logic in the existing accountauth/store seams and split HTTP
   routing by resource without duplicating login logic.
2. **`internal/gateway/telegram_accounts.go` and gateway tests** — add canonical
   attempt collection/item routing, use DELETE for cancellation, keep explicit
   code/password body DTOs with strict decode behavior, return account ID on
   authorization, and prove foreign IDs are not-found. Preserve status
   classification and no-secret guarantees.
3. **`internal/gateway/accounts_authz_test.go` and
   `internal/gateway/telegram_lifecycle_routes_test.go`** — move old-path
   positive assertions to canonical routes; add create/status/code/password/
   cancel/authorization, account list/detail/foreign access, disconnect/logout/
   delete, legacy 404, and account-channel regression assertions.
4. **`web/apps/web/app/lib/account-api.ts`, `types.ts`, API tests and consumers**
   — switch path helpers/methods and request/result types; resolve completion by
   GET of `attempt.account_id` only; update old comments and mocks. No
   fallback-to-another-account behavior.
5. **`docs/openapi.yaml`, `docs/openapi_test.go`, embedded docs and examples** —
   replace old paths; add `Telegram Accounts` and `Telegram Login` tags,
   requested operation IDs, concrete DTO schemas, actual explicit statuses, and
   lifecycle descriptions; regenerate/refresh `/docs` artifacts using the
   repository's supported process.
6. **Repository search and validation** — search all old route spellings and
   generated assets; run focused gateway/docs/frontend tests, web typecheck,
   embedded panel build as appropriate, then relevant Go regression/static
   checks. Record failures known to predate this handoff separately.

### Must not change

- `internal/accountauth` state-machine behavior or gotd routing/isolation unless
  an API test establishes a specific existing defect.
- Account-scoped `/api/v1/telegram/accounts/{account_id}/channels/...`
  operation paths.
- Channel/local API contracts or unrelated existing working-tree edits.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `internal/gateway/telegram_lifecycle_routes_test.go` | `TestTelegramLifecycleUsesCanonicalResourceRoutes` | Canonical account collection/detail, separate login namespace, and old route absence. | FAIL (genuine Red; compile succeeds) | `go test ./internal/gateway -run '^TestTelegramLifecycleUsesCanonicalResourceRoutes$' -count=1` |
| `internal/gateway/accounts_authz_test.go` | Existing ownership/login/action/account-channel tests | Move their route paths to the canonical namespace and extend lifecycle assertions. | Existing tests currently target legacy routes; implementation follow-up. | `go test ./internal/gateway -run 'TestEachUserListsOnlyTheirOwnTelegramAccounts|TestOneUserCannotReadAnotherUsersAccountByID|TestOneUserCannotCancelAnotherUsersLoginAttempt|TestAccountScopedChannelRoutes' -count=1` |
| `web/apps/web/app/lib/account-api.test.ts` | Route construction suite | Assert new methods and DELETE cancellation, reject legacy route construction. | Currently asserts old contract. | `node scripts/test-panel.mjs` (from `web/apps/web`) |
| `docs/openapi_test.go` | OpenAPI structural/security tests | Verify canonical paths, operation IDs, tags, request/response schemas, refs, and explicit statuses. | New assertions required. | `go test ./docs -count=1` |

## F. Red-phase evidence

- Command: `go test ./internal/gateway -run '^TestTelegramLifecycleUsesCanonicalResourceRoutes$' -count=1`
- Exit code: `1`
- Failure excerpt:
  ```
  GET /api/v1/telegram/accounts: status = 404, want 2xx
  GET /api/v1/telegram/accounts/{owned-id}: status = 404, want 2xx
  GET /api/v1/telegram/login-attempts/lga_unknown: code = "account_not_owned",
    want "login_attempt_invalid"
  GET /api/v1/me/telegram-accounts: status = 200, want 404
  POST /api/v1/me/telegram-accounts/login/start: status = 503, want 404
  ```
- Why each failure is a genuine Red:
  - Canonical accounts/login attempts are not dispatched to their resource
    handlers.
  - The old account collection remains registered.
  - Old login/start remains routed (503 is the configured-service-unavailable
    response, not route not-found).
  - Test compilation and request execution succeeded against unchanged
    production code.
- Environment/unrelated failures: none for this focused command. Broader
  gateway failures remain as documented in the current dirty `STATE.md` and
  must not be attributed to this task without rerunning.

## G. Implementation instructions

1. Verify authorization explicitly names this handoff before editing production
   code.
2. Read the mandatory implement workflow, this handoff, and TDD/API-documentation
   skills; inspect `git status` because the baseline worktree is heavily changed.
3. Rerun the Red command and compare behavior.
4. Implement §D in order; do not duplicate state-machine/business logic.
5. Record actual results and limitations in §J.

## H. Validation

- Targeted gateway route/ownership/login/account lifecycle tests.
- `go test ./docs ./internal/gateway -run 'OpenAPI|ScalarDocs|TelegramLifecycle|Account' -count=1`
- Frontend panel tests and `npm run typecheck` in `web/`.
- `go test ./...`, `gofmt -l .`, `go vet ./...`, `go build ./...`,
  `git diff --check`, contract/OpenAPI checks, and embedded panel build when
  compatible with the working tree.
- Do not claim unrelated baseline failures are passes or task regressions
  without isolation.

## I. Progress

- [x] Discovery completed
- [x] Plan written
- [x] Tests written (§E)
- [x] Red verified (§F)
- [x] Approved by user
- [x] Implementation started
- [x] Targeted tests passed
- [ ] Regression tests passed (broader existing dirty-tree failures remain)
- [ ] Validation complete → status `DONE`

## J. Final notes

- The user explicitly approved this handoff on 2026-11-25 and directed
  implementation to continue in place, preserving the extensive dirty tree.
- Implemented canonical account routes at `/api/v1/telegram/accounts` and
  login-attempt routes at `/api/v1/telegram/login-attempts`; removed the old
  route dispatch. Login cancellation is DELETE on the attempt resource.
- Added typed HTTP request/response DTOs for lifecycle envelopes and the public
  login-attempt representation. Login completion returns the real
  `attempt.account_id`; the wizard resolves only that account through account
  detail, never by scanning or selecting from the collection.
- Preserved and tested disconnect/logout/delete semantics, owner isolation,
  code/password non-disclosure, old-route 404s, and account-scoped channels.
- Updated the standalone OpenAPI contract with account/login tags, operation
  IDs, explicit responses and lifecycle schemas. Refreshed all 153 embedded
  panel files from the frontend build.
- Passed targeted gateway lifecycle/ownership/account-channel tests,
  `TestOpenAPITelegramAccountAndLoginLifecycleContract`,
  `TestOpenAPIDocumentIsValidAndReferencesDeclaredComponents`,
  Scalar docs tests, full frontend `npm test`, frontend typecheck,
  `go vet ./...`, `go build ./...`, and `git diff --check`.
- `go test ./... -count=1` remains red across unrelated dirty-tree gateway
  authorization, automation, channel, publish/send tests and one gotd sticker
  readback test. The full docs package also fails the existing local-channel
  canonical-path assertions (`/local/channels/{channel_id}` and obsolete
  `/leave`); the focused Telegram lifecycle/OpenAPI contract tests pass.
  `gofmt -l .` reports unrelated existing files only. These failures have not
  been attributed to this change or proven to be baseline.
- No live Telegram login, browser interaction, commit, or push was performed.
