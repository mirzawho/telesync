---
task_id: decouple-admin-api-routing
title: Decouple the admin panel mount from API routing
status: VERIFYING
created: 2026-11-25
updated: 2026-11-25
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-25)
---

# Decouple the admin panel mount from API routing

## A. Metadata

Approved by the user on 2026-11-25. Implementation is complete; validation
remains incomplete because repository-wide tests expose pre-existing unrelated
failures in the dirty worktree.

## B. Requirements

### Problem

The gateway currently applies `Config.BasePath` to the API as well as the panel.
With `BasePath == "/admin"`, `/admin/api/v1/...` is accepted and the canonical
root `/api/v1/...` is not dispatched to the API. Frontend build base and
development proxy similarly produce/accept `/admin/api/...`.

### Desired behavior

- The API and health routes remain at `/api/v1/...` and `/healthz`, regardless
  of the admin panel mount.
- The configured admin mount affects only panel assets and SPA navigations.
- `/admin/api/...` is not an alias, redirect, API response or SPA page.
- API misses remain API/not-found responses and never serve the panel document.
- Frontend request helpers, direct fetches, embedded assets, and Scalar use
  origin-root API paths.

### Acceptance criteria

- [x] `GET /api/v1/local/channels/10` reaches API auth/route handling with panel
  mounted at `/admin`.
- [x] Representative `/admin/api/v1/...` routes return ordinary 404 and never
  reach API handlers.
- [x] `/admin`, `/admin/`, and deep admin routes serve the SPA.
- [x] Unknown `/api/v1/...` routes do not serve `index.html`.
- [x] API routing is independent of admin mount configuration.
- [x] Frontend and dev proxy use canonical root API paths.
- [x] OpenAPI/Scalar request URLs resolve to the application origin's API.
- [x] Rebuilt embedded assets contain no generated `/admin/api` URLs.
- [x] Focused route/OpenAPI and frontend tests pass; repository search has no unexplained
  runtime `/admin/api` occurrences.

### Out of scope

- API resource/authentication/response changes, proxy abstractions, API
  versioning, compatibility aliases, unrelated routing refactors.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `internal/gateway/gateway.go` | `Config.BasePath`; `ServeHTTP` strips it before health/docs/API/panel dispatch; `serveAPI` strips it again. |
| `internal/runtime/runtime.go` | `DaemonOptions.BasePath` is described as shared and forwarded into gateway config. |
| `internal/gateway/panel_test.go` | Current integration tests explicitly expect `/admin/api/...` and root API rejection. |
| `internal/gateway/automation_basepath_test.go` | Current tests assert API routes and webhook media URLs gain `/admin`. |
| `internal/automation/automation.go` | `APIMount` combines generic base path and `/api/v1`. |
| `internal/automation/webhooks/{webhooks.go,payload.go}` | Webhook media URLs derive their API mount from gateway base path. |
| `web/apps/web/vite.config.ts` | Vite base is `/admin/`; dev proxy explicitly maps `/admin/api` to root API. |
| `web/apps/web/app/lib/api.ts` | Central API base currently prefixes `import.meta.env.BASE_URL`. |
| `web/apps/web/app/routes/login.tsx` | Login bypasses helper and also prefixes `BASE_URL`. |
| `web/apps/web/app/components/channel-avatar.tsx` | Direct fetch builds API path from `BASE_URL`. |
| `docs/openapi.yaml` | `servers.url: ..` currently resolves docs-relative requests under `/admin`. |
| `internal/gateway/scalar_docs_test.go` | Existing tests ensure Scalar works under the admin mount, using relative docs URLs. |
| `cmd/telesync/runtime.go` | Daemon startup constructs runtime options and mount value. |
| `internal/gateway/panel_test.go` | Added Red integration test for independent namespaces and SPA/API fallback behavior. |

### Symbols and contracts

- `gateway.Config.BasePath` — generic prefix used for panel, docs, health and API
  dispatch; should become panel-specific or otherwise no longer affect API.
- `(*gateway.Server).ServeHTTP` — dispatches routes after trimming
  `BasePath`.
- `(*gateway.Server).serveAPI` — trims `BasePath` again before route matching.
- `automation.APIMount(basePath)` — currently returns `<basePath>/api/v1`.
- `API_BASE` — currently `${import.meta.env.BASE_URL}api/v1`; helper paths are
  relative to this value.

### Dependencies and call paths

- `cmd/telesync` → `runtime.RunDaemon` → `gateway.New` → `ServeHTTP`:
  `BasePath` is shared from daemon to gateway.
