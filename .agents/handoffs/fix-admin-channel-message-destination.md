---
task_id: fix-admin-channel-message-destination
title: Fix Admin Panel channel message destination resolution
status: VERIFYING
created: 2026-11-25
updated: 2026-11-25
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-25)
---

# Fix Admin Panel channel message destination resolution

## A. Metadata

Prepared against `053a02791a90de7defd51391172d88cf0c51cd39`. Approval was
received on 2026-11-25 and implementation is awaiting final verification.

## B. Requirements

### Problem

`GET /api/v1/local/channels/{id}` returns the canonical channel and its
`client_key`, but omits the associated account ID. The Admin Panel needs that
account ID to address the account-scoped Telegram message routes.

### Desired behavior

- Detail responses provide the local row's `account_id` and `client_key`
  alongside `data.channel`, without changing `channel.id` from the Telegram ID
  string.
- The panel uses the local row ID only for local endpoints and `source.local_channel_id`;
  it uses the detail's Telegram ID string and associated account identity for
  account-scoped Telegram operations.
- The selected global client/filter never substitutes for the channel's stored
  client/account identity.
- Channel `new`, `edit`, `delete`, and `read` capabilities remain independent,
  and application permissions plus backend authorization remain enforced.
- In-flight/missing/failed channel lookups and operation failures are not
  mislabeled as a missing destination.

### Acceptance criteria

- [ ] Local channel detail returns `data.account_id`, `data.client_key`, and
  `data.channel` from one authorized local row.
- [ ] The exact nested detail response is parsed; the local ID, Telegram ID,
  account ID, and client key remain distinct.
- [ ] Message read/send/edit/delete paths use the row-associated account and
  Telegram ID string, not a selected global client or local ID.
- [ ] Send/edit/delete/read permissions are independently evaluated; global
  `content.publish`, resource visibility, and backend authorization are
  unchanged.
- [ ] Loading and genuine missing/forbidden/disconnected/API-failure states are
  distinguishable; structured API errors remain visible.
- [ ] Publishing keeps `source.local_channel_id` and
  `destination.channel_id` semantics, including source validation.
- [ ] Regression tests cover identifier separation, large remote ID strings,
  permission combinations, navigation between accounts/clients, successful
  mutations, and structured failures.
- [ ] Relevant Go tests, frontend tests, typecheck, OpenAPI checks, and builds
  pass; live Telegram behavior is reported separately from mocked tests.

### Out of scope

- Changing Telegram or application authorization policy.
- Adding message endpoints or changing publish payload semantics.
- Live Telegram integration verification without an explicitly available
  configured test account.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `internal/gateway/local_channels.go` | `getLocalChannel` currently emits `data.channel` and `data.client_key`, but not `data.account_id`. The resolved `channelstore.Channel` has both identifiers. |
| `internal/gateway/local_channels_test.go` | Handler contract tests; a regression assertion was added for the missing identity fields. |
| `web/apps/web/app/routes/_panel/channel-messages.tsx` | `loadChannel` parses the envelope's nested `data.channel`, `data.client_key`, and optional `data.account_id`; currently falls back to `channel.account_id`. |
| `web/apps/web/app/components/channel-explorer/channel-messages-pane.tsx` | `identityValid` requires account ID, client key, and Telegram ID string; otherwise line 931 displays the destination-unavailable text. Send/edit/delete call `accountId` plus `channel.id`. |
| `web/apps/web/app/lib/channel-message-api.ts` | Account-scoped API paths preserve Telegram IDs as strings using `String(channelID)` and reject invalid identifiers. |
| `web/apps/web/app/lib/channel-message-permissions.ts` | Maps `read`, `new`, `edit`, and `delete` independently, granting only explicit `true`. |
| `web/apps/web/app/components/publish-dialog.tsx` | Uses account-scoped copy API and backend-returned API error details. |
| `web/apps/web/app/lib/publish-draft.ts` | Publish payload separates source local ID from string destination Telegram ID. |
| `internal/gateway/publish.go` | Preserves `content.publish`, resource checks, and backend destination validation. |
| `docs/openapi.yaml` | Standalone OpenAPI contract; amend the local channel detail response documentation if its documented schema is made specific. |
| `web/apps/web/app/routes/_panel/channel-messages.test.tsx` | Existing test covers nested channel plus `client_key` and account ID, but its fixture currently supplies an account ID the handler does not return. |
| `web/apps/web/app/lib/channel-message-api.test.ts` | Existing tests verify account-scoped endpoint construction and remote IDs. |
| `web/apps/web/app/components/channel-explorer.test.tsx` | Existing independent Telegram permission and missing-destination UI checks. |

### Symbols and contracts

- `(*Server).getLocalChannel` — resolves/authorizes the local row, calls its
  mapped worker, then returns `{"channel": ..., "client_key": ...}`.
- `loadChannel(token, id, url)` — receives a local path ID; returns a typed
  lookup with canonical Telegram channel, record client key, and account ID.
