---
task_id: normalize-local-api-channel-routes
title: Normalize local channel routes under /api/v1/local
status: AWAITING_APPROVAL
created: 2026-11-25
updated: 2026-11-25
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: not_requested
---

# Normalize local channel routes under `/api/v1/local`

## A. Metadata

This handoff prepares the local API route normalization task. The user clarified
that `DELETE /local/channels/{channel_id}` replaces the existing
`POST /local/channels/{id}/leave` behavior, including the optional
`{"telegram": true}` request body. With no flag or `false`, only the local
record is deleted. No production routes, frontend requests, or OpenAPI source
were changed during preparation.

## B. Requirements

### Problem

Local channels are already served under `/api/v1/local/channels`, and
repository-wide search found no `/api/v1/managed-channels` route or reference
before this handoff. The API diverges from the requested canonical contract in
two ways: local channel path parameters are documented as `{id}` rather than
`{channel_id}`, and deletion is exposed as `POST /{id}/leave` rather than
`DELETE /{channel_id}`.

### Desired behavior

- Local channel API uses `/api/v1/local/channels` with the documented methods:
  collection GET; detail GET/DELETE; avatar GET; messages GET; categories
  GET/PUT.
- `DELETE /api/v1/local/channels/{channel_id}` replaces the old POST leave path
  and preserves its ownership, delete permission, serialization, optional
  Telegram-leave behavior, and honest partial-failure handling.
- The old `/leave` path is not dispatched or documented; no alias or redirect.
- Telegram-account channel routes and IDs remain separate and unchanged.
- Other local resources remain in their existing `/api/v1/local/...` namespaces.
- No `/api/v1/managed-channels` route or duplicate local channel API is added.

### Acceptance criteria

- [ ] DELETE removes the owner-authorized local row; absent/false Telegram flag
  does not call Telegram, and true calls Telegram before row deletion.
- [ ] Missing/foreign rows and callers without delete permission retain current
  not-found/forbidden behavior; Telegram failures retain the local row.
- [ ] `POST /api/v1/local/channels/{channel_id}/leave` returns ordinary 404 and
  does not modify the row.
- [ ] All frontend deletion actions use DELETE on the canonical detail URL and
  preserve the optional body semantics.
- [ ] OpenAPI lists only canonical local-channel paths and methods, with
  `channel_id` parameters and an optional DELETE body matching actual behavior.
- [ ] Account-scoped Telegram channel routes and local channel ID semantics
  remain distinct.
- [ ] Current API docs/examples describe canonical routes and deletion method.
- [ ] Existing categories, users, WordPress, and automation resources remain
  beneath `/api/v1/local`.
- [ ] A repository-wide search confirms no supported `managed-channels` route,
  old leave route, or duplicate channel family remains.

### Out of scope

- Telegram account route changes, API redesign, authentication or pagination
  changes, response-envelope changes, database/table/domain renames, unrelated
  cleanup, panel redesign, and moving any resource out of `/local`.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `internal/gateway/gateway.go` | `serveAPI` dispatches `localChannelsPrefix` to `serveLocal`; no managed-channels route registration was found. |
