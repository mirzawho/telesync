---
task_id: standardize-server-connection-errors
title: Standardize frontend server connection errors
status: IMPLEMENTING
created: 2026-11-27
updated: 2026-11-27
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-27)
---

# Standardize frontend server connection errors

## A. Metadata

See frontmatter. This handoff follows `.agents/workflows/prepare-change.md`.

## B. Requirements

### Problem

Frontend API/network failures are inconsistently rendered as error cards, inline
messages, or route-level placeholders with retry controls. Some catch paths
also turn a failed request into a legitimate-looking empty collection. The
global requirement is that server communication failures are indicated through
the existing application Toast system only, while normal page structure and
previously loaded data remain available.

### Desired behavior

- Network, timeout, gateway, unavailable-service, and other communication
  failures use the existing `ToastProvider`/`useToast` system and localized
  safe messages.
- A communication failure does not render a dedicated page/section error card,
  banner, inline message, icon, or UI retry control.
- Existing data remains visible on failed background refresh; initial loading
  ends without pretending that the request succeeded with an empty result.
- Auth/session, permission, validation, business refusal, legitimate empty
  state, operational status, and historical execution failure behavior remains
  distinct and unchanged.
- One logical outage/request failure does not spam repeated notifications on
  re-renders, retries, polling, or concurrent route loads. Reuse existing toast
  deduplication (same text, 2.5-second window); investigate whether broader
  outage-level throttling is required before adding infrastructure.

### Acceptance criteria

- [ ] Every server communication-error rendering path in the inventory below
      has been migrated or explicitly verified as not a connection-error UI.
- [ ] Existing Toast infrastructure is reused; no dependency/provider added.
- [ ] Connection failures notify without replacing the normal page layout.
- [ ] Cached data and loading termination behavior are preserved.
- [ ] Validation, authz, business, empty, operational, and historical errors
      remain visible through their appropriate existing mechanisms.
- [ ] Automated checks cover initial load, mutations, background refresh,
      deduplication, and recovery behavior.
- [ ] Browser scenarios and frontend build/test/typecheck are recorded.

### Out of scope

- Backend/API contract or permission changes.
- Replacing existing request/data-fetch retry capabilities.
- Reformatting historical automation delivery/run failures as connection
  notifications.
- Changing form validation, authentication/authorization, permission
  explanations, or legitimate empty states.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `web/apps/web/app/lib/api.ts` | Shared `apiRequest`; maps fetch failure/timeout to `ApiError(0, "network_error", localized message)`, non-OK responses to `ApiError(status, code, server message)`, and invalid JSON to `invalid_response`. |
| `web/packages/ui/src/components/toast.tsx` | Existing app Toast implementation; variants include `error`; `ToastProvider` deduplicates identical text over 2.5 seconds and refreshes live toast timers. |
| `web/apps/web/app/root.tsx` | Mounts the sole `ToastProvider` around all app routes; also has root-level error boundary. |
| `web/apps/web/app/components/states.tsx` | Shared `ErrorState` renders destructive card, alert-triangle icon and optional retry button; `LoadingState` and `EmptyState` are separate. |
| `web/apps/web/app/lib/page.tsx` | `PageError` wraps any route-loader error in `ErrorState` and reload retry. |
| `web/apps/web/app/lib/app-resources.ts` | Shared cache used by several routes. `ensureAppResource` returns loaded cached data after failed refresh; uncached errors are rethrown. `refreshAppResource` rejects; this layer currently does not notify. |
| `web/apps/web/app/lib/app-state.ts` | Resource-store state/seam; inspect in implementation for loading/error lifecycle and preserve its cache contract. |
| `web/apps/web/app/routes/_panel/layout.tsx` | Panel error boundary shows a full-page `ErrorState`, route/service messages, details, reload retry and login link. |
| `web/apps/web/app/routes/_panel/*.tsx` | Loader, action, ErrorBoundary and page-level API error handling enumerated below. |
| `web/apps/web/app/components/{channel-explorer,publish,automation,accounts}/*.tsx` | Local request/polling and dialog error states enumerated below. |

### Symbols and contracts

- `apiRequest<T>()` — central HTTP client. `status === 0` identifies network
  failure (including timeout); `code === "aborted"` is caller cancellation and
  must not notify. HTTP 5xx and malformed responses are communication failures;
  401/403 and domain 4xx need existing auth/permission/business treatment.
- `ToastProvider` / `useToast()` — existing notification API. Provider is
  mounted once in `root.tsx`; don't mount another.
