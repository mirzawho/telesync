---
task_id: standardize-data-pagination
title: Standardize admin pagination on DataPagination and shadcn primitives
status: VERIFYING
created: 2026-11-27
updated: 2026-11-27
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-27)
---

# Standardize admin pagination on DataPagination and shadcn primitives

## A. Metadata

Status: `IMPLEMENTING`; approval explicitly granted by user on 2026-11-27.

## B. Requirements

### Problem

`DataPagination` exists and is already used on the numbered server-paged
administrators, categories, automation overview, runs, and deliveries lists.
However it currently renders its own navigation markup and native `<select>`,
not the official shadcn/ui Pagination and Select primitives. Its API supports
page-size choices, but the routes do not pass a page-size parameter/callback,
so users cannot change `per_page`. Other full-inventory and cursor-based
interfaces (Channel Explorer, WordPress site list, message history) are not
numbered server-paged lists and should not be converted to numbered pagination.

### Desired behavior

- Keep one controlled `DataPagination` in `web/apps/web/app/components/`.
- Build its navigation from the official shadcn/ui Base UI Pagination
  composition, and its page-size control from the shadcn Select primitive;
  do not add another pagination dependency or hand-build replacement
  primitives.
- Offer route-provided page sizes within the endpoint limit (gateway
  `rpc.MaxPerPage` is 100); selecting one updates URL/API `per_page` and resets
  to page 1 while preserving unrelated query state.
- Search/filter changes and page-size changes start at page 1. Existing API
  contracts, result counts, stale-page correction, and unknown-total capability
  constraints remain truthful.
- Use first/last controls only for random-access known-total lists; unknown
  totals expose only supplied adjacent pages. Empty collections hide the pager.
- Migrate all numbered server-paged views; retain domain-specific cursor or
  full-inventory navigation where numbered paging is not supported/used.
- Keep Persian RTL, responsive compact layout, accessible names/tooltips, and
  consistent design tokens. Update the admin UI skill to mandate this shared
  component.

### Acceptance criteria

- [x] Official shadcn Pagination and Select compositions are the only shared
  pagination primitives; no native page-size select or competing pager remains.
- [x] The five current numbered list routes accept and preserve a bounded
  `per_page`, reset page after size/search/filter changes, and honor API metadata.
- [x] Known/unknown total, empty data, disabled controls, RTL, mobile and
  accessible labels/tooltips are covered by tests.
- [x] Admin UI skill requires `DataPagination` and describes endpoint-owned
  page-size limits.
- [ ] Focused panel tests, app/UI typechecks, production build, formatting and
  `git diff --check` pass; no generated embedded assets are overwritten without
  safe synchronization.

### Out of scope

- Backend/API contract changes, new pagination libraries, cursor/message-history
  conversion, WordPress site-list pagination, or changing collection semantics.
- Rebuilding/pruning embedded panel assets while the existing dirty generated
  assets remain user-owned and unsynchronized.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `web/apps/web/app/components/data-pagination.tsx` | Existing controlled shared pager; currently native select and hand-authored navigation. |
| `web/apps/web/app/components/data-pagination.test.tsx` | Existing SSR behavior tests; one new test added in preparation. |
| `web/apps/web/app/routes/_panel/{administrators,categories,automation,automation-runs,automation-deliveries}.tsx` | All current numbered server-paged views; currently fixed `PAGE_SIZE = 20`. |
| `web/apps/web/app/lib/pagination.ts` | URL-preserving stale-page correction when totals are known. |
| `web/packages/ui/src/components/` | Shared shadcn-style Base UI primitives; no Pagination or Select component currently exists. |
| `.agents/skills/telesync-admin-ui/SKILL.md` | Requires `DataPagination` for numbered lists, but needs an explicit future-mandate for shadcn primitives and route page-size wiring. |
| `internal/rpc/rpc.go`, `internal/gateway/{gateway,categories,automation}.go` | `rpc.MaxPerPage` is 100; list endpoint page-size validation. |

### Symbols and contracts

- `DataPagination({ pagination })` — controlled discriminated known/unknown
  total state, callbacks for page/page-size changes, optional allowed sizes.
- `pageCorrectionHref(url, page, pageSize, total, totalPages)` — preserves
  filters while correcting an out-of-range URL page when metadata permits.
- API list metadata supplies `total`, `total_pages`, `has_more`, `page`, and
  `per_page`; do not derive missing total data for presentation.
- `rpc.MaxPerPage == 100`; route-provided choices must not exceed that limit.

### Dependencies and call paths

- Route loader parses URL state → requests the relevant list with `page` and
  currently fixed `per_page=20` → returns server metadata → route renders
  `DataPagination` → callbacks navigate URL.
- The pagination component imports shared Button only; page size currently
  renders a native `<select>`. The shared UI package has Base UI dependencies
  and shadcn Base UI-style Button/Combobox, but no Select/Pagination files.

### Graphify findings

- Called graph stats first: the saved JSON reports 12,408 nodes and zero
  `edges`; focused Graphify queries returned noisy locator results. The saved
  graph is not trusted as a relationship map and freshness against HEAD is
  unverified (also recorded in `STATE.md`).
- Graph locator pointed at `DataPagination`, the five routes, pagination tests,
  and `rpc.MaxPerPage`; these facts were verified in source. Graph generated
  additional untracked cache/reflection artifacts; preserve them.

### Constraints that apply

- Follow `.agents/workflows/implement-handoff.md` only after explicit approval
  naming this handoff. Preparation did not edit production code.
- Preserve route loader/action architecture and URL state. Search/filter
  navigation must preserve unrelated parameters and reset only `page`.
