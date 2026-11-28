---
task_id: remove-automation-telegram-server-picker
title: Remove redundant Telegram server selection from workflow and webhook forms
status: AWAITING_APPROVAL
created: 2026-11-26
updated: 2026-11-26
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: not_requested
---

<!-- Status values: DISCOVERING | PLANNING | WRITING_TESTS | AWAITING_APPROVAL |
     APPROVED | IMPLEMENTING | VERIFYING | DONE | BLOCKED
     approval: not_requested | granted (by <who>, <date>) | blocked -->

# Remove redundant Telegram server selection from workflow and webhook forms

## A. Metadata

Prepared against the baseline commit above and the current extensively modified
worktree. This is a frontend behavior change only. No production code has been
changed in this preparation; the only task edits are six failing regression
tests in the already-dirty workflow and webhook test files. Approval has not
been requested or granted.

## B. Requirements

### Problem

Both automation source forms currently ask the operator to choose a Telegram
server separately from the Telegram account. This duplicates information:
`TelegramAccount.server_key` already identifies the account's configured
connection, and each managed source channel carries both `account_id` and
`client_key`. The forms already have account-based source filtering, but still
render `SourceServerField` and disable the source-channel picker until a server
is chosen.

### Desired behavior

- The workflow and webhook source forms do not render a Telegram server
  selector or tell the operator to choose a server.
- The operator chooses the Telegram account; its managed channels become the
  source choices without a second server choice.
- Source choices remain scoped to that account. An absent account does not
  silently select one or widen access; an existing source is not rebound to a
  different account without an explicit choice.
- The automation form loaders do not fetch the server inventory solely to
  populate a field that no longer exists.

### Acceptance criteria

- [ ] Workflow form renders its account and source-channel controls, but no
  Telegram server field or server-selection placeholder.
- [ ] Webhook form renders its account and source-channel controls, but no
  Telegram server field or server-selection placeholder.
- [ ] Selecting an account makes only its managed source channels available;
  saving still requires the explicit account and the required source channel(s).
- [ ] Neither automation form loader requests `GET /api/v1/telegram` just to
  populate server choices.
- [ ] Existing source locking, account ownership, destination account choices,
  webhook payload, and other form validations remain intact.
- [ ] Focused automation tests, web typecheck/build, and relevant embedded-panel
  checks pass. The change is not described as user-verified until the owner
  checks both admin pages.

### Out of scope

- Removing account selection or changing account ownership/binding rules.
- Changing Telegram account/server configuration, backend routes, or API
  contracts.
- Removing `TelegramServerCombobox` from the application; it remains used by
  publishing UI.
- Changing workflow destination account selection, WordPress controls, or
  Telegram delivery behavior.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `web/apps/web/app/components/automation/source-selection.tsx` | Shared account/channel scoping helpers and the `SourceServerField` wrapper. |
| `web/apps/web/app/components/automation/workflow-form.tsx` | Workflow source account, server selector, source picker and save guards. |
| `web/apps/web/app/components/automation/webhook-form.tsx` | Webhook source account, server selector, source picker and save guards. |
| `web/apps/web/app/routes/_panel/automation-workflow-form.tsx` | Workflow loader fetches and returns the server inventory. |
| `web/apps/web/app/routes/_panel/automation-webhook-form.tsx` | Webhook loader fetches and returns the server inventory. |
| `web/apps/web/app/lib/types.ts` | `TelegramAccount.server_key` and managed-channel `account_id` / `client_key` types. |
| `web/apps/web/app/components/automation/workflow-form.test.tsx` | Workflow form and loader behavior tests. |
| `web/apps/web/app/components/automation/webhook-form.test.tsx` | Webhook form and loader behavior tests. |
| `web/apps/web/app/components/telegram-server-combobox.tsx` | Generic selector still used by publishing UI; must remain. |

### Symbols and contracts

- `TelegramAccount.server_key` — configured connection key carried on the
  account DTO (`lib/types.ts:109-128`).
- `SourceChannel` — carries local managed-channel `id`, `accountId`, and
  `clientKey` (`source-selection.tsx:12-22`).