- `ErrorState` — generic destructive visual state currently used for both
  communication errors and some non-communication cases; do not remove without
  migrating legitimate non-connection usages.
- `PageError` — shared page-level failure UI with reload action.
- `ensureAppResource()` — cached successful data survives a failed refresh;
  loader throws only if there is no previously loaded response.
- React Router loaders/actions — route-level errors are rendered by nearest
  `ErrorBoundary`; route loader catches often convert errors into `{status:
  "error", message}` and render component-local ErrorState instead.
- `ToastProvider.toast()` has short-window same-message dedupe. Current
  per-page effects often already dedupe action notifications by last key, but
  there is no verified central in-flight/outage dedupe.

### Dependencies and call paths

- Route/component → `apiRequest` directly or through `app-resources`,
  domain-specific clients/hooks → caught/returned error state → inline
  `ErrorState`, `PageError`, banner, form/dialog text, or error-specific retry.
- Route action → `ApiError` → action data → effect notification or inline
  error. Preserve validation and business refusals; classify communication
  errors before selecting presentation.
- Component effect/poller → API helper → local `error`/`pollError` state →
  inline dialog/list message. Avoid toasts from render; notification side
  effects should be bounded/deduplicated.

### Global audit inventory

Line references are from the prepared baseline worktree (some files are already
modified by unrelated user work; re-check exact hunks before implementation).
Status is `OPEN` for every connection-capable path; where error state mixes
transport and domain errors, split classification rather than blanket removal.

