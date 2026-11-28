---
task_id: admin-panel-shared-state
title: Centralized admin-panel shared data state
status: DONE
created: 2026-11-26
updated: 2026-11-26
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-26)
---

# Centralized admin-panel shared data state

## A. Metadata

Prepared and implemented after the user explicitly approved
`.agents/handoffs/admin-panel-shared-state.md`.

## B. Requirements

### Problem

The app has no shared backend-resource cache/store or query library. Route
loaders independently request shared resources on page loads and revalidation.
`requireSession()` calls `/auth/me`, but the current working-tree version already
deduplicates it by token and generation; it is not a route-navigation request
in that version. This task is therefore the broader shared-data architecture,
not a duplicate `/me` suppression patch.

### Desired behavior

- Keep one authenticated `me` snapshot per current token/session generation;
  route transitions and concurrent consumers reuse it.
- Lazy-load shared resources on first need and cache them with centralized
  freshness policy, keyed by resource plus endpoint parameters/query.
- Deduplicate simultaneous requests per cache key.
- Expose `ensure`, forced `refresh`, targeted `invalidate`, read/subscribe and
  authenticated-state reset behavior; failed refreshes retain last good data.
- Keep page/query-specific pagination distinct; do not pretend one page is the
  whole dataset. Keep channels separated by account/server and list query.
- Synchronize create/update/delete and other mutations with targeted cache
  updates/invalidation.
- Clear protected cached data on logout or active-session 401; ignore late
  responses from an earlier session.
- Do not persist protected data or add a large state-management dependency.

### Acceptance criteria

- [ ] `me`, accounts, Telegram server list, channels, managed/local channels,
      WordPress sites, admins, categories, and other safely shareable existing
      resources have centralized ownership or an explicit documented
      page-specific reason not to share.
- [ ] Navigating among panel routes does not request `/auth/me` again while the
      same valid session remains active.
- [ ] Resource cache supports ensure/refresh/invalidate, per-key deduplication,
      configurable TTL, stale-data retention on refresh errors, and reset.
- [ ] Parameterized resources use stable distinct keys; paginated/query results
      do not collide or claim completeness incorrectly.
- [ ] Relevant successful mutations update or invalidate cache entries; failed
      mutations do not corrupt cached state.
- [ ] Logout/401 clears protected state; old in-flight responses cannot hydrate
      the next or logged-out session.
- [ ] Current route UX, authorization checks, request envelopes, and API
      contracts remain unchanged; no backend route change or sensitive
      persistence is introduced.
- [ ] Frontend tests and typecheck pass; panel bundle is rebuilt only if needed
      by the repository's normal build workflow.

### Out of scope

- Backend/API contract or permission changes.
- Persisting admin/resource payloads in browser storage.
- Aggressive polling or eager loading every resource at login.
- Replacing route-specific forms, filters, modal state, or message/history
  behavior with global state.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `web/apps/web/app/root.tsx` | Top React Router app root; currently mounts only `ToastProvider` and `Outlet`. |
| `web/apps/web/app/routes.ts` | React Router 8 route tree; `_panel/layout.tsx` wraps all protected routes. |
| `web/apps/web/app/lib/api.ts` | Shared `apiRequest`, envelope parsing, `ApiError`, and centralized 401 callback. |
| `web/apps/web/app/lib/session.ts` | Token storage, `Me`/`PanelSession`, `requireSession`, and token+generation dedupe for `/auth/me`. |
| `web/apps/web/app/routes/_panel/layout.tsx` | Calls `requireSession` in layout loader and passes `me` to sidebar/bottom-nav permission filtering. |
| `web/apps/web/app/routes/_panel/channels.tsx` | Independently loads servers, current user's accounts, local channels, categories, and category membership lists; channel operations are account scoped. |
| `web/apps/web/app/routes/_panel/my-accounts.tsx` | Loads user accounts and Telegram servers; lifecycle mutations redirect/reload. |
| `web/apps/web/app/routes/_panel/wordpress.tsx` | Loads query-filtered site list and categories; creates/edits/deletes sites via route action. |
| `web/apps/web/app/routes/_panel/administrators.tsx` | Loads paginated/search-filtered users; admin mutations use actions. Self profile/password changes already invalidate `me`. |
| `web/apps/web/app/routes/_panel/categories.tsx` | Loads paginated/search-filtered categories; mutations redirect/reload. |
| `web/apps/web/app/routes/_panel/automation-workflow-form.tsx` | Concurrently loads workflows, server list and WordPress sites for form choices. |
| `web/apps/web/scripts/test-panel.mjs` | esbuild + Node test runner for panel suites; no Vitest/Jest dependency. |
| `web/apps/web/package.json` | React 19, React Router 8, TypeScript 6; no Redux/Zustand/TanStack Query/SWR dependency. |