- Browser API helper/login/avatar fetch → `BASE_URL` (`/admin/`) + `api/v1`
  → `/admin/api/v1/...`; Vite dev proxy strips `/admin`.
- Webhook media serialization → `automation.APIMount(BasePath)` → absolute
  media URL with `/admin/api/v1`.
- Scalar at `/admin/docs` uses relative `..` server; OpenAPI paths are root
  `/api/v1/...`, producing requests below the current `/admin` mount.

### Graphify findings

- Graphify query identified gateway, panel, frontend assets and the existing
  base-path tests. Existing graph reports 11,333 nodes and zero edges; it is
  stale/incomplete and cannot verify call relationships. `graph_stats` is not
  available in this environment. Findings below were verified directly from
  source. Graph build commit/currentness is unknown.

### Constraints that apply

- API contract changes require `docs/openapi.yaml` and contract tests.
- Frontend source is `web/`; built assets in `internal/panel/files` are embedded
  and must be rebuilt using `node web/scripts/build-panel.mjs`.
- Preserve docs as a top-level independent endpoint, root health, SPA deep
  links, API auth behavior, and webhook media links.
- Current working tree contains extensive user changes, including active
  gateway/docs/frontend changes; preserve all unrelated work.
- Repository workflow requires test-first preparation, Red test evidence,
  handoff and stop. Production code must not be changed before explicit approval
  naming this handoff.

### Unknowns / risks

- Whether to rename `BasePath` to `AdminBasePath` everywhere or alter its
  documented semantics in place; avoid unnecessary config aliases and migration
  ambiguity.
- Decide whether `/healthz` and `/docs` are always root-level even when a panel
  mount is configured (the requirement says yes).
- Webhook media URL generation has reused the generic prefix; it must be
  decoupled without changing media route paths or accidentally requiring panel
  mount configuration.
- Scalar requests must be verified as concrete URLs, not only by string
  inspection. Current relative configuration is knowingly mount-dependent.
- Existing tests encode the old behavior and will need intentional updates.
- The dirty tree has prior compile/test failures recorded in `STATE.md`; broad
  verification may be blocked by unrelated changes.

## D. Implementation plan

1. `internal/gateway/gateway.go` and `internal/runtime/runtime.go` — make the
   panel mount apply only to panel dispatch. Route `/api/v1/...`, `/healthz`,
   and `/docs` directly at origin root; ensure unknown paths return 404 and
   admin-prefixed API-shaped requests are not API routes or SPA fallback.
2. `internal/automation/automation.go`, webhook config/wiring, and callers —
   remove panel base path from API media URL construction so webhook payloads
   keep canonical `/api/v1/...` URLs.
3. Gateway/runtime tests — replace tests that bless mounted API URLs; test root
   API routing, `/admin/api` 404s for login/me/local/Telegram examples, panel
   root/deep links, root health/docs, and API-not-found isolation.
4. Frontend `api.ts`, `login.tsx`, `channel-avatar.tsx`, Vite config, and any
   search-discovered direct request — centralize API base at `/api/v1`, remove
   `/admin/api` dev proxy, and keep panel asset/router base at `/admin/`.
5. OpenAPI and docs tests — set a root-origin server URL without duplicating
   `/api/v1`; assert effective Scalar/OpenAPI operation URLs resolve to `/api/v1`.
6. Frontend tests and embedded build — verify API requests are origin-rooted
   when the page is served at `/admin/`; rebuild embedded assets and search
   emitted output for stale API paths.
7. Run focused gateway/webhook/docs/frontend tests, OpenAPI contract tests,
   `npm run typecheck`, relevant build, and the smallest feasible Go checks;
   report unrelated dirty-tree failures as blockers, not passes.

### Must not change

- API resource paths, authorization, authentication behavior or response
  envelopes.
- Admin route names or frontend visual design.
- The canonical API OpenAPI path inventory.
- Unrelated user changes in the worktree.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `internal/gateway/panel_test.go` | `TestAdminAndAPIRoutesAreIndependent` | Root API auth response; `/admin/api` 404; admin SPA deep links; unknown API not SPA. | FAIL (expected Red) | `go test ./internal/gateway -run '^TestAdminAndAPIRoutesAreIndependent$' -count=1` |
| `internal/gateway/panel_test.go` | Existing `TestPanelPageAndAssetsAreServedUnderTheBasePath` | Existing panel file/SPA behavior. | Existing assertions pass within Red run. | same |
| Frontend API helper tests (to add during approved implementation) | — | Assert API requests are root-relative under the `/admin` panel base. | Not written in preparation. | `cd web/apps/web && node scripts/test-panel.mjs` |

