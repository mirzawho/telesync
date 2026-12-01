---
task_id: refactor-channel-history-copy-dialog
title: Refactor the Channel History Copy Dialog UI/UX
status: VERIFYING
created: 2026-12-01
updated: 2026-12-01
baseline_commit: e0b70d941e05a9362da36a55bb3b026f9277f7d6
approval: granted (by user, 2026-12-01)
---

# Refactor the Channel History Copy Dialog UI/UX

## A. Metadata

User approved this named handoff on 2026-12-01. Frontend implementation is
underway; backend/API behavior remains out of scope.

## B. Requirements

### Problem

`ChannelCopyDialog` exposes its source account ID in a technical description,
uses plain radio controls, verbose ID labels, and raw RFC3339 text fields.
Destination fields and form structure also need to use shared UI conventions.

### Desired behavior

- Keep the title `کپی تاریخچه کانال` and describe only the selected source
  channel in concise Persian; never render the raw source account ID there.
- Reuse `TelegramAccountSelector`, the existing destination `Select`, and
  installed UI components. Keep destination channels restricted by the existing
  `capability=send` query and clear dependent selection on account change.
- Replace range radios with shared shadcn-style `Tabs`, preserving
  `message_ids` / `dates`, default ID mode, and both mode values across switches.
- Use concise ID labels, descriptions, localized inline validation, and submit
  only the active mode's values. Keep API types, inclusive boundaries, and
  optional end semantics unchanged.
- Replace RFC3339 text entry with a reusable localized date/time picker. Display
  user-readable Persian dates and 24-hour time, support clearing the optional
  end, validate ordering, and serialize the selected instant into the existing
  RFC3339 request shape without a hardcoded offset or unintended shift.
- Preserve operation acceptance, idempotency, progress polling, notifications,
  error recovery, and controls.

### Acceptance criteria

- [x] Source description is concise and contains no internal account identifier.
- [x] Destination selectors retain current account/channel eligibility and
  loading/error/empty behavior; changing accounts cannot submit a stale channel.
- [x] Shared Tabs replaces radios, uses equal full-width triggers, and retains
  both modes' entered values.
- [x] Active-only validation and payloads preserve current range API contract.
- [x] Persian inline validation covers positive integer IDs, inclusive ID order,
  valid date values, and inclusive date order.
- [ ] A reusable picker selects/updates/clears date and time accessibly and
  serializes browser-local wall time to the corresponding explicit-offset
  RFC3339 instant.
- [ ] Dialog remains responsive, RTL, theme-compatible, and preserves operation
  execution behavior.
- [ ] Focused tests, typecheck, production build, and formatting checks are
  recorded; no live copy operation is initiated.

### Out of scope

- Backend, worker, route, permission, API/OpenAPI, database, range semantics,
  scheduling, and channel-copy execution changes.
- New form library or large date/time dependency.
- Rebuilding/pruning embedded panel assets while generated assets are dirty.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `web/apps/web/app/components/channel-explorer/channel-copy-dialog.tsx` | Dialog, destination loading, validation, request construction, submission and operation lifecycle. |
| `web/apps/web/app/components/channel-explorer/channel-copy-dialog.test.tsx` | New test-only regressions added during preparation. |
| `web/apps/web/scripts/test-panel.mjs` | Existing Node/esbuild panel test runner; now includes the new test file. |
| `web/apps/web/app/components/accounts/telegram-account-selector.tsx` | Canonical searchable single-account selector and safe account identity. |
| `web/apps/web/app/lib/account-api.ts` | `listAccountChannels` requests `capability=send`; channel titles and Telegram IDs are strings. |
| `web/packages/ui/src/components/{tabs,dialog,button,field,input,label,select}.tsx` | Installed Base UI-backed design-system primitives. |
| `web/apps/web/app/components/persian-digits.ts` | Existing `faDateTime` uses `fa-IR-u-ca-persian`; `faDigits` keeps API values ASCII. |
| `web/apps/web/app/lib/channel-copy-api.ts` | Unchanged union contract: `message_ids` numeric IDs or `dates` RFC3339 strings; optional ends omitted. |
| `internal/channelcopy/range.go`, `service.go` | Existing backend requires explicit-offset RFC3339 and validates end ≥ start; acceptance captures a snapshot high-water ID. |

