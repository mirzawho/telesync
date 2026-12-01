---
task_id: remove-channel-copy-progress-view
title: Close Channel History Copy Dialog After Acceptance
status: VERIFYING
created: 2026-12-01
updated: 2026-12-01
baseline_commit: e0b70d941e05a9362da36a55bb3b026f9277f7d6
approval: granted (by user, 2026-12-01)
---

# Close Channel History Copy Dialog After Acceptance

## A. Metadata

The user approved this named handoff on 2026-12-01. The dialog refactor is
implemented; validation is recorded in §J. No API, backend, or generated assets
were changed.

## B. Requirements

### Problem

`ChannelCopyDialog` currently changes into an operation-monitoring view after
the POST is accepted. It continues polling, displays operation details and
offers pause/resume/cancel controls. The requested UX is configure → submit →
success confirmation → close, while accepted work continues in the backend.

### Desired behavior

- Keep the dialog/form open and values intact while the create request is
  pending; prevent duplicate submits and keep the existing loading button.
- Treat the successful response from `createChannelHistoryCopy` as acceptance:
  show one localized success toast and immediately close. Do not fetch status,
  wait for processing, or show an intermediate screen.
- On refusal/error, remain open, retain entered values and show the existing
  error presentation; allow retry with existing request/idempotency behavior.
- Reopening a still-mounted dialog starts a fresh configuration session. All
  close paths reset its local form state.
- Remove only dialog-owned monitoring, polling, operation state/rendering and
  pause/resume/cancel logic. Keep API helpers, backend behavior, and other shared
  operation-management functionality untouched.
- Closing/unmounting cannot send a cancellation request or abort a successfully
  accepted operation. Do not bind the create request or operation lifetime to a
  dialog cleanup signal.
- Preserve request DTOs, range validation and serialization, destination
  filtering, account/channel loading, permissions, and current page location.

### Acceptance criteria

- [x] Dialog renders only copy configuration and submission UI.
- [x] Successful API acceptance shows the Persian success toast exactly once
  and immediately closes the dialog.
- [x] No post-submission progress view, counters, operation ID, mappings,
  statuses, pause/resume/cancel buttons, or status polling remains in this
  dialog.
- [x] Pending submission keeps the dialog open, blocks duplicate requests and
  preserves all form fields.
- [x] Submission failure keeps the dialog open and preserves entered values for
  correction/retry.
- [x] Reopening resets the configuration, including range mode and destinations.
- [x] Dialog close/unmount does not call pause/cancel or interrupt accepted
  backend work; no dialog-specific timer/subscription remains.
- [x] Existing message-ID/date range request payloads and shared API operation
  helpers remain unchanged.
- [x] Focused tests, available typecheck/build/static checks, and any available
  browser verification are recorded. No real copy operation is triggered.

### Out of scope

- Backend execution, worker/job scheduling, API endpoints/contracts, database,
  operation history, shared API pause/resume/cancel helpers, global monitoring,
  new management pages/navigation, existing range/date picker UI, and embedded
  panel assets.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `web/apps/web/app/components/channel-explorer/channel-copy-dialog.tsx` | Dialog state, form, POST submission, polling effect, operation rendering and controls. |
| `web/apps/web/app/components/channel-explorer/channel-copy-dialog.test.tsx` | Existing range/helper/source tests; three new lifecycle/monitoring regression tests were appended. |
| `web/apps/web/app/lib/channel-copy-api.ts` | Existing create/status/pause/resume/cancel API helpers and DTOs. Do not change. |
| `web/apps/web/app/lib/channel-copy-api.test.ts` | Existing request shape and source-bound operation route tests. |
| `web/apps/web/app/routes/_panel/channels.tsx` | Conditionally mounts the dialog and controls its open state on the channels page. |
| `web/apps/web/app/routes/_panel/channel-messages.tsx` | Keeps the dialog component mounted with controlled `open`, so reset-on-close is required for a fresh later session. |
| `web/apps/web/app/root.tsx` | One global `ToastProvider`, available to routes/components via `useToast`. |
| `web/packages/ui/src/components/toast.tsx` | Existing shared toast API: `useToast().toast({ variant, title, description })`. |
| `web/apps/web/scripts/test-panel.mjs` | Node `node:test` + esbuild runner already includes the dialog test file. |