- `channelsForAccount()` and `sourceItemsForAccount()` — scope source channels
  to an account and preserve already-selected rows during form transitions
  (`source-selection.tsx:100-139`).
- `WorkflowForm()` currently calls `serverKeyFor()`, `channelsForServer()`, and
  `SourceServerField()` in addition to its account-scoped channel helpers.
- `WebhookForm()` currently calls `serverKeyFor()`, `reachableIds()`, and
  `SourceServerField()` in addition to its account-scoped channel helpers.
- Both route loaders independently fetch `/telegram` for the selector; neither
  call changes a backend route or response contract.

### Dependencies and call paths

- Workflow route `clientLoader()` → `/local/channels`, account list, and
  `/telegram` → `WorkflowForm()` → `SourceServerField()` →
  `TelegramServerCombobox()`.
- Webhook route `clientLoader()` → `/local/channels`, account list, and
  `/telegram` → `WebhookForm()` → `SourceServerField()` →
  `TelegramServerCombobox()`.
- In both forms, account changes already filter channel rows through
  `channelsForAccount()` and clear a source that belongs to a different
  account.
- Workflow Telegram destinations already choose an account and derive their
  `clientKey` from `selected.server_key`; they do not need a second server
  selector and are not part of this change.

### Graphify findings

- `graphify stats` is unsupported in this environment and no `graph_stats` tool
  is exposed. Manual stats on the saved graph reported 12,408 nodes and 57,031
  links. Its manifest hashes do not match the current form/test files, so the
  saved full graph is stale for this worktree and was not treated as current
  evidence.
- To avoid overwriting pre-existing dirty `graphify-out/` work, a fresh targeted
  AST graph was extracted in the approved temp area from the ten relevant
  frontend source/test files: 324 nodes and 652 edges. Its call/import edges
  confirm both form → `SourceServerField()` → `TelegramServerCombobox()` and
  both form → `channelsForAccount()` paths. The targeted community clustering
  places both forms and their source-selection helpers together (community 9),
  `SourceServerField()` in community 8, and `TelegramAccount` in community 7.
- The repository-wide `graphify-out/` already contains extensive modified and
  untracked generated work; it was preserved and not refreshed in place.

### Constraints that apply

- Account identity remains explicit and account-scoped; do not fall back to a
  different account or widen the channel list.
- Keep workflow source locking and destination account identities unchanged.
- Keep the generic `TelegramServerCombobox` because publishing screens use it.
- This changes no API route, request/response DTO, permission, or OpenAPI
  contract; do not add speculative contract edits.
- Preserve existing dirty changes in the automation forms, routes, tests,
  embedded panel, and Graphify outputs.

### Unknowns / risks

- The exact browser appearance has not been checked in an authenticated admin
  session. Owner verification of both pages remains required.
- Removing the `/telegram` reads also removes an unnecessary `servers.view`
  dependency from these forms; confirm this is desired as part of the change.
- The existing account-scoped helper preserves selected rows while the account
  is unset. Implementation must keep legacy selections visible/repairable
  without offering unowned channels as new choices.

## D. Implementation plan

1. **`source-selection.tsx`** — Retire the server-only field/filter helpers
   from automation source selection once their call sites are removed. Retain
   `accountId`, `clientKey`, and account-scoped helpers; do not delete the
   generic server selector used elsewhere.
2. **`workflow-form.tsx`** — Remove the source server prop/state/error/control.
   Make the selected account drive the source-channel options and picker
   availability; preserve the explicit-account and local source-id save guards.
3. **`webhook-form.tsx`** — Remove the equivalent server prop/state/error/control.
   Keep account plus source-channel requirements, and preserve existing selected
   rows until an explicit account change scopes them.
4. **Both route modules** — Stop requesting `/telegram` for the forms and remove
   the server-list loader fields/imports. Continue loading owned accounts and
   managed source channels.
5. **Both form test files** — Replace server-choice expectations with assertions
   for account-driven channel selection and add loader assertions that no server
   inventory request is made. Keep/extend account-isolation and save-blocking
   coverage rather than weakening it.