### Symbols and contracts

- `ChannelCopyDialog` defaults `rangeKind` to `message_ids`; `buildRequest`
  currently emits only that mode, uses inclusive range values, omits empty ends,
  and rejects nonpositive/unsafe IDs and reversed ranges.
- `listAccountChannels(token, accountID)` already loads pages with
  `capability: "send"`; do not duplicate or broaden this request.
- `TelegramAccountSelector` accepts the caller-filtered connected account list;
  its display identity avoids showing opaque account IDs.
- Existing `@workspace/ui/components/tabs` exports `Tabs`, `TabsList`,
  `TabsTrigger`, and `TabsContent`. Set `className="w-full"` on the list and
  `className="min-w-0 flex-1"` on triggers for equal-width tabs.
- `channelcopy.Range` parses RFC3339 values with explicit offsets; backend date
  boundaries are inclusive. The dialog's open-ended helper corresponds to the
  accepted operation's captured `snapshot_max_message_id`, not continuous
  future copying.
- The project has no shared Calendar/DateTimePicker and no date/calendar
  dependency in workspace manifests. Existing date display is Jalali via
  `Intl.DateTimeFormat` and `faDateTime`; no application-wide timezone policy
  was found. A picker must explicitly use browser-local time and keep selected
  local date/time separate from serialization.

### Dependencies and call paths

- `/admin/channels` route → `ChannelCopyDialog`; also reused by the channel
  messages route.
- Dialog → `listMyAccounts` → connected accounts; selection → existing
  `listAccountChannels(... capability=send)` → `createChannelHistoryCopy` with
  the existing request body/idempotency key.
- Date picker should be controlled/presentational; dialog retains state and
  serializes into `ChannelCopyRequest`. No new API request is needed.

### Graphify findings

- `graph_stats` returned 12,408 nodes, 57,031 edges and 32 communities;
  targeted traversal pointed to `channels.tsx`, the channel-copy component,
  shared Tabs/Button and Persian date formatting.
- Graph report says it was built at `887910fd`, while current HEAD is
  `e0b70d941e05a9362da36a55bb3b026f9277f7d6`. Treat graph findings as a map
  only; all load-bearing behavior above was checked in source. The graph was
  not rebuilt to avoid altering generated graph output in this heavily dirty
  checkout.

### Constraints that apply

- Follow `.agents/workflows/implement-handoff.md`; approval was explicitly
  granted for this handoff.
- Follow `.agents/skills/telesync-admin-ui/SKILL.md`: reuse project selectors,
  shared primitives, safe identity, logical RTL utilities and semantic tokens.
- Preserve all existing dirty source and embedded assets. Current checkout has
  extensive unrelated frontend/backend modifications and existing failing
  panel assertions.

### Unknowns / risks

- There is no reusable calendar and no calendar dependency. The implementation
  must settle a small, accessible Jalali-calendar composition without silently
  switching to an independent calendar convention or adding an unnecessary
  dependency. Existing formatter provides Jalali display but not Jalali date
  arithmetic or calendar navigation.
- The browser-local timezone is not currently communicated anywhere. The picker
  should visibly identify the local timezone (human-readable zone name) near the
  field; DST gaps/overlaps need explicit handling so serialization does not
  change the user's chosen wall time.
- Existing dialog SSR output is inside a portal and is absent from
  `renderToStaticMarkup`; no DOM/browser test dependency is installed. Current
  preparation regressions inspect source strings, so implementation should add
  component/helper tests for serialization and interaction where existing test
  seams permit.
- The approved implementation adds a small pure helper contract:
  `createLocalDateTime({year, monthIndex, day, hour, minute}): Date | null`
  rejects impossible local calendar/time values, and
  `serializeDateTime(value: Date): string` returns a valid RFC3339 UTC instant
  without changing `value.getTime()`.