### Symbols and contracts

- `ChannelCopyDialog({open, onOpenChange, token, sourceAccountID,
  sourceChannelID, sourceTitle})` is used from both Channels and Channel Messages.
- `createChannelHistoryCopy(...)` resolves to `ChannelCopyAccepted` containing
  `operation_id`, status, status URL and snapshot max ID. Its resolved response
  is the actual acceptance boundary; do not call `getChannelHistoryCopy` after it.
- `submit` already prevents duplicate submission with `pending`, uses an
  idempotency key for the same request fingerprint, preserves form state on
  catch, and resets `pending` in `finally`.
- Current state includes `operation`, `pollError`, `refreshVersion`,
  `requestIntent`, and pending. The polling effect waits with a timeout then
  fetches `getChannelHistoryCopy`; `control` calls pause/resume/cancel; `refresh`
  manually queries status; the render branches on `operation`.
- Existing success notifications use the root-owned Telesync `ToastProvider`,
  not Sonner or a new toast library.

### Dependencies and call paths

- `/admin/channels` → `ChannelCopyDialog`; the channel-messages route also
  renders it while toggling its `open` prop.
- Form submit → `createChannelHistoryCopy` POST → accepted response. Current
  flow stores the operation, then an effect polls the status endpoint and
  renders monitoring controls. The create call passes `{ token }`, not an
  `AbortSignal`.
- API-level status/control functions remain exported and tested in
  `channel-copy-api.ts`; repository search found no other app caller beyond this
  dialog and the API contract tests. Preserve the helpers regardless.
- The backend accepts and schedules the operation before returning from the
  existing create API. Status polling is presentation only; no create-operation
  abort/cancel cleanup is attached to the dialog.
- `ToastProvider` wraps the application root once, so the component can call
  `useToast` directly.

### Verified facts vs unknowns

- **Verified:** dialog-specific polling is the `useEffect` keyed by `operation`,
  `open`, and `refreshVersion`; it has an abort controller for status reads and
  a timer helper. It does not own the accepted background job.
- **Verified:** the dialog's only cancel/pause/resume calls are its `control`
  function and buttons; closing currently only delegates to `onOpenChange`.
- **Verified:** channel-messages keeps `ChannelCopyDialog` mounted when closed;
  without explicit reset, current range/destination state can survive reopening.
- **Verified:** Channels conditionally renders the component; its existing
  parent close callback removes the source selection and returns to the current
  channels page.
- **Unknown:** no DOM/browser test library or browser automation was found in
  the inspected test/MCP inventory. The current regression tests use source
  contracts, not rendered dialog interactions.
- **Unknown:** runtime API network failures after a server might have accepted
  a request remain the existing idempotency/retry scenario. Do not infer success
  without a successful accepted-response result, and preserve the same intent
  key while retrying the same request.

### Graphify findings

- `graph_stats`: 12,408 nodes, 57,031 edges, 32 communities. A targeted query
  surfaced `channels.tsx`, `ToastProvider`/`useToast`, and operation concepts,
  but the operation-specific query was noisy and not relied on for behavior.
- Local graph report provenance is stale (`887910fd`); repository HEAD is
  `e0b70d941e05a9362da36a55bb3b026f9277f7d6`. Treat Graphify as a map; verified
  all load-bearing behavior in source. Did not rebuild generated graph output in
  the heavily dirty checkout.

### Constraints that apply

- Follow `.agents/workflows/prepare-change.md`: test-only Red, named handoff,
  stop. Production edits require explicit user approval naming this handoff.
- Follow `.agents/skills/telesync-admin-ui/SKILL.md`: reuse shared UI and toast
  systems, preserve field values on refusal, and do not alter API/permission
  behavior.
- Preserve all unrelated dirty files and the existing user-owned
  Channel Copy dialog/date-picker work. Do not rebuild/prune embedded panel
  assets; generated assets are already dirty.
- Do not remove `channel-copy-api.ts` operation management helpers or backend
  pause/resume/cancel behavior.

## D. Implementation plan