| Page/route or surface | File; component/function; lines | Current behavior | Proposed replacement | Status |
| --- | --- | --- | --- | --- |
| Shared page failures (all panel routes below) | `web/apps/web/app/lib/page.tsx`; `PageError`; 60–68 | Destructive `ErrorState`, message, full reload retry | Toast communication failures; retain route shell/data and loading termination; keep component only if legitimate non-network uses remain | OPEN |
| Shared error visual | `web/apps/web/app/components/states.tsx`; `ErrorState`; 46–74 | Card, warning icon/title/message and retry | Remove only connection-error branches; preserve `ErrorState` for non-connection operational/business uses if any | OPEN |
| Panel route boundary | `web/apps/web/app/routes/_panel/layout.tsx`; `ErrorBoundary`; 296–348 | Full-page card for 503/other thrown loader errors, router details, retry | Preserve panel layout where router permits; toast safe communication message; auth/404/permission semantics remain | OPEN |
| Root boundary | `web/apps/web/app/root.tsx`; `ErrorBoundary`; 69–95 | Full-screen error text for route errors; 404 and unexpected errors mixed | Audit whether network failures reach it; toast only for classified API communication failures, preserve 404/unexpected programming behavior | OPEN |
| Automation list | `web/apps/web/app/routes/_panel/automation.tsx`; loader, boundary and `AutomationPage`; 222–230, 327–330, 565–570 | API failures become `{status:"error"}` then PageError; revalidator ErrorState | Toast; retain PageShell/table/cached data and terminate loading; preserve forbidden and automation refusal UI | OPEN |
| Workflow form | `web/apps/web/app/routes/_panel/automation-workflow-form.tsx`; loader/page; 210–221, 521–525, 812–817 | Loader failure PageError; not-found and forbidden have distinct branches | Toast only for communication; keep genuine missing/forbidden states | OPEN |
| Webhook form | `web/apps/web/app/routes/_panel/automation-webhook-form.tsx`; options loader/page; 159–161, 198–214, 465–468, 614–619 | Source channel failure can become empty `rows` plus inline error; loader PageError; retry state | Notify communication error; do not portray failed source fetch as empty; keep cached rows, form and business validation | OPEN |
| Automation runs | `web/apps/web/app/routes/_panel/automation-runs.tsx`; loader/page; 173–188, 192–196, 374–379 | PageError on initial loader; section ErrorState on revalidation | Toast; preserve run rows and page layout; retain historical run failure records | OPEN |
| Automation run detail | `web/apps/web/app/routes/_panel/automation-run.tsx`; loader/page; 96–111, 115–119, 151–156 | PageError plus initial detail ErrorState/retry | Toast for transport only; keep actual run status/failure record visible | OPEN |
| Automation deliveries | `web/apps/web/app/routes/_panel/automation-deliveries.tsx`; loader/page; 168–183, 187–191, 330–335 | PageError and collection ErrorState | Toast; retain cached delivery rows; historical delivery failure status remains | OPEN |
| Automation delivery detail | `web/apps/web/app/routes/_panel/automation-delivery.tsx`; loader/page/action; 120–135, 177–181, 293–296, 325–330 | PageError, loading error card; action `error` inline; delivery retry is a legitimate operational retry | Toast for connection failure only; preserve delivery retry and historical refusal/status | OPEN |
| Dashboard | `web/apps/web/app/routes/_panel/dashboard.tsx`; `ErrorBoundary`, dashboard panels; 208–211, 333–336 and resource cards around 220–336 | PageError and section ErrorState/retry; dashboard metrics may be independent | Toast; preserve successful metrics and dashboard frame; do not replace failed metrics with fabricated zero | OPEN |
| Categories | `web/apps/web/app/routes/_panel/categories.tsx`; loader/page/revalidation/action; 148–158, 272–275, 501–506, 733–738 | PageError, ErrorState and inline action error; some API errors are validation/conflict | Toast transport only; cached rows/form remain; preserve conflict, validation and permission messages | OPEN |
| Administrators | `web/apps/web/app/routes/_panel/administrators.tsx`; loader/page/action/permissions; 170–182, 390–393, 543–548, 355–375 | PageError, section ErrorState, permissions fetch error inline; mutations map API failure to action state | Toast for communication failures; retain permission denial and field/business handling | OPEN |
| WordPress sites | `web/apps/web/app/routes/_panel/wordpress.tsx`; loader/page/action; 162–176, 414–417, 565–570, 1164–1169 | PageError and ErrorState; site mutation/error text mixes transport, URL, duplicate and permission cases | Toast transport only; retain validation/duplicate/permission/WordPress business errors and loaded sites | OPEN |
| Statistics | `web/apps/web/app/routes/_panel/stats.tsx`; loader, boundary, refresh, page; 73–100, 137–138, 240–256 | Error returned in loader/local state, explicit ErrorState/retry and telemetry status | Toast communication failure; preserve previous telemetry, status semantics and range controls; “monitoring unavailable” may be a legitimate operational state and needs classification | OPEN |
| My Accounts | `web/apps/web/app/routes/_panel/my-accounts.tsx`; loader/action/page; 76–88, 132–143, 263–266, 320–330 | Loader action-data errors and ErrorState/retry; offline/auth-required account states also present | Toast connection failure only; preserve account rows and genuine offline/auth state | OPEN |
| Telegram channels | `web/apps/web/app/routes/_panel/channels.tsx`; availability loaders/actions and page; 170–232, 368–515, 769–772, 1143–1148, 1255–1260 | Server/account fetch errors, availability message, section ErrorState/retry; action failures render inline | Toast network/5xx/timeouts only; preserve not-configured, denied, channel-not-found, partial-failure, and form validation behavior | OPEN |
| Channel messages route | `web/apps/web/app/routes/_panel/channel-messages.tsx`; loader; 76–81 | Missing/forbidden map to missing; other failures map to unavailable for pane | Ensure communication error toasts and does not become an unavailable placeholder; preserve missing/forbidden semantics | OPEN |
| Login | `web/apps/web/app/routes/login.tsx`; action form; 211–216 | All login action failures show inline error | Keep credential/auth errors inline; network/service failures should notify and preserve the form | OPEN |
| Home / legacy route boundary | `web/apps/web/app/routes/_panel/home.tsx`; `ErrorBoundary`; 12–16; `automation-legacy-redirect.tsx`; 52–60 | Route failure is rendered as ErrorState or error description | Verify API communication failures are possible; toast if so, preserve routing/not-found behavior | OPEN |
| Publishing destination options | `web/apps/web/app/components/publish-dialog.tsx`; destination loader/state; 181–227, 402–453 | Failed accounts/servers become `optionsError` ErrorState; retry counter handles channel fetch | Toast network failures; retain selected/persisted data and destination form; do not show false empty destination list | OPEN |
| Publishing submit/report | `web/apps/web/app/components/publish-dialog.tsx`; submit/report; 362–404, 514–545, 575–582 | action failure shown in report inline; may contain validation, partial, or uncertain publish outcome | Toast only communication errors; preserve validation and honest partial/unknown publish result (never claim success or repeat send) | OPEN |
| Shared destination picker | `web/apps/web/app/components/publish/destination-panel.tsx`; `ErrorState`; 123–126, 192 | Channel/site option errors rendered as dedicated card; retry callback | Toast transport failure; keep picker and prior options; distinguish legitimate no-sites/no-channels | OPEN |
| Publish editor/source attachment | `web/apps/web/app/components/publish/source-attachment-media.tsx`, `content-editor-panel.tsx`, `message-media.tsx`; error/retry states; 31–83, 198, 208–310 | Destructive media failure/retry UI; may represent local file processing or server attachment fetch | Classify network-backed fetch failures for Toast; retain local file/processing and explicit retry behavior when not a server communication failure | OPEN |
| Channel message timeline | `web/apps/web/app/components/channel-explorer/channel-messages-pane.tsx`; fetch/retry/catch/`TimelineError`; 564–717, 820–838, 985–1045 | Initial/pagination failures show inline message/retry; send/edit outcomes have separate states | Toast connection failures only; preserve messages, cursors, unknown send/edit outcome safeguards, and user retry mechanism if request-layer recovery remains appropriate | OPEN |
| Channel information dialog | `web/apps/web/app/components/channel-explorer/channel-information-dialog.tsx`; `ChannelInformationError`; 103–110, 355 | Dialog replaces profile content with dedicated error message | Toast communication failure while preserving dialog shell and any cached profile; keep legitimate profile-not-found states | OPEN |
| Channel copy dialog | `web/apps/web/app/components/channel-explorer/channel-copy-dialog.tsx`; accounts/channels loaders, poll and actions; 126–210, 286–394, 466–471, 674–701 | Inline error and polling-error blocks; account failure may suppress legitimate empty state; action failures use local text | Toast connection failures; retain dialog/job state and last known data; keep failed/unknown copy outcome, validation, cancellation, and action controls | OPEN |
| Create channel dialog/form | `web/apps/web/app/components/channel-explorer/create-channel-dialog.tsx`; `CreateChannelForm`; 59–107; `create-channel-form.tsx`; 207 | Server request failure is inline; create result/business error and local image/username errors share destructive styling | Toast transport failures; preserve uncertain creation outcome warning and duplicate-prevention behavior; keep local validation and permission messages | OPEN |
| Channel delete/confirmation dialogs | `channel-delete-dialog.tsx` 40–51, 74–126; `confirm-dialog.tsx` 34–50; shared action callers | Generic `error` prop rendered inline, including potentially API transport failures | Classify caller errors; transport to Toast; preserve destructive confirmation, validation and partial-failure result | OPEN |
| Change password dialog | `web/apps/web/app/components/change-password-dialog.tsx`; action/catch; 102–132, 190–195 | Authentication and request failures share inline message | Network/service failures Toast; keep password validation and expired-session reauthentication behavior | OPEN |
| Shared form mutation errors | `web/apps/web/app/components/automation/workflow-form.tsx`, `webhook-form.tsx`; action errors and fields; 552–567, 665+, 900+; administrator/category/WordPress forms above | Returned action errors rendered in inline alert; includes validation/business and possible API transport | Route transport failures to Toast, leave form values intact; keep field/business validation inline | OPEN |
| Workflow WordPress options | `web/apps/web/app/components/automation/workflow-wordpress-options.tsx`; `terms.error`; 268–270 | Terms fetch error is a destructive inline message | Toast communication errors; keep selection and previous terms; preserve domain-specific empty/invalid state | OPEN |
| Workflow list toggle | `web/apps/web/app/components/automation/workflows-table.tsx`; toggle error; 112–116 and caller `automation.tsx` 483–488 | Per-row destructive toggle error may contain API communication or business refusal | Toast only communication failure; preserve row state and refusal explanation as appropriate | OPEN |
| Account selector | `web/apps/web/app/components/accounts/telegram-account-selector.tsx`; error/retry rendering; 51, 132, 199–205 | Inline account-loading error and retry | Toast connection failure; keep current selection/cached accounts; distinguish no connected account | OPEN |
| Permissions/admin dialogs | `web/apps/web/app/components/administrators/permissions-dialog.tsx`; errors; 81, 175–180, 255–317; `administrator-dialogs.tsx` 428 | Inline errors may conflate request failure with validation/permission failures | Toast communication errors; retain permission validation and access-denied feedback | OPEN |
| Other shared field/action error primitives | `web/apps/web/app/components/password-input.tsx` 41–91; `publish-primitives.tsx` 261–263; `channel-message-composer.tsx` 393; `message-actions.tsx` 117; `secret-field.tsx` 113; `status.tsx` 151 | Inline errors can be field validation, action errors, secret lookup or historical status; not all are transport errors | Trace each producer; migrate only API communication error variant, preserve field/business/historical statuses | OPEN |

