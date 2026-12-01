---
task_id: fix-datetime-picker-jalali-navigation-and-time
title: Fix and Refactor the Shared DateTimePicker
status: VERIFYING
created: 2026-12-01
updated: 2026-12-01
baseline_commit: e0b70d941e05a9362da36a55bb3b026f9277f7d6
approval: granted (by user, 2026-12-01)
---

# Fix and Refactor the Shared DateTimePicker

## A. Metadata

Implementation is complete; validation is in progress. Browser interaction
verification is unavailable in the current environment, and unrelated dirty-tree
failures block the aggregate frontend test/typecheck commands.

## B. Requirements

### Problem

The shared `DateTimePicker` has incorrect RTL chevrons, skips Jalali months, uses
a browser-native time input, and commits date/time edits before the user presses
its visible `تأیید` button.

### Desired behavior

- Previous/next controls are on the correct RTL sides, use matching unmirrored
  Lucide chevrons, and move exactly one Jalali month per activation.
- Month calculations are calendar-aware, non-mutating and correct through all
  months, Esfand/Farvardin, leap Esfand and rapid consecutive activations.
- Displayed month, confirmed value, draft date and draft time remain independent.
  Selecting/navigating only changes draft/display state; confirmation alone calls
  `onChange`. Dismissal leaves the confirmed value unchanged.
- Opening starts at the confirmed value's month, or the current browser-local
  month when empty. Reopening never retains an unrelated navigated month.
- Replace `input[type=time]` with a reusable 24-hour TimePicker built from
  installed Telesync/shadcn controls. Support every hour `00`–`23` and minute
  `00`–`59`, preserve values while navigating/selecting dates, and prevent form
  submission from any picker control.
- Preserve Persian calendar labels, Saturday-first/RTL layout, local timezone
  selection, RFC3339 instant serialization, optional clear behavior, existing
  dialog API/range semantics and accessible keyboard controls.

### Acceptance criteria

- [ ] Correct RTL placement, icon direction, accessible names and navigation
  actions.
- [ ] Each click advances exactly one Jalali month; regression from Azar:
  `آذر → آبان → مهر → شهریور`.
- [ ] Full forward/backward month sequences and year/leap boundaries are tested.
- [ ] Navigation does not mutate selected value/date/time or submit the parent
  form.
- [ ] Confirm/dismiss/reopen/clear preserve controlled-value semantics.
- [ ] Reusable TimePicker uses existing shared Select/Input/Button/Field
  primitives, covers 00:00–23:59 at one-minute precision and has no native
  time-picker UI.
- [ ] Jalali localization, local timezone behavior and RFC3339 serialization are
  preserved without API/backend changes.
- [ ] Both Channel History Copy date fields use the fixed shared component.
- [ ] Focused tests, relevant regression/typecheck/build/static checks and any
  available browser verification are recorded; no real copy is triggered.

### Out of scope

- Backend/API, channel-copy range behavior, database, timezone policy changes,
  new UI framework, large date/time dependency, unrelated dialog refactors, and
  embedded panel asset rebuild/prune.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `web/apps/web/app/components/date-time-picker.tsx` | Shared custom Jalali calendar, month navigation, popover and current native time input. |
| `web/apps/web/app/lib/channel-copy-date.ts` | Existing browser-local Date construction, Persian formatting, local-zone label and UTC RFC3339 serialization. |
| `web/apps/web/app/components/channel-explorer/channel-copy-dialog.tsx` | Two DateTimePicker consumers (start/end); controlled values are included in the existing date-range request. |
| `web/packages/ui/src/components/{select,input,label,button}.tsx` | Installed shadcn-style Base UI controls to reuse for the TimePicker. |
| `web/apps/web/scripts/test-panel.mjs` | Node `node:test` + esbuild runner; no DOM test library is installed. |
| `web/apps/web/app/components/date-time-picker.test.tsx` | New source-contract regressions registered in the panel runner. |
| `web/apps/web/app/lib/jalali-calendar.test.ts` | New month-sequence tests for the planned pure Jalali navigation helper. |
| `web/apps/web/package.json`, `web/packages/ui/package.json`, `web/package-lock.json` | Dependency and test-tool inventory. |

### Symbols and contracts

- `DateTimePicker` accepts controlled `value: Date | null` and
  `onChange(Date | null)`, with `clearable`, `invalid`, `describedBy`, `id` and
  `label`. Its parent contract and channel-copy request type must remain stable.
