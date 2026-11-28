---
task_id: admin-panel-localstorage-endpoint
title: Use localStorage endpoint for admin-panel API requests
status: VERIFYING
created: 2026-11-28
updated: 2026-11-28
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-28)
---

# Use localStorage endpoint for admin-panel API requests

## A. Metadata

See frontmatter. The user explicitly approved this handoff by name on
2026-11-28.

## B. Requirements

### Problem

The API client currently builds requests against `window.location.origin`.
Operators need to optionally set `localStorage.endpoint` to route the panel's
API calls to a separate API host.

### Desired behavior

- A non-empty `localStorage` value at key `endpoint` is treated as an absolute
  API host/base URL; the panel appends `/api/v1` and the requested API path.
- When the key is missing or empty, requests continue to use the panel origin
  and existing `/api/v1` prefix.
- All browser API requests use the same endpoint resolver, including login,
  channel avatars, message media and cached media downloads.

### Acceptance criteria

- [x] API requests use `https://api.example.test/api/v1/...` when the endpoint
  key is `https://api.example.test`.
- [x] Missing/empty endpoint preserves the current panel-origin behavior.
- [x] Login and direct media/avatar fetches use the same resolver as
  `apiRequest`.
- [x] Endpoint resolution does not change API paths, auth headers, token
  storage, or error handling.
- [ ] Relevant panel tests pass; web typecheck and production build pass.

### Out of scope

- Adding an endpoint-setting UI or writing the localStorage key.
- Changing gateway routing, authentication, permissions, or API contracts.
- Changing generated/embedded panel assets as part of preparation.

## C. Code discovery

Only the facts needed to implement. Cite paths/symbols; no source dumps.

### Relevant files

| Path | Role |
| --- | --- |
| `web/apps/web/app/lib/api.ts` | `API_BASE` and shared `apiRequest`; URL currently uses panel origin. |
| `web/apps/web/app/routes/login.tsx` | Login `clientAction` directly fetches `/api/v1/auth/login`. |
| `web/apps/web/app/components/channel-avatar.tsx` | Avatar loader directly fetches a root-relative API path. |
| `web/apps/web/app/lib/message-media.ts` | Message media and downloads resolve `API_BASE` against panel origin. |
| `web/apps/web/app/lib/media-blob-cache.ts` | Cached media downloads resolve `API_BASE` against panel origin. |
| `web/apps/web/app/lib/api.endpoint.test.ts` | New behavior-first regression tests for configured and absent endpoint. |
| `web/apps/web/scripts/test-panel.mjs` | Panel test bundler; includes the new regression test. |

### Symbols and contracts

- `apiRequest(method, path, options)` — builds `new URL(API_BASE + path, window.location.origin)` and performs the shared API call.
- `API_BASE` — currently the constant `/api/v1`; direct media consumers import it.
- Login and avatar fetches are independent direct `fetch` calls and must use a
  shared URL resolver to avoid being left on the panel host.

### Dependencies and call paths

- Route loaders/actions → `apiRequest` → `fetch`.
- Login `clientAction` → direct `fetch`.
- Channel avatar loader → direct `fetch`.
- Message media / download → direct `fetch`.
- Cached media blob loader → direct `fetch`.

### Graphify findings

- `graph_stats` first: 12,408 nodes, 57,031 edges, 32 communities (92%
  EXTRACTED, 8% INFERRED).
- Targeted Graphify results identify the frontend API client and its use across
  media helpers; source reads confirmed the actual URL construction and direct
  fetches listed above.
- Graph queried against baseline commit
  `053a02791a90de7defd51391172d88cf0c51cd39`.

### Constraints that apply

- Preserve React Router loader/action boundaries and existing API/auth contracts.
- Keep the fallback behavior when no endpoint is configured.
- Use behavior-first tests and update `STATE.md` and append `LOG.md`.
- Preserve pre-existing user changes. `api.ts` and `scripts/test-panel.mjs`
  already have user modifications in this worktree.

### Unknowns / risks

- A malformed non-empty endpoint value is rejected with `TypeError`; it is not
  silently redirected to the panel origin.
- Cross-origin deployment requires the API host to allow the panel origin via
  CORS; no live endpoint was provided for verification.