### Verified facts

- `apiRequest` uses a 15-second `AbortSignal.timeout`; fetch rejection becomes
  localized network error with status 0. Explicit caller abort becomes code
  `aborted`.
- HTTP response errors expose server-provided `error.message`; toast messaging
  must continue using safe localized mappings and must not leak raw exception or
  technical response details.
- Existing Toast is installed at the root, has an `error` variant and short
  same-text deduplication.
- The shared route resource cache preserves prior loaded data when an ensure
  refresh fails; uncached initial errors bubble. Shared hooks do not currently
  toast.
- Route errors and local error strings include mixed categories. A blanket
  `ErrorState` deletion would incorrectly remove business, permission,
  validation, operational, or historical error UI.

### Graphify findings

- Saved graph has 12,408 nodes and **0 edges**; a focused query identified
  `apiRequest`, `ToastProvider`, `ErrorState`, `PageError`, and relevant routes,
  but no call relationships can be trusted.
- `graphify stats` is unsupported and no `graph_stats` tool is available.
  Graph freshness against current HEAD is unverified. Graph was not rebuilt or
  overwritten because its artifacts are existing user work.
- Source verification is the evidence for the inventory above.

### Constraints that apply

- Follow `AGENTS.md`'s Prepare → explicit named approval → Implement handoff
  process. This handoff is not approval.