| `internal/gateway/users.go` | `serveLocal` routes local channels, categories, users, WordPress, stats, and automation under their `/api/v1/local/...` prefixes. |
| `internal/gateway/local_channels.go` | `localChannelsPrefix` is `/api/v1/local/channels`. Detail currently permits GET only; `leaveLocalChannel` handles POST `/{id}/leave`, owner lookup, delete authorization, optional Telegram leave, then local deletion. |
| `internal/gateway/local_channels_test.go` | Existing local listing/detail/avatar/category and extensive leave behavior tests. Added `TestLocalChannelDeleteUsesCanonicalRouteWithoutLeaveAlias` as a Red test; existing leave tests must migrate to DELETE during implementation. |
| `internal/gateway/authz_isolation_test.go` | Local channel delete authorization/isolation cases currently target POST `/{id}/leave`; migrate method/path while preserving assertions. |
| `docs/openapi.yaml` | Local collection is canonical, but detail/avatar/messages/categories use `{id}` and deletion is documented as POST `/{id}/leave`. |
| `docs/openapi_test.go` | Added `TestOpenAPILocalChannelsUseCanonicalResourceRoutes`, which checks canonical local paths/methods and absence of obsolete paths; it is Red against current OpenAPI. |
| `web/apps/web/app/routes/_panel/channels.tsx` | Loader/category calls use `/local/channels`; deletion action currently posts to `/{id}/leave` with the optional `telegram` flag. |
| `web/apps/web/app/lib/api.ts` | Shared `apiRequest` supports explicit HTTP methods and is used for the deletion action. |
| `docs/CHANNELS.md` | Current user-facing doc describes removal as `POST .../{id}/leave`. |
| `.agents/memory/ARCHITECTURE.md` | Current architecture note describes the POST leave flow; update this active note, not historical log/state snapshots. |
| `.agents/memory/STATE.md`, `.agents/memory/LOG.md` | Already modified by prior work; append the new current status/activity without overwriting those changes. |

### Symbols and contracts

- `Server.serveLocal` — routes by local resource prefix; local channels already
  live within this namespace.
- `Server.localChannels` — dispatches detail GET and leave POST; currently a
  DELETE detail request receives 405.
- `Server.leaveLocalChannel` — retains the current removal contract and side
  effect ordering; implementation can reuse it behind DELETE and rename only if
  that improves clarity.
- `decodeLeaveRequest` — treats an absent body as local-only and validates the
  optional boolean `telegram` field.
- `localChannelStore`, `leaveCaller`, `localAllowed`, `leaveOnTelegram` — keep
  store availability, authenticated owner scoping, delete authorization, and
  Telegram worker selection.
- `apiRequest` — frontend helper accepts method, path, and optional body.

### Dependencies and call paths

- Current deletion: `serveAPI` → `serveLocal` → `localChannels` →
  `leaveLocalChannel` → owner-scoped local row lookup → delete permission →
  optional Telegram leave → `DeleteChannelRow`.
- Required deletion: same internal behavior reached by
  `DELETE /api/v1/local/channels/{channel_id}`; the separate `/leave` subpath
  must fall through to `notFound`.
- Frontend: `_panel/channels.tsx` action → `apiRequest` → local channel detail
  route. It currently sends `{telegram}` to the POST leave route.
- Telegram-side channels remain at
  `/api/v1/telegram/accounts/{account_id}/channels...`; local rows use their
  local database IDs and are not interchangeable with Telegram IDs.
- Local categories, users, WordPress, and automation prefixes are already
  `/api/v1/local/...`.

### Repository-wide classification

- Search found no pre-existing `managed-channels`, `/api/v1/managed-channels`,
  or `managed_channels` route reference in the scanned source/docs/API files.
  `managed_channels` is permitted as an internal persistence/domain name and is
  not to be renamed.
- Local channel frontend reads already use `/local/channels`; only the
  deletion action uses the old `/leave` route.
- Current local channel OpenAPI paths use `{id}` for detail/avatar/messages/
  categories, while the requested contract names that path parameter
  `{channel_id}`. This naming change does not change the URL segment shape.
- Local resource route constants confirm categories, users, WordPress, and
  automation already remain under `/api/v1/local`.
- `docs/CHANNELS.md` and the active architecture note reference old deletion
  semantics. Historical memory/log entries are archival and should not be
  rewritten as though their earlier observations were false.

### Graphify findings

- Existing `graphify-out/graph.json` reports 11,333 nodes, 40 communities, and
  zero edges; repository memory identifies it as stale/incomplete. The required
  `graph_stats` tool is unavailable. A targeted Graphify query found local
  channel, route and test nodes but was broad/truncated and could not verify
  call edges. Source files and targeted searches verified the facts above.
- Graph freshness is not claimed; graph was not rebuilt because it is
  incomplete and the checkout contains extensive user changes.

### Constraints that apply

- Repository workflow requires Prepare → Red test → handoff → stop; no
  production implementation before explicit approval naming this handoff.
