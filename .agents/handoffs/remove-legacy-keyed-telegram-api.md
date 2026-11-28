---
task_id: remove-legacy-keyed-telegram-api
title: Remove legacy key-based public Telegram routes
status: BLOCKED
created: 2026-11-25
updated: 2026-11-25
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-25)
---

# Remove legacy key-based public Telegram routes

## A. Metadata

Approved by the user on 2026-11-25. The preparation regression is intentionally
Red; implementation may proceed under this handoff only.

## B. Requirements

### Problem

The gateway still dispatches public `/api/v1/telegram/{key}/...` requests and
uses `accountResolver.Resolve(owner, serverKey)` to choose a caller-owned
Telegram session. The account-scoped route family already names
`/api/v1/telegram/accounts/{account_id}/...`; a configured connection key must
not select a personal session.

### Desired behavior

- No `/api/v1/telegram/{key}/...` operation is dispatched; representative paths
  return the regular `404 not_found` envelope without invoking a worker.
- Supported account-scoped Telegram routes continue to use explicit,
  owner-checked `account_id`; disconnected, missing, and foreign accounts never
  select another session.
- Remove compatibility-only server-key-to-account resolution and keyed-only
  handlers/DTO behavior, but retain internal configuration, routing, persistence,
  and server-key metadata that still identify a connection/backend.
- Remove the legacy paths and now-unused OpenAPI components; retain
  `/api/v1/telegram` server/configuration inventory.
- No frontend consumer or current user documentation instructs callers to use
  key-based Telegram session URLs.

### Acceptance criteria

- [ ] All legacy methods/paths from the task baseline and any additional
  discovered public key-scoped paths cease dispatching.
- [ ] Account-scoped route, ownership, authorization, and no-fallback tests pass.
- [ ] No resolver can select a Telegram account from a server/client key for a
  public session operation.
- [ ] OpenAPI validates, contains no legacy paths or unused components, and
  still documents the account-scoped API and server inventory.
- [ ] Frontend session requests use explicit account IDs where a supported
  account-scoped operation exists; no implicit account selection is introduced.
- [ ] Current docs/examples are corrected; historical notes are clearly
  distinguished from active instructions.
- [ ] Official/custom configuration and backend isolation remain intact.
- [ ] Formatting, relevant Go tests, OpenAPI contract tests, web tests/typecheck
  when changed, and the practical broad suite are reported accurately.

### Out of scope

- API hierarchy redesign, renaming `/api/v1/local`, database/schema changes
  unless demonstrably required, panel redesign, and changes to official/custom
  MTProto configuration or routing.
- Removing `server_key`/`client_key` as backend configuration or persistence
  identity.