- `firstDayOfJalaliMonth`, `adjacentJalaliMonth` and `calendarDays` are currently
  private to the component. `adjacentJalaliMonth(value, direction)` clones the
  input but resets the Gregorian day to 15 before searching formatted Persian
  month keys.
- `chooseDay` and `changeTime` call `onChange` immediately, while the separate
  `تأیید` action only closes the popover. The existing external `value` effect
  also resets displayed month and local time.
- Proposed tested pure seam:
  `navigateJalaliMonth(value: Date, direction: -1 | 1): Date`, returning a new
  browser-local date at the first day of the adjacent Jalali month without
  mutating `value`. `formatJalaliDate` remains the existing display/parts source.

### Dependencies and call paths

- Channel History Copy dialog → start/end `DateTimePicker` → shared Jalali
  formatter/date helper → existing RFC3339 request serialization.
- Installed: `@base-ui/react@1.9.0`, `shadcn@4.23.0`, React `19.3.1`, and
  `lucide-react@1.63.0`.
- There is no `Calendar` component under `web/packages/ui/src/components`, no
  `react-day-picker`, `date-fns-jalali`, or `jalaali-js` in the installed
  dependency tree, and no existing reusable TimePicker. `shadcn` is the CLI
  package, not an available shadcn MCP server. MCP resources expose Figma and
  Graphify only.
- No `@testing-library/react`, jsdom, happy-dom, Playwright package or browser
  MCP is available. Tests can exercise pure helpers and static source contracts;
  actual portaled interaction/browser verification may remain unavailable unless
  another local browser harness is found during implementation.
- Timezone behavior is currently browser-local: `Date` local getters/setters
  construct selected times and `toISOString()` serializes the represented
  instant. `browserTimeZone()` displays a localized name derived from the
  browser's current zone. No app-wide IANA-zone override was found. Do not
  introduce `Asia/Tehran` or a fixed offset without evidence.

### Verified root cause and RTL finding

- **Month skips:** `adjacentJalaliMonth` does `cursor.setDate(15)` (Gregorian
  day-of-month) before recording the current Persian month and scanning. For a
  displayed month beginning on Gregorian 22 November 2026 (1 Azar 1405), that
  moves the cursor to 15 November, which is still Aban. The backward scan then
  crosses into Mehr and returns Mehr's first day. Reproducing the current
  function under Node/ICU produced
  `آذر → مهر → مرداد → خرداد → فروردین`, confirming skipped months. Do not
  anchor month arithmetic to a Gregorian day number; begin from the actual
  displayed Jalali month's first day and find the adjacent month boundary.
- **Icons reversed:** the first navigation control is the previous-month control
  and, under `Popover.Popup dir="rtl"`, is laid out at the right. It renders
  `ChevronRightIcon` but applies `rtl:rotate-180`, turning it left. The next
  control is laid out at the left and similarly turns `ChevronLeftIcon` right.
  Remove the double transform; preserve previous/right-chevron and next/
  left-chevron action mapping.
- **State/confirmation:** selection and time changes call parent `onChange`
  before confirmation; month navigation also updates `focusedDay` independently.
  Refactor to explicit draft value/date/time while retaining one authoritative
  displayed-month state. Navigation must not commit a draft.
- `weekdayLabels()` currently uses a hard-coded 2026 date as a weekday anchor;
  remove the fixed-year anchor while retaining Saturday-first localized labels.

### Graphify findings

- `graph_stats` returned 12,408 nodes, 57,031 edges and 32 communities. A targeted
  query located the date formatter, shared UI Input and channel messages/dialog
  context.
- Local `GRAPH_REPORT.md` says its graph was built from commit `887910fd`, while
  HEAD is `e0b70d941e05a9362da36a55bb3b026f9277f7d6`; graph output is stale or
  inconsistent. It was used only as a map; the component and exact bug were
  verified directly. The graph was not rebuilt because the checkout contains
  extensive unrelated dirty/generated work.
- `graphify_list_prs` found no open PRs targeting `main`.

### Constraints that apply

- Follow `.agents/workflows/prepare-change.md`: test-only Red, handoff, stop.
  Implementation starts only after explicit user approval naming this handoff.
- Follow `.agents/skills/telesync-admin-ui/SKILL.md`: use existing shared
  controls, semantic styles, RTL, focus and accessible names.
