---
task_id: wordpress-responsive-filter-grid
title: Fix WordPress responsive filter layout
status: VERIFYING
created: 2026-11-28
updated: 2026-11-28
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-28)
---

# Fix WordPress responsive filter layout

## A. Metadata

This handoff was prepared under `.agents/workflows/prepare-change.md`.
Production implementation is gated on explicit approval naming this handoff.

## B. Requirements

### Problem

The WordPress sites search and category filter are rendered in a `DataToolbar`
with flex column behavior below `lg`; their wrappers also have `lg:max-w-sm`,
preventing equal full-width columns at tablet/desktop sizes.

### Desired behavior

- WordPress search and category filters use a `grid grid-cols-1 md:grid-cols-2
  gap-3 w-full` container.
- Each control and its wrapper uses `w-full min-w-0`.
- Controls stack on mobile and occupy equal columns side by side at `md` and up.
- Preserve RTL, component styling/behavior and filter semantics.
- Apply the change to other management pages only if they have the same
  two-control layout issue.

### Acceptance criteria

- [x] Responsive markup has one full-width, one-column mobile grid and two
  equal-width columns from `md`.
- [x] Both control wrappers and both controls use `w-full min-w-0`; no max-width
  or flex layout constraint prevents full-width grid items.
- [x] Filtering behavior, URL state, requests, RTL and existing visual styling
  remain unchanged.
- [x] Review other management pages; apply no unrelated layout changes.
- [ ] Responsive tests pass and desktop/tablet/mobile geometry is verified in a
  browser where available.

### Out of scope

- Filtering logic, API requests, URL semantics, shared component behavior,
  permissions, or unrelated page layouts.
- Embedded panel asset synchronization unless separately reviewed as safe.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `web/apps/web/app/routes/_panel/wordpress.tsx` | `SitesToolbar` composes the site search and category filter. |
| `web/apps/web/app/routes/_panel/wordpress.responsive.test.tsx` | SSR responsive markup assertions for WordPress tables and filters. |
| `web/apps/web/app/components/data-toolbar.tsx` | Shared toolbar always has flex layout and wraps search/filter/action slots. |
| `web/apps/web/app/components/search-input.tsx` | Search control accepts a wrapper class and preserves form submission behavior. |
| `web/apps/web/app/components/category-multi-select.tsx` | Thin wrapper around the shared category picker; accepts `className`. |
| `web/apps/web/app/components/multi-picker.tsx` | Shared picker accepts `className` for its control. |
| `web/apps/web/app/routes/_panel/categories.tsx` | Category management has only one search control. |
| `web/apps/web/app/routes/_panel/administrators.tsx` | Administrator management has only one search control. |
| `web/apps/web/app/routes/_panel/automation.tsx` | Search plus tab triggers; distinct unequal-width tab/search composition. |

### Symbols and contracts

- `SitesToolbar()` — currently wraps a `DataToolbar` inside the search form.
  It sets `flex-col ... lg:flex-row`, search `w-full min-w-0 lg:max-w-sm`,
  and category wrapper `w-full min-w-0 lg:max-w-sm`.
- `DataToolbar()` — renders a flex/wrap root; default search wrapper is
  `min-w-0 flex-1`, filter slot wrapper is `flex w-full min-w-0 ...`.
- `SearchInput` — controlled input, submits through its enclosing form on Enter.
- `CategoryMultiSelect` — controlled picker; its existing filtering callbacks
  and values are route-owned.

### Dependencies and call paths

- WordPress page → `SitesToolbar` → search form and `DataToolbar` → controlled
  `SearchInput` plus category filter slot → `CategoryMultiSelect`.
- Filter callback and URL changes remain in `WordPressSites`; presentation-only
  changes should not alter that path.

### Graphify findings

- Graph stats returned 12,408 nodes, 57,031 edges and 32 communities.
- A targeted query located `wordpress.tsx`, `wordpress.responsive.test.tsx`,
  `DataToolbar`, and `MultiPicker`; the graph output is a locator and is not
  claimed to be fresh against the dirty working tree. Findings were verified
  against source.

### Constraints that apply

- Keep React Router loader/action, URL state and filtering semantics unchanged.
- Preserve Persian RTL and use the existing shared controls.
- Run the responsive test runner, focused formatting and `git diff --check`.
- Do not regenerate the embedded panel bundle casually: generated assets are
  already extensively untracked/user-owned.