- `ChannelMessagesPane` — its `channelId` prop is local; `channel.id` is remote.
  `accountId` is required to use `/telegram/accounts/{account}/...`.
- `channelMessageCapabilities` — channel permissions are independent explicit
  booleans.
- `sendChannelMessage`, `editChannelMessage`, `deleteChannelMessage` — address
  Telegram routes by account and Telegram channel ID, not local row ID.
- `buildTelegramPayloads` — emits source `local_channel_id` and string
  `destination.channel_id`; the connection/account belongs elsewhere in the
  route selection.

### Dependencies and call paths

- Local route ID → `getLocalChannel` → stored row and worker selected from that
  row → response `data.channel` + `data.client_key` (currently missing
  `data.account_id`).
- `clientLoader` → `loadChannel` → `ChannelMessagesPane`; omitted account ID
  becomes `""` → `identityValid === false` → send/edit/delete controls are
  unavailable and the destination-unavailable message is shown.
- Valid account ID + `channel.id` string → message API helpers →
  `/telegram/accounts/{account_id}/channels/{telegram_id}/messages...`.
- Publish dialog → copy route with source local ID and destination remote ID;
  backend enforces `content.publish`, source visibility, destination visibility,
  and Telegram posting capability.

### Graphify findings

- Existing graph file was present. Direct graph JSON stats: 11,333 nodes and
  zero edges; its query did not provide reliable call relationships. The CLI
  has no `graph_stats` command, so the mandated graph_stats call was
  unavailable. Source facts above were verified directly.
- A targeted graph query pointed to `channel-messages.tsx`,
  `channel-messages-pane.tsx`, `local_channels.go`, and relevant tests; the
  graph appears stale/incomplete and was not treated as source truth.

### Constraints that apply

- `AGENTS.md`: preserve custom client isolation; local IDs and Telegram IDs are
  not interchangeable; never substitute selected global client; preserve
  channel access through `visible()`; preserve `content.publish` and backend
  checks; update standalone OpenAPI contract when route response contract
  changes.
- `.agents/skills/tdd-go/SKILL.md`: behavior-first test and genuine Red; no
  mocking framework.
- `.agents/skills/api-documentation/SKILL.md`: verify handler DTOs, update
  `docs/openapi.yaml`, run contract checks if response documentation changes.
- Decisions D41, D58, D60, D68: local ID in local routes, canonical remote ID
  string in detail, publishing authorization separation, and existing message
  edit contract.

### Unknowns / risks

- The reproduced response does not include `account_id`; the implementation
  should add this non-breaking field to the outer detail `data` object, not
  infer account identity from a client key or global selection.
- The checked-in OpenAPI response currently uses a generic success envelope;
  decide whether to document the complete response schema or add only the
  `account_id`/`client_key` clarification consistent with nearby contracts.
- Many unrelated files are already modified/deleted in the working tree,
  including docs, runtime, and memory files. The implementation session must
  inspect and preserve them; the preparation did not alter those changes.
- A single handler test is currently the only new Red. The implementation
  session must add the broader frontend and mutation regression tests before
  production changes.

## D. Implementation plan

1. **`internal/gateway/local_channels_test.go`** — keep the new failing
   assertion for `data.account_id` and `data.client_key`; extend it to assert
   Telegram ID is a string and channel permissions reflect independent fields.
2. **`internal/gateway/local_channels.go`** — update `getLocalChannel` response
   to include the resolved row's `account_id` alongside existing
   `channel`/`client_key`; do not move either identifier into the channel object
   or change local route semantics.
3. **`web/apps/web/app/routes/_panel/channel-messages.tsx` and tests** — type and
   parse the full envelope; use the returned account ID and exact client key
   from that local row. Exercise the reported nested shape and different
   channel/account navigation without deriving identity from workspace filters.
4. **Frontend tests around `channel-message-api.ts`,
   `channel-messages-pane.tsx`, and publish tests** — add string/large Telegram
   ID, independent capability, application-level denial, loading/missing,
   operation-specific error, and successful send/edit/delete/publish request
   regressions. Preserve existing endpoint and payload contracts.
5. **`docs/openapi.yaml` and contract tests** — document the additive detail
   response identity fields if needed; do not change existing route behavior
   or regenerate unrelated docs.
6. Run targeted Go/frontend tests, OpenAPI tests, typecheck, `go test ./...`,
   `go vet ./...`, `go build ./...`, and frontend build. Report mocked tests
   and any live Telegram validation separately.

### Must not change

- The meaning of local `{id}` routes or the channel object's `id` (Telegram ID
  string).
- Telegram message APIs' account-scoped paths or the publish request's source
  and destination fields.
- Any existing permission policy, `content.publish`, source validation,
  idempotency, or Telegram-side authorization.