- Adding compatibility redirects, aliases, or error behavior.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `internal/gateway/gateway.go` | `serveAPI` currently dispatches every `paths` prefix to `serveTelegram`; that entry point parses the key, resolves an account, selects an account worker, then calls the shared `routeTelegram`. The shared dispatcher also serves the account-scoped family. |
| `internal/gateway/telegram_accounts.go` | `accountResources` parses explicit account IDs, currently permits channels/copy, owner-checks through `resolveAccount`, selects the owner’s account worker, and reuses `routeTelegram`. |
| `internal/gateway/accounts.go` | Contains `accountResolver`, `storeAccountResolver`, `NewStoreAccountResolver`, key-to-account `Resolve`, `resolveAccount`, an unused `legacyChannelAccess`/`LegacyAccountLookup` declaration, shared store scoping, and response route-selector helpers. |
| `internal/accountauth/accountauth.go` | `AccountResolver` and selection/no-eligible errors are only referenced by the gateway compatibility resolver and runtime wiring in the inspected Go search. Confirm all references before deleting. |
| `internal/runtime/runtime.go` | Wires `gateway.NewStoreAccountResolver`; account worker registry remains needed for explicit account routing. |
| `internal/gateway/accounts_authz_test.go` | Has three tests asserting key-to-owner resolution/ambiguity/no-other-owner selection. The new `TestLegacyKeyedTelegramRoutesAreNotRegistered` is Red. The same file has account ownership and explicit-account regressions that must remain. |
| `internal/gateway/account_resolver_internal_test.go` | Tests only `NewStoreAccountResolver` and its key-based selection behavior; candidate for removal when the resolver is removed. |
| `internal/gateway/gateway.go`, `accounts.go`, `auth.go`, `channels.go`, `edit.go`, `send.go`, `delete_message.go`, `channel_creation.go`, `publish.go` | Shared dispatch, selector/URL/DTO compatibility behavior and keyed-route comments. Preserve code used by account routes; remove key-only branches and stale route wording. |
| `docs/openapi.yaml`, `docs/openapi_test.go` | Current YAML includes all 20+ key-scoped operations; the existing route inventory test positively expects `/api/v1/telegram/{key}/health`. Both files are uncommitted user work; preserve their other changes while updating. |
| `web/apps/web/app/components/message-card.tsx`, `web/apps/web/app/components/channel-explorer/message-item.tsx` | Custom emoji URL builders still use a client key. Current account-resource pre-dispatch accepts channels/copy only, so account-scoped custom-emoji availability is an implementation/product decision; do not silently invent a replacement contract. |
| `web/apps/web/app/lib/account-api.ts`, `channel-message-api.ts`, account/channel/publish/automation route and component files | Existing supported channel/send/edit/copy flows already build explicit account-scoped URLs; `client_key`/`server_key` also remain in channel metadata, automation persistence, and account selection for valid backend identity purposes. |
| `PROJECT_BRIEF.md`, `TASKS.md`, `docs/CHANNELS.md`, `docs/AUTOMATION.md`, `docs/MIGRATION-V0.0.5.md`, `TELESYNC_SYSTEM_KNOWLEDGE.md`, `.agents/memory/*`, historical handoffs | Mixed active instructions, historical snapshots, and backend terminology. Classify individually; update active docs, avoid rewriting archival records unless they misrepresent current supported behavior. |
| `internal/channelstore/telegram_accounts.go`, migrations/tests, `internal/channelstore/register_account.go` | `ResolveLegacy` and quarantined legacy data/adoption preserve migrated data. These are persistence/migration concepts, not the public gateway resolver; retain unless reference analysis proves otherwise. |

### Symbols and contracts

- `Server.serveAPI` — `strings.HasPrefix(path, paths)` is the legacy public
  route registration point. Removing this dispatch lets unknown API paths reach
  normal `notFound`.
- `Server.serveTelegram` — legacy key parsing and key-to-account resolution
  entry point; no account-scoped caller uses it.
- `Server.routeTelegram` — shared implementation called by
  `accountResources`; preserve its account-scoped business operations and
  refactor any response/path selector that has become key-only.
- `Server.resolveAccount` — explicit account branch performs owner-scoped
  `Accounts.ByID`; implicit branch invokes `Resolver.Resolve`. Split/remove the
  implicit branch so account routes no longer require a compatibility resolver.
- `Server.accountResources` — only supported session-operation entry point
  discovered; requires explicit account ID before selecting the worker.
- `accountRouteIDForResponse` / `routeSelectorOf` — retain account-aware URL
  and response identity behavior; remove legacy-only behavior after checking all
  callers.
- `accountResolver.Resolve` currently selects exactly one eligible account by
  `(owner, server_key)`, returns selection-required for ambiguity, and is a
  compatibility account-selection abstraction, not valid for public session
  operations after this change.

### Dependencies and call paths

- Legacy: `serveAPI` → `serveTelegram` → `resolveAccount(owner, key, "")` →
  `accountScopedWorkers(owner).Worker(accountID)` → shared `routeTelegram`.
