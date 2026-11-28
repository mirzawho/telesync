---
task_id: borderless-admin-empty-states
title: Remove surrounding borders from admin-panel empty states
status: VERIFYING
created: 2026-11-27
updated: 2026-11-27
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-27)
---

# Remove surrounding borders from admin-panel empty states

## A. Metadata

The user approved this handoff by name on 2026-11-27. A shared state-aware
surface has been implemented and applied to bordered empty/list wrappers.

## B. Requirements

### Problem

The shared `EmptyState` markup is borderless, but several route-level bordered
surfaces wrap it. Empty tables/search results can therefore still appear inside
a visible bordered card.

### Desired behavior

- Every rendered `EmptyState` has no visible surrounding border, including its
  enclosing surface.
- Data-bearing tables retain their current outer borders, row separators, and
  table styling.
- Empty, search-empty, and filter-empty results are borderless throughout the
  admin panel.
- EmptyState icons, text, spacing, alignment, actions, and action-button borders
  remain unchanged.

### Acceptance criteria

- [x] Empty and filtered/search-empty states have no surrounding border.
- [x] Data-bearing table borders and row separators remain unchanged.
- [x] Existing EmptyState presentation and action buttons remain unchanged.
- [x] Relevant focused UI regression tests pass.

### Out of scope

- API, route, permission, data-loading, or query behavior changes.
- Global CSS overrides, changes to action button borders, and unrelated UI work.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `web/apps/web/app/components/states.tsx` | Shared `EmptyState` and state-aware `EmptyStateSurface`. |
| `web/apps/web/app/components/empty-state-surface.responsive.test.tsx` | SSR test for borderless empty and bordered populated surfaces. |
| `web/apps/web/app/routes/_panel/categories.tsx` | Empty/search-empty wrapper border removed; populated table border retained. |
| `web/apps/web/app/routes/_panel/administrators.tsx` | Empty/search-empty wrapper border removed; populated table border retained. |
| `web/apps/web/app/routes/_panel/wordpress.tsx` | Empty/filter-empty wrapper border removed; populated table border retained. |
| `web/apps/web/app/routes/_panel/automation.tsx` | Empty listing wrapper border removed; populated table border retained. |
| `web/apps/web/app/routes/_panel/automation-runs.tsx` | Empty/filter-empty wrapper border removed; populated table border retained. |
| `web/apps/web/app/routes/_panel/automation-deliveries.tsx` | Empty/filter-empty wrapper border removed; populated table border retained. |
| `web/apps/web/app/routes/_panel/channels.tsx` | Contains both `EmptyState` and a local `WorkspaceEmptyState`; inspect parent surfaces. |
| `web/apps/web/app/components/channel-explorer/channel-messages-pane.tsx` | Message-pane empty states; inspect surrounding borders. |
| `web/apps/web/app/routes/_panel/channel-messages.tsx` | Route-level message empty states. |
| `web/apps/web/scripts/test-responsive.mjs` | Automatically discovers `*.responsive.test.tsx` in app and shared UI. |
| `.agents/skills/telesync-admin-ui/SKILL.md` | UI and regression-test conventions. |

### Symbols and contracts

- `EmptyState()` remains a plain `<div>` with its original layout and spacing.
- `EmptyStateSurface({ empty, children })` preserves the rounded `bg-card`
  wrapper, applies `border` only when `empty` is false, and leaves children
  unchanged.
- `Table()` renders an unbordered overflow wrapper; table/header/row primitives
  supply table semantics and row separators. Do not remove those styles.
- Several route-level empty/list branches use the same bordered wrapper for both
  empty content and tables; this requires state-aware wrapper treatment.

### Dependencies and call paths

- Route loader/search/filter state → route component’s empty/data branch →
  bordered surface or shared `EmptyState` / table component.
- `node scripts/test-responsive.mjs` runs existing responsive SSR tests and
  discovers new responsive test files in the app and shared UI package.

### Graphify findings

- Existing saved graph contains 12,408 nodes and 57,031 edges. Targeted query
  locates `EmptyState()`, `Table()`, the shared component, route files, and
  responsive tests, but is noisy/truncated.
- `graphify stats` is unsupported in this installation; graph freshness against
  the current worktree is unverified. Source facts above were verified directly.

