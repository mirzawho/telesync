---
task_id: canonical-automation-account-scope
title: Canonical account scope for automation Telegram resources
status: VERIFYING
created: 2026-11-26
updated: 2026-11-26
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-26)
---

<!-- Status values: DISCOVERING | PLANNING | WRITING_TESTS | AWAITING_APPROVAL |
     APPROVED | IMPLEMENTING | VERIFYING | DONE | BLOCKED
     approval: not_requested | granted (by <who>, <date>) | blocked -->

# Canonical account scope for automation Telegram resources

## A. Metadata

Preparation was test-only. The working tree was already extensively modified
at discovery; the baseline commit is recorded above, but tests and source
observations were made against the current dirty worktree. The user approved
this named handoff on 2026-11-26; implementation is recorded below and remains
in verification.

## B. Requirements

### Problem

Automation UI drafts already carry account IDs, but the gateway request and
response DTOs omit the workflow/webhook source account. Consequently strict JSON
decoding rejects `account_id`, responses cannot restore the saved scope, and
webhook delivery payloads omit the source event's canonical account. Existing
store/event seams already distinguish account identity from `client_key` and
local managed-channel IDs, but this contract is incomplete at the gateway/UI
boundary.

### Desired behavior

- Every new Telegram webhook is bound to one explicitly selected, caller-owned
  account and only managed source channels registered under that account.
- A webhook account change is explicit; it never selects the first/default
  account. A source channel that is not registered under the selected account
  is rejected. Existing account binding is preserved when an older PATCH client
  omits the new field.
- A workflow's account is the source managed channel's authoritative account.
  A supplied `account_id` is a claim to validate, not an alternate identity.
  The response exposes that account so the UI can restore the exact selection.
- Workflow Telegram destination accounts remain independent of the source
  account; each destination continues to use its own explicitly selected
  account and existing ownership checks.
- Account-scoped events and execution remain isolated. Webhook payloads add the
  canonical source `account_id` while retaining existing stable source fields.
- Preserve `client_key` as the configured network/client identity and
  `managed_channel_id` as the local permission identity; neither substitutes
  for `account_id` or Telegram's remote peer ID.
- Never auto-bind legacy or unbound resources to a first/default account.

### Acceptance criteria

- [x] Gateway accepts and validates explicit webhook account IDs, returns them,
      and rejects missing/foreign accounts or source channels outside the
      selected account.
- [x] Webhook PATCH can explicitly move a user-owned webhook to another account
      only with valid replacement sources; an omitted account field preserves
      the stored binding for older clients.
- [x] Workflow create/update accepts an optional account claim, rejects a
      mismatch with the source registration, and returns the source account ID.
- [x] UI save is blocked until the workflow source and webhook account/source
      choices are explicitly scoped; source and Telegram destination accounts
      remain independent.
- [x] Webhook source payload includes canonical `account_id` additively and
      event/delivery account isolation remains covered.
- [x] `docs/openapi.yaml` and focused API contract tests describe the request,
      response, and webhook payload fields.
- [x] Focused Go/frontend/OpenAPI tests pass; applicable build, vet, and
      regression checks are recorded. No live Telegram or webhook receiver
      verification is implied by package tests.

### Out of scope

- Changing route paths, Telegram client isolation/dial behavior, permission
  semantics, workflow destination identity, publishing behavior, or unrelated
  admin-panel/shared-state work.
- Adding a migration unless implementation discovers that existing persisted
  account fields are insufficient. Current records and stores already contain
  account columns.
