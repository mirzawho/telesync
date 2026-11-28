---
task_id: trace-me-request-channel-selection
title: Trace and eliminate current-user requests on channel selection
status: BLOCKED
created: 2026-11-25
updated: 2026-11-25
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: not_requested
---

# Trace and eliminate current-user requests on channel selection

## A. Metadata

New investigation after the user reported the prior current-user cache change
did not stop a `/me` request on each channel switch. Do not treat the previous
implementation or its loader test as proof of runtime behavior. Root cause is
not established; no production code has been changed for this investigation.

## B. Requirements

### Problem

The user reports Chrome Network entries for each channel selection:

```text
GET /admin/api/v1/me
GET /admin/api/v1/local/channels/{id}
GET .../messages
```

The current checkout's source and locally served bundle do not expose that
exact current-user path: `apiRequest("GET", "/auth/me")` composes
`/admin/api/v1/auth/me`, and no direct frontend caller of bare `/me` was found.
The existing loader regression passes. The actual request initiator and cause
therefore remain unresolved; do not infer a fix from this mismatch.

### Desired behavior

- After initial authentication, selecting any channel does not issue or await
  another current-user request or permission refresh.
- Channel-detail and message requests retain their existing bearer token and
  backend authorization.
- Login, logout, reload, expired-session 401 handling, and switching identities
  continue to work.

### Acceptance criteria

- [ ] Capture the actual `/me` request initiator/call stack in the user's runtime
  or a reproducible local browser session; distinguish `/me` from `/auth/me`.
- [ ] Add a regression test that fails before the fix and covers the discovered
  trigger, not only repeated direct calls to one loader.
- [ ] After login and clearing Network, select channels 9 and 10, return to 9,
  and perform at least 10 channel switches; measure zero additional current-user
  requests and confirm details/messages continue loading.
- [ ] Verify full reload, login/logout, expired/invalid-session 401 handling,
  and account identity changes.
- [ ] Preserve Bearer headers and backend authorization; no backend contract
  change unless the traced root cause requires one.
- [ ] Frontend regression tests and typecheck pass.

### Out of scope

- Debounce/throttle, timers, arbitrary TTL increases, parallel/background
  `/me`, weakening authz, or unrelated refactors.
- Changing backend endpoint semantics without evidence that it is required.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `web/apps/web/app/components/channel-explorer/channel-list.tsx` | Channel row is a React Router `<Link>` to `/channels/{localId}/messages`; no auth or API call in the selection handler. |
| `web/apps/web/app/routes/_panel/channels.tsx` | Parent workspace loader calls `requireSession()`; `shouldRevalidate()` returns true only for form submissions. |
| `web/apps/web/app/routes/_panel/channel-messages.tsx` | Nested client loader calls `requireSession()` then `loadChannel()`, which GETs `/local/channels/{id}`. |
| `web/apps/web/app/routes/_panel/layout.tsx` | Panel layout client loader calls `requireSession()` and supplies current-user data to navigation. |
| `web/apps/web/app/lib/session.ts` | Current implementation caches the `Me` promise by token and session generation; only token changes and explicit invalidation clear it. |
| `web/apps/web/app/lib/api.ts` | `apiRequest()` adds Bearer authorization and invokes the auth-loss handler on 401. |
| `web/apps/web/app/lib/account-api.ts` | Defines `/me/telegram-accounts` account resources; this is not a bare `/me` current-user request. |
| `web/apps/web/app/routes/_panel/channel-messages.test.tsx` | Existing test covers repeated direct channel-loader calls, one `/auth/me`, ten channel-detail requests, explicit invalidation, token replacement, and 401 behavior. |

### Symbols and contracts

- `ChannelListItem()` — renders a router link with the selected local channel ID.
- `channels.clientLoader()` — calls `requireSession()`, but parent
  `shouldRevalidate()` suppresses it for ordinary route changes.
- `channel-messages.clientLoader()` → `requireSession(request)` →
  `loadChannel(token, id, url)` → `apiRequest("GET", "/local/channels/{id}")`.
- `requireSession()` → `currentUser(token)` → `apiRequest("GET", "/auth/me")`.
- `apiRequest()` composes `API_BASE` and the relative path and sends the
  `Authorization: Bearer` header; any 401 triggers the existing auth-loss hook.
- Frontend source search found no bare `/me` caller. The account API uses
  `/me/telegram-accounts`, a different resource path.

### Dependencies and call paths

- Channel row click → React Router link/navigation → nested
  `channel-messages.clientLoader` → `requireSession()` → cached `currentUser()`
  (expected cache hit) → `loadChannel()` → local channel detail GET.
- Parent layout and channel workspace also guard through `requireSession()`;
  these loader calls should reuse the same module cache in the running bundle.
- No channel-selection handler, route component, global subscription, or API
  interceptor was found that explicitly calls `invalidateCurrentUser()`.
- Explicit invalidation call sites found are token set/clear and successful
  self-profile/password updates in `administrators.tsx`.

### Graphify findings

- `graphify stats` is unsupported (`unknown command 'stats'`). The saved graph
  contains 11,333 nodes and targeted query results are broad; it includes paths
  from deleted docs, so freshness against this dirty working tree is
  unverified/stale. Queries named `loadChannel()` and `requireSession()`, but
  source inspection was needed to verify the actual route and API path.
- A full graph rebuild was not run because the working tree contains extensive
  unrelated changes and graph outputs are already dirty.

### Runtime findings

- `http://localhost:8080/healthz` responds 200. The active daemon binary's
  modification time matches the current local embed build.
- The local panel HTML references `manifest-b9f25e27.js`; its live
  `channel-messages` loader imports `session-C9iE5l9A.js`. The fetched session
  chunk contains `/auth/me` and not a bare `/me` endpoint.
