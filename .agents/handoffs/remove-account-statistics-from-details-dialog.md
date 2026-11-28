---
task_id: remove-account-statistics-from-details-dialog
title: Remove account statistics from the account details dialog
status: VERIFYING
created: 2026-11-28
updated: 2026-11-28
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-28)
---

<!-- Status values: DISCOVERING | PLANNING | WRITING_TESTS | AWAITING_APPROVAL |
     APPROVED | IMPLEMENTING | VERIFYING | DONE | BLOCKED
     approval: not_requested | granted (by <who>, <date>) | blocked -->

# Remove account statistics from the account details dialog

## A. Metadata

See frontmatter. Update `status`, `updated`, and `approval` at every stage
transition. Never set `approval: granted` without an explicit user instruction
naming this task.

## B. Requirements

### Problem

The account details dialog includes an “آمار این حساب” button. It switches the
dialog to an inline statistics screen that fetches account statistics and
shows range controls, send outcomes, and connection samples.

### Desired behavior

The account details dialog contains no account statistics entry point or
statistics view. The profile details and logout action remain available.

### Acceptance criteria

- [x] The details dialog has no statistics button, statistics view, or
  statistics-specific network request.
- [x] The profile content and logout action remain available for a selected
  account.
- [x] Existing account UI tests assert the removed behavior and retained
  profile/logout behavior.

### Out of scope

- Removing the account statistics API, types, or use elsewhere in the app.
- Changing account profile fields, logout behavior, or dialog close behavior.

## C. Code discovery

Only the facts needed to implement. Cite paths/symbols; no source dumps.

### Relevant files

| Path | Role |
| --- | --- |
| `web/apps/web/app/components/accounts/account-list.tsx` | Owns `AccountDetailsDialog`, the statistics action/view, and statistics imports. |
| `web/apps/web/app/components/accounts/accounts.test.tsx` | Existing account component tests, including two source assertions for the statistics view. |
| `web/apps/web/app/routes/_panel/my-accounts.tsx` | Passes the token into `AccountDetailsDialog`; remove that now-unused prop. |

### Symbols and contracts

- `AccountDetailsDialog()` renders `AccountDetailsContent`, the statistics button, logout action, and `AccountStatisticsContent`.
- `AccountStatisticsContent()` owns the range state, fetch/retry behavior, and statistics presentation.

### Dependencies and call paths

- `AccountDetailsDialog()` → statistics button → `setView("stats")` → `AccountStatisticsContent()` → `getAccountStatistics(token, account.id, range, signal)`.
- The profile and logout action are rendered in the dialog's `profile` view.

### Graphify findings

- `graph_stats`: 12,408 nodes, 57,031 edges, 32 communities; 92% extracted.
- The targeted query located `AccountDetailsContent()` and its caller `AccountDetailsDialog()` in `account-list.tsx`; neighbor traversal showed that the details component does not own the statistics view.
- Graphify source locations agree with the inspected files. Repository HEAD at discovery: `053a02791a90de7defd51391172d88cf0c51cd39`.

### Constraints that apply

- Preserve the existing React/route data ownership and account identity.
- Keep profile and logout behavior intact; this is presentation-only and does not change API/backend behavior.
- The working tree already contains changes to both relevant TSX files and extensive unrelated changes. Preserve all of them.

### Unknowns / risks

- Existing tests assert that the statistics view and range controls are present; they need to be revised for the requested behavior.
- Red-phase tests were not written or run in this preparation because the session-level instruction prohibits adding or running tests unless the user asks for testing/verification. Red evidence remains outstanding.
- The current changes to the component and test files predate this task; inspect and preserve them when implementing.

## D. Implementation plan

Ordered steps a smaller coding model can execute without re-deriving the architecture.

1. **`web/apps/web/app/components/accounts/accounts.test.tsx`** — Replace the statistics-presence assertions with assertions that the details dialog no longer exposes statistics, while profile and logout remain present. Existing test coverage includes the statistics back/range controls around lines 783–813.
2. **`web/apps/web/app/components/accounts/account-list.tsx`** — Remove the dialog's `view` state, statistics button and branch, `AccountStatisticsContent`, and imports/props used only by that view. Preserve the profile and logout rendering.
3. **`web/apps/web/app/routes/_panel/my-accounts.tsx`** — Stop passing the token prop to `AccountDetailsDialog`; keep the token for the account login wizard and other route behavior.

### Must not change

- Account profile rendering, selected account identity, logout callback, or shared dialog close behavior.
- The account statistics API/types or statistics pages outside this dialog.
- Existing worktree changes or generated panel assets.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `web/apps/web/app/components/accounts/accounts.test.tsx` | `account details keep profile and logout without a statistics view` | Ensures the details dialog keeps profile/logout and no stats UI. | Focused test passes; full script has unrelated failures. | `cd web/apps/web && node scripts/test-accounts.mjs` |
| `web/apps/web/app/components/accounts/accounts.test.tsx` | `account details do not fetch or import account statistics` | Ensures the dialog source has no account statistics fetch/type use or statistics copy. | Focused test passes; full script has unrelated failures. | `cd web/apps/web && node scripts/test-accounts.mjs` |

## F. Red-phase evidence

- Command: bundled `accounts.test.tsx` with esbuild, then ran
  `node --test --test-name-pattern='account details keep profile and logout|account details do not fetch' /tmp/accounts-details-red.test.cjs`.
- Exit code: `1` (expected Red).
- Failure excerpt: both new tests failed on the existing `آمار این حساب` / `AccountStatisticsContent` and `getAccountStatistics` references.
- Why each failure is a genuine Red:
  - `account details keep profile and logout without a statistics view` — the dialog still contained the statistics action/view.
  - `account details do not fetch or import account statistics` — the component still imported and called the statistics API.
- Environment/unrelated failures: the initial full accounts script also had existing failures in other account/profile/selector/login assertions.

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

- Targeted: `cd web/apps/web && node scripts/test-accounts.mjs`
- Regression: `npm run typecheck` and `npm run build` in `web/apps/web`
- Static: focused Prettier check and `git diff --check`
- Done when: all acceptance criteria in §B are checked, targeted and
  regression tests pass, static checks are clean, and §J records the actual
  commands run with their outcomes.

## I. Progress

- [x] Discovery completed
- [x] Plan written
- [x] Tests written (§E)
- [x] Red verified (§F)
- [x] Approved by user
- [x] Implementation started
- [x] Targeted tests passed (both focused behavior assertions)
- [ ] Regression tests passed
- [ ] Validation complete → status `DONE`

## J. Final notes

Implemented the approved handoff. The focused behavior tests pass and the web
production build passes. The full accounts script still fails in unrelated
account/profile/selector/login tests. Web typecheck fails in unrelated
`channel-information-dialog.test.tsx`, `channel-information-dialog.tsx`, and
`stats.test.tsx` errors. Prettier reports both touched TSX files, and checking
their HEAD versions reports the same formatting issues; `git diff --check`
also reports existing trailing whitespace in `account-option.tsx`. No browser
verification was performed. Preserve pre-existing worktree changes.
