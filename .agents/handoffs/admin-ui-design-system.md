---
task_id: admin-ui-design-system
title: Standardize the Telesync admin UI and design system
status: VERIFYING
created: 2026-11-27
updated: 2026-11-27
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-27)
---

# Standardize the Telesync admin UI and design system

## A. Metadata

This handoff records implementation of the approved admin-panel
architecture/design-system refactor. User approval was granted on 2026-11-27.
The working tree has extensive user-owned changes; those changes and dirty
embedded assets have been preserved.

## B. Requirements

### Problem

The panel already has a useful shared foundation, but common behaviors are
split between generic primitives, app-level components, and route-local
implementations. Pagination is duplicated, account selection has separate
single/multiple APIs, status and field styles drift, and some responsive,
permission, loading, and accessibility states are incomplete. The panel has not
yet been visually verified across the requested viewport range.

### Desired behavior

- Keep the existing React Router app, Base UI-backed `@workspace/ui`, feature
  folders, route loaders/actions, and API/authentication contracts.
- Standardize semantic tokens, typography, density, page headers, tables,
  pagination, search/filter layout, forms, navigation, and loading/empty/error
  and success states.
- Establish one `TelegramAccountSelector` API with a discriminated single /
  multiple selection contract, and reuse one account identity/status
  presentation without changing account eligibility or identity semantics.
- Use a typed `DataPagination` contract that distinguishes known-total from
  unknown-total APIs. Never invent totals, page counts, or unsupported
  navigation.
- Use shared UI Table primitives for standard data tables; keep message history
  and other genuinely different presentations semantic and feature-specific.
- Make RTL, mixed-direction content, keyboard behavior, accessible names,
  permissions, and responsive layouts part of shared component contracts.
- Add exactly one repository Skill at
  `.agents/skills/telesync-admin-ui/SKILL.md`, document the implemented paths and
  interfaces, and reference it from `AGENTS.md`.

### Acceptance criteria

- [x] Shared contracts and ownership boundaries are documented before parallel
      implementation.
- [x] Existing UI primitives are reused; no competing table engine or
      unnecessary dependency is added.
- [x] All standard tables use one shared table infrastructure and consistent
      row/cell density.
- [x] Applicable numbered-list pagination uses `DataPagination`; cursor/message
      history pagination remains correct and domain-specific.
- [x] Known-total and unknown-total pagination expose only supported operations,
      respect endpoint page-size limits, reset page state when filters change,
      and recover correctly after last-page deletion.
- [x] Search/filter toolbars preserve current URL/API semantics and distinguish
      empty collections from no-match results.
- [x] One canonical Telegram account selector supports single and multiple
      selection; account identity/status is reused in selectors, tables, and
      summaries.
- [x] Empty, loading, error, forbidden, disconnected, and success states remain
      distinct and use shared application patterns.
- [x] WordPress write controls require the existing manage permission; account
      load failures never masquerade as an empty channel inventory.
- [x] Page headers, actions, tables, filters, and forms follow shared responsive
      and typography conventions.
- [x] Navigation uses one permission-filtered configuration for desktop and
      mobile variants, with a documented resolution for the WordPress permission
      summary limitation below.
- [ ] RTL, mixed Persian/Latin values, directional icons, portaled controls,
      focus, keyboard operation, and semantic table scrolling are tested.
- [x] Every existing admin route is reviewed and applicable pages are migrated;
      route-specific workflows and backend authorization remain unchanged.
- [x] The permanent Skill describes actual components/interfaces and is
      required by `AGENTS.md`.
- [ ] Frontend tests, typecheck, build, responsive/browser checks (where
      available), and safe embedded-panel integration are recorded honestly.

### Out of scope

- Backend business logic, authentication, authorization policy, API routes or
  response contracts, database schemas, Telegram behavior, and automation
  behavior.
- Editing the stale repository-root `panel/` scaffold.
- Removing code/dependencies based only on apparent similarity or lack of an
  obvious source import.