- Supported: `serveAPI` → `accountResources` → `resolveAccount(owner, "",
  accountID)` → owner-scoped account worker → shared `routeTelegram`.
- Account route selection is backed by `AccountStore.ByID(owner, accountID)`;
  worker lookup is narrowed to the authenticated owner. Keep these checks and
  existing account-scoped no-fallback tests.
- Runtime currently wires both account worker registry and the resolver;
  remove only the resolver wiring/dependency, not the account registry.
- Public `GET /api/v1/telegram` is registered separately as server inventory and
  must remain.

### Repository-wide classification (initial pass)

- **Public legacy HTTP API:** `internal/gateway/gateway.go` dispatcher and
  `routeTelegram` compatibility entry; all `/api/v1/telegram/{key}/...`
  OpenAPI entries; route builders and tests that request those paths.
- **Compatibility layer:** gateway `storeAccountResolver`/implicit
  `resolveAccount` branch; runtime resolver wiring; keyed route-selection
  response behavior; legacy route-specific tests. `legacyChannelAccess` /
  `LegacyAccountLookup` currently appear declaration-only in gateway search.
- **Frontend consumer:** custom-emoji URL builders in `message-card.tsx` and
  `message-item.tsx` use a key. Other inspected message/channel/create/join/
  publish/edit flows already use explicit account routes or local APIs.
- **Documentation/example:** active current brief/tasks/channels docs and system
  knowledge contain stale route instructions. OpenAPI is the active contract.
  `.agents/memory/STATE.md`, LOG/history, decisions and older handoffs contain
  snapshots of prior implementation and require careful historical treatment.
- **Internal configuration / persistence / routing:** `server_key` and
  `client_key` appear across account records, channel rows, automation records,
  runtime configuration, supervisors, worker identity, MTProto profiles, routing,
  avatar caches, and RPC. These still name the backend/configuration and must not
  be blanket-deleted or conflated with `account_id`.
- **Persistence migration compatibility:** channelstore quarantine,
  `ResolveLegacy`, `legacy_session_adoptions`, nullable account references, and
  migration tests are durable-data treatment. They do not themselves expose a
  public keyed route; preserve absent contrary call/reference evidence.
- **Unknown / needs focused review:** custom emoji currently has a key-based
  frontend URL but is rejected by account-resource dispatch (only `channels` and
  `messages/copy` are accepted). Determine whether to expose the existing shared
  operation under explicit account identity or remove that frontend feature;
  do not claim an existing account-scoped equivalent.

### Graphify findings

- `graphify-out/graph.json` exists and reports 11,333 nodes, 40 communities, and
  zero edges. The required `graph_stats` tool is unavailable; `graphify stats`
  is not a supported CLI command. A targeted `graphify query` located gateway,
  account and route symbols but was broad/truncated and could not prove call
  edges. Per `STATE.md`, the saved graph is stale/incomplete against HEAD.
- Graphify could not verify the relationships; facts above were checked against
  source and focused `rg` searches. Graph freshness is not claimed. Graph file
  was not rebuilt because the existing graph is incomplete and the working tree
  contains extensive user modifications.

### Constraints that apply

- Mandatory Prepare workflow: test-only Red and handoff, then stop; no production
  changes before explicit approval naming this handoff.
- Deny-by-default permissions, owner-scoped account lookup, and explicit
  account identity must remain. Missing/disconnected accounts never fall back.
- Official/custom backend profiles and key isolation remain valid internal
  concepts.
- Route/contract changes require OpenAPI updates and the tests specified by
  `.agents/skills/api-documentation/SKILL.md`.
- Preserve all pre-existing working-tree changes; the checkout has extensive
  modified/deleted/untracked files, including `docs/openapi.yaml`,
  `docs/openapi_test.go`, gateway/runtime files, current docs, and memory files.

### Unknowns / risks