1. **`web/apps/web/app/components/channel-explorer/channel-copy-dialog.tsx`**
   — add `useToast`; after and only after awaited create acceptance, show
   `variant: "success"`, title `عملیات کپی ثبت شد`, description
   `پیام‌ها در پس‌زمینه کپی می‌شوند.`, then reset and call
   `onOpenChange(false)`. Do not wait for operation status. Leave catch values
   intact and keep the dialog open; retain pending guard/loading button and
   request/idempotency behavior.
2. In the same file, remove the operation-only import/type/state, `TERMINAL`,
   status labels, timer helper, polling effect, manual refresh, pause/resume/
   cancel handler, operation conditional branches, operation details/lists and
   controls. Do not modify the API helper module.
3. Add a single dialog-close handler for Escape/outside/close-button paths that
   prevents user dismissal while submission is pending and resets the complete
   local configuration on close. Successful acceptance must use a close path
   that is not blocked by the still-pending render state. Reset ID/date fields,
   range mode/errors, destination selections and transient errors. Do not tie
   accepted operation execution to this reset/unmount. Existing account/channel
   list effects can keep their own abort cleanup.
4. **`web/apps/web/app/components/channel-explorer/channel-copy-dialog.test.tsx`**
   — keep the new tests and extend if useful; verify acceptance→single toast and
   close, removal of dialog monitoring, fresh reopen lifecycle, pending guard,
   refusal preserving values/open state, and that close has no cancel API call.
   Keep range/date/API tests unchanged. Current environment supports source
   contract and helper tests but has no DOM harness; do not fake a DOM.
5. Run the focused dialog/API tests, full panel runner, web app typecheck/build,
   scoped Prettier and `git diff --check`. Browser checks only if a real harness
   is discovered. Never trigger a real copy.

### Must not change

- `web/apps/web/app/lib/channel-copy-api.ts` or its tests; backend/API/OpenAPI,
  schemas, storage, operation execution, queue or worker behavior.
- `DateTimePicker`, existing range tabs/validation, destination selection and
  permission rules, page navigation, global toast implementation, other
  operation-management interfaces, or generated embedded assets.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `web/apps/web/app/components/channel-explorer/channel-copy-dialog.test.tsx` | `accepted copy closes the dialog and shows the shared success toast` | Require actual acceptance to produce localized success notification and close. | PASS | Focused esbuild bundle + `node --test`, command in §F; Green invocation in §J. |
| Same | `the configuration dialog has no operation monitoring or control state` | Reject dialog polling/status/control imports and progress UI. | PASS | Same. |
| Same | `closing starts a fresh form session, while submission failures stay open` | Require reset lifecycle on close and preserve failure semantics. | PASS | Same. |
| Same | pending/refusal retry contract | Keep the dialog open, loading state and duplicate-submit guard while preserving fields on failure. | PASS | Same. |
| Same | existing range/date/API-helper source tests | Guard unchanged payload/range behavior. | PASS; run with `TZ=America/New_York` gave all 12 dialog tests passing. | Same. |
| `web/apps/web/app/lib/channel-copy-api.test.ts` | accepted request and operation-control routes | Preserve request DTO and shared API helpers. | 3/3 PASS | Focused esbuild bundle + `node --test`, command in §J. |

## F. Red-phase evidence

- Command from `web/apps/web`:
  `../../node_modules/.bin/esbuild app/components/channel-explorer/channel-copy-dialog.test.tsx --bundle --platform=node --format=cjs --out-extension:.js=.cjs --jsx=automatic --outfile=.channel-copy-dialog.lifecycle.red.cjs --alias:@=/Volumes/NVME/Projects/Mirza/telesync/web/apps/web/app --alias:@workspace/ui=/Volumes/NVME/Projects/Mirza/telesync/web/packages/ui/src`
  followed by `node --test .channel-copy-dialog.lifecycle.red.cjs`.
- Exit code: `1`; bundle succeeded. Three new lifecycle tests fail as intended:
  success toast/close is absent, `getChannelHistoryCopy` monitoring remains, and
  there is no reset-on-close lifecycle. Eight assertions pass, including the
  pending/refusal contract; the timezone-specific DST assertion is skipped under
  the host timezone. Temporary bundle was removed.