- Keep cursor/message history domain-specific; current Channels filters the
  already-loaded inventory, while WordPress list fetches an inventory and
  renders no numbered list pager.
- Preserve user-owned changes. The worktree is heavily modified, with the
  existing component/tests, several routes, Graphify output, and embedded
  assets already untracked or dirty. Do not run embed mirror/prune casually.

### Unknowns / risks

- Confirm exact page-size choices at implementation time; proposal is
  `[10, 20, 50, 100]`, all within the current API maximum. Endpoint contracts
  should be checked individually before wiring choices.
- Confirm the precise official Base UI Pagination and Select primitive
  implementations against current shadcn docs/source; no such shared UI
  primitives currently exist.
- The requested API behavior for a page size persisted in `per_page` needs
  careful URL navigation and tests for query/filter resets on each route.
- Browser/assistive-technology visual verification and embedded asset
  synchronization remain unverified.

## D. Implementation plan

1. **`web/packages/ui/src/components/pagination.tsx` and `select.tsx`** — add
   the official shadcn Base UI compositions, adapted to existing aliases,
   design tokens, RTL and shared button conventions; no external pager library.
2. **`web/packages/ui/src/components/*pagination*.test.tsx` and Select tests**
   — verify the composition, semantics, labels, disabled behavior, and RTL
   class/layout assumptions.
3. **`web/apps/web/app/components/data-pagination.tsx` and tests** — compose
   those primitives; retain controlled known/unknown total contracts; guard
   available sizes; expose first/last only when supported; ensure empty/pending
   states and accessible icon controls/tooltips.
4. **`web/apps/web/app/routes/_panel/{administrators,categories,automation,automation-runs,automation-deliveries}.tsx`**
   — parse bounded `per_page` and page from URL, pass endpoint-safe allowed
   sizes, update the URL through controlled callbacks, reset page on size or
   search/filter changes, and use actual metadata for page correction/counts.
   Preserve other query state, including automation tab/filter state.
5. **Route/component tests and test runners** — cover size changes, query
   preservation, resets, page boundaries, unknown totals, empty results, and
   maximum size per applicable API.
6. **`.agents/skills/telesync-admin-ui/SKILL.md`** — require `DataPagination`
   for all future numbered lists and document the official primitives,
   per-route API limits, unknown-total controls, query reset, and exclusions.
7. Verify shared UI typecheck, focused and full relevant frontend tests,
   frontend typecheck/build, scoped formatting, diff check, and repository-wide
   absence of competing numbered pager markup. Inspect embed effects but do not
   mirror/prune dirty generated assets without authorization.

### Must not change

- Backend API contracts, permissions, pagination semantics of existing APIs,
  message-history cursors, or unrelated dirty work.
- Do not add another pagination library or invent totals/page counts.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `web/apps/web/app/components/data-pagination.test.tsx` | `pagination uses the shared shadcn pagination and Select primitives` | Pin shared official Pagination/Select composition and reject native `<select>`. | FAIL (expected red) | `node scripts/test-panel.mjs` from `web/apps/web` |
| Existing same file | known/unknown total, empty, boundaries, pending controls | Preserve current user-visible behavior during refactor. | PASS | Same command |

## F. Red-phase evidence

- Command: `node scripts/test-panel.mjs` (working directory
  `web/apps/web`)
- Exit code: `1`
- Result: 222 tests; 221 passed, 1 failed.
- Failure excerpt:
  ```
  ✖ pagination uses the shared shadcn pagination and Select primitives
  AssertionError: The input did not match /data-slot="pagination"/
  ```
- Why this is a genuine Red:
  - The added SSR test asserts the requested shared pagination composition;
    unchanged `DataPagination` renders `data-slot="data-pagination"` with a
    native `<select>` and does not render the shadcn Pagination/Select slots.
- Environment/unrelated failures: none observed in this run.

## G. Implementation instructions

Implementation is authorized by the user's explicit approval of
`.agents/handoffs/standardize-data-pagination.md`. The working tree is
extensively dirty; preserve all existing edits and generated assets. Re-run the
Red command before implementation.

## H. Validation

- Targeted: `node scripts/test-panel.mjs`; focused tests for administrators and
  automation, including routes.
- Regression: `npm test --workspace web` and `npm run typecheck`, `npm run build`
  in `web/apps/web`; `npm run typecheck` in `web/packages/ui`.
- Static: scoped Prettier and `git diff --check`; grep audit for remaining
  competing pagination implementations.
- Done when all §B acceptance criteria are verified. Inspect generated embed
  script effects and current dirt before deciding whether synchronization is
  safe.

## I. Progress

- [x] Discovery completed
- [x] Plan written
- [x] Tests written (§E)
- [x] Red verified (§F)
- [x] Approved by user
- [x] Implementation started
- [x] Targeted pagination/panel tests passed
- [ ] All regression checks passed
- [ ] Validation complete → status `DONE`

## J. Final notes

Implementation added shared Base UI Pagination/Select primitives and composed
them in `DataPagination`; all five numbered lists now parse and persist bounded
`per_page` state with page reset and URL preservation. The frontend pagination
suite passes 226/226 and administrator tests pass 30/30. UI typecheck, frontend
production build, scoped Prettier and `git diff --check` pass. The automation
suite passes 208/214; its six failures belong to the separately
awaiting-approval automation-server-picker handoff. App typecheck is blocked by
two existing `WorkflowDraft.sourceChannels` errors in `workflow-form.test.tsx`.
Browser/assistive-technology geometry and
embedded-asset synchronization remain unverified. The embedded mirror/prune
script was not run because generated panel assets are already dirty user work.