### Symbols and contracts

- `apiRequest<T>(method, path, options)` returns `{data, meta}` and raises
  `ApiError`; API responses use the existing envelope.
- `setAuthLostHandler()` lets `api.ts` report 401 centrally without importing
  session state. Current `session.ts` handler clears only the matching token.
- `setToken()` invalidates the module-level current-user request cache.
- `requireSession(request)` returns `{token, me}`, deduplicating current-user
  fetches by token and generation and preventing stale session results from
  winning. Profile/password changes call `invalidateCurrentUser(token)`.
- Route data is loaded through React Router client loaders/actions. React Context
  alone is not usable from those loaders; a keyed external store/cache with
  focused React selectors/hooks (for example `useSyncExternalStore`) is the
  candidate shape, mounted/connected at app root.
- `channels.tsx` query data is not a single collection: selected account IDs,
  filtering/search and local pagination affect results; server/account identity
  must be part of cache key.
- Admins and categories use page/search parameters. WordPress uses `q` and
  category IDs. These query results require distinct keys or deliberately
  page-specific ownership.

### Dependencies and call paths

- Panel route → clientLoader → `requireSession()` → current-user cache →
  `GET /auth/me`.
- Panel layout loader → same `requireSession()` result → sidebar and bottom-nav
  permission rendering; they do not independently fetch `/me`.
- Each domain route loader → `apiRequest()` directly for its shared list(s).
- Route action → API mutation → redirect/revalidation → loader fetches the
  collection again. Existing mutation synchronization is mostly route
  revalidation, not shared-cache update.
- API `401` → `authLostHandler(token)` → matching current token removed.

### Graphify findings

- Graphify query identified the frontend as React Router and pointed to
  `web/apps/web/app/lib/session.ts`, `api.ts`, route loaders and
  `root.tsx`; source reads verified these facts.
- Required `graph_stats` tool is not available in this environment. Graphify
  CLI `stats` is also unsupported. Read-only inspection found
  `graphify-out/graph.json` has 11,333 nodes and 0 edges, so it is stale or
  incomplete for relationship analysis; conclusions above are source-verified,
  not inferred from graph edges.

### Constraints that apply

- Follow `.agents/workflows/implement-handoff.md` only after explicit approval
  naming this handoff. This preparation must not edit production code.
- Preserve the session's distinction between a genuine 401 and network/server
  errors; do not log out on outages.
- Keep permissions from the cached `me`; use existing permission helpers and
  do not use `/auth/me` as general resource synchronization.
- Keep account/server isolation and existing pagination/query semantics.
- No new large dependency; no sensitive resource persistence.
- `STATE.md` and `LOG.md` already have uncommitted edits. Append/update only
  without reverting or replacing unrelated content.

### Unknowns / risks

- The working tree has extensive unrelated dirty changes, including `session.ts`,
  `api.ts`, multiple frontend loaders/tests, embedded assets, docs and backend
  files. Do not rebase/reset or overwrite them. The preparation test runner was
  modified additively only.
- The latest `/me` cache implementation is present as uncommitted working-tree
  content, not in baseline HEAD. Its broader session lifecycle should be
  reconciled with the store rather than replaced.
- Confirm whether the state cache can safely be a module singleton for the
  browser-only SPA while avoiding server-render request sharing. Avoid using it
  for server loaders.
- Existing pages use loader data/revalidation for forms and navigation. A store
  migration must retain pending/error states and not break route hydration or
  mutation redirects.