- Custom emoji is the clear remaining frontend key-based session URL. Current
  account API does not route it. Decide during implementation whether the
  supported shared worker operation can be exposed under
  `/telegram/accounts/{account_id}/custom_emoji/{document_id}` without expanding
  product scope, or remove/disable the consumer.
- Review all OpenAPI schema/parameter references after route deletion; delete
  only components that become unreferenced.
- Existing gateway tests in `accounts_authz_test.go`, delete/avatar/channel
  contract tests, publish/send/edit tests, and `gateway_test.go` include behavior
  specifically tied to key routes. Migrate retained business invariants to
  account routes; delete obsolete compatibility assertions.
- Repository-wide docs include archival handoffs and historical state snapshots.
  Remove active instructions, but do not erase historical evidence or overwrite
  unrelated user edits.
- Full test suite baseline is not known to be green; latest `STATE.md` reports
  unrelated gateway and gotd failures. Re-run and distinguish from task failures.

## D. Implementation plan

1. `internal/gateway/accounts_authz_test.go` — retain the new no-route regression,
   replace key-resolution tests with account-route coverage where needed, and
   migrate important isolation assertions before removing old route tests.
2. `internal/gateway/gateway.go` — remove only `paths` prefix registration and
   `serveTelegram`; keep server inventory and shared account dispatcher.
3. `internal/gateway/accounts.go`, `telegram_accounts.go`, `runtime/runtime.go`,
   `accountauth/accountauth.go` — make explicit-account resolution depend only
   on owner-scoped account lookup; remove server-key selection resolver and
   runtime wiring if no other valid callers remain. Keep account-scoped worker
   selection, channel-store scoping, and response account identity.
4. Shared gateway handlers/tests — remove compatibility-specific path/DTO
   behavior and key-only helpers only after caller analysis; preserve
   account-scoped channel, create/join, publish, send, edit, delete, media, and
   authorization behavior.
5. OpenAPI source/tests — remove all `/api/v1/telegram/{key}/...` methods from
   `docs/openapi.yaml`, remove newly unused components/parameters, assert
   representative and pattern-based absence, and retain explicit account routes
   plus `/api/v1/telegram` inventory.
6. Frontend — audit request builders, loaders, actions, media/custom-emoji
   builders, and tests. Keep explicit account IDs and require explicit user
   selection; do not select by `server_key`. Resolve the custom-emoji unknown
   before changing the consumer.
7. Active docs/examples — correct the current brief, task list, channel/API
   documentation and system knowledge; classify historical memory/handoffs and
   avoid destructive edits to archival or dirty user content.
8. Repeat repository-wide pattern searches, classify remaining key terms,
   format and run focused gateway/account/authorization/OpenAPI/web validation,
   then run the broad practical suite. Record real outcomes in this handoff and
   update `STATE.md`/`LOG.md`.

### Must not change

- Database schema/migrations, quarantined data adoption, config `server_key`,
  persisted `client_key`, worker/supervisor identity, official/custom MTProto
  profile, routing, PEM keys, or `GET /api/v1/telegram` inventory.
- Account-scoped ownership checks, `visible()` authorization, explicit
  `account_id` worker lookup, and no-fallback behavior.
- User changes already present in the working tree except where the approved
  task requires a minimal additive edit; preserve neighboring edits.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `internal/gateway/accounts_authz_test.go` | `TestLegacyKeyedTelegramRoutesAreNotRegistered` | Regression for representative channels/profile/history key paths returning normal 404 | FAIL (expected Red; all three currently return 200) | `go test ./internal/gateway -run '^TestLegacyKeyedTelegramRoutesAreNotRegistered$' -count=1` |