- Automatically repairing or assigning an account to legacy rows.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `internal/gateway/automation.go` | Public request/view DTOs, webhook/workflow handlers, mapping and source visibility checks. |
| `internal/automation/records.go` | Shared webhook/workflow record contracts; account IDs already exist on both records and inputs. |
| `internal/channelstore/webhooks.go` | Persists webhook account ownership and source rows; validates account/source relationships on create. |
| `internal/channelstore/workflows.go` | Derives workflow account from its source registration and checks any supplied claim. |
| `internal/automation/events/observe.go` | Resolves observed Telegram updates to the exact account-bound managed registration. |
| `internal/automation/workflows/engine.go` | Rejects queued workflow jobs/events whose owner/account do not match the stored workflow. |
| `internal/automation/webhooks/payload.go` | Builds the stable public webhook event source object. |
| `web/apps/web/app/lib/automation.ts` | Wire/domain conversion and `webhookBody` / `workflowBody`; both body builders already serialize `account_id`. |
| `web/apps/web/app/components/automation/webhook-form.tsx` | Webhook account selector, account-filtered source choices and form completion state. |
| `web/apps/web/app/components/automation/workflow-form.tsx` | Workflow source account selection and independent Telegram destination account blocks. |
| `web/apps/web/app/routes/_panel/automation-webhook-form.tsx` | Webhook loader/action form-wire handling. |
| `web/apps/web/app/routes/_panel/automation-workflow-form.tsx` | Workflow loader/action form-wire handling. |
| `docs/openapi.yaml`, `docs/openapi_test.go` | Standalone public contract and contract tests. Current automation request/view schemas omit the new source account fields. |
| `internal/gateway/automation_account_scope_test.go` | New account-scope gateway Red tests in the current worktree. |
| `internal/automation/webhooks/payload_test.go` | Added `source.account_id` payload assertion; this file also contains unrelated dirty changes. |
| `web/apps/web/app/components/automation/webhook-form.test.tsx` | New webhook explicit-account form test plus existing empty-account serialization compatibility assertion. |
| `web/apps/web/app/components/automation/workflow-form.test.tsx` | New explicit workflow source-account form test. |

### Symbols and contracts

- `webhookRequest` currently has no `AccountID`; `webhookView` likewise omits
  `AccountID`. `webhookInputOf` copies source IDs and other configuration fields
  but not the account.
- `workflowRequest` and `workflowView` currently omit the workflow account.
  `workflowDestinationRequest.AccountID` already exists for per-destination
  identity.
- `channelstore.Store.CreateWebhook` checks account ownership when
  `rec.AccountID` is non-empty. `requireOwnedWebhookSource` currently accepts
  any registered source when the account is empty. `UpdateWebhook` always keeps
  the existing account and validates replacement source IDs against it.
- `channelstore.Store.CreateWorkflow` obtains the authoritative account from
  the source `managed_channels` row, rejects an explicitly mismatched claim,
  and stores the authoritative value. A source without a personal account is
  rejected. Telegram destinations are separately checked against their own
  accounts.
- Event observation stores the resolved account on `MessageEvent`.
  `WorkflowEngine` checks both queued owner account and event account against
  the stored workflow account. `WebhookIDsForChannel` only fans out where
  webhook, source registration and subscription account IDs match.
- `webhooks.Source` currently serializes local `managed_channel_id`,
  `client_key`, Telegram peer ID and channel labels, but not the event's
  canonical `AccountID`.
- Both frontend body builders already include `account_id`; current webhook and
  workflow form completeness checks do not require an explicit source account.
  Account selectors and source-account filtering are already present.
- Current webhook UI test `a create posts exactly the fields the contract names`
  asserts an empty draft serializes `account_id: ""` (“never a guessed one”).
  Preserve this serialization assertion; it does not require the server to
  accept an unscoped Telegram webhook.
- `docs/openapi.yaml` request schemas `WebhookRequest` and `WorkflowRequest`,
  and their automation response shapes, omit the account fields. The spec has
  no webhook event source schema matching the payload object.

### Dependencies and call paths

- Webhook form → `webhookBody` → route `clientAction` → strict gateway decoder →
  `webhookInputOf` → webhook service/store → account-matched event subscriptions
  → `webhooks.Source` payload.
- Workflow form → `workflowBody` → route `clientAction` → strict gateway
  decoder → `workflowInputOf` / `CreateWorkflow` → stored source account →
  queued owner/event checks in `workflows.Engine` → each destination's own
  account.
- Permission checks continue to use local `managed_channels.id` via
  `visible()`; Telegram peer IDs and `client_key` are not permission identities.

### Graphify findings

- Targeted Graphify queries located the gateway DTO/mapping and storage/event
  relationships listed above; load-bearing facts were checked against source.
- `graph_stats` is unavailable in this environment, so graph freshness against
  the current dirty worktree/HEAD is unverified. Graphify output is locator
  evidence only; source and tests are authoritative.

### Constraints that apply

- Never infer a default/first account. Keep workflow source and destination
  account identities independent.