- The local session chunk uses the current cache implementation. This confirms
  the local server is not serving an old pre-cache channel-loader bundle, but
  does not identify the request the user sees.
- `node scripts/test-panel.mjs` passes 189/189, including the existing
  `channel selection reuses the current-user result` test. This is a loader
  harness, not browser/network proof.
- Runtime browser verification is blocked in this environment: Chrome's
  DevTools Protocol port 9222 is not listening, AppleScript JavaScript
  execution is disabled, and Playwright is not installed in the web workspace.
  No Network initiator/call stack, login credentials, or user-authenticated
  automation context was available. Do not claim the requested 10-switch test
  was performed.

### Constraints that apply

- Follow `.agents/workflows/implement-handoff.md` only after explicit user
  approval naming this handoff.
- Do not change auth headers, backend permission enforcement, 401 handling, or
  the backend contract to hide the extra request.
- Preserve all existing dirty-tree changes. There are extensive unrelated
  source and embedded-asset changes.
- Runtime completion requires measured browser network verification; tests,
  cache inspection, and build output alone are insufficient.

### Unknowns / risks

- Does the user's actual row show `/admin/api/v1/me`, or is the request
  `/admin/api/v1/auth/me` and shortened in the report? Current source and local
  served bundle support only the latter for current-user identity.
- Which initiator (document, script/module, service worker, extension, or
  another deployed bundle) produces the observed request?
- Does the user's browser have a different/stale cached bundle, another panel
  origin, or a service worker not represented by this local server?
- No root cause or production fix is established.

## D. Implementation plan

1. Obtain actual request initiator evidence (Network Initiator stack/HAR or
   runtime instrumentation in an authenticated browser) and reconcile the
   request's exact path with the currently served bundle.
2. Add/extend the route-level or browser regression at the actual trigger;
   capture a genuine Red before changing production code. The existing direct
   loader test is already Green and must not be weakened or presented as proof.
3. Change only the confirmed caller/guard/revalidation behavior so the current
   authenticated state is reused without a new network request. Preserve token
   headers, 401 invalidation/redirect, account isolation, and backend checks.
4. Run focused and full frontend tests, typecheck, build the embedded panel, and
   validate reload/login/logout/401/account switching.
5. Run the requested browser sequence (channels 9, 10, 9, then at least ten
   switches) after clearing Network; record actual request count and confirm
   detail/message loading. Do not mark DONE without this evidence.

### Must not change

- Backend API contracts or permission enforcement without a verified need.
- Login/logout semantics, Bearer-token behavior, or expired-session handling.
- Unrelated frontend, backend, or dirty-tree work.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `web/apps/web/app/routes/_panel/channel-messages.test.tsx` | `channel selection reuses the current-user result` | Ten direct loader runs expect one `/auth/me` and ten matching channel-detail requests. | PASS (not a reproduction of the reported browser request) | `cd web/apps/web && node scripts/test-panel.mjs` |

No new test was written: the candidate behavior is already passing in the
existing harness, so manufacturing a failing assertion would not be a genuine
Red. First obtain the actual runtime caller, then add the regression in its
natural test seam.

## F. Red-phase evidence

- Status: BLOCKED; no genuine Red was established.
- Existing command: `cd web/apps/web && node scripts/test-panel.mjs`
- Exit code: `0`; 189 tests passed, including the current channel-selection
  cache regression.
- Why this is not sufficient: the test invokes one imported client loader
  repeatedly with a mocked `fetch`; it does not reproduce the user's
  authenticated browser bundle/network initiator.
- Environment blocker: Chrome has no listening DevTools Protocol port, and
  AppleScript JavaScript execution is disabled. No authenticated browser
  automation was available. The local server's served bundle uses `/auth/me`,
  not the reported bare `/me`, so the observed request has not been matched to
  source.

## G. Implementation instructions

1. Verify authorization: the user must explicitly name this handoff as approved.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this file, and
   `.agents/skills/tdd-go/SKILL.md`.
3. Resolve the runtime-path mismatch before implementing. Do not claim a root
   cause from the source-only investigation.
4. Add a genuine failing regression for the discovered trigger, then implement
   the smallest fix while preserving authentication and authorization.
5. Complete all browser-network acceptance criteria in §B and record actual
   evidence in §J.

## H. Validation

- Targeted frontend: `cd web/apps/web && node scripts/test-panel.mjs`
- Regression: `cd web/apps/web && npm test`; `cd web && npm run typecheck`
- Build/static: `cd web && node scripts/build-panel.mjs`; `git diff --check`
- Runtime: authenticated Chrome Network/initiator inspection and the repeated
  channel-switch sequence in §B.
- Done only when all §B criteria pass, especially the measured zero additional
  current-user requests during at least ten real channel switches.

## I. Progress

- [x] Discovery completed to the extent possible; runtime caller remains unknown
- [x] Plan written, with runtime-dependent implementation intentionally deferred
- [ ] Tests written (§E); existing candidate test passes and does not reproduce
- [ ] Red verified (§F)
- [ ] Approved by user
- [ ] Implementation started
- [ ] Targeted tests passed for a fix
- [ ] Regression tests passed for a fix
- [ ] Runtime verification complete
- [ ] Validation complete → status `DONE`

## J. Final notes

Blocked before production changes. Source and the locally served bundle trace
the channel click to a client loader that calls `requireSession()` before
channel details, but that helper's cache should make the call a memory hit.
There is no source caller for the exact bare `/me` URL the user reports.
Existing panel tests pass, so no false Red was created. Need a browser Network
initiator/call stack or authenticated runtime instrumentation to identify the
real caller before choosing a fix. No login/logout/account-switch browser test
or ten-switch measurement was performed.