## F. Red-phase evidence

- Command: `go test ./internal/gateway -run '^TestAdminAndAPIRoutesAreIndependent$' -count=1`
- Exit code: `1`
- Failure excerpt:
  ```
  POST /admin/api/v1/auth/login = 415, want 404
  GET /admin/api/v1/auth/me = 401, want 404
  GET /admin/api/v1/local/channels/10 = 401, want 404
  GET /admin/api/v1/telegram/accounts/test/channels = 401, want 404
  ```
- Why this is a genuine Red: with `BasePath="/admin"`, the currently shared
  gateway dispatch trims `/admin` and routes the resulting API paths. The new
  assertions require the admin prefix to be absent from API registration.
- Canonical `/api/v1/auth/me` and `/api/v1/local/channels/10` produced 401 as
  expected; existing `/admin` panel behavior and the unknown API fallback
  assertions passed in this focused run.
- No environment or compilation failure occurred.

## G. Implementation instructions

1. Verify the user explicitly approved `.agents/handoffs/decouple-admin-api-routing.md`.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this file, and
   `.agents/skills/tdd-go/SKILL.md`.
3. Re-run the Red command before production changes.
4. Follow §D in order; expand frontend/OpenAPI tests before changing those
   implementations.
5. Record actual validation and remaining runtime path searches in §H/§J.

## H. Validation

- PASS: `go test ./internal/gateway -run
  '^Test(AdminAndAPIRoutesAreIndependent|ChangingAdminBasePathDoesNotMoveAPI|APIAnswersAtTheOriginRoot|PagesNeedNoCredential|PanelPageIsOnlyForNavigations|UnauthenticatedRequestNamesTheMountedLogin|ScalarDocsStayAtTheOriginRootWithAdminMounted|AutomationRoutesStayAtRootWithAdminMounted|CopyRouteStaysAtRootWithAdminMounted)$' -count=1`
- PASS: `go test ./internal/automation/... ./internal/apiref ./internal/panel -count=1`
- PASS: `go test ./internal/runtime ./cmd/telesync -count=1`
- PASS: `go test ./docs -run '^TestOpenAPIDocumentIsValidAndReferencesDeclaredComponents$' -count=1`
- PASS: `cd web/apps/web && node scripts/test-panel.mjs` (189/189)
- PASS: `cd web && npm run typecheck`
- PASS: `cd web && node scripts/build-panel.mjs` (153 files embedded)
- PASS: `go build ./...`
- PASS: `git diff --check`
- FAIL: `go test ./... -count=1`; besides many unrelated dirty-tree gateway
  authorization/account/automation/channel fixture failures and a gotd sticker
  readback failure, `docs` fails `TestOpenAPILocalChannelsUseCanonicalResourceRoutes`
  on local-channel path-contract differences. Full-suite pass is not claimed.
- The first `go build ./...` and `go vet ./...` attempts exposed and led to a
  correction of an obsolete `webhooks.Config` field in daemon wiring. Build
  and vet were rerun after that correction and both passed.
- The gateway webhook media end-to-end tests currently stop at the unrelated
  `automation_owner_mismatch` fixture state before asserting delivery URLs;
  webhook builder unit tests in `internal/automation/webhooks` pass.

## I. Progress

- [x] Discovery completed
- [x] Plan written
- [x] Tests written (§E)
- [x] Red verified (§F)
- [x] Approved by user
- [x] Implementation started
- [x] Targeted tests passed
- [x] Focused regression tests passed; broad suite remains blocked by the
  unrelated failures listed in §H.
- [ ] Validation complete → status `DONE`

## J. Final notes

Gateway now uses `AdminBasePath` only for panel routing, API/health/docs stay at
the origin root, and webhook media URL construction no longer accepts an admin
mount. Frontend API helpers/direct fetches and the dev proxy use `/api/v1`;
OpenAPI declares `/` and Scalar requests `/docs/openapi.yaml`. Embedded bundles
were rebuilt and the panel test verifies they contain root API paths but no
`/admin/api/`.

The only current-source `/admin/api` strings are negative routing/embedded-bundle
tests. Remaining repository occurrences are historical state/log/handoff
records; none are runtime routes or generated client URLs. Gateway webhook
integration fixtures and the broad Go suite remain blocked as described in §H.
