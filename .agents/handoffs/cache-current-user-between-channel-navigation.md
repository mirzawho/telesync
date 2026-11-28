---
task_id: cache-current-user-between-channel-navigation
title: Cache current-user data across channel navigation
status: DONE
created: 2026-11-25
updated: 2026-11-25
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-25)
---

# Cache current-user data across channel navigation

## A. Metadata

Approved by the user on 2026-11-25. Implement only the scoped change described
in this handoff.

## B. Requirements

### Problem

`requireSession()` in `web/apps/web/app/lib/session.ts` calls `/auth/me` every
time it is invoked. The channel workspace loader and the nested
`channel-messages` loader both call it; the nested loader is re-run as the
channel `:id` changes. The shared panel layout also calls it in its loader.
Consequently, switching channels can request the same current-user data again
even though the token/session identity did not change.

### Desired behavior

- Cache the current-user result independently of channel, route, server, and
  selected-channel state, keyed to the authenticated session identity.
- Channel navigation and channel data revalidation must continue to load their
  own resources without requesting `/auth/me`.
- A changed token, logout, reload/session restore, auth loss, or an explicit
  current-user permission/profile refresh must correctly refresh or clear the
  cached value.
- Keep the existing 401-to-login behavior; do not treat channel selection as
  an auth or permission refresh.

### Acceptance criteria

- [x] Repeated channel-message loader runs for different channel IDs issue one
  `/auth/me` request for an unchanged session and still issue the matching
  channel-detail requests.
- [x] Login with a new token and a full reload fetch current-user data for the
  new/restored session.
- [x] A 401 invalidates the current session and follows the existing login
  redirect flow.
- [x] There is an explicit way to invalidate/refetch current-user data after a
  genuine current-user permission/profile change.
- [x] Channel, message, pagination, route, and local state changes cannot
  invalidate the current-user cache.
- [x] Focused frontend regression tests, frontend tests, and typecheck pass.

### Out of scope

- Backend/API route or `/auth/me` semantics.
- Channel/message request behavior other than decoupling it from current-user
  refresh.
- Debounce, throttle, global request suppression flags, or unrelated frontend
  refactors.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `web/apps/web/app/lib/session.ts` | `requireSession()` reads the sessionStorage token and unconditionally requests `/auth/me`; clears token only when that request itself returns 401. |
| `web/apps/web/app/routes/_panel/layout.tsx` | Panel layout loader calls `requireSession()` and consumes `me` for sidebar/navigation access. |
| `web/apps/web/app/routes/_panel/channels.tsx` | Channel workspace loader calls `requireSession()`; `shouldRevalidate()` already prevents its channel list from reloading absent a form submission. |
| `web/apps/web/app/routes/_panel/channel-messages.tsx` | Nested route loader calls `requireSession()` before loading the local channel record. Changing `:id` reruns this route loader. |
| `web/apps/web/app/routes/_panel/channel-messages.test.tsx` | Existing route-loader test harness; includes unrelated uncommitted edits that must be preserved. Added a loader-repeat regression below. |
| `web/apps/web/app/routes/login.tsx` | Successful login writes its new token through `setToken()`. |
| `web/apps/web/app/routes/logout.tsx` | Logout clears token through `setToken(null)`. |
| `web/apps/web/app/routes/_panel/administrators.tsx` | Existing permissions mutation refuses changes to the current user's own permissions; determine whether other profile/permission mutations can affect current user before selecting explicit invalidation sites. |
| `web/apps/web/app/lib/api.ts` | `apiRequest()` exposes 401 as `ApiError`; consumers generally perform route-specific redirects. A cache implementation must not leave an invalid token/session behind on 401. |

### Symbols and contracts

- `requireSession(request): Promise<PanelSession>` — returns `{token, me}` and
  currently fetches `/auth/me` on every call.
- `setToken(token)` — stores/clears the access token; called by login, logout,
  expired `/auth/me`, and the password-change flow.
- `channel-messages.clientLoader` — invokes `requireSession()` and then requests
  `/local/channels/{id}`.
- `channels.shouldRevalidate` — returns true only for form submissions, so
  channel ID/search changes do not reload its list loader.

### Dependencies and call paths

- Channel selection updates the nested `channels/:id/messages` route → React
  Router reruns the nested client loader → `requireSession()` → GET `/auth/me`
  → `loadChannel()` → GET `/local/channels/{id}`.
- Panel layout and several other route loaders also call `requireSession()`;
  the defect is not a React Query key or `queryClient.invalidateQueries`
  (TanStack Query is not a dependency and no query invalidation calls exist in
  the app source).
- Login → `setToken(newToken)` → navigate to the panel → loader calls
  `requireSession()`.
- Logout or `/auth/me` 401 → `setToken(null)` → login redirect.
- A channel detail 401 is redirected by `channel-messages` loader, but it does
  not itself clear the token. Preserve and verify this auth-loss edge when
  introducing a cache.

### Graphify findings

- Existing graph contains 11,333 nodes and reports 0 edges; memory log already
  marks it stale/incomplete. `graphify stats` is unsupported in this
  environment, so graph counts were derived from the saved graph JSON instead
  of a `graph_stats` tool.