- Preserve all existing unrelated dirty files and embedded panel assets. Do not
  run the asset mirror/prune script.
- Do not add a date library or UI framework absent a newly verified need.

### Unknowns / risks

- No React DOM test harness exists, so pure calendar/time helper tests cannot
  prove all Base UI popover, Select keyboard, focus-return and mobile behavior.
  Do not claim browser interaction verified without a real harness.
- Confirm precise DST handling while splitting draft date from draft time:
  preserve the current gap/overlap rejection and never silently shift a wall
  time.
- `Intl` Persian-calendar support is provided by runtime ICU. Test known year
  boundaries and leap Esfand in the installed Node runtime and avoid converting
  between Gregorian/Jalali representations more than necessary.

## D. Implementation plan

1. **`web/apps/web/app/lib/jalali-calendar.ts`** — extract pure
   `navigateJalaliMonth(value, direction)` and month-start/key helpers. Clone
   input; use `Intl` Persian-calendar parts to find a month boundary by local
   calendar-day stepping from the current month's actual first day. Never use a
   fixed 30-day delta or Gregorian `.setMonth()`/day-15 anchor.
2. **`web/apps/web/app/lib/jalali-calendar.test.ts`** — make the existing new
   tests compile and pass; expand for calendar month lengths, year transitions,
   leap Esfand, selected-date immutability and rapid sequential calls.
3. **`web/apps/web/app/components/time-picker.tsx`** (new reusable shared app
   component) — controlled `HH:mm` built from installed Select primitives;
   24 hour options and 60 minute options, zero-padded ASCII values, accessible
   Persian labels, LTR value ordering, disabled/invalid support, no implicit
   submit. Add pure formatting/validation tests without another dependency.
4. **`web/apps/web/app/components/date-time-picker.tsx`** — use the tested Jalali
   helper and TimePicker; remove `type="time"` and the double RTL transforms.
   Keep previous/right-chevron at the right and next/left-chevron at the left.
   Split confirmed prop from draft date/time, initialize draft on open, commit
   only on `تأیید`, and discard on dismissal. Keep navigation state independent
   and initialize from selected/current local month each time the popover opens.
   Remove the fixed-year weekday anchor; retain Saturday-first order and
   accessible keyboard/RTL behavior.
5. **`web/apps/web/app/components/date-time-picker.test.tsx`** — keep the new
   regressions and add any component-level/source checks that are meaningful
   under current test infrastructure. Verify both channel-copy field usages and
   that non-submit controls cannot submit the form. Do not introduce fake DOM
   tests.
6. Validate targeted tests, full panel runner, web typecheck/build, shared UI
   typecheck, Prettier and scoped `git diff --check`. Try browser verification
   only if a real tool is discovered; no real channel-copy operation.

### Must not change

- `web/apps/web/app/lib/channel-copy-api.ts`, backend/API/OpenAPI/DB contracts,
  channel-copy inclusive range semantics, destination eligibility, or operation
  lifecycle.
- Existing timezone policy (browser-local) or RFC3339 instant semantics.
- Unrelated dirty source, generated embedded panel assets, or workspace
  dependencies unless investigation proves a necessary compatible dependency.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `web/apps/web/app/components/date-time-picker.test.tsx` | RTL icons, month helper use, shared TimePicker, draft confirmation | Regressions for the current component's four reported/verified defects. | 4 assertion Reds | Bundle with esbuild then `node --test` from `web/apps/web`. |
| `web/apps/web/app/lib/jalali-calendar.test.ts` | Azar three-click sequence, twelve-month traversal, leap Esfand/year crossing, immutable selected value | Executable behavior tests for the proposed pure month helper. | Expected compile Red: `jalali-calendar.ts` is not implemented yet. | `../../node_modules/.bin/esbuild app/lib/jalali-calendar.test.ts --bundle --platform=node --format=cjs --outfile=.jalali-calendar.red.cjs --alias:@=<absolute-app-path>` |
| Existing `channel-copy-dialog.test.tsx` | Range serialization/API request behavior | Ensure no range/API regression. | Existing; to rerun during implementation. | `node scripts/test-panel.mjs` |

## F. Red-phase evidence