- Rebuilding/pruning `internal/panel/files` without first reviewing the dirty
  generated assets and the effect of `web/scripts/build-panel.mjs`.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `web/apps/web/package.json` | React Router app scripts and runtime dependencies; Node `test` scripts use esbuild and `node:test`. |
| `web/apps/web/components.json` | shadcn configuration: `base-nova`, shared CSS, Lucide, RTL. |
| `web/packages/ui/package.json` | Shared Base UI-backed component package; `@base-ui/react` is declared here, not by the app. |
| `web/packages/ui/src/components/` | Existing Button, Input, Textarea, Field, Checkbox, Switch, Dialog, AlertDialog, Sheet, Sidebar, DropdownMenu, Combobox, Badge, Avatar, Card, Table, Skeleton, Empty, and other primitives. No app-level `DataTable`, `DataPagination`, Select wrapper, or Popover wrapper was found. |
| `web/packages/ui/src/styles/globals.css` | Shared semantic token, typography, font, radius, and light/dark theme source. |
| `web/apps/web/app/root.tsx` | Persian `lang`/RTL document root; mounts one toast and shared app-state provider. |
| `web/apps/web/app/lib/page.tsx`, `components/page-header.tsx` | Existing `PageShell`, `PageError`, `PageHeader`, and `Breadcrumbs`. `PageShell` is used by the dashboard, categories, admins, WordPress, automation, and accounts. |
| `web/apps/web/app/components/states.tsx`, `web/packages/ui/src/components/empty.tsx` | App `EmptyState`/`ErrorState`/`LoadingState` and composable UI Empty primitives. |
| `web/apps/web/app/components/search-input.tsx`, `multi-picker.tsx`, `confirm-dialog.tsx` | Existing app-level search, picker, and confirmation patterns. |
| `web/apps/web/app/components/accounts/account-combobox.tsx` | Existing single-account selector used by channels, channel creation, publishing, workflows, and webhooks. |
| `web/apps/web/app/components/accounts/account-multi-select.tsx` | Existing checkbox-list multi-account filter used in the channel workspace. |
| `web/apps/web/app/components/accounts/account-option.tsx`, `account-list.tsx`, `web/apps/web/app/lib/telegram-account.ts` | Shared option and account status/title helpers, plus table/detail presentation and status badge. |
| `web/apps/web/app/lib/api.ts`, `session.ts`, `app-state.ts`, `app-resources.ts` | API `PageMeta`, session/auth behavior, keyed shared resource state and resource loaders. Preserve route ownership and cache keys. |
| `web/apps/web/app/lib/nav.ts`, `routes/_panel/layout.tsx`, `components/bottom-nav.tsx` | One existing navigation configuration, permission filtering, desktop sidebar and mobile/tablet bottom navigation. |
| `web/apps/web/app/routes/_panel/{dashboard,stats,channels,channel-messages,categories,administrators,my-accounts,wordpress,automation,automation-runs,automation-deliveries,automation-workflow-form,automation-webhook-form}.tsx` | Existing admin page and workflow modules. Feature-specific behavior remains route-owned. |
| `web/apps/web/app/routes/_panel/{categories,administrators,automation-runs,automation-deliveries}.tsx` | Four duplicated `PageLink` pagination implementations. |
| `web/apps/web/app/routes/_panel/automation.tsx` | Additional route-local `AutomationPagination`. |
| `web/apps/web/scripts/test-panel.mjs`, `scripts/test-responsive.mjs`, `scripts/test-accounts.mjs` | Existing esbuild + Node test runners. A test-only entry for the new pagination contract was added to `test-panel.mjs`. |
| `web/scripts/build-panel.mjs`, `internal/panel/files/` | Build/mirror path for the embedded panel; the script prunes/mirrors generated assets. Those assets are already dirty user work. |
| `.agents/skills/` | Skill convention is `.agents/skills/<id>/SKILL.md` with YAML `name` and `description`; no existing admin UI Skill was found. The `shadcn-ui` directory has no `SKILL.md`. |

### Symbols and contracts