- Targeted graph queries were broad and did not establish useful call edges;
  source inspection and `rg` verified the frontend facts above.
- Graph snapshot freshness against HEAD is unverified.

### Constraints that apply

- Follow `.agents/workflows/implement-handoff.md` only after this handoff is
  explicitly approved by name.
- Preserve all pre-existing dirty-tree changes. In particular,
  `channel-messages.tsx` and its test already contain uncommitted account-ID
  changes; the added test must not overwrite them.
- Use behavior-first frontend tests; no backend change.
- Do not claim live browser/network verification unless performed.

### Unknowns / risks

- Establish the complete current-user 401 behavior across all `apiRequest()`
  call sites before changing cache lifetime. Some route loaders catch 401 and
  redirect without clearing the token; current repeated `/auth/me` calls
  provide a later check.
- Confirm whether password change or any other frontend operation can change
  the signed-in user's own permissions/profile and identify its explicit
  invalidation point.
- Route-loader unit tests prove the session cache contract, not a browser
  Network-panel run across ten actual selections.

## D. Implementation plan

1. `web/apps/web/app/lib/session.ts` — add session-identity-bound current-user
   caching/single-flight and an explicit invalidation mechanism; reset/replace
   it when `setToken()` changes identity and on auth loss. Keep `/auth/me`
   independent of channel parameters and ensure a failed request is not cached.
2. `web/apps/web/app/lib/api.ts` and affected route callers, if required by
   discovery — ensure any relevant 401 invalidates the matching session and
   reaches the existing login flow; avoid a circular dependency or a blanket
   refetch on channel activity.
3. Explicit current-user profile/permission mutation site, if one exists —
   invalidate only after a successful mutation affecting the signed-in user.
4. Extend the route/session tests for repeated channel IDs, changed token,
   rejected/401 current-user fetch, and explicit invalidation; run focused web
   tests, the frontend suite, and `npm run typecheck` in `web/`.

### Must not change

- Backend route/response contract for `/auth/me`.
- Channel endpoint identity, data fetching, or message permissions semantics.
- Existing login/logout redirects or the token's sessionStorage key.
- Unrelated dirty working-tree files.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `web/apps/web/app/routes/_panel/channel-messages.test.tsx` | `channel selection reuses the current-user result` | Invoke the channel client loader for ten channel IDs with the same token; require one `/auth/me` call and ten channel-detail calls. | PASS (189 panel tests) | `cd web/apps/web && node scripts/test-panel.mjs` |

## F. Red-phase evidence

- Command: `cd web/apps/web && node scripts/test-panel.mjs`
- Exit code: `1` (expected; the new assertion failed).
- Failure excerpt:
  ```
  ✖ channel selection reuses the current-user result
  AssertionError: changing channel IDs must reuse the current-user result for this session
  2 !== 1
  tests 186 / pass 185 / fail 1
  ```
- Why the failure is a genuine Red:
  `channel-messages.clientLoader` ran for channel IDs 2 and 3 with the same
  token. Its contract test observed two `/auth/me` requests instead of one,
  directly because `requireSession()` issues the request on every invocation.
  Both corresponding `/local/channels/{id}` requests still ran.
- Environment/unrelated failures: none observed in this focused panel run.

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

- Targeted: `cd web/apps/web && node scripts/test-panel.mjs`
- Regression: `cd web/apps/web && npm test`; `cd web && npm run typecheck`
- Static: `git diff --check`
- Done when: all acceptance criteria in §B are checked, targeted and
  regression tests pass, typecheck is clean, and §J records actual commands
  and outcomes.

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

Implemented the session-scoped in-memory current-user cache and single-flight
request in `session.ts`; `setToken()` and `invalidateCurrentUser()` advance its
generation. All API 401s notify the session handler, which clears the matching
token; stale 401s from an old token do not clear a replacement session, and a
new token is retried. Successful updates to the signed-in user's profile or
password explicitly invalidate the cached user. No backend or endpoint contract
changed.

The channel-loader regression now covers ten channel IDs under one token and
observes one `/auth/me` request plus ten matching channel-detail requests.
Current-user invalidation, new-token identity, and a channel-detail 401/login
redirect also have regressions. The test fixture changes in this file and
related frontend tests were necessary to model authenticated sessions; no
behavior tests were weakened.

Validation PASS:
- `cd web/apps/web && node scripts/test-panel.mjs` — 189/189.
- `cd web/apps/web && npm test` — all frontend suites passed, including panel
  189/189 and the other reported component suites.
- `cd web && npm run typecheck` — passed.
- Prettier check on changed frontend files — passed.
- `git diff --check` — passed.
- `cd web && node scripts/build-panel.mjs` — production panel build/embed
  completed.

Manual browser/DevTools verification and actual ten-channel navigation were
not performed; the loader regression verifies the request-count behavior.
Graphify was stale/incomplete and `graph_stats` was unavailable as recorded in
discovery. The broader working tree contains many unrelated existing changes;
they were preserved. No commit or push was made.
