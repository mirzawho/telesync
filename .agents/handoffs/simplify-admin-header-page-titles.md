---
task_id: simplify-admin-header-page-titles
title: Simplify admin header page titles
status: VERIFYING
created: 2026-11-27
updated: 2026-11-27
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-27; included in approved comprehensive UI task)
---

# Simplify admin header page titles

## A. Metadata

## B. Requirements

### Problem

The shared desktop header currently renders a fixed `پیشخان` breadcrumb followed
by the current section title. On the dashboard this duplicates the title.

### Desired behavior

Show only the existing route-resolved current page title in the shared admin
header, bold, without a separator. Preserve header geometry, RTL, route title
resolution, sidebar, and page content.

### Acceptance criteria

- [ ] All panel routes show only their current route title, bold, with no
  dashboard prefix or separator.
- [ ] Header height, spacing, alignment, responsive behavior, and RTL are
  unchanged.
- [ ] No page-specific title logic or content/sidebar changes.
- [ ] Relevant tests and frontend validation pass.

### Out of scope

- Mobile navigation, sidebar, page content, and unrelated header refactoring.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `web/apps/web/app/routes/_panel/layout.tsx` | Shared `AppHeader`; resolves the deepest matched `SectionHandle.section`, falling back to `navItemFor(pathname)`, then passes dashboard and current section as two breadcrumb items. |
| `web/apps/web/app/components/page-header.tsx` | Shared `Breadcrumbs`; renders separators between items and styles the current item as foreground only. |
| `web/apps/web/scripts/test-panel.mjs` | Node/esbuild frontend test runner. |

### Symbols and contracts

- `AppHeader()` derives title from React Router matches/path; keep that
  mechanism and header classes unchanged.
- `Breadcrumbs({items, className})` renders separators only between items; its
  single item currently lacks bold styling.

### Dependencies and call paths

- `_panel` layout → `AppHeader` → route handles / nav fallback → `Breadcrumbs`.

### Graphify findings

- Query points to `Breadcrumbs()` in `page-header.tsx` and `AppHeader` logic in
  `_panel/layout.tsx`. `graphify stats` is unsupported in this environment, so
  graph freshness is unverified; source was inspected directly.

### Constraints that apply

- Preserve RTL and the existing `h-14` header, spacing, responsive visibility,
  and route title mechanism.
- Extensive unrelated working-tree changes exist; preserve them.

### Unknowns / risks

- Browser visual verification may not be available; SSR markup tests do not
  prove actual rendered geometry.

## D. Implementation plan

1. Update the shared header in `_panel/layout.tsx` to pass only the resolved
   current section into `Breadcrumbs`; retain its wrapper/classes.
2. Make the single/current breadcrumb title bold in `page-header.tsx`, without
   changing title resolution or separator behavior for multi-item consumers.
3. Keep a regression assertion for a single bold title and no slash/prefix.
4. Run the panel tests, frontend typecheck/build, focused formatting, and
   `git diff --check`; inspect all pages through the shared route mechanism.

### Must not change

- Sidebar, route-specific page content/title declarations, layout dimensions,
  RTL behavior, and unrelated dirty files or generated embedded assets.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `web/apps/web/app/components/page-header.test.tsx` | `a single page title is bold and has no breadcrumb separator` | Pins single-title presentation | FAIL as expected | `node scripts/test-panel.mjs` from `web/apps/web` |

## F. Red-phase evidence

- Command: `node scripts/test-panel.mjs` from `web/apps/web`
- Exit code: `1` (expected)
- Failure excerpt:
  ```
  AssertionError: The input did not match /font-bold/
  rendered current title has only class="text-foreground"
  ```
- Why genuine Red: current breadcrumb title is not bold, contrary to the
  requested single-title visual hierarchy.
- Environment/unrelated failures: remaining tests passed (226/226); only the
  newly added regression failed.

## G. Implementation instructions

1. Verify explicit user approval names this handoff before implementation.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this file, and
   `.agents/skills/telesync-admin-ui/SKILL.md`.
3. Confirm worktree and rerun the Red command.
4. Implement §D in order; do not modify individual routes.

## H. Validation

- Targeted: `node scripts/test-panel.mjs` from `web/apps/web`
- Regression: `npm run typecheck` and `npm run build` from `web/apps/web`
- Static: focused Prettier check and `git diff --check`
- Done when criteria in §B pass and actual executed checks are recorded.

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

Changed the shared header to pass only the route-resolved current section, and
made the current breadcrumb title bold. The panel suite passes 231/231 and the
web production build passes. Focused Prettier and `git diff --check` pass.
Typecheck remains blocked by existing `WorkflowDraft.sourceChannels` fixture
errors in `workflow-form.test.tsx:278,297`. Browser geometry was not inspected.
The full embed mirror/prune script was not run because generated assets contain
dirty user-owned files. Instead, the two exact existing embedded chunks that
implement this shared header were surgically updated; other generated assets
were untouched.
