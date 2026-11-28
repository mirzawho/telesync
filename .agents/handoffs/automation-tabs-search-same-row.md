---
task_id: automation-tabs-search-same-row
title: Keep automation tabs and search on one row
status: VERIFYING
created: 2026-11-28
updated: 2026-11-28
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-28)
---

<!-- Status values: DISCOVERING | PLANNING | WRITING_TESTS | AWAITING_APPROVAL |
     APPROVED | IMPLEMENTING | VERIFYING | DONE | BLOCKED
     approval: not_requested | granted (by <who>, <date>) | blocked -->

# Keep automation tabs and search on one row

## A. Metadata

See frontmatter. The user explicitly approved this handoff by name on
2026-11-28.

## B. Requirements

### Problem

On the automation page, the collection tabs appear above the search field even
when there is enough desktop width to show them together. The user supplied a
screenshot and asked that the tabs and search field share one row.

The named `workflows-table.tsx` contains only the workflow table. The tabs and
search are assembled by `AutomationToolbar` in
`web/apps/web/app/routes/_panel/automation.tsx`, using shared `DataToolbar`.
`DataToolbar` currently gives the filters wrapper `w-full`; that full-width
flex item pushes the following search input onto a second row.

### Desired behavior

- On the automation page, the tabs precede the search field in the same
  available desktop toolbar row.
- The search field keeps its flexible width and existing collection-specific
  placeholder.
- Narrow layouts can wrap when their available width cannot fit both controls.
- Other `DataToolbar` consumers and the automation query/tab behavior remain
  unchanged.

### Acceptance criteria

- [x] Automation toolbar markup does not assign full-row width to the tabs
  wrapper when the search is positioned after filters.
- [x] The tabs render before the search field, which can flex into remaining
  desktop width.
- [x] Existing automation tab, search and responsive behavior tests pass.

### Out of scope

- Changing `WorkflowsTable` columns or row actions.
- Changing route query parameters, search debounce, pagination, API behavior,
  permissions, or embedded panel assets.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `web/apps/web/app/routes/_panel/automation.tsx` | Owns `AutomationToolbar`; passes `searchPosition="after-filters"`, the two tabs, and the flexible search class. |
| `web/apps/web/app/components/data-toolbar.tsx` | Shared toolbar; the filters wrapper currently has `w-full`, forcing a full-width flex item before search. |
| `web/apps/web/app/routes/_panel/automation.test.tsx` | Existing automation route/toolbar SSR and markup tests. |
| `web/apps/web/app/routes/_panel/automation-toolbar.test.tsx` | New isolated regression test; verifies that the tabs wrapper does not consume the full row. |
| `web/apps/web/scripts/test-automation.mjs` | Runs a named automation test file in isolation. |

### Symbols and contracts

- `AutomationToolbar({ tab, search, onSearchChange })` — places the open
  collection's tabs and search into `DataToolbar`.
- `DataToolbar({ search, searchPosition, filters, actions, className })` —
  shared responsive composition. `searchPosition="after-filters"` currently
  renders a `w-full` filters wrapper before search.

### Dependencies and call paths

- Automation route's tabs root → `AutomationToolbar` → `DataToolbar` →
  filters wrapper (`w-full`) then `SearchInput`.
- Workflow records are separately rendered by `WorkflowsTable`; that component
  does not own the tab/search layout.

### Graphify findings

- `graph_stats`: 12,408 nodes, 57,031 edges, 32 communities (92% extracted,
  8% inferred).
- Targeted query and neighbors identify the automation route, `WorkflowsTable`,
  shared UI table primitives and automation tests. Graph output was not
  verified byte-for-byte against the dirty worktree; source inspection is the
  authority for the toolbar behavior.
- Repository HEAD at preparation time: `053a02791a90de7defd51391172d88cf0c51cd39`.

### Constraints that apply

- Follow `.agents/workflows/implement-handoff.md` only after explicit user
  approval naming this handoff.
- Preserve RTL, accessible tab names, current search placeholder/state, route
  semantics and narrow-screen wrapping.
- Keep this change limited to the shared toolbar layout and focused UI test;
  do not rebuild or overwrite dirty embedded assets.

### Unknowns / risks

- No browser or computed-layout check was run. SSR markup confirms the
  full-width wrapper cause; responsive geometry remains to be checked during
  implementation verification.
- The worktree contains extensive unrelated modified and untracked files.
  Scoped status showed no pre-existing changes in the automation route/test
  files before this preparation; preserve all unrelated work.

## D. Implementation plan

1. **`web/apps/web/app/components/data-toolbar.tsx`** — when
   `searchPosition="after-filters"`, size the filters wrapper to its content
   (`w-fit shrink-0`) instead of `w-full`; retain existing full-width behavior
   for the default search-before-filters layout.