- Browser visual/theme/keyboard verification and screenshots remain unavailable
  in this preparation run.

## D. Implementation plan

1. **`web/apps/web/app/components/channel-explorer/channel-copy-dialog.tsx`**
   — retain lifecycle and API calls; split presentation only as useful. Replace
   description, use `DialogFooter`, `Field`/`Input` or existing form patterns,
   and Tabs. Preserve controlled range state across tab switches and condition
   validation/payload on active mode. Add field-local errors; remove native
   required validation as the sole error path.
2. **`web/apps/web/app/components/date-time-picker.tsx`** (new reusable
   component, if no suitable reusable control is found) — localized Persian
   Jalali calendar and 24-hour time selection, browser-local zone context,
   controlled `Date | null` value, accessible clear action, no channel-copy
   business logic. Use existing Base UI and semantic tokens; do not add a large
   date dependency. Confirm picker behavior for DST gaps/overlaps.
3. **`web/apps/web/app/lib/channel-copy-date.ts`** (only if useful as an
   isolated test seam) — convert local date/time selection to a valid instant,
   serialize explicit-offset RFC3339 (UTC `Z` is acceptable only after correct
   instant conversion), preserve seconds precision, and provide localized
   validation. Keep the API request interfaces untouched.
4. **`web/apps/web/app/components/channel-explorer/channel-copy-dialog.test.tsx`
   and focused date helper tests** — replace source-text checks with rendered
   component/helper tests if a testable seam is available; cover description
   secrecy, tabs/default/equal widths, IDs, range preservation, date selection,
   clearing, DST/offset serialization, active-only validation, payload
   omission, and destination stale-selection behavior with mocked requests.
5. Run focused panel tests, relevant account tests, app typecheck, production
   build and scoped Prettier/diff checks. Do not run embed mirror/prune because
   `internal/panel/files` contains dirty generated assets.

### Must not change

- `web/apps/web/app/lib/channel-copy-api.ts`, API schemas/routes, backend range
  or acceptance behavior, permission filtering, and the operation lifecycle.
- Existing `internal/panel/files` output or unrelated dirty files.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `web/apps/web/app/components/channel-explorer/channel-copy-dialog.test.tsx` | `channel history copy describes the source without exposing its account id` | Require concise dynamic source description with no internal account ID. | FAIL (expected assertion Red) | `node scripts/test-panel.mjs` from `web/apps/web`; isolated command recorded in §F |
| Same | `channel history copy uses tabs and human-readable range fields` | Require Tabs, concise ID labels/help, and no radios/raw timestamp format. | FAIL (expected assertion Red) | Same |
| Same | date/time serialization and invalid local values | Require instant-preserving RFC3339 output and reject impossible local dates/times. | Compile Red (missing helper exports; exact contract documented in §C) | Same |
| `web/apps/web/app/lib/channel-copy-api.test.ts` | existing date and operation contract tests | Keep RFC3339 request shape and source-bound operation controls unchanged. | Not rerun separately; existing unchanged test is included by panel runner. | `node scripts/test-panel.mjs` |

## F. Red-phase evidence

- Focused command:
  `../../node_modules/.bin/esbuild app/components/channel-explorer/channel-copy-dialog.test.tsx --bundle --platform=node --format=cjs --out-extension:.js=.cjs --jsx=automatic --outfile=.channel-copy-dialog.test.cjs`
  followed by
  `node --test .channel-copy-dialog.test.cjs` from `web/apps/web`.
- Exit code: `1`; build succeeds, both assertions fail on current UI.
- Failure excerpt:
  ```
  ✖ channel history copy describes the source without exposing its account id
    AssertionError: description should use the channel's readable name
  ✖ channel history copy uses tabs and human-readable range fields
    AssertionError: range mode should use shadcn Tabs
  ```