- The worktree contains extensive unrelated changes and generated assets; do
  not overwrite or clean them.

## D. Implementation plan

1. **`web/apps/web/app/lib/api.ts`** — add one browser-safe URL resolver that
   reads `localStorage.endpoint` at request time, appends `/api/v1`, and falls
   back to the panel origin only when the setting is absent/empty. Use it in
   `apiRequest`; preserve the exported `API_BASE` path contract for callers or
   migrate consumers to the resolver without changing route paths.
2. **Direct API callers** — update `routes/login.tsx`,
   `components/channel-avatar.tsx`, `lib/message-media.ts`, and
   `lib/media-blob-cache.ts` to use that resolver. Keep current auth headers,
   timeouts, and browser/SSR behavior.
3. **Tests** — expand endpoint tests to cover empty/missing values and exercise
   the resolver for direct callers where existing seams allow. Keep the test
   registered in `scripts/test-panel.mjs`.
4. **Validate** — run panel tests, `npm run typecheck`, and `npm run build` in
   `web/apps/web`; run focused Prettier and `git diff --check`. Do not regenerate
   embedded assets unless implementation is explicitly scoped to do so and the
   generated-tree effects are reviewed first.

### Must not change

- API route suffixes, API response contracts, permission policy, authentication
  behavior, and stored token semantics.
- Existing user changes in `api.ts`, `scripts/test-panel.mjs`, or generated
  assets.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `web/apps/web/app/lib/api.endpoint.test.ts` | `API requests use the configured localStorage endpoint as the API host` | Verify configured host is used with `/api/v1`. | PASS | `cd web/apps/web && node scripts/test-panel.mjs` |
| `web/apps/web/app/lib/api.endpoint.test.ts` | Missing, empty, and invalid endpoint tests | Protect fallback and reject invalid settings without fallback. | PASS | `cd web/apps/web && node scripts/test-panel.mjs` |

## F. Red-phase evidence

- Command: `cd web/apps/web && node scripts/test-panel.mjs`
- Exit code: `1`.
- Failure excerpt:
  ```
  tests 251
  pass 249
  fail 2
  actual:   'http://panel.example/api/v1/test'
  expected: 'https://api.example.test/api/v1/test'
  ```
- Why the endpoint test is a genuine Red:
  - `API requests use the configured localStorage endpoint as the API host`
    asserts the new configured-host behavior and currently receives the panel
    origin instead.
- Environment/unrelated failures:
  - Existing `hardware live dashboard shows lifetime network totals independent
    of history` assertion failed because the lifetime traffic section is absent;
    unrelated to endpoint resolution and not assessed against a clean baseline.
  - Remaining 249 panel tests passed.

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
- Regression: `cd web/apps/web && npm run typecheck && npm run build`
- Static: focused Prettier check and `git diff --check`
- Done when: all acceptance criteria in §B are checked, targeted and regression
  tests pass, static checks are clean, and §J records actual commands and
  outcomes.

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

Implementation completed for URL resolution. `apiURL()` reads the key at
request time, accepts absolute HTTP(S) bases, appends `/api/v1` and the API path,
uses the panel origin for missing/blank values, and rejects invalid configured
values without fallback. The shared JSON client, login, avatar, message
media/download and cached media fetches use it. Existing API paths and request
headers/timeouts are unchanged.

Validation:

- `node scripts/test-panel.mjs`: 252 pass, 1 unrelated failure in the existing
  lifetime-network-totals dashboard assertion. All endpoint tests pass.
- `npm run build`: PASS.
- `npm run typecheck`: BLOCKED by existing `total_rx_bytes` fixture type errors
  in `app/routes/_panel/stats.test.tsx` at lines 300 and 373.
- `npx prettier --check app/lib/api.endpoint.test.ts scripts/test-panel.mjs`:
  PASS. Whole-file Prettier checks on several changed TS files report formatting
  differences outside the edited hunks; those files were not reformatted to
  avoid touching unrelated code.
- `git diff --check`: PASS.

No live cross-origin API/CORS verification was performed. Embedded generated
assets were not synchronized. Existing dirty work and generated assets were
preserved. Status remains `VERIFYING` because typecheck and the full panel suite
are not fully green.