- Failure excerpts:
  ```
  ✖ accepted copy closes the dialog and shows the shared success toast
  ✖ the configuration dialog has no operation monitoring or control state
    AssertionError: dialog should not contain getChannelHistoryCopy
  ✖ closing starts a fresh form session, while submission failures stay open
    AssertionError: source.includes("const resetForm =")
  ```
- This is a genuine assertion Red against existing production source, not a
  compiler/environment failure. No production code was changed.
- Existing working tree is heavily dirty across backend, frontend and generated
  embedded panel assets. The target dialog/test were already dirty from the
  previously approved Channel History Copy UI work; changes in this preparation
  are limited to appended test assertions and this handoff plus memory notes.

## G. Implementation instructions

1. Verify explicit approval names
   `.agents/handoffs/remove-channel-copy-progress-view.md`; otherwise stop at
   `AWAITING_APPROVAL`.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this handoff,
   `.agents/skills/tdd-go/SKILL.md`, and
   `.agents/skills/telesync-admin-ui/SKILL.md`.
3. Re-run §F against unchanged production source.
4. Implement §D only. Keep the create POST independent from dialog cleanup; do
   not add an abort signal or any operation cancellation on close.
5. Record validation honestly in §J and update `STATE.md`/`LOG.md`.

## H. Validation

- Targeted: dialog tests, existing channel-copy range/date tests and
  `channel-copy-api.test.ts`.
- Regression: `node scripts/test-panel.mjs`; app `npm run typecheck` and
  `npm run build`.
- Static: scoped Prettier and `git diff --check`.
- Browser: if tooling exists, verify pending, success/toast/close, failure/retry,
  reopen reset, Escape/outside close, no cancel request and no lingering
  polling. Use mocked API only; no live copy.
- Completion also requires reporting known full-suite/typecheck/browser
  limitations accurately.

## I. Progress

- [x] Discovery completed
- [x] Plan written
- [x] Tests written (§E)
- [x] Red verified (§F)
- [x] Approved by user (user, 2026-12-01)
- [x] Implementation started
- [x] Targeted tests passed
- [ ] Regression suite passed (panel runner has unrelated existing failures; details in §J)
- [ ] Validation complete → status `DONE`

## J. Final notes

Implemented the configuration-only flow in
`web/apps/web/app/components/channel-explorer/channel-copy-dialog.tsx`.
Removed operation state, status polling/timer, refresh, status labels, operation
rendering/counters/mappings, and pause/resume/cancel controls. On a valid
`ChannelCopyAccepted` response, the dialog displays one shared `useToast`
success message, resets the form and closes immediately. Failures keep the form
open with values and the same idempotency intent available for retry. All
ordinary close paths reset form/destination state and are ignored while the
create request is pending. The create request has no dialog-owned AbortSignal;
dialog close performs no control request. List-loading effects still abort their
own requests on close.

Validation on 2026-12-01:

- Focused dialog bundle under `TZ=America/New_York`: **12/12 passed**, including
  the new acceptance/toast/close, no-monitoring, fresh-reset, and failure/pending
  assertions.
- Existing mocked `channel-copy-api.test.ts`: **3/3 passed**; range payload and
  shared pause/resume/cancel API helpers were not modified.
- Production web build, shared UI package typecheck, scoped Prettier and
  `git diff --check`: **passed**.
- App typecheck remains blocked by four diagnostics in
  `channel-information-dialog.test.tsx` (callback prop), `channel-information-dialog.tsx`
  (unsupported badge `layout` prop), and `stats.test.tsx` (two
  `HardwareResourcePoint.total_rx_bytes` fixture properties). These do not
  reference either changed dialog file.
- Full panel runner: **278 tests; 271 pass, 6 fail, 1 skip**. Failures are in
  channel-explorer profile/action/info contracts (4), message-actions layout
  (1), and Stats lifetime network totals (1). The focused dialog and API tests
  pass independently. These files are outside this handoff's implementation
  scope; no clean-baseline comparison was performed, so "pre-existing" is not
  proven.
- No DOM/browser automation harness is installed, so rendered/keyboard behavior
  was not browser-verified. No real copy was submitted; API/backend and embedded
  assets were not changed.

Status remains `VERIFYING` because the repository-wide frontend suite/typecheck
are not clean and browser interaction verification is unavailable. The shared
Telesync operation API functions and backend operation management are preserved.