- Unrelated working-tree changes or generated documentation artifacts.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `internal/gateway/local_channels_test.go` | `TestLocalChannelGetReturnsTheStoredSnapshotInTheCanonicalShape` | Assert detail response returns row account/client IDs and four live Telegram permissions. | BLOCKED at package compile by unrelated gateway errors. | `go test ./internal/gateway -run '^TestLocalChannelGetReturnsTheStoredSnapshotInTheCanonicalShape$' -count=1` |
| `internal/gateway/local_channels_test.go` | `TestLocalChannelDetailKeepsLargeTelegramIDAsAString` | Assert large Telegram ID remains exact as a string and reaches the row's worker. | BLOCKED at package compile by unrelated gateway errors. | `go test ./internal/gateway -run '^TestLocalChannelDetailKeepsLargeTelegramIDAsAString$' -count=1` |
| `web/apps/web/app/routes/_panel/channel-messages.test.tsx` | local detail route tests | Verify nested detail mapping and reject a 200 response missing row account identity. | PASS (mocked API). | `cd web/apps/web && node scripts/test-panel.mjs` |
| `web/apps/web/app/lib/channel-message-api.test.ts` | large Telegram channel ID test | Verify large string ID stays exact in account-scoped API path. | PASS (mocked fetch). | `cd web/apps/web && node scripts/test-panel.mjs` |
| `web/apps/web/app/lib/channel-message-permissions.test.ts` | independent permission test | Verify each Telegram capability is independent and fails closed. | PASS. | `cd web/apps/web && node scripts/test-panel.mjs` |

Existing frontend tests also cover denied send/edit/delete, publish payload
source/destination separation, and structured publish errors. Backend
authorization verification remains blocked by current gateway compilation
errors; no live Telegram operation was run.

## F. Red-phase evidence

- Command:
  `go test ./internal/gateway -run '^TestLocalChannelGetReturnsTheStoredSnapshotInTheCanonicalShape$' -count=1`
- Exit code: `1` (expected: the existing detail handler does not return
  `data.account_id`).
- Failure excerpt:
  ```
  local_channels_test.go:290: destination identity = client "official"/account "", want client "official"/account "acc_eackew37g4vmv116ybq5kqz9dx"
  ```
- Why this is a genuine Red:
  - `TestLocalChannelGetReturnsTheStoredSnapshotInTheCanonicalShape` asserts
    the account and client identity belong to the same authorized local row;
    actual response omits the account ID required by account-scoped message
    routes.
- Environment/unrelated failures: none for this focused invocation.

## G. Implementation instructions

1. Verify explicit user approval naming this handoff before any production
   changes.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this file,
   `.agents/skills/tdd-go/SKILL.md`, and
   `.agents/skills/api-documentation/SKILL.md`.
3. Inspect the existing working tree carefully; it already contains extensive
   unrelated changes. Do not stage, revert, or overwrite them.
4. Re-run the §F Red command and compare with the recorded result.
5. The response fix, typed frontend contract, OpenAPI schema, and focused
   frontend regressions are implemented. Do not change unrelated dirty
   WordPress/admin files merely to force the gateway/full frontend suites green.
6. Resolve the gateway compile blockers under their own approved scope, then
   rerun the handler and OpenAPI gateway tests before marking this handoff DONE.

## H. Validation

- Targeted: focused local channel handler test; frontend message route/API/UI
  tests.
- Regression: `go test ./...`, `cd web/apps/web && npm test`,
  `cd web && npm run typecheck`.
- Static/build: `gofmt -l .`, `go vet ./...`, `go build ./...`,
  `cd web && npm run build`.
- API contract if updated:
  `go test ./docs ./internal/gateway -run 'OpenAPI|ScalarDocs' -count=1`.
- Done when: all §B acceptance criteria have verified tests; static/build and
  contract checks pass. Mocked tests are not live Telegram verification.

## I. Progress

- [x] Discovery completed
- [x] Plan written
- [x] Tests written (§E)
- [x] Red verified (§F)
- [x] Approved by user
- [x] Implementation started
- [x] Targeted frontend tests passed (mocked)
- [ ] Targeted gateway tests passed (blocked by unrelated compilation failures)
- [ ] Regression tests passed
- [ ] Validation complete → status `DONE`

## J. Final notes

The local detail response now includes the row's `account_id`; the typed panel
contract requires both account and client identity and rejects a successful
HTTP response when either is missing. Telegram channel IDs remain strings.
OpenAPI documents the additive outer response fields.

Passed: panel tests (185), publish tests (111), content tests (26), typecheck,
frontend build, `go test ./docs`, and scoped `git diff --check`. The full web
test script stops at two unrelated administrator resource-picker tests.
Gateway handler tests, gateway OpenAPI tests, `go vet`, and `go build` are
blocked by pre-existing WordPress signature/duplicate errors and an unused
import in `users.go`; the full Go suite also reports unrelated channelstore
and gotd failures.

Frontend/API tests use mocked responses. No real Telegram send/edit/delete/
publish or authenticated integration was performed. Keep status VERIFYING
until gateway compilation and handler/API contract tests pass.