- Category/channel cross-list membership (`/local/categories/{id}/channels`)
  has a potentially large fan-out. Decide whether to cache on demand or leave it
  page-specific; do not eagerly fetch all categories' memberships at app boot.
- Telegram server list may be permission-sensitive and independent of account
  list; use current API semantics and avoid assuming equivalence.
- Current route tests exercise repeated `/me` route loading, but browser network
  initiator behavior has not been manually verified in this preparation.
- Existing frontend suite status is unknown at this baseline; only the
  preparation's expected Red command was run.

## D. Implementation plan

1. `web/apps/web/app/lib/app-state.ts` — introduce a typed keyed resource store
   with `createResourceStore<T>(loader, ttlMs, now?)`; expose `ensure(key)`,
   `refresh(key)`, `invalidate(key)`, `get(key)`, `subscribe(key, listener)`,
   and `reset()`. Snapshot contract: `{data, loading, loaded, error, loadedAt,
   stale}`. Deduplicate per key, preserve prior data/error semantics, and use a
   generation so `reset()` makes late completions inert.
2. `web/apps/web/app/lib/app-state.test.ts` — make the Red tests in §E compile
   and pass; extend coverage for expiry, targeted invalidation, notification,
   reset and stale response safety.
3. `web/apps/web/app/lib/session.ts` and `app-state.ts` — bind authenticated
   store reset to token replacement/logout/active 401 without treating network
   errors as logout. Keep `/auth/me` as one authoritative current-user snapshot;
   do not periodically expire it. Ensure an explicit invalidation causes only
   the intended `/auth/me` refetch.
4. `web/apps/web/app/root.tsx` and focused hooks under `app/hooks/` or `app/lib/`
   — mount the app-state bridge at the persistent root and add small
   `useSyncExternalStore` selectors/hooks for auth and domain resources. Keep
   auth/resource subscriptions separated to limit rerenders. Ensure no global
   store leaks across server requests.
5. `app/lib/app-resources.ts` (or equivalent) — define centralized TTLs and
   resource loaders using existing `apiRequest`/envelopes. Use stable keys that
   include the session generation, account/server key, pagination and filters
   when relevant. Load only on first need.
6. Panel resource loaders/hooks — migrate in measured groups: server list and
   accounts; account-keyed channels/local managed channels; WordPress sites;
   admins; categories; then automation lists/options that demonstrably share
   those resources. Preserve route-specific query pagination and error handling.
7. Route actions/mutation helpers — on successful create/update/delete,
   update returned entity or remove it; invalidate only dependent caches after
   complicated side effects. Update current user's profile/permissions cache
   only when the signed-in user's own data changes. Never use `/auth/me` to
   synchronize unrelated resources.
8. Add/extend tests for resource endpoint request counts, channel key isolation,
   session reset/401 races, mutation synchronization and preserved pagination.
   Run frontend test suites, `npm run typecheck`, build and `git diff --check`.
   Rebuild embedded panel only if source/bundle workflow requires it.

### Must not change

- Backend routes, response envelopes, API permissions, OpenAPI contract.
- `internal/panel/files` by hand; generated bundle changes only via the normal
  frontend build if appropriate and safe with existing dirty assets.
- Existing localStorage/sessionStorage token policy or redirect semantics
  without evidence and explicit need.
- Message/history/API data whose freshness is intentionally live or whose reads
  have side effects.
- Any pre-existing unrelated worktree changes.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `web/apps/web/app/lib/app-state.test.ts` | `ensure caches fresh values and concurrent callers share one request` | Per-key deduplication and reuse of fresh data. | BLOCKED/RED: required module absent. | `cd web/apps/web && node scripts/test-panel.mjs` |
| Same | `refresh bypasses cache and invalidate makes the next ensure reload` | Forced refresh and lazy invalidation semantics. | BLOCKED/RED: required module absent. | Same |
| Same | `parameterized resource keys do not share data` | Separate server/account keys do not collide. | BLOCKED/RED: required module absent. | Same |
| Same | `failed refresh retains the previous value and reports the error` | Keep last good value while exposing error. | BLOCKED/RED: required module absent. | Same |
| Same | `reset prevents an old request from restoring cleared protected data` | Logout/session generation race safety. | BLOCKED/RED: required module absent. | Same |
| `web/apps/web/app/routes/_panel/channel-messages.test.tsx` | Existing session-cache route regression(s) | Verify repeated loader use does not repeat `/auth/me` with the current session cache. | Existing tests not run in this preparation; repository STATE records previous 189/189 and the current cache as DONE. | `cd web/apps/web && node scripts/test-panel.mjs` |

