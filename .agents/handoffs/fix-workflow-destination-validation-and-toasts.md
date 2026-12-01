---
task_id: fix-workflow-destination-validation-and-toasts
title: Fix workflow destination validation and use error toasts
status: VERIFYING
created: 2026-12-01
updated: 2026-12-01
baseline_commit: e0b70d941e05a9362da36a55bb3b026f9277f7d6
approval: granted (by user, 2026-12-01)
---

# Fix workflow destination validation and use error toasts

## A. Metadata

The shared workflow create/edit form is affected. The user explicitly approved
this handoff on 2026-12-01.

## B. Requirements

### Problem

A valid Telegram destination selected in the workflow form is rejected with
«دست‌کم یک مقصد هنوز کامل نیست…». Discovery traced this to the browser form
serializer omitting the selected Telegram `accountID`; `clientAction` parses the
omitted property as `""`, and the existing destination validator correctly
rejects it. The backend independently requires `account_id`, so validation must
not be relaxed.

The shared form also renders an action error as a large inline alert while
rendering some of the same reason beside a field. The root already mounts the
project's `ToastProvider`; route code uses `useToast()` and the provider
deduplicates identical messages within 2.5 seconds.

### Desired behavior

- Serialize each Telegram destination's exact selected account ID along with
  its client key, channel ID, options and enabled state.
- Keep validation for missing account, client key, channel/site, name, source,
  and the existing disabled-destination business rules intact.
- Use one error toast for a client-side or backend form submission failure;
  avoid repeat notices from rerenders/revalidations.
- Remove duplicate form-level error banners while retaining helpful
  field-level validation indicators and conflict navigation.
- Keep the user's draft when a request fails. Apply the same shared logic on
  workflow create and edit.

### Acceptance criteria

- [x] One and multiple valid Telegram channels serialize their exact account
      IDs and are accepted on create and edit.
- [x] Telegram + WordPress, WordPress-only, multiple account blocks, and
      account/channel changes retain the correct destination identity.
- [x] Incomplete destinations remain blocked; no validation rule is weakened.
- [x] Existing enable/disable destination and workflow rules are unchanged.
- [x] Client and backend submission errors use the existing error toast once,
      with no redundant form-level alert.
- [x] Success toasts and Persian/RTL behavior remain intact; failed requests
      preserve typed values and duplicate submissions are guarded.
- [ ] Focused automation tests, web typecheck/build, and relevant formatting
      checks are run and reported honestly.

### Out of scope

- API/schema/database changes, changes to publishing semantics, new
  notification libraries/providers, and unrelated automation form refactors.
- Synchronizing embedded assets: the generated panel tree is already dirty and
  includes user-owned changes; inspect the build script and working tree first.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `web/apps/web/app/components/automation/workflow-form.tsx` | Shared create/edit form; destination block state, completeness checks, inline alert and UI submit handler. |
| `web/apps/web/app/routes/_panel/automation-workflow-form.tsx` | Shared route/action; serializes form state, parses destination JSON, validates and submits API body, reports success. |
| `web/apps/web/app/lib/automation.ts` | `DestinationDraft`, `workflowBody`, and the canonical wire mapping; includes Telegram `account_id`. |
| `web/apps/web/app/components/automation/workflow-form.test.tsx` | Existing destination and create/edit action regression suite. |
| `web/packages/ui/src/components/toast.tsx` | Existing `ToastProvider`/`useToast` utility, variants and message deduplication. |
| `web/apps/web/app/root.tsx` | Mounts exactly one `ToastProvider` and the shared API connection-error bridge. |
| `internal/channelstore/workflows.go` | Backend `validateWorkflowDestinations`; requires Telegram `client_key`, `account_id`, nonzero `channel_id`. |

### Symbols and contracts

- `WorkflowForm` (`workflow-form.tsx`) derives destination blocks from the
  canonical `WorkflowDraft`; `isCompleteDestination` requires Telegram
  `accountID`, `clientKey`, and nonzero `channelID`.
- Its `onSubmit` serializes destination rows as camelCase JSON. At baseline it
  includes `clientKey`, `channelID`, `siteID`, `options`, and `enabled`, but
  omits `accountID`.
- `clientAction` parses that JSON via `readDestinations`; an absent/non-string
  account is deliberately normalized to `""`. It rejects the row before the API
  call.