- Preserve `managed_channels` persistence/domain naming and all local versus
  Telegram channel identity distinctions.
- Route/contract changes require OpenAPI updates and its contract tests.
- Keep owner-scoped row lookup, explicit permissions, Telegram account
  isolation, and existing `partial_failure` handling.
- The working tree has extensive pre-existing changes; preserve them and make
  only narrowly scoped additive edits in implementation.

### Unknowns / risks

- DELETE request bodies are supported by the existing optional leave decoder.
  The OpenAPI document currently marks the POST body required despite the
  implementation accepting no body; the canonical DELETE contract must mark it
  optional and document the `telegram` behavior accurately.
- Many gateway tests and authorization-isolation cases currently issue POST
  `/{id}/leave`; migrate those tests and keep their existing assertions.
- Existing OpenAPI test expected a legacy keyed Telegram health route in an
  independently approved-but-blocked handoff. That is unrelated to this task
  and must not be changed here.
- Working tree has unrelated compile/reporting history; the new focused gateway
  test did compile and run in this preparation, but broad-suite status is not
  established.

## D. Implementation plan

1. **`internal/gateway/local_channels.go`** — route DELETE detail requests to
   the current delete implementation, remove `/leave` dispatch, retain the
   method-specific 405/404 behavior for other paths, and update route comments.
   Keep owner lookup, permission checks, optional Telegram behavior, locking,
   response contract, and partial-failure order unchanged.
2. **`internal/gateway/local_channels_test.go`,
   `internal/gateway/authz_isolation_test.go`** — update current removal and
   authorization tests to DELETE on `/{id}`; preserve Telegram-before-delete,
   no-fallback, foreign-owner, permission, body-validation, and partial-failure
   assertions. Keep the new canonical-path/no-alias regression.
3. **`web/apps/web/app/routes/_panel/channels.tsx` and frontend tests** — send
   DELETE to `/local/channels/${id}` and keep the optional boolean request body.
4. **`docs/openapi.yaml`, `docs/openapi_test.go`** — rename local channel path
   parameters to `{channel_id}`, describe DELETE and optional request body,
   remove POST `/leave`, and keep the Red OpenAPI regression passing.
5. **`docs/CHANNELS.md` and `.agents/memory/ARCHITECTURE.md`** — update active
   deletion instructions and method. Leave historical snapshots intact except
   for the append-only current state/log update.
6. Search all source, docs, tests, examples and frontend for old route usage;
   verify Telegram routes and `/api/v1/local` resource families are unchanged.
   Run relevant Gateway/local/authz/OpenAPI/frontend validations and record
   actual outcomes.

### Must not change

- Telegram account routes, route identity, Telegram/local channel ID semantics,
  authentication, pagination, response envelopes, operations/jobs, and API
  version.
- Database schema, `managed_channels` table/domain identifiers, or internal
  persistence names.
- Categories, users, WordPress, automation, or any other resource namespace.
- Existing user changes outside the narrow route/test/docs consumer edits.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `internal/gateway/local_channels_test.go` | `TestLocalChannelDeleteUsesCanonicalRouteWithoutLeaveAlias` | DELETE detail succeeds with local-only behavior and old POST leave path is 404/no-op | FAIL (DELETE currently 405) | `go test ./internal/gateway -run '^TestLocalChannelDeleteUsesCanonicalRouteWithoutLeaveAlias$' -count=1` |
| `docs/openapi_test.go` | `TestOpenAPILocalChannelsUseCanonicalResourceRoutes` | Contract lists canonical `{channel_id}` paths/methods and omits leave/managed paths | FAIL (paths are `{id}`, DELETE missing, leave path remains) | `go test ./docs -run '^TestOpenAPILocalChannelsUseCanonicalResourceRoutes$' -count=1` |
| `internal/gateway/local_channels_test.go` | existing `TestLocalChannelLeave*` cases | Preserve local/Telegram behavior, validation, worker failure, and partial failure under DELETE | Existing tests currently call POST `/leave`; migrate in implementation | `go test ./internal/gateway -run '^TestLocalChannel(Leave|Delete)' -count=1` |
| `internal/gateway/authz_isolation_test.go` | local-channel delete isolation cases | Preserve 403/404 and no cross-user access | Existing tests currently call POST `/leave`; migrate in implementation | `go test ./internal/gateway -run 'LocalChannel.*(Isolation|Permission|Ownership)|TestAuthorization' -count=1` |
| `web/apps/web/app/routes/_panel/channels.tsx` and route tests | channel deletion action | Ensure browser uses DELETE on canonical detail path | Not yet run | configured web route tests and `npm run typecheck` from `web/` |