- Preserve account/client isolation, existing permission checks, strict JSON
  decoding, and local managed-channel IDs for authorization.
- Keep webhook payload changes additive; retain existing stable source keys.
- Route/response contract changes require updating `docs/openapi.yaml` and
  contract tests. No applied migration may be edited.
- Preparation is test-only: do not implement production behavior before the
  user explicitly approves this named handoff.
- Preserve all existing uncommitted and untracked work.

### Unknowns / risks

- Policy for rebinding an operator-created/ownerless legacy webhook to a
  user-owned account is not established. Do not broaden resource ownership
  silently; confirm caller/account ownership at the gateway and preserve
  existing owner semantics.
- Legacy unbound webhook rows are not auto-bound. Current account-matched
  subscription fanout excludes unbound rows; decide whether the UI should allow
  explicit repair/rebinding or present them as quarantined if such rows exist.
- Proposed compatibility: create requires a non-empty explicit account;
  omitted `account_id` on PATCH preserves the current binding; an explicit
  account switch is allowed only after same-owner and source-registration
  validation. Empty account on create or explicit clearing should not create an
  unscoped source. Confirm this policy during approval if different legacy
  semantics are desired.
- The current UI's body-builder test also serializes a blank account for an
  unbound draft. The form-level validation should prevent submission without
  an account; preserve the body-builder contract without treating it as server
  acceptance.
- Existing working-tree changes include modifications to
  `internal/gateway/automation.go`, frontend automation tests/routes, the
  standalone OpenAPI files, and many unrelated files/assets/deletions. They
  were not produced by this preparation and must not be overwritten.

## D. Implementation plan

1. **`internal/gateway/automation.go`** — add presence-aware `AccountID` fields
   to webhook/workflow requests and the webhook/workflow views. Map webhook
   account input; validate explicit webhook accounts against the authenticated
   user's account and source registrations. Treat a workflow account as an
   optional source-account claim and let the store remain authoritative.
2. **`internal/automation/webhooks/service.go` and
   `internal/channelstore/webhooks.go`** — carry an explicit account through
   create/update, preserve binding when PATCH omits it, permit only a valid
   same-owner account change, and validate every new source against the selected
   account. Keep legacy unbound rows unbound unless explicitly repaired; do not
   infer an account.
3. **`internal/automation/webhooks/payload.go`** — add `account_id` to the
   source payload from `MessageEvent.AccountID`; retain `managed_channel_id`,
   `client_key`, remote peer ID and labels unchanged. Add/extend payload tests.
4. **`web/apps/web/app/components/automation/webhook-form.tsx`,
   `workflow-form.tsx`, and automation form routes** — require explicit account
   scope before submit, keep source channel options filtered to the chosen
   account, restore account selection from API views, and leave destination
   account selection independent. Preserve body-builder serialization and old
   PATCH clients' omitted-field behavior.
5. **`docs/openapi.yaml` and contract tests** — document request/view account
   fields and the additive webhook source payload. Add focused assertions for
   request/response schemas; do not hand-edit generated pages.
6. Run the focused Go/UI Red tests to Green, relevant webhook/workflow/event
   tests, OpenAPI/Scalar tests, then applicable `go test ./...`, `go vet`,
   `go build`, web typecheck/tests, formatting and diff checks. Record exact
   results; no live Telegram or receiver verification is claimed.

### Must not change

- Do not change HTTP route paths or Telegram dial/client selection.
- Do not derive account identity from `client_key`, a first account, a
  destination account, or an unverified channel peer.
- Do not change workflow destination account independence or permission
  identity.
- Do not remove existing webhook payload fields or alter their meanings.
- Do not alter unrelated dirty gateway, UI, OpenAPI, embedded-panel or Graphify
  work.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `internal/gateway/automation_account_scope_test.go` | `TestWebhookRequiresAndReturnsItsExplicitAccount` | Require explicit webhook scope and return account/source IDs. | PASS with all focused gateway account-scope cases. | `go test ./internal/gateway -run '^Test(WebhookRequiresAndReturnsItsExplicitAccount|WebhookRejectsSourcesOutsideItsSelectedAccount|WebhookUpdateCanMoveBetweenOwnedAccountsWithNewSources|WorkflowSourceAccountClaimMustMatchItsManagedChannel|WebhookAccountMustBelongToTheAuthenticatedOwner)$' -count=1` |