- `workflowBody` maps Telegram draft rows to API `account_id`,
  `client_key`, and `channel_id`; no API contract change is needed.
- `useToast()` from `@workspace/ui/components/toast` is already imported by the
  workflow route for success notifications. The provider drops duplicate text
  inside 2.5 seconds. The app root already owns the provider.
- Backend validation requires all three Telegram identity fields and validates
  type-specific address exclusivity. It must remain unchanged.

### Dependencies and call paths

- Select destination account/channel → update `WorkflowDraft.destinations` →
  `WorkflowForm.onSubmit` serializes rows → route `clientAction` parses them →
  `isCompleteDestination` validation → `workflowBody` builds API body →
  gateway/store validation.
- In the failing path the account ID is lost between `WorkflowForm.onSubmit`
  and `clientAction`; the validator is not the defect.
- Create and edit both render the same `WorkflowForm` and use the same
  `clientAction`.
- Action errors return `ActionData.error` and optional `fieldErrors`; the page
  currently passes both to `WorkflowForm`, which can display the same failure
  in the page banner and a field section.

### Graphify findings

- `graph_stats` reports 12,408 nodes, 57,031 edges, 32 communities.
- Targeted traversal located the shared workflow component and route, the
  `workflowBody` wire mapper, and toast provider/useToast. `git log` associates
  the graph output with baseline `e0b70d9`; source files were verified directly.
- Current working tree has substantial unrelated dirty publishing/database
  work, including dirty STATE/LOG and generated panel assets. Preserve all of
  it.

### Constraints that apply

- Follow `AGENTS.md` prepare/implement lifecycle: this session only writes
  tests, documents a handoff, and stops. Production changes require the user to
  explicitly approve this handoff by name.
- Keep account IDs opaque, preserve all real validation, preserve entered
  values on refusals, use existing UI/toast conventions and avoid new providers.
- Do not rebuild/mirror the embedded panel while its generated assets are
  already dirty without first proving the exact output safe.

### Unknowns / risks

- The exact screenshot was not available as a file in the working tree; the
  reported Persian message and current code reproduce the symptom.
- Existing tests are Node SSR/action tests, not browser interaction tests. The
  initial regression reproduces the real serialized payload at the action
  boundary; implementation should add/retain a test directly pinning the
  destination serializer's `accountID` mapping (extract a small pure helper if
  needed).
- Browser-level toast timing/duplicate-submit behavior is not currently
  exercised by this suite; use the nearest existing runner and state clearly if
  browser automation is unavailable.

## D. Implementation plan

1. `workflow-form.tsx` — include each row's exact `accountID` in destination
   serialization. Keep account changes clearing channel choices and all
   destination completeness rules unchanged.
2. `workflow-form.test.tsx` and, if useful, a small pure serializer helper —
   pin serialized Telegram account identity for one/multiple channels, changed
   account/channel, WordPress and mixed destinations. Make the test exercise the
   form serializer, not just a hand-built `clientAction` payload.
3. `workflow-form.tsx` — route client-side validation errors through the
   existing `useToast()` provider, retaining useful field-level indicators and
   existing enable refusal behavior; remove the redundant form-level banner.
4. `automation-workflow-form.tsx` — report action/backend errors through one
   deduplicated submission-result effect using `useToast()`, retain success
   notifications, and prevent duplicate submissions without resetting draft
   values on failure. Keep source-conflict link behavior useful without a
   duplicate red alert.
5. Add/update tests for valid/invalid create and edit payloads, backend/API
   failures, notification-once behavior, disabled destinations, WordPress and
   multi-destination cases. Run targeted automation tests, `npm run typecheck`,
   `npm run build`, relevant Prettier and `git diff --check`; report existing
   worktree blockers precisely.

### Must not change

- `internal/channelstore/workflows.go`, gateway/API schemas, database schema,
  publishing code, route URLs/permissions, workflow wire contract, or
  `ToastProvider` configuration.
- Existing user changes or generated assets outside the focused workflow
  component/route/test and required memory/handoff records.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `web/apps/web/app/components/automation/workflow-form.test.tsx` | `saving the form's serialized Telegram destinations preserves their account` | Reproduces real UI's current JSON shape for multiple Telegram channels; expects successful API write and exact account IDs. | FAIL (expected Red) | `node scripts/test-automation.mjs app/components/automation/workflow-form.test.tsx` |