- `PageMeta` in `app/lib/api.ts` has optional `page`, `per_page`, `total`,
  `total_pages`, `has_more`, and `next_page`. Actual endpoints differ; several
  list endpoints use page 1 / 20 rows and cap `per_page` at 100.
- `DataPagination` does not exist. The Red tests define the initial component
  API as a `pagination` discriminated union:
  - `kind: "known-total"`: `page`, `pageSize`, optional `pageItemCount`,
    `total`, optional `allowedPageSizes`, `onPageChange`, optional
    `onPageSizeChange`.
  - `kind: "unknown-total"`: `page`, `pageSize`, optional `pageItemCount`,
    optional supported `previousPage`/`nextPage`, optional `allowedPageSizes`,
    `onPageChange`, optional `onPageSizeChange`.
  Keep or deliberately revise this API only with tests updated for a documented
  reason. Unknown-total pagination must not expose first/last or fabricated
  totals; a supplied `nextPage` is authoritative.
- `PageShell()` composes `PageHeader()` above its route-owned content.
- `EmptyState()` is widely consumed; compose it from UI `Empty` slots where
  appropriate rather than introducing another empty-state markup system.
- `AccountCombobox()` and `AccountMultiSelect()` currently expose separate
  single/multiple interactions. Both use `AccountOption()`; `telegram-account.ts`
  provides actual account titles, server labels, connection/status labels, and
  connected-state helpers. The new canonical selector must preserve opaque
  `account.id`, caller scoping, selection eligibility, and no-fallback behavior.
- `navItems`, `visibleNavItems()`, `primaryNavItems()`, `overflowNavItems()`,
  and `navItemActive()` in `lib/nav.ts` feed the sidebar and bottom navigation.
- `Table()` in `@workspace/ui` already wraps a semantic `<table>` in a
  `min-w-0 overflow-x-auto` container; standard tables should compose it.
- `AutomationPagination()` is route-local. Four other routes repeat `PageLink`
  behavior. Do not convert the message timeline's page-id/cursor behavior or
  WordPress's unpaginated collection into an unsupported numbered table pager.

### Dependencies and call paths

- Browser route → React Router loader/action → `requireSession()` / shared
  `apiRequest()` and app resource store → existing gateway API.
- Route data and URL query state own fetching, pagination, filters, and
  mutations; shared presentation components must not introduce duplicate API
  state or a second permission system.
- App root → UI primitives and providers → panel components and route outlet.
- Layout loader supplies `me`; `nav.ts` filters both sidebar and mobile
  destinations. Server authorization remains authoritative.
- `web/scripts/build-panel.mjs` builds `web/apps/web` and mirrors its assets into
  the embedded panel; it is not a safe generic cleanup command for this dirty
  tree.

### Graphify findings

- `graphify-out/graph.json` was inspected before source. Direct JSON statistics:
  12,408 nodes, 57,031 links, 32 community IDs. The required `graph_stats` tool
  is unavailable and `graphify stats` is unsupported; these counts were
  computed from the saved graph JSON.
- Targeted graph queries and `graphify explain` located:
  `AccountCombobox()` and its five feature consumers; `AccountMultiSelect()` and
  the channel list; shared `AccountOption()`; `PageShell()` and its page
  consumers; `EmptyState()` and its route consumers; and
  `AutomationPagination()`. Relevant graph labels include “Layout Navigation
  Menu” and “Web Page Shell Types”.
- The saved `GRAPH_REPORT.md` is dated 2026-11-09; the graph build-state file
  does not establish that the graph matches current `HEAD`. The worktree is
  heavily dirty and graph artifacts are themselves user-owned/untracked.
  Freshness and relationships against current `HEAD` therefore remain
  **unverified**; the graph was not refreshed to avoid overwriting those
  artifacts. Source/audit findings above were checked against current files.

### Constraints that apply

- Follow `.agents/workflows/implement-handoff.md` only after explicit user
  approval naming this handoff. Do not mark this handoff approved otherwise.