- The worktree is heavily dirty. `wordpress.tsx`,
  `wordpress.responsive.test.tsx`, `categories.tsx`, and `administrators.tsx`
  already have modifications. Do not overwrite or clean up those changes.

### Unknowns / risks

- Browser automation / installed Chromium availability has not been checked in
  this preparation; SSR assertions establish classes, not actual computed
  geometry.
- Other management pages checked do not have the same pair of equal-width
  search/category controls: categories/admins have a single search; automation
  combines search with intentionally compact tabs.
- Existing changes to the WordPress page are broad and unrelated to this layout
  task; implementation must stay limited to `SitesToolbar` and its test.

## D. Implementation plan

1. **`wordpress.tsx` — `SitesToolbar()`**: replace the current flex/max-width
   composition for the two filters with a full-width responsive grid using
   `grid grid-cols-1 md:grid-cols-2 gap-3 w-full`. Give each child wrapper and
   control `w-full min-w-0`; keep the enclosing search form and clear-filter
   action behavior/placement intact.
2. **`wordpress.responsive.test.tsx`**: retain the new SSR assertions and adjust
   only if the final semantic markup requires equivalent stable selectors.
3. Run the responsive suite, scoped Prettier, web typecheck/build as feasible,
   and `git diff --check`. If a browser is available, inspect mobile, tablet and
   desktop widths and report the actual viewport sizes/results.
4. Update `STATE.md` and append `LOG.md` with verified/unverified outcomes.

### Must not change

- Filter state, URL query parameters, callbacks, API request/loading behavior,
  search submission, category picker behavior or shared toolbar behavior.
- Other management page layouts without the same issue.
- Existing dirty/untracked files or generated embedded assets.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `web/apps/web/app/routes/_panel/wordpress.responsive.test.tsx` | `filter controls use a full-width responsive two-column grid` | Assert grid breakpoint, full-width/min-width wrappers and controls, and absence of flex/max-width constraints. | PASS (70/70) | `cd web/apps/web && node scripts/test-responsive.mjs` |

## F. Red-phase evidence

- Command: `cd web/apps/web && node scripts/test-responsive.mjs`
- Exit code: `1`
- Result: 69 passed, 1 failed.
- Failure excerpt:
  ```
  ✖ filter controls use a full-width responsive two-column grid
  AssertionError [ERR_ASSERTION]: filter grid is present
  ```
- Why this is a genuine Red:
  - The new assertion expects a dedicated responsive filter grid with stable
    `wordpress-filter-grid` marker. Current `SitesToolbar` renders a flex
    `DataToolbar` and has no such grid.
- Environment/unrelated failures: none in this run. No production code changed
  during preparation.

## G. Implementation instructions

1. Verify the user explicitly approved this handoff by name. Otherwise stop.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this handoff,
   and `.agents/skills/telesync-admin-ui/SKILL.md`.
3. Confirm the baseline and inspect the current state of the two target files;
   preserve all other dirty work. Re-run the Red command.
4. Implement only §D, keeping filtering and shared components unchanged.
5. Record actual tests/build/browser outcomes in §I and §J.

## H. Validation

- Targeted: `cd web/apps/web && node scripts/test-responsive.mjs`
- Static: focused Prettier check for the changed TSX files; `git diff --check`.
- Frontend: `cd web/apps/web && npm run typecheck && npm run build`.
- Visual: browser checks at representative mobile (<768px), tablet (≥768px)
  and desktop widths; report exact viewport dimensions. SSR is not a substitute
  for browser geometry verification.
- Done when all §B acceptance criteria are checked and §J records actual results.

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

Approved by the user on 2026-11-28. Replaced only the WordPress toolbar's flex
composition with a full-width responsive grid; the controlled search/category
components, form submission, clear-filter action, URL callbacks and API behavior
remain unchanged. SSR responsive suite passes 70/70; production web build,
focused Prettier and `git diff --check` pass. Typecheck is blocked by the
existing `total_rx_bytes` fixture errors in `_panel/stats.test.tsx:300,373`.
No browser or Playwright executable was available, so desktop/tablet/mobile
computed geometry remains unverified; handoff remains VERIFYING.