## F. Red-phase evidence

- Gateway command:
  `go test ./internal/gateway -run '^TestLocalChannelDeleteUsesCanonicalRouteWithoutLeaveAlias$' -count=1`
- Exit code: `1` (expected; assertions reached).
- Failure excerpt:
  ```
  TestLocalChannelDeleteUsesCanonicalRouteWithoutLeaveAlias:
  DELETE local channel = 405, want 200
  ```
- Why genuine Red: the request reaches the currently registered local channel
  dispatcher; DELETE on the detail path is rejected because only GET is
  currently accepted. This tests observable route behavior, not compilation.
- OpenAPI command:
  `go test ./docs -run '^TestOpenAPILocalChannelsUseCanonicalResourceRoutes$' -count=1`
- Exit code: `1` (expected; assertions reached).
- Failure excerpt:
  ```
  canonical local channel path /api/v1/local/channels/{channel_id} is missing
  obsolete local-channel leave path remains: /api/v1/local/channels/{id}/leave
  ```
- Why genuine Red: the embedded YAML currently documents `{id}` and POST
  `/leave`; the required canonical operation/parameter names are absent.
- `git diff --check` passed. Broader tests and frontend checks were not run.

## G. Implementation instructions

1. Verify the user explicitly approved
   `.agents/handoffs/normalize-local-api-channel-routes.md`.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this handoff,
   and `.agents/skills/tdd-go/SKILL.md`; inspect current status before editing.
3. Re-run both Red commands in §F and compare outcomes.
4. Execute §D in order. Do not weaken existing authorization, ownership,
   no-fallback, Telegram side-effect, or partial-failure assertions.
5. Run §H and record actual outcomes in §I and §J.

## H. Validation

- Gateway/local: `go test ./internal/gateway -run 'TestLocalChannel(Delete|Leave|List|Avatar|Messages|Categories)' -count=1`
- Authorization: relevant local channel cases in `internal/gateway/authz_isolation_test.go`.
- OpenAPI: `go test ./docs ./internal/gateway -run 'OpenAPI|ScalarDocs' -count=1`
- Frontend: route tests covering `_panel/channels.tsx` and `npm run typecheck`
  from `web/` if affected.
- Static: `gofmt -l` on changed Go files and `git diff --check`.
- Broad practical checks: `go test ./... -count=1`, `go vet ./...`,
  `go build ./...`; report existing failures accurately.
- Search: `managed-channels`, `/api/v1/managed-channels`,
  `/local/channels/{id}/leave`, and frontend/Go leave path builders; distinguish
  intentional negative regression assertions and historical documentation.

## I. Progress

- [x] Discovery completed (Graphify limitations recorded)
- [x] Plan written
- [x] Tests written (§E)
- [x] Red verified (§F)
- [ ] Approved by user
- [ ] Implementation started
- [ ] Targeted tests passed
- [ ] Regression tests passed
- [ ] Validation complete → status `DONE`

## J. Final notes

Preparation only. Confirmed there is no existing managed-channels route family;
the implemented namespace already uses `/api/v1/local/channels`. The requested
change is primarily the canonical DELETE method/path and OpenAPI parameter
spelling, plus consumer/docs migration. User explicitly chose to preserve the
existing optional Telegram leave behavior under DELETE. The tree contains
extensive pre-existing changes, including dirty gateway and untracked OpenAPI
files; they were preserved. The only source/test edits in this preparation are
the two Red tests. No production, frontend, OpenAPI source, or active route docs
were changed.