| `web/apps/web/app/components/automation/workflow-form.test.tsx` | `a backend form error is not rendered as a duplicate inline alert` | Prevents rendering backend submission errors again as a form-level alert; toast remains the notification surface. | FAIL (expected Red) | `node scripts/test-automation.mjs app/components/automation/workflow-form.test.tsx` |
| Existing workflow form suite | 49 existing tests in the same run | Baseline validation for create/edit, WordPress, channel grouping, options, and existing errors. | PASS (49) | Same command |

## F. Red-phase evidence

- Command: `node scripts/test-automation.mjs app/components/automation/workflow-form.test.tsx`
- Exit code: `1`
- Result: 51 tests, 49 passed, 2 failed; esbuild compiled the test bundle and
  Node assertions ran.
- Failure excerpts:
  ```
  a backend form error is not rendered as a duplicate inline alert
  AssertionError: ok(!out.includes(message))
  ```
  ```
  saving the form's serialized Telegram destinations preserves their account
  AssertionError: Expected values to be strictly equal: undefined !== true
  ```
- Why each failure is a genuine Red:
  - The serialization test submits the current UI JSON shape (account omitted),
    which `clientAction` correctly considers incomplete. It asserts the valid
    page configuration is saved and the exact account survives into the API
    destination rows.
  - The alert test renders the shared form with an action error and proves the
    same error is currently shown inline instead of only by the existing toast
    convention.
- Environment/unrelated failures: none in this focused run. An initial direct
  `node --test` attempt on the `.tsx` file failed because Node does not load TSX
  directly; the prescribed esbuild runner was used for the Red evidence.

## G. Implementation instructions

1. Verify the user explicitly approved
   `.agents/handoffs/fix-workflow-destination-validation-and-toasts.md`.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this file, and
   `.agents/skills/telesync-admin-ui/SKILL.md`; do not repeat repository-wide
   discovery.
3. Re-run the Red command and compare with §F.
4. Implement §D in order, starting with the account serialization regression.
   Never relax `isCompleteDestination`, `readDestinations`, or backend rules to
   make the request pass.
5. Record actual verification and remaining limitations in §I/§J and update
   `.agents/memory/STATE.md` and append `.agents/memory/LOG.md`.

## H. Validation

- Focused: `cd web/apps/web && node scripts/test-automation.mjs app/components/automation/workflow-form.test.tsx`
- Regression: `cd web/apps/web && node scripts/test-automation.mjs`
- Typecheck/build: `cd web/apps/web && npm run typecheck && npm run build`
- Formatting: scoped Prettier check and `git diff --check`.
- Done when: acceptance criteria in §B are checked, tests assert the actual
  browser serialization, focused/full automation test results are recorded,
  relevant typecheck/build/format checks are run, and no API/database or
  unrelated generated assets changed.

## I. Progress

- [x] Discovery completed
- [x] Plan written
- [x] Tests written (§E)
- [x] Red verified (§F)
- [x] Approved by user
- [x] Implementation started
- [x] Targeted tests passed
- [x] Regression tests passed
- [ ] Validation complete → status `DONE`

## J. Final notes

Implemented the serializer fix and toast-based error reporting. The serializer
now preserves each destination's `accountID`; existing validation remains
unchanged. Client validation errors are sent to the existing toast utility,
action failures are toasted once on the submission transition (connection
failures remain with the root API connection-error bridge), and the duplicate
form-level error banner was removed. Source-conflict guidance remains as a
field-section callout. Submission is guarded while pending.

Verification on 2026-12-01:

- Focused workflow form suite: 53/53 pass.
- Full automation suite: 220/220 pass.
- `npm run build` in `web/apps/web`: pass.
- `npm run typecheck` in `web/packages/ui`: pass.
- Scoped Prettier and scoped `git diff --check`: pass.
- `npm run typecheck` in `web/apps/web`: blocked by four unrelated existing
  errors in `channel-information-dialog.test.tsx`, `channel-information-dialog.tsx`,
  and two stale `stats.test.tsx` hardware fixtures. No errors were reported in
  the changed workflow files.

The SSR/action runner does not exercise browser toast timing or duplicate-submit
interactions; those remain unverified in a browser. The route's transition guard,
pending-submit guard, root connection-error bridge, and existing toast
deduplication are retained. The worktree already contains unrelated publishing,
database, webhook, and generated-panel changes; these were preserved and the
embedded panel was not synchronized.
