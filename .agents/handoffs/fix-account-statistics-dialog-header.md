---
task_id: fix-account-statistics-dialog-header
title: Fix account statistics dialog header and navigation UI
status: AWAITING_APPROVAL
created: 2026-11-27
updated: 2026-11-27
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: not_requested
---

# Fix account statistics dialog header and navigation UI

## A. Metadata

Status is `AWAITING_APPROVAL`; this preparation session added failing tests
only. The UI source remains unchanged.

## B. Requirements

### Problem

`AccountStatisticsContent` currently renders a separate row with a text
“بازگشت به حساب” button and a plain heading inside the stats content. The
dialog's `DialogHeader` only contains a screen-reader-only title and description.
`DialogContent` also always renders its own absolutely positioned close button.
The account statistics currently scroll with the whole popup.

### Desired behavior

- Show a single horizontal `DialogHeader`/`DialogTitle` navigation row with an
  icon-only Back action on the inline end (right in RTL), title beside it, and
  inline Close on the opposite side.
- Back returns to the same account's profile while leaving the dialog open;
  Close/Escape close the entire account dialog and return to the account table.
- Back exists only when there is a prior profile view; no text back label.
- Remove the default absolute close affordance for this dialog only, without
  affecting other dialogs.
- Keep range selector and existing account statistics in a content pane below
  a subtle divider; allow that pane to scroll while the header stays fixed.
- Preserve responsive layout, RTL/LTR icon direction, dark mode, focus,
  keyboard access, and current statistics data behavior.

### Acceptance criteria

- [ ] Back, title and Close share one vertically aligned row, with title on the
  right in RTL and Close at the left.
- [ ] Back is a ghost icon button using ArrowRight, with accessible name and
  tooltip “بازگشت به پروفایل حساب”; no text “بازگشت به حساب”.
- [ ] Back returns to the same account profile; Close and Escape close the
  complete dialog flow. No duplicate Close button.
- [ ] Back is omitted when there is no prior profile navigation state.
- [ ] Range selector, existing statistic cards and connection information live
  below the header; only content scrolls.
- [ ] Header works in RTL/LTR, mobile/desktop and dark mode without overflow;
  use logical properties and no absolute positioning.
- [ ] Standard Dialog focus management and accessible title remain intact.
- [ ] Browser-rendered dialog is inspected at narrow and desktop widths; record
  actual visual verification, not just source/test results.

### Out of scope

- Backend, API, database, statistics calculations/data fetching, logout logic,
  and unrelated pages/dialogs.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `web/apps/web/app/components/accounts/account-list.tsx` | Owns `AccountDetailsDialog`, profile-to-stats state, and `AccountStatisticsContent`. |
| `web/apps/web/app/components/accounts/accounts.test.tsx` | Account component and UI behavior test suite. New dialog-header assertions added here. |
| `web/packages/ui/src/components/dialog.tsx` | Shared Dialog primitives; `DialogContent` unconditionally renders absolute `dialog-close-x`. |
| `web/apps/web/app/components/change-password-dialog.tsx`, `publish-dialog.tsx`, `administrators/permissions-dialog.tsx` | Other dialogs inspected; no reusable navigation-header component found. |
| `.agents/skills/telesync-admin-ui/SKILL.md` | RTL, logical layout, accessibility and verification constraints. |

### Symbols and contracts

- `AccountDetailsDialog({ account, open, onOpenChange, onLogout })` owns local
  `view` state; its effect resets view to profile when the dialog closes.
- Profile's “آمار این حساب” button sets `view` to `"stats"`; the account object
  remains the same prop, so returning to profile preserves identity.
- `AccountStatisticsContent({ token, accountID, onBack })` fetches statistics
  independently of its display structure; keep the fetch/range semantics.
- `DialogContent` is a wrapper around Base UI Popup and currently accepts the
  Popup props while rendering the built-in Close after children. A targeted
  opt-out prop may be needed to prevent duplicate close buttons.
- Standard primitives `DialogHeader`, `DialogTitle`, `DialogClose` and `Button`
  are available from `@workspace/ui`; Lucide icons are already used in this
  component.

### Dependencies and call paths

- Account row action `details` → `AccountDetailsDialog` profile view →
  “آمار این حساب” → `view="stats"` → `AccountStatisticsContent`.
- Back should set `view="profile"` only; DialogClose should use Dialog's normal
  close behavior, which invokes `onOpenChange(false)` and resets to profile.
- Dialog Escape/focus behavior comes from Base UI and should not be replaced.

### Graphify findings

- Existing graph `graphify-out/graph.json` returned `DialogContent()`,
  `DialogHeader()`, `DialogClose()` and `AccountDetailsDialog()` nodes, pointing
  to `web/packages/ui/src/components/dialog.tsx` and
  `web/apps/web/app/components/accounts/account-list.tsx`.
- Graph stats/HEAD freshness could not be verified in this session; graph is
  known from prior project notes to be dated 2026-11-09. The graph query is a
  navigation aid only; source was read to verify the facts above.

### Constraints that apply