| same | `TestWebhookRejectsSourcesOutsideItsSelectedAccount` | Reject source registered under another account. | PASS in the focused gateway command. | same command |
| same | `TestWebhookUpdateCanMoveBetweenOwnedAccountsWithNewSources` | Allow explicit account rebind with matching replacement source. | PASS in the focused gateway command. | same command |
| same | `TestWorkflowSourceAccountClaimMustMatchItsManagedChannel` | Validate source account claim and return canonical account. | PASS in the focused gateway command. | same command |
| `internal/channelstore/webhooks_test.go` | `TestWebhookUpdateMovesAccountWithItsSourceRegistration`, `TestLegacyUnboundWebhookStaysUnboundWhenAccountIsOmitted` | Preserve omitted bindings, allow validated owner-scoped moves, and do not auto-bind legacy records. | PASS. | `go test ./internal/channelstore -run '^Test(WebhookUpdateMovesAccountWithItsSourceRegistration|LegacyUnboundWebhookStaysUnboundWhenAccountIsOmitted|WebhookSourcesAreReplacedListedAndCascaded)$' -count=1` |
| `internal/automation/webhooks/payload_test.go` | `TestSourceCarriesTheChannelsOwnNamingUnderStableKeys` | Pin stable source identifiers plus additive account ID. | PASS. | `go test ./internal/automation/webhooks -run '^TestSourceCarriesTheChannelsOwnNamingUnderStableKeys$' -count=1` |
| `web/apps/web/app/components/automation/webhook-form.test.tsx` | `a webhook source cannot be saved until its Telegram account is explicit` | Prevent implicit account selection for webhook sources. | PASS: 46/46. | `node scripts/test-webhook.mjs app/components/automation/webhook-form.test.tsx` (from `web/apps/web`) |
| `web/apps/web/app/components/automation/workflow-form.test.tsx` | `a workflow source cannot be saved until its Telegram account is explicit` | Prevent implicit account selection for workflow source. | PASS: 46/46. | `node scripts/test-automation.mjs app/components/automation/workflow-form.test.tsx` (from `web/apps/web`) |
| same webhook form test file | `a create posts exactly the fields the contract names` | Preserve the existing empty-account body-builder serialization; never guess an account. | PASS within 45 other webhook tests. | `node scripts/test-webhook.mjs app/components/automation/webhook-form.test.tsx` |

## F. Red-phase evidence

- Gateway command:
  `go test ./internal/gateway -run '^Test(WebhookRequiresAndReturnsItsExplicitAccount|WebhookRejectsSourcesOutsideItsSelectedAccount|WebhookUpdateCanMoveBetweenOwnedAccountsWithNewSources|WorkflowSourceAccountClaimMustMatchItsManagedChannel)$' -count=1`
- Exit code: `1`; package compiled and all four new tests failed on assertions.
- Failure excerpt:
  ```
  TestWebhookRequiresAndReturnsItsExplicitAccount: missing-account response =
  {"error":{"code":"invalid_input","message":"the JSON object contains an unknown field or an invalid field type."}}
  TestWebhookUpdateCanMoveBetweenOwnedAccountsWithNewSources: status = 400, want 201
  TestWorkflowSourceAccountClaimMustMatchItsManagedChannel: mismatched-source
  response contains the generic unknown-field error
  ```
- Payload command:
  `go test ./internal/automation/webhooks -run '^TestSourceCarriesTheChannelsOwnNamingUnderStableKeys$' -count=1`
- Exit code: `1`; failure: `source.account_id = <nil> (<nil>), want acc_testfixture`.
- Frontend commands:
  ```
  node scripts/test-webhook.mjs app/components/automation/webhook-form.test.tsx
  node scripts/test-automation.mjs app/components/automation/workflow-form.test.tsx
  ```
  Both exit `1`; each reports 45 pass / 1 fail. The only failures are the new
  explicit-account submit assertions: each form currently enables Save when a
  source is selected without an account.
- The Go failures are genuine behavior Reds: compilation succeeds, and
  strict decoding rejects the account fields before the new validation and
  response behavior can occur. The payload assertion reaches JSON serialization
  and proves the field is missing. The UI assertions reach rendered form
  behavior; unrelated tests in each focused file pass.