- Load `.agents/skills/tdd-go/SKILL.md` only for Go tests; this task's tests are
  frontend tests and should follow existing `node:test` + esbuild harness.
- No new dependencies/providers; preserve Toast root ownership and existing
  dedupe.
- Keep Persian/RTL, authz, business validation, operational status, empty
  states, and historical execution failures distinct.
- Preserve user-owned dirty files and generated embedded assets; do not run the
  pruning panel mirror without explicit safe staging/approval.

### Unknowns / risks

- Whether a common central notification seam can safely cover loader and
  background requests without notifying during render, duplicate mutation
  notifications, or duplicate notification across route remounts.
- Which non-`ApiError` clients wrap fetch errors or use their own timeout/error
  classes; audit every API helper before broad classification.
- Whether "gateway errors" means all HTTP 5xx or selected codes; classify by
  existing architecture while keeping business-specific 4xx errors intact.
- Existing `ErrorState` callers in publishing, stats and channel exploration
  mix transport, operational, business, file-processing, and unknown-outcome
  states. Their exact producer-to-renderer contract must be traced before edits.
- Browser verification requires an authenticated browser/environment not
  confirmed available.
- Working tree already has many dirty frontend source/test files and generated
  panel assets, including several files in this audit; no unrelated changes may
  be overwritten.

## D. Implementation plan

1. Re-check current dirty diffs for every listed frontend file; do not replace or
   discard concurrent work.
2. Trace API/helper producers into all listed consumers and make an explicit
   connection-error classifier using current `ApiError` contracts. Treat
   aborts, 401/403, validation/business 4xx, and historical result statuses
   separately.
3. Establish a notification side-effect seam that uses root `useToast` /
   existing Toast behavior, is never invoked during render, and deduplicates
   repeated/in-flight communication failures without swallowing request errors.
   Prefer changes in shared request/resource boundary only if the call lifecycle
   can be observed safely; otherwise use route/component effects and explain
   why.
4. Migrate loader/ErrorBoundary flows and remove `PageError` presentation for
   communication failures while preserving route shells, cached data and
   appropriate not-found/forbidden behavior.
5. Migrate background resource/refetch, polling, mutation, dialog and form
   consumers in the inventory. Do not report failure as successful empty data;
   preserve prior rows and stop spinners.
6. Remove `ErrorState`/`PageError` imports, props, styles or helpers only when
   proven unused after migration. Preserve valid non-connection call sites.
7. Update/extend regression tests and run the full frontend checks. Only update
   embedded panel assets through a safe, approved additive workflow.

### Must not change

- API routes/contracts, authentication/authorization meaning, form validation,
  business refusal messages, true empty states, account/channel ownership, and
  historical automation/run/publish outcomes.
- Existing Toast provider implementation/configuration or dependencies unless
  implementation evidence demonstrates a necessary minimal fix.