- These are genuine assertion Reds: the existing description includes
  `{sourceAccountID}` and range mode uses native radio inputs/raw timestamp
  text. The tests assert explicitly requested user-visible copy/control
  contracts. Temporary test bundle was removed.
- `node scripts/test-panel.mjs` was also run. Result: 260 tests, 252 pass, 8
  fail. The two new tests fail as expected. Six other failures are existing
  dirty-tree assertions in channel-information-dialog (4), chat-layout (1), and
  hardware lifetime network totals (1); these do not touch this task's files.
  This run is not a clean suite pass and baseline equivalence was not established.
- No production source was changed during preparation.

## G. Implementation instructions

1. Verify explicit approval names
   `.agents/handoffs/refactor-channel-history-copy-dialog.md`; otherwise stop
   at `AWAITING_APPROVAL`.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this handoff, and
   `.agents/skills/telesync-admin-ui/SKILL.md`.
3. Recheck the recorded failing tests against unchanged production code.
4. Implement §D in order. Preserve destination filtering and operation
   semantics; resolve Jalali calendar and browser-local DST behavior rather
   than guessing or changing API contracts.
5. Complete §H, record exact results in §J and update `STATE.md`/`LOG.md`.

## H. Validation

- Targeted: focused dialog/date tests and existing channel-copy API tests.
- Regression: `node scripts/test-panel.mjs`, account tests, and
  `npm run typecheck` / `npm run build` in `web/apps/web`.
- Static: scoped Prettier, `git diff --check`, and UI package typecheck if shared
  UI files change.
- Browser: if tooling is available, visually and interactively verify both range
  modes, RTL, themes, narrow viewport, calendar placement, keyboard/focus,
  destination switching and mocked submissions. Never initiate a live channel
  copy. Do not mirror/prune embedded assets.

## I. Progress

- [x] Discovery completed
- [x] Plan written
- [x] Tests written (§E)
- [x] Red verified (§F)
- [x] Approved by user (user, 2026-12-01)
- [x] Implementation started
- [x] Targeted helper/dialog assertions passed
- [ ] Regression suites clean (see §J; unrelated failures remain)
- [ ] Validation complete → status `DONE`

## J. Final notes

Implementation preserves existing request DTOs (`start_id`/optional `end_id`
and `start_at`/optional `end_at`), operation lifecycle, and send-capability
destination filtering. Date selections are browser-local and serialized as
their UTC RFC3339 instant (`Z`), without changing the instant. No API/backend
changes or live copy operation were made.

Validation on 2026-12-01:

- Focused dialog/helper test bundle with `TZ=America/New_York`: **8/8 pass**,
  including DST gap/overlap rejection and inclusive/open-ended range payloads.
- `node scripts/test-panel.mjs`: **266 tests, 259 pass, 6 fail, 1 skipped**.
  All task-specific assertions and existing channel-copy API tests pass. The six
  failures are in channel-information dialog assertions (4), message-action
  positioning (1), and hardware lifetime totals (1); none is in this change.
  The DST fixture is skipped by this runner under the host timezone and passed
  in the focused New York run.
- `npm run build`: **pass**.
- `npm run typecheck`: **blocked by four errors outside this change**:
  `channel-information-dialog.test.tsx`, `channel-information-dialog.tsx`, and
  two stale `HardwareResourcePoint` fixtures in `stats.test.tsx`.
- `node scripts/test-accounts.mjs`: **158 tests, 146 pass, 12 fail** in existing
  account-profile/login assertions; destination selector/account API code was
  not changed. `node scripts/test-responsive.mjs`: **71 tests, 69 pass, 2 fail**
  in dashboard and Telegram statistics assertions. These are unrelated working-
  tree failures; clean-baseline comparison was not performed.
- Scoped Prettier and `git diff --check`: **pass**. No shared UI files or
  embedded panel assets were changed/rebuilt.
- Browser/visual/keyboard-interaction verification remains unavailable, and
  no real copy operation was initiated. Keep status `VERIFYING` until browser
  review and a clean frontend typecheck/regression run can be established.