- Preserve existing routes, API behavior, form workflows, authorization,
  permission checks, account identity, filters, query strings, and existing
  user changes.
- Use semantic tokens and existing Base UI/shadcn wrappers before adding a
  primitive. No TanStack Table dependency is installed; evaluate the existing
  semantic Table before introducing a table engine.
- Use Flexbox/Grid and normal flow for app layouts; use logical CSS properties
  except for intentional, documented physical-side behavior such as the current
  RTL sticky action column.
- Treat reads/errors/forbidden/disconnected/empty as distinct. Never invent
  data, statuses, counts, permission grants, or selector options.
- The frontend suite uses Node's built-in test runner and esbuild. The current
  dirty-tree state previously recorded wider web test/typecheck failures; they
  are not proven clean-baseline failures and were not re-run in this preparation.
- Protect the dirty embedded panel assets. Do not run the mirror/prune build
  without reviewing exactly which generated files it will replace/remove.

### Unknowns / risks

- **WordPress navigation permission summary:** `Me.access` has no WordPress
  boolean. `Me.permissions.global` exists, but the API may also allow
  per-site `view: allow`; `/auth/me` does not expose those grants. The current
  nav therefore always shows WordPress, and the page uses a forbidden state.
  Do not hide the item based only on absent global access if that would hide a
  legitimate per-site grant. Resolve whether an existing safe collection
  preflight can produce an access boolean without fetching excessive data, or
  document the remaining API limitation; do not add a competing permission
  model or silently change the API contract.
- The OpenAPI spec under-documents several existing list filters and generic
  metadata omits `total_pages`; no API contract changes are in scope. Preserve
  the actual route behavior and document any UI limitation.
- Some lists are capped when fetched for selectors/display (for example, up to
  500 categories in one helper path and 100 categories in WordPress). Do not
  imply completeness; decide whether the existing workflow needs explicit
  truncation or additional supported paging.
- `@workspace/ui` has no Select or Popover wrapper. The app has a direct
  `@base-ui/react/popover` import although Base UI is declared by the UI
  workspace. Inspect the installed Base UI primitive before adding a wrapper;
  do not introduce a second package-level primitive implementation.
- `.dark` token definitions exist but no app-level dark-mode activation was
  found. Keep existing theme tokens correct; do not add a theme toggle without
  a requirement.
- Responsive and accessibility findings from static inspection—including
  short WordPress dialog overflow, 320px message width, focus contrast,
  scroll-region keyboard access, and portaled/keyboard behavior—need actual
  browser/assistive-technology verification where available.
- Current working tree contains extensive modified and untracked backend,
  frontend, documentation, generated panel, Graphify, memory, and handoff
  files. Do not reset, clean, overwrite, or regenerate them.

## D. Implementation plan

1. **Preflight and ownership** — verify explicit approval of this exact
   handoff; re-read `AGENTS.md`, the implement workflow, this handoff, and
   `tdd-go`; inspect `git status` and the already-dirty target files. Keep shared
   files single-owner and page migration files partitioned by feature.
2. **Design-system foundation** — test first; normalize only justified semantic
   tokens/variants in `web/packages/ui/src/styles/globals.css` and existing
   primitives. Keep Vazirmatn for Persian, Outfit for the configured sans
   family, and existing semantic light/dark tokens. Standardize compact,
   readable typography and control/table density; route status styling through
   shared semantic variants. Do not add arbitrary colors or a theme toggle.
3. **`DataPagination`** — implement the tested contract in
   `web/apps/web/app/components/data-pagination.tsx`, composing existing Button
   and the appropriate existing/newly justified UI select primitive. Known
   totals may show calculated range, total pages, and first/last controls.
   Unknown totals show no fabricated totals and only supplied adjacent-page
   operations. Page-size options are endpoint-specific. Keep page/filter URL
   policy in route loaders/actions; reset/normalize page on filter/size changes,
   handle final-page deletion, stale results, and empty-vs-stale-page states in
   route tests.