## F. Red-phase evidence

- Command: `cd web/apps/web && node scripts/test-panel.mjs`
- Exit code: `1`.
- Failure excerpt:
  ```
  Could not resolve ".../web/apps/web/app/lib/app-state"
  (originally "@/lib/app-state")
  ```
- Why this is the intended Red: all five new tests import the exact
  `createResourceStore<T>(loader, ttlMs, now?)` contract in §D and assert
  request deduplication, ensure/refresh/invalidate semantics, parameterized key
  isolation, last-good-data retention, and reset race safety. The implementation
  module/API does not yet exist. The repository workflow explicitly allows a
  missing API compile failure when this handoff documents its exact contract.
- The test bundle did not compile, so existing tests in the same runner did not
  execute. No test pass is claimed. This is not an infrastructure failure.
- No production code was changed.

## G. Implementation instructions

1. Verify explicit user approval naming
   `.agents/handoffs/admin-panel-shared-state.md`; otherwise stop.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this file and
   `.agents/skills/tdd-go/SKILL.md`. Check `git status` and preserve the
   extensive existing worktree.
3. Re-run §F. The expected current failure is unresolved `@/lib/app-state`;
   investigate if the baseline changed.
4. Execute §D in order, keeping tests behavior-first. Do not replace the
   existing `me` cache with route-level booleans or eager bootstrap requests.
5. Never modify tests merely to get green; explain any legitimate correction in
   §J. Record results and limitations in §I/§J.

## H. Validation

- Targeted: `cd web/apps/web && node scripts/test-panel.mjs`
- Regression: `cd web && npm test`; `cd web/apps/web && npm run typecheck`
- Static/build: `cd web/apps/web && npm run build`; `git diff --check`
- Check generated panel state and run `node web/scripts/build-panel.mjs` only
  when required by the embed workflow and after inspecting its effect on
  existing dirty assets.
- Manual network check if an authenticated browser is available: login should
  call `/api/v1/auth/me` once; navigate through dashboard, WordPress, admins,
  Telegram and back with no `/auth/me` from navigation; revisit fresh resources
  without duplicate list calls; exercise explicit refresh and logout.

## I. Progress

- [x] Discovery completed
- [x] Plan written
- [x] Tests written (§E)
- [x] Red verified (§F)
- [x] Approved by user
- [x] Implementation started
- [x] Targeted tests passed
- [x] Regression tests passed
- [x] Validation complete → status `DONE`

## J. Final notes

Implemented the keyed in-memory store, React root provider/subscription hooks,
central resource TTLs and API loaders, with resource ownership integrated into
the session token reset and 401 lifecycle. Shared route reads now cover accounts,
servers, account-scoped channels, managed channels and pagination, category
memberships, WordPress sites, administrator/category queries, dashboard stats,
and automation form options. Successful account, channel, category, user,
WordPress, and workflow mutations invalidate dependent entries. Query/page keys
remain distinct; login `/auth/me` remains in its pre-existing session cache.

Added resource-store and API-cache tests for deduplication, canonical query keys,
freshness, forced refresh, targeted invalidation, session separation, and stale
response races. The full web test command passes (801 tests across its suites),
`npm run typecheck`, `npm run build`, focused Prettier checks for the new store
and tests, and `git diff --check` pass. One initial full-suite run exposed a
cross-test cache leak in the webhook-form stub; the harness now resets the
authenticated resource cache between independent stub sessions, and the rerun
passes.

No browser network-initiator/manual logout check was available; route-level
session regressions and store/API tests are the verification evidence. No
backend/API contract or embedded panel bundle was changed by this task. The
worktree already contained extensive unrelated changes and generated asset
changes; they were preserved and not reverted.