2. **`web/apps/web/app/routes/_panel/automation.tsx`** — change only if needed
   after checking the rendered flex sizing; retain tabs-before-search order and
   the existing flexible search class.
3. **`web/apps/web/app/routes/_panel/automation-toolbar.test.tsx`** — retain the
   regression assertion and extend it only if implementation needs a stable
   contract for the expected wrapper width.

### Must not change

- `WorkflowsTable` data, columns, row actions, or workflow semantics.
- Query, tab, loader/action, search debounce, pagination, permission, or API
  behavior.
- Generated or embedded panel assets as routine cleanup.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `web/apps/web/app/routes/_panel/automation-toolbar.test.tsx` | `automation tabs and search share the available toolbar row` | Guards against a full-width filters wrapper before the search field and preserves tab-before-search order. | PASS (1 test; Red verified before implementation) | `node scripts/test-automation.mjs app/routes/_panel/automation-toolbar.test.tsx` from `web/apps/web` |
| `web/apps/web/app/routes/_panel/automation.test.tsx` | toolbar and route regression cases | Confirms tabs, search, URL state and automation page remain unchanged. | PASS (31 tests) | `node scripts/test-automation.mjs app/routes/_panel/automation.test.tsx` from `web/apps/web` |
| `web/apps/web/app/components/data-toolbar.test.tsx` | shared toolbar behavior | Confirms generic slot composition and wrapping behavior remain intact. | PASS (3 tests) | `node scripts/test-automation.mjs app/components/data-toolbar.test.tsx` from `web/apps/web` |
| `web/apps/web/app/routes/_panel/automation-webhooks.responsive.test.tsx` | responsive automation surfaces | Confirms existing workflow and related tables keep their responsive scroller behavior. | PASS (5 tests) | `node scripts/test-automation.mjs app/routes/_panel/automation-webhooks.responsive.test.tsx` from `web/apps/web` |

## F. Red-phase evidence

- Command: `node scripts/test-automation.mjs app/routes/_panel/automation-toolbar.test.tsx`
- Exit code: `1` (assertion failure, expected)
- Failure excerpt:
  ```
  AssertionError: the tabs wrapper must not consume the row before the search field
  actual: '<div data-slot="data-toolbar-filters" class="flex w-full min-w-0 flex-wrap items-center gap-2">'
  ```
- Why the failure is a genuine Red:
  - The test compiled and rendered `AutomationToolbar` inside its required
    `Tabs` context, then failed on the actual `w-full` class in the filters
    wrapper. No production code was changed.
- Environment/unrelated failures: The sandbox initially blocked Node from
  reading the system OpenSSL configuration. The focused test was rerun outside
  the sandbox and reached the intended failing assertion.

## G. Implementation instructions

1. Verify explicit user approval names
   `.agents/handoffs/automation-tabs-search-same-row.md`. If not, stop and
   report `AWAITING_APPROVAL`.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this file, and
   `.agents/skills/tdd-go/SKILL.md`. Do not redo repository-wide discovery.
3. Confirm baseline commit and inspect scoped working-tree state; rerun the Red
   command and compare its failure.
4. Implement §D in order; do not modify unrelated dirty work or generated
   assets.
5. Run §H validation and record actual results in §I and §J.

## H. Validation

- Targeted: focused toolbar test passes as part of a three-file run: 35/35
  tests passed across toolbar, automation route, and shared DataToolbar.
- Responsive: `automation-webhooks.responsive.test.tsx` passes 5/5.
- Build: `npm run build` in `web/apps/web` passes.
- Typecheck: `npm run typecheck` in `web/apps/web` fails on four unrelated
  existing errors in the channel-information dialog/test and Stats fixtures
  (`onCopyHistory`, `layout`, and two `total_rx_bytes` fields).
- Static: focused Prettier check passes. Whitespace checks on the two new
  untracked files emitted no diagnostics; Git returns 1 for `--no-index` because
  the compared files differ from `/dev/null`.
- Visual: no browser geometry check was available; SSR classes and responsive
  regression tests were checked.
- Done when: the focused and relevant regression tests pass, tabs precede the
  search in one desktop row, narrow wrapping remains usable, and §J records
  actual checks without claiming unavailable verification.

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

Approval received by handoff name on 2026-11-28. Updated only the shared
`DataToolbar` filters wrapper: when a search is present after filters, it uses
`w-fit shrink-0`; other toolbar orders and filter-only layouts keep `w-full`.
Focused toolbar, route, shared-toolbar and responsive tests pass (40 total),
and the production build and focused Prettier check pass. Typecheck remains
blocked by four existing unrelated errors in channel-information and Stats.
The automation route was already modified in the worktree and was left
untouched. No browser geometry check was available; handoff remains VERIFYING.