6. Run the focused automation suite, web typecheck/build, inspect generated
   embedded-panel changes if the established build workflow updates them, and
   preserve every unrelated pre-existing edit.

### Must not change

- Backend automation data, API routes/contracts, OpenAPI schemas, or migrations.
- Account selection/ownership requirements and account-scoped channel behavior.
- Workflow destination accounts or the publishing UI's use of
  `TelegramServerCombobox`.
- Unrelated WordPress, authorization, cache, and UI work already present in the
  worktree.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `workflow-form.test.tsx` | `a workflow source follows its account without a separate server choice` | No server field; an explicit account makes source channels selectable. | FAIL (expected Red) | `cd web/apps/web && node scripts/test-automation.mjs` |
| `workflow-form.test.tsx` | `choosing a workflow account enables its source-channel picker` | Account selection alone enables the workflow source picker. | FAIL (expected Red) | Same |
| `workflow-form.test.tsx` | `loading a workflow form does not request a separate server list` | No unneeded `/api/v1/telegram` loader read. | FAIL (expected Red) | Same |
| `webhook-form.test.tsx` | `a webhook source follows its account without a separate server choice` | No server field; an explicit account makes source channels selectable. | FAIL (expected Red) | Same |
| `webhook-form.test.tsx` | `choosing a webhook account enables its source-channel picker` | Account selection alone enables the webhook source picker. | FAIL (expected Red) | Same |
| `webhook-form.test.tsx` | `loading a webhook form does not request a separate server list` | No unneeded `/api/v1/telegram` loader read. | FAIL (expected Red) | Same |

## F. Red-phase evidence

- Command: `node scripts/test-automation.mjs` from `web/apps/web`
- Exit code: `1`
- Result: 210 tests ran; 204 passed and the six new tests above failed.
- Failure excerpts:
  ```
  ✖ loading a webhook form does not request a separate server list
  ✖ a webhook source follows its account without a separate server choice
  ✖ choosing a webhook account enables its source-channel picker
  ✖ a workflow source follows its account without a separate server choice
  ✖ choosing a workflow account enables its source-channel picker
  ✖ loading a workflow form does not request a separate server list
  ```
- Why each failure is a genuine Red:
  - Both server-control assertions fail because the current rendered markup
    includes `webhook-source-server` / `workflow-source-server`.
  - Both account-picker assertions fail because the current forms still disable
    their source pickers when no separate server is selected.
  - Both loader assertions fail because the current loaders request
    `/api/v1/telegram`.
  - The test bundle compiled and the other 204 automation tests passed; no
    infrastructure or compilation failure occurred.
- Environment/unrelated failures: none observed in this focused run.

## G. Implementation instructions

1. Verify this handoff has been explicitly approved by name before changing
   production code.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this file, and
   the relevant frontend/TDD guidance.
3. Re-run the Red command and compare it with §F.
4. Implement §D without disturbing account scope or the other dirty changes.
5. Run the §H checks and record actual results; do not call the change user-
   verified until the owner checks both admin pages.

## H. Validation

- Focused: `cd web/apps/web && node scripts/test-automation.mjs`
- Regression: `cd web && npm test --workspace web`; `cd web && npm run typecheck`
- Build: `cd web && npm run build`; run the existing embedded-panel build/test
  flow if the built panel must be refreshed.
- Static: `git diff --check`; inspect the task diff and confirm no API contract
  or backend files changed.
- Done when: all §B acceptance criteria pass, both pages are checked by the
  owner, and §J records test/build results and any remaining verification gap.

## I. Progress

- [x] Discovery completed
- [x] Plan written
- [x] Tests written (§E)
- [x] Red verified (§F)
- [ ] Approved by user
- [ ] Implementation started
- [ ] Targeted tests passed
- [ ] Regression tests passed
- [ ] Validation complete → status `DONE`

## J. Final notes

Preparation only. No production/frontend, route-loader, API, OpenAPI, or
embedded-panel source changes were made. The six new tests are the only
task changes in the two test files, which already contained unrelated
uncommitted edits. The full dirty worktree and `graphify-out/` changes remain
preserved. Handoff awaits explicit approval.