- Retry/polling mechanics and uncertain Telegram/WordPress side-effect recovery.
- Existing dirty frontend or embedded generated files outside a reviewed
  change.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `web/apps/web/app/lib/page.connection-error.test.tsx` | `page connection failures do not render an inline error card or retry control` | SSR regression asserts shared page connection failure is not rendered as title/message/retry inline | FAIL (genuine Red; current PageError emits all three) | From `web/apps/web`: bundle with esbuild using the test-panel alias/defines, then `node --test .page-connection-error.test.cjs` |

### Required implementation test additions

- Initial route loader communication error retains shell and shows one toast;
  cached resource remains visible on background refresh failure.
- 15-second timeout and HTTP 502/503 produce safe localized toast; caller
  abort, 401, 403, 404, validation and domain error do not become connection
  toasts.
- Mutation failures notify once without discarding form state; business and
  field validation remain inline.
- Multiple simultaneous identical failures/retries/polling do not spam; after
  server recovery, refreshed data appears and loading stops.
- Component coverage for all route/dialog families in §C, plus static audit for
  no connection-specific `PageError`/`ErrorState` branches left.

## F. Red-phase evidence

- Command (from `web/apps/web`):
  ```
  ../../node_modules/.bin/esbuild app/lib/page.connection-error.test.tsx --bundle --platform=node --format=cjs --out-extension:.js=.cjs --jsx=automatic --target=node20 --outfile=.page-connection-error.test.cjs --alias:@=$(pwd)/app --alias:@workspace/ui=$(pwd)/../../packages/ui/src '--define:import.meta.env.BASE_URL="/"' --define:import.meta.env.DEV=false --define:import.meta.env.PROD=true '--define:import.meta.env.MODE="test"' --log-level=warning
  node --test .page-connection-error.test.cjs
  ```
- Exit code: `1` (expected assertion failure; temporary bundle removed).
- Failure excerpt:
  ```
  AssertionError: expected not to match /بارگذاری ناموفق بود/
  actual HTML contains destructive card, connection description and تلاش دوباره button
  ```
- Why this is a genuine Red:
  - `PageError` currently renders `ErrorState` with `errorMessage(error)` and a
    full-page reload callback; the test asserts those dedicated connection
    error elements are absent.
- Environment/unrelated failures: none for this focused test. The first
  attempted local esbuild path was incorrect; rerun with the workspace-root
  esbuild path succeeded and produced the genuine failure above.

## G. Implementation instructions

1. Verify explicit user approval naming
   `.agents/handoffs/standardize-server-connection-errors.md`; otherwise stop.
2. Follow `.agents/workflows/implement-handoff.md`, read this handoff and the
   listed inventory/context; inspect existing dirty diffs before editing.
3. Re-run the §F Red command and compare the exact failing assertion.
4. Follow §D, do not treat all error states as connection failures.
5. Update §C inventory row statuses only after each behavior is migrated and
   verified; record deviations and unverified scenarios in §J.

## H. Validation

- Targeted: new connection error suite plus affected route/component suites.
- Regression: `npm test --workspace web` and `npm run typecheck --workspace web`.
- Production: `npm run build --workspace web`.
- Browser: simulate offline, timeout, 502/503, refetch, mutation, retries,
  concurrent failure, navigation during outage and restoration.
- Done only when no dedicated connection-error UI remains and every criterion
  in §B is verified. Record current unrelated dirty-tree failures honestly.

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

- Implementation is partial and the handoff remains `IMPLEMENTING`. Shared API
  classification/toast plumbing, a root bridge, page-boundary behavior and
  selected route/dialog/form paths were changed. The map-based legacy-message
  suppression is provisional and needs review; it does not establish coverage
  of every inventory row.
- `cd web/apps/web && node scripts/test-panel.mjs`: passed (includes the new
  API and PageError cases). `cd web/apps/web && npm test`: passed.
- `cd web && npm run build`: passed. `cd web && npm run typecheck`: blocked by
  two `WorkflowDraft.sourceChannels` fixture errors in
  `app/components/automation/workflow-form.test.tsx` (lines 278 and 297).
- `git diff --check`: passed.
- Browser outage/recovery scenarios were not exercised; no browser automation
  verification is claimed. Initial load/refetch, polling, publish, account
  selector, dashboard and several other inventoried surfaces remain unverified
  or unmigrated. Do not mark acceptance criteria or inventory rows complete.
- Many pre-existing unrelated dirty files and generated assets remain; preserve
  them. No embedded assets were intentionally synchronized.