4. **Tables and toolbars** — create an app-level typed `DataTable` over
   `@workspace/ui` semantic Table and a shared filter/search composition using
   existing `SearchInput`, Input, Field, and Combobox primitives. Add only
   capabilities exercised by current routes; preserve server-side sorting,
   pagination, selection, and query semantics. Do not add TanStack Table unless
   evidence shows the existing composition is insufficient.
5. **Telegram domain presentation** — test first; provide exactly one
   `TelegramAccountSelector` with a discriminated single/multiple selection
   contract. Reuse a `TelegramAccountIdentity` and one connection-status mapping
   based on `telegram-account.ts`. Internally retain mode-specific behavior
   where necessary (the channel account filter is a checkbox-list interaction,
   not automatically a chip combobox). Migrate `AccountCombobox` and
   `AccountMultiSelect` consumers without changing opaque IDs, connected
   restrictions, or stale/disconnected handling.
6. **Shared states and confirmations** — compose app `EmptyState` from UI
   `Empty` primitives; preserve compact/standard layouts. Standardize loading,
   refresh, error, forbidden, empty, and success behavior. Use AlertDialog for
   destructive actions where appropriate. Keep account confirmation open or
   recoverable after failure; restore a visible confirmed message-delete
   success cue; do not show creation actions without permission.
7. **Navigation and permissions** — extend the existing `navItems` source with
   stable ID, group/order, access predicate, active-match and placement
   metadata; all renderers consume one authorized model. Add group labels where
   appropriate, keep mobile bottom navigation prioritized, safe-area aware, and
   gap-free. Resolve the WordPress per-site-access limitation in §C before
   claiming permission-correct hiding. Keep route/server authorization intact.
8. **Page and form migrations** — migrate each applicable route in isolated
   ownership groups: dashboard/stats; Telegram accounts/channels; categories
   and WordPress; administrators; automation overview/forms/histories. Reuse
   shared components and preserve existing form validation, API payloads,
   URL state, eligibility, loading/error behavior, and actions. Keep the
   message timeline, publish workspace, and unpaginated WordPress collection
   feature-specific where their workflows genuinely differ.
9. **Permanent Skill** — after component APIs are real, create
   `.agents/skills/telesync-admin-ui/SKILL.md` (and concise references if useful)
   with actual paths/interfaces/examples. Update `AGENTS.md` to require loading
   it for admin UI work and explicitly prohibit page-local recreations of
   canonical components. Do not create duplicate Skills under the existing
   empty `shadcn-ui` directory.
10. **Integration/QA** — add behavior tests before each production change;
    migrate every applicable consumer; search for competing implementations.
    Run frontend test suites, UI/app typechecks and builds, `git diff --check`,
    and responsive/browser/keyboard checks at 320, 375, 430, 768, 1024, 1280,
    1440, and 1920px where browser tooling is available. Review embedded asset
    effects before using the mirror/prune build. Independent QA reviewers must
    not review only their own implementation work.

### Must not change

- Gateway routes/business logic, API contracts/OpenAPI, authn/authz rules,
  database schema, Telegram/WordPress calls, automation execution, or route
  compatibility.
- The app's existing URL/query semantics, channel-message cursor behavior,
  opaque Telegram account IDs, or no-fallback behavior.
- Any unrelated dirty user changes, existing generated panel assets, or
  Graphify output.