- Environment/infrastructure failures: none observed. `git diff --check` on the
  new/related test files passed.

## G. Implementation instructions

1. Verify you are authorized: the user explicitly named this handoff as
   approved. If not, stop and report `AWAITING_APPROVAL`.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this file, and
   `.agents/skills/tdd-go/SKILL.md`. Do not re-run repository-wide discovery.
3. Confirm the baseline commit still exists and the working tree is sane;
   re-run the Red command in §F and compare with the recorded evidence.
4. Execute §D in order. Do not rewrite §E tests except to fix genuine test
   bugs, and say so in §J if you do.
5. Run §H validation. Record results in §I and §J.

## H. Validation

- Targeted Go: the gateway and webhook commands in §E, plus relevant
  `internal/channelstore`, `internal/automation/events`,
  `internal/automation/workflows`, and `internal/automation/webhooks` tests.
- API contract: `go test ./docs ./internal/gateway -run 'OpenAPI|ScalarDocs' -count=1`
  and focused handler tests.
- Frontend: both focused scripts in §E, `npm test --workspace web`, and
  `npm run typecheck` from `web/`.
- Static/regression: `gofmt -l .`, `go vet ./...`, `go build ./...`,
  `go test ./...`, and `git diff --check`; report unrelated existing failures
  distinctly rather than claiming a pass.
- Done when: all acceptance criteria in §B are checked, focused and regression
  tests pass, static checks are clean, and §J records the actual commands run
  with their outcomes.

## I. Progress

- [x] Discovery completed
- [x] Plan written
- [x] Tests written (§E)
- [x] Red verified (§F)
- [x] Approved by user
- [x] Implementation started
- [x] Targeted tests passed
- [ ] Regression tests passed
- [ ] Validation complete → status remains `VERIFYING`

## J. Final notes

User approved this handoff on 2026-11-26. Preflight confirmed the baseline commit
exists and the recorded Reds remain present. The current worktree contains
extensive pre-existing changes and deletions. The overlapping diffs inspected
in `payload.go` (API media URL mount), `gateway/automation.go` (WordPress
destination ownership), and the automation form routes (shared resource cache)
are unrelated to account scope and will be preserved.

### Implementation and verification (2026-11-26)

- Added presence-aware webhook/workflow account request fields and canonical
  account response fields. Webhook create requires a caller-owned Telegram
  account; PATCH omission retains its binding, while an explicit account move
  is validated against the caller and every selected managed source. Workflow
  storage remains authoritative for the source account and rejects a mismatched
  optional claim. Telegram destination accounts remain independent.
- Webhook source payloads now add `account_id` from the observed event. The
  webhook and workflow forms block saves until their source scope is explicit.
  OpenAPI request, response and webhook event-source schemas describe the
  account identities.
- Added storage coverage for omitted account preservation, validated account
  moves, cross-owner refusal and legacy unbound preservation. Existing gateway
  webhook test fixtures were updated to submit explicit account IDs and use an
  account-owning test principal; the operator-token case continues to assert
  that it cannot bind a personal webhook account.
- PASS: focused gateway account-scope tests, webhook store tests,
  `internal/channelstore`, `internal/automation/events`, `internal/automation/workflows`,
  `internal/automation/webhooks`, focused OpenAPI account-contract test, both
  focused form suites (46/46 each), `npm test --workspace web`,
  `npm run typecheck`, `go vet ./...`, `go build ./...`, and `git diff --check`.
- NOT PASS: `go test ./... -count=1` remains red in `docs`, `internal/gateway`
  and `internal/gotdclient`. The docs failures are the existing local-channel
  route assertions; gateway output includes broad dirty-tree permission/owner/
  route fixtures and webhook queue-owner mismatches; gotd reports the sticker
  destination readback test. These failures were not established against the
  baseline commit. The broader `go test ./docs ./internal/gateway -run
  'OpenAPI|ScalarDocs'` command also fails only the local-channel path contract;
  the focused automation account contract passes. `gofmt -l .` reports six
  other repository files, none changed for this handoff.
- Graphify `graph_stats` remains unavailable; the saved graph is locator-only.
  No live Telegram, external webhook receiver, authenticated browser interaction,
  commit or deployment was performed. Keep the handoff `VERIFYING` until the
  repository-wide regression blockers are resolved or explicitly accepted.