- Component contract test command:
  `../../node_modules/.bin/esbuild app/components/date-time-picker.test.tsx --bundle --platform=node --format=cjs --out-extension:.js=.cjs --jsx=automatic --outfile=.date-time-picker.red.cjs`
  then `node --test .date-time-picker.red.cjs` from `web/apps/web`.
- Exit code: `1`; all four tests compile and fail assertions against current
  production source. Failures cover the RTL double flip, missing extracted
  navigation helper, missing shared Select TimePicker/native `type="time"`, and
  immediate `onChange(next)` before confirmation. The temporary bundle was
  removed.
- Calendar behavior test bundle with the app alias resolves the existing date
  formatter and fails only because
  `@/lib/jalali-calendar` does not exist. This is the exact pure-helper contract
  specified in §C and §D; it is an expected compile Red, not an environment
  failure.
- An independent Node reproduction of the existing navigation code from
  `2026-11-22` confirmed skipped labels. Full suite was not run because adding
  the intentionally missing helper test makes the current aggregate bundle stop
  at that expected unresolved module.
- No production source, API, backend or embedded asset was edited for this task.

## G. Implementation instructions

1. Verify explicit approval names
   `.agents/handoffs/fix-datetime-picker-jalali-navigation-and-time.md`;
   otherwise stop at `AWAITING_APPROVAL`.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this handoff and
   `.agents/skills/telesync-admin-ui/SKILL.md`.
3. Re-run the §F Red commands against unchanged production code and compare
   with the recorded evidence.
4. Implement §D in order. Preserve the date helper's timezone/DST guarantees and
   the Channel History Copy request/lifecycle.
5. Record exact validation and any browser limitation in §J; update memory files.

## H. Validation

- Targeted: new date-time-picker and Jalali calendar tests, existing channel-copy
  helper/API assertions.
- Regression: `node scripts/test-panel.mjs`; app `npm run typecheck` and
  `npm run build`.
- Static: UI package `npm run typecheck`, scoped Prettier, scoped
  `git diff --check`.
- Browser: inspect actual RTL icon position/action, sequential month changes,
  time Select keyboard/mobile behavior, confirm/dismiss/reopen/clear and both
  dialog fields if tooling becomes available. Do not trigger copy.
- Done only when acceptance criteria and targeted tests are green and all
  unavailable browser/full-suite checks are reported honestly.

## I. Progress

- [x] Discovery completed
- [x] Plan written
- [x] Tests written (§E)
- [x] Red verified (§F)
- [x] Approved by user (user, 2026-12-01)
- [x] Implementation started
- [x] Targeted tests passed
- [ ] Regression tests passed (aggregate runner has unrelated failures)
- [ ] Validation complete → status `DONE`

## J. Final notes

Implemented `navigateJalaliMonth` using the first actual day of the displayed
Jalali month and local-day boundary stepping; navigation now returns exactly the
adjacent month without mutating its input. Removed the duplicate RTL icon
rotation, replaced native time input with an app-level 24-hour/60-minute shared
Select-based TimePicker, and separated draft date/time from the confirmed value.
Date/time edits now commit on `تأیید`; clear remains an explicit immediate action.
Weekday labels remain Saturday-first with a current-local Saturday anchor.

Validation on 2026-12-01:

- Passed: 4 DateTimePicker source-contract tests; 4 Jalali helper tests including
  the Azar regression, twelve-month traversal each direction, year/leap-Esfand
  boundary and input immutability; focused Channel History Copy dialog tests
  (7 pass, 1 expected DST-fixture skip in the host timezone).
- Passed: production web build; shared UI package typecheck; scoped Prettier and
  `git diff --check`.
- Aggregate `node scripts/test-panel.mjs` still exits 1 from unrelated existing
  failures in channel-information (2), chat-layout (1), and Stats (1) tests.
  The DateTimePicker and Jalali tests pass in the aggregate output.
- App typecheck exits 2 on four existing unrelated errors: channel-information
  test callback, `TelegramAccountBadge` layout prop, and two Stats fixture
  `total_rx_bytes` fields. No errors are reported in changed production files.
- Browser verification remains unavailable: no browser automation or DOM test
  harness is installed. No real channel-copy operation ran; embedded assets and
  dependencies were not changed.

During implementation, the initial static confirmation regression incorrectly
asserted that the file could contain no `onChange(next)` at all, which also
rejected the required confirmation commit. Corrected the test to inspect only
the draft-edit handlers and separately assert the commit path; this test-only
correction is now green.