- Repository workflow requires preparation to stop after Red and handoff;
  production/UI implementation needs explicit approval naming this handoff.
- Preserve the dirty checkout and all unrelated work. The account component,
  account tests, many other UI files, and shared UI are already modified.
- Account/admin UI must retain RTL direction, logical spacing, accessible
  labels/focus, adequate keyboard target, and existing API/account behavior.
- The user requests browser visual verification; do not claim it without an
  actual rendered inspection.

### Unknowns / risks

- No screenshot attachment was available to the assistant in this session;
  source structure is verified, screenshot pixels are not.
- Current stats view is only entered through the profile button, so it
  inherently has a prior profile. If a direct stats entry is added later, model
  that explicitly rather than always showing Back.
- Shared `DialogContent`'s opt-out API affects a shared primitive; verify all
  existing dialogs retain their default close affordance.
- LTR icon behavior should be expressed through direction-aware styling (or
  icon transform) and verified in a rendered browser.

## D. Implementation plan

1. `web/apps/web/app/components/accounts/account-list.tsx` — import the
   necessary `ArrowRightIcon`, Tooltip and `DialogClose`; compose a single
   navigation header with `DialogHeader`/`DialogTitle`, accessible Back icon
   button, and inline DialogClose. Keep the selected account/view state intact.
2. `web/packages/ui/src/components/dialog.tsx` — add a narrowly scoped option
   to suppress the built-in absolute close button, defaulting to current
   behavior, and use it only in the account details dialog.
3. `account-list.tsx` — separate dialog content from the header; place range
   selector and all current stats in the scrollable content pane. Ensure popup
   remains bounded and header does not scroll.
4. `web/apps/web/app/components/accounts/accounts.test.tsx` — strengthen tests
   around inline header, one close action, profile back/close distinction,
   accessible naming, absence of old text, and content placement.
5. Run focused account tests, UI typecheck/build, responsive tests, and
   `git diff --check`; then launch the app and inspect the actual dialog in RTL
   on mobile and desktop, plus LTR if available. Record limitations honestly.

### Must not change

- API, backend, DB, statistics selectors/aggregation/fetch behavior, logout
  behavior, account ownership, and unrelated dialogs' default close behavior.
- Existing changes outside the focused account UI/tests and the minimal shared
  Dialog primitive adjustment.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `web/apps/web/app/components/accounts/accounts.test.tsx` | `account statistics use one inline RTL navigation header with distinct back and close actions` | Requires title/back/tooltip/close affordance and checks no old text / duplicate close. | FAIL (genuine Red) | `node scripts/test-accounts.mjs` in `web/apps/web` |
| `web/apps/web/app/components/accounts/accounts.test.tsx` | `account statistics keep range controls and scrollable data below a fixed header` | Requires header and range/content separation with scrollable content. | FAIL (genuine Red) | `node scripts/test-accounts.mjs` in `web/apps/web` |

## F. Red-phase evidence

- Command: `node scripts/test-accounts.mjs` from `web/apps/web`
- Exit code: `1`
- Failure excerpt:
  ```
  account statistics use one inline RTL navigation header with distinct back and close actions
  AssertionError: expected /DialogTitle[^>]*>آمار و وضعیت حساب/

  account statistics keep range controls and scrollable data below a fixed header
  AssertionError: expected /className="[^"]*overflow-y-auto/
  ```
- Why each failure is a genuine Red:
  - The title is currently a plain `h3` in statistics content, not a
    `DialogTitle` in the navigation header; no ArrowRight/Tooltip/DialogClose
    inline header exists and the old text button is present.
  - Existing dialog popup is the scroll container, with range controls inside
    the statistics component; there is no fixed header/content scroll split.
- Environment/unrelated failures: test runner completed and these two new
  assertions failed against unchanged production source. Other suite results
  were not separately audited in this run.

## G. Implementation instructions

1. Verify you are authorized: the user explicitly named this handoff as
   approved. If not, stop and report `AWAITING_APPROVAL`.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this file, and
   `.agents/skills/telesync-admin-ui/SKILL.md`.
3. Confirm the baseline and working tree; rerun the Red command and compare.
4. Implement §D in order without changing unrelated dirty work.
5. Run §H validation and record actual results. Browser visual inspection is
   required before marking done.

## H. Validation

- Targeted: `cd web/apps/web && node scripts/test-accounts.mjs`
- Responsive: `cd web/apps/web && node scripts/test-responsive.mjs`
- Static/build: `cd web/apps/web && npm run typecheck && npm run build`;
  `cd web/packages/ui && npx tsc --noEmit`; `git diff --check`.
- Visual: run the app and inspect the actual account statistics dialog in RTL
  at narrow and desktop widths and dark mode; verify LTR direction if possible.
- Done when: all §B criteria pass, focused/regression checks and build pass, and
  the browser inspection is recorded.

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

This task begins in a heavily modified checkout. The test-only change is in the
already modified account test file; no production file was changed. A browser
visual inspection has not been performed. Do not run the embedded panel mirror
without first inspecting its effects on dirty generated assets.