| `internal/gateway/accounts_authz_test.go` | `TestAccountScopedChannelListEnforcesOwnershipAndKeepsAccountsIndependent`, `TestDisconnectedAccountChannelListIsUnavailable`, account-scoped publish tests | Preserve explicit owner isolation, disconnected-account no-fallback, and selected worker behavior | Existing; not run in this preparation | `go test ./internal/gateway -run 'Test(AccountScoped|DisconnectedAccount)' -count=1` |
| `docs/openapi_test.go` | OpenAPI route/component/security validation | Update to assert absence of key routes while account API remains | Existing test currently expects legacy health path; not run in this preparation | `go test ./docs -run 'OpenAPI' -count=1` |
| `web/apps/web` | Existing account/channel/message API tests | Preserve explicit account URL construction and frontend contracts | Not run in this preparation | `npm test` and `npm run typecheck` from `web/` or the configured web app |

## F. Red-phase evidence

- Command: `go test ./internal/gateway -run '^TestLegacyKeyedTelegramRoutesAreNotRegistered$' -count=1`
- Preparation run exit code: `1` (expected; assertions failed on currently
  registered key routes).
- Post-approval preflight rerun exit code: `1` (blocked before test execution;
  the package does not compile due to unrelated dirty-tree changes).
- Failure excerpt:
  ```
  GET /api/v1/telegram/official/channels: status = 200, want 404
  GET /api/v1/telegram/official/profile: status = 200, want 404
  GET /api/v1/telegram/official/channels/5001/messages: status = 200, want 404
  ```
- Why this is a genuine Red:
  - The authenticated test fixture owns an explicit account on `official`; the
    existing key route selects it and reaches the worker, producing 200 instead
    of ordinary not-found. The test asserts externally visible route behavior.
- Environment/unrelated failures: none for the focused preparation run; it
  compiled and executed. On approval rerun, compilation is blocked by
  `internal/gateway/wordpress.go` duplicate/changed WordPress handler signatures
  and an unused `encoding/json` import in `internal/gateway/users.go`; those
  files contain pre-existing user changes and were not edited. The rerun is not
  a Red result. Broader baseline remains unverified.

## G. Implementation instructions

1. Verify the user explicitly approved `.agents/handoffs/remove-legacy-keyed-telegram-api.md`.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this file, and
   `.agents/skills/tdd-go/SKILL.md`; inspect current status before modifying.
3. Re-run the Red command in §F and compare with the recorded result.
4. Execute §D in order; do not weaken account ownership/isolation assertions.
5. Run §H and record actual outcomes in §I and §J.

## H. Validation

- Targeted gateway: `go test ./internal/gateway -run 'Test(LegacyKeyedTelegramRoutesAreNotRegistered|AccountScoped|DisconnectedAccount)' -count=1`
- Account/authorization: relevant `internal/gateway` account ownership and
  `authz` tests, plus account runtime/RPC tests when touched.
- OpenAPI: `go test ./docs ./internal/gateway -run 'OpenAPI|ScalarDocs' -count=1`
- Frontend if changed: web test suite and `npm run typecheck`.
- Static: `gofmt -l .`, `go vet ./...`, `go build ./...`, `git diff --check`.
- Broad: `go test ./... -count=1`; report existing/unrelated failures accurately.
- Repeat exact searches requested by the task and review every remaining result.

## I. Progress

- [x] Discovery completed (Graphify limitations recorded)
- [x] Plan written
- [x] Tests written (§E)
- [x] Red verified (§F)
- [x] Approved by user
- [ ] Implementation started
- [ ] Targeted tests passed
- [ ] Regression tests passed
- [ ] Validation complete → status `DONE`

## J. Final notes

User approved this handoff on 2026-11-25. Preflight re-ran §F, but the gateway
package no longer compiles in the current working tree because of unrelated
pre-existing changes in `internal/gateway/wordpress.go` and
`internal/gateway/users.go`. Per workflow, this is BLOCKED, not a Red result.
No production implementation was started and no user changes were modified.
Resume when those compile blockers are resolved or an isolated buildable
worktree is provided. The Graphify stats tool remains unavailable and its saved
graph is stale/incomplete.