- The root `panel/` scaffold.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `web/apps/web/app/components/data-pagination.test.tsx` | `known-total pagination shows honest range and page count` | Known total/range, page count, and first/last controls. | RED: expected `DataPagination` module is absent. | Focused esbuild command in §F |
| Same | `unknown-total pagination exposes only supported adjacent pages` | Current range, no fabricated total/page count, no first/last controls. | RED: expected `DataPagination` module is absent. | Same |
| Same | `an empty known-total collection does not render pagination` | Empty known-total collections have no pager. | RED: expected `DataPagination` module is absent. | Same |
| Same | `known-total navigation disables controls at collection boundaries` | Disabled first/previous and next/last at boundaries. | RED: expected `DataPagination` module is absent. | Same |
| `web/apps/web/scripts/test-panel.mjs` | Existing panel suite entry | Adds the new component test to the app's existing esbuild/Node runner. | Pre-existing user edits preserved; one test path added. | `cd web/apps/web && node scripts/test-panel.mjs` (expected to remain Red until implementation) |
| `web/apps/web/app/components/accounts/accounts.test.tsx` | Existing account identity/selector cases | Extend for canonical selector modes, missing values, status, labels, and keyboard/accessibility contracts. | Not run in this preparation. | `cd web/apps/web && node scripts/test-accounts.mjs` |
| `web/apps/web/app/lib/automation-nav.test.ts` | Existing navigation/access cases | Extend for grouped canonical navigation, unresolved access, and every placement. | Not run in this preparation. | Existing panel test runner |
| Existing route responsive, filter, form, and pagination suites under `app/routes/_panel/` and `app/components/` | Existing behavior regression | Preserve route-specific query, filter, mutation, and responsive behavior while migrating. | Not run in this preparation; see current `STATE.md` for prior dirty-tree failures. | Relevant existing app scripts |

During implementation, add focused tests before each shared component/page
migration for DataTable empty/loading/error and long-cell cases; account
single/multiple/keyboard/error/large-selection cases; permission-filtered
navigation; form server/network errors and duplicate submissions; filter-driven
page reset; final-page deletion; and unknown-total next/previous targets.

## F. Red-phase evidence

- Command:
  `cd web/apps/web && ../../node_modules/.bin/esbuild app/components/data-pagination.test.tsx --bundle --platform=node --format=cjs --outfile=/dev/null --jsx=automatic --target=node20 --alias:@=/Volumes/NVME/Projects/Mirza/telesync/web/apps/web/app --alias:@workspace/ui=/Volumes/NVME/Projects/Mirza/telesync/web/packages/ui/src --log-level=warning`
- Exit code: `1`.
- Failure excerpt:
  ```
  Could not resolve ".../web/apps/web/app/components/data-pagination"
  (originally "@/components/data-pagination")
  ```
- Why this is a genuine Red: the tests import the planned public component and
  assert user-visible behavior for known totals, unknown totals, empty data, and
  disabled boundaries. No production module currently exports
  `DataPagination`. The exact initial prop contract is recorded in §C; the
  workflow permits a missing-API compile failure when the required contract is
  explicit.
- The new test file and test-runner entry are test-only. No production source,
  API, dependency, or embedded asset was changed.
- `prettier --check` for the new test and existing runner passed. The focused
  esbuild Red was re-run after the final test edit and fails only on the absent
  component. No full web test/typecheck/build or browser run is claimed.
- Environment/unrelated failures: broader dirty-tree failures are recorded in
  `.agents/memory/STATE.md` from earlier runs, but were not reproduced here.

## G. Implementation instructions

1. Verify explicit user approval naming
   `.agents/handoffs/admin-ui-design-system.md`; otherwise stop and leave this
   handoff `AWAITING_APPROVAL`.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this handoff, and
   `.agents/skills/tdd-go/SKILL.md`. Re-check the extensive current working tree;
   do not overwrite dirty files or generated assets.
3. Re-run the §F Red against unchanged production code and compare the failure.
   If the component now exists, inspect its behavior and update this handoff
   honestly; do not manufacture a Red or weaken assertions.
4. Execute §D in order with tests first for each behavior. Keep generic UI
   primitives business-logic-free, route state in route owners, and domain
   behavior in feature components.
5. Maintain explicit file ownership when using implementation agents; shared
   styles, exports, navigation config, root layout, and dependency manifests
   each have one owner at a time. Do not let page migrations redesign shared
   APIs.
6. Record actual validation and unresolved decisions in §I/§J and update
   `.agents/memory/STATE.md` and append `.agents/memory/LOG.md`.

## H. Validation