### Constraints that apply

- Repository workflow requires behavior-first tests and a stop at handoff.
- Preserve RTL/theme behavior and all data-table borders/separators.
- Do not overwrite unrelated existing edits or dirty generated embedded assets.
- Implementation requires explicit approval naming this handoff.

### Unknowns / risks

- All EmptyState usages must be audited, including filtered results and
  non-table pages; the usage search found additional automation, dashboard,
  account/channel, and form states.
- The regression test verifies the shared surface; route-specific loader branches
  were source-reviewed and the complete web app production build passed.
- The worktree contains extensive pre-existing modifications, including dirty
  route files and embedded generated assets. Do not replace or synchronize them
  as part of this task.

## D. Implementation plan

1. Added the responsive test and confirmed Red against the missing shared
   `EmptyStateSurface` export.
2. Implemented `EmptyStateSurface` and applied it to the six bordered
   list/table wrappers. Audited remaining `EmptyState` usages; their parents do
   not apply a surrounding border.
3. Focused responsive tests passed 26/26; panel tests passed 226/226. Web build,
   scoped Prettier, and `git diff --check` passed. Broader results are in §J.
4. Recorded results and remaining verification risks in this handoff and memory.

### Must not change

- `EmptyState` iconography, typography, spacing, alignment, descriptions, or
  action controls.
- Borders on action buttons, populated tables, and row separators.
- Search/filter logic, authorization, data fetching, or unrelated page styling.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `web/apps/web/app/routes/_panel/categories.responsive.test.tsx` | Existing populated table tests | Preserve populated table scrolling/layout | Existing tests; no empty-ancestor assertion | `cd web/apps/web && node scripts/test-responsive.mjs app/routes/_panel/categories.responsive.test.tsx` |
| `web/apps/web/app/routes/_panel/administrators.responsive.test.tsx` | Existing populated table tests | Preserve table borders/layout | Existing tests; no empty-ancestor assertion | `cd web/apps/web && node scripts/test-responsive.mjs app/routes/_panel/administrators.responsive.test.tsx` |
| `web/apps/web/app/components/empty-state-surface.responsive.test.tsx` | `EmptyStateSurface` preserves empty and populated surfaces | Assert empty is borderless and populated surface/table styling remain | 2/2 pass after implementation | `cd web/apps/web && node scripts/test-responsive.mjs app/components/empty-state-surface.responsive.test.tsx` |

## F. Red-phase evidence

- Command: `cd web/apps/web && node scripts/test-responsive.mjs app/components/empty-state-surface.responsive.test.tsx`
- Exit code: `1` (expected; missing planned shared export)
- Failure excerpt:
  ```
  No matching export in "app/components/states.tsx" for import "EmptyStateSurface"
  ```
- Why this is a genuine Red: the test imports the exact shared surface contract
  specified in §C and asserts borderless empty output and retained bordered
  populated output without changing production code.
- Environment/unrelated failures: none observed; esbuild compiled until the
  missing export assertion.

## G. Implementation instructions

1. Approval and Red evidence are recorded above; §D is implemented.
2. Do not expand scope. Update §I/§J with actual validation results.

## H. Validation

- Focused: `cd web/apps/web && node scripts/test-responsive.mjs <new-test-file>`
- Regression: panel/responsive tests, `npm run typecheck`, and `npm run build`
  in `web/apps/web`; relevant UI package typecheck.
- Static: Prettier on changed files and `git diff --check`.
- Do not claim completion until the acceptance criteria in §B pass.

## I. Progress

- [x] Discovery completed
- [x] Plan written
- [x] Tests written (§E)
- [x] Red verified (§F)
- [x] Approved by user
- [x] Implementation started
- [x] Targeted tests passed
- [ ] Regression tests passed
- [ ] Validation complete → status `DONE`

## J. Final notes

Panel tests passed 226/226; focused responsive surface/table/page tests passed
26/26; web build, scoped Prettier, and `git diff --check` passed. Full responsive
tests were 61/62 due to an unrelated My Accounts logout-confirmation assertion.
Typecheck remains blocked by two existing `WorkflowDraft.sourceChannels` test
fixture errors. Full verification is not green, so status remains VERIFYING.
Embedded assets were not synchronized because those generated files are dirty
user-owned work.