- Focused Red: command in §F.
- Frontend regression: `cd web && npm test --workspace web`.
- Typecheck/build: `cd web/apps/web && npm run typecheck && npm run build`;
  `cd web/packages/ui && npm run typecheck`.
- Formatting/diff: focused Prettier checks and `git diff --check`.
- Browser verification: every accessible route at representative viewports from
  320px through 1920px; exercise dialogs, mobile navigation, tables, mixed
  direction content, and keyboard-only flows. Capture screenshots if browser
  tooling is available. Static markup tests alone do not establish geometry or
  WCAG contrast.
- Embedded panel: inspect the exact mirror/prune diff first; ensure the embedded
  bundle corresponds to the tested source without deleting user-owned assets.
- API contract tests are not expected because API routes/contracts are out of
  scope. Do not “fix” existing API/OpenAPI mismatches as part of this UI task.

## I. Progress

- [x] Discovery completed
- [x] Plan written
- [x] Tests written (§E)
- [x] Red verified (§F)
- [x] Approved by user
- [x] Implementation started
- [x] Targeted tests passed
- [ ] Regression tests passed (six tests from the separate, unapproved
      automation-server-picker handoff remain intentionally red)
- [ ] Validation complete → status `DONE`

## J. Final notes

### Implemented

- Added the reusable known/unknown-total `DataPagination` and page-correction
  helper; migrated categories, administrators, automation overview, run history,
  and delivery history while retaining URL/filter state and endpoint limits.
- Added the discriminated `TelegramAccountSelector` and shared safe account
  identity/status presentation; migrated the existing single- and
  multiple-account consumers without changing caller-owned eligibility.
- Kept standard data tables on the shared semantic UI Table. Its horizontal
  scroller is now a named, keyboard-focusable region with a visible focus ring.
- Applied the reviewed RTL, mixed-direction, navigation, page/state, and
  WordPress permission contracts. WordPress write controls require
  `wordpress.create`. `/auth/me` still omits per-site WordPress view grants, so
  the WordPress nav entry remains visible rather than hiding legitimate access.
- Added `.agents/skills/telesync-admin-ui/SKILL.md` and referenced it from
  `AGENTS.md`.
- The stale-final-page route regression and the table-scroll accessibility
  regression pass. No API/backend behavior or dependency was added.

### Validation (2026-11-27)

- Pass: panel suite **221/221**, account suite **142/142**, responsive suite
  **60/60**, automation overview route suite **30/30**, `@workspace/ui`
  typecheck, production web build, scoped Prettier checks, and `git diff --check`.
- Not green: full automation suite **207/213**; the six failing cases are the
  test-only Red phase of `.agents/handoffs/remove-automation-telegram-server-picker.md`,
  which remains `AWAITING_APPROVAL`. They assert removal of the separate server
  picker; that behavior was not implemented under this handoff. Consequently
  `npm test --workspace web` stops in that suite.
- Not green: app typecheck reports two `WorkflowDraft.sourceChannels` excess
  property errors in `workflow-form.test.tsx:278,297`, from those same
  unapproved test changes. Do not silently change that separate handoff here.
- Not verified: browser geometry/keyboard behavior across 320–1920px or
  assistive-technology behavior. Static tests are not a substitute.
- Embedded-panel synchronization was deliberately skipped. The mirror/prune
  script can replace or remove the already-dirty `internal/panel/files` assets;
  they were not reviewed as safe to overwrite.
- The saved Graphify graph was not refreshed. `graph_stats` is unavailable and
  `graphify stats` is unsupported; the saved graph reports 12,408 nodes and
  57,031 links, but is dated 2026-11-09 and freshness against current HEAD is
  unverified. No graph artifacts were changed.
- No commit, deployment, authenticated browser session, live daemon, or live
  Telegram/WordPress operation was performed. Existing user-owned changes remain
  preserved.

The handoff remains `VERIFYING` until browser/accessibility and safe embedded
integration are reviewed, and the separate automation test/typecheck blockers
are resolved or explicitly accepted. No implementation or independent QA
subagents were used for this implementation pass.
