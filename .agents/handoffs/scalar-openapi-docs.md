---
task_id: scalar-openapi-docs
title: Replace generated Markdown API docs with OpenAPI and Scalar
status: BLOCKED
created: 2026-11-24
updated: 2026-11-24
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-24)
---

# Replace generated Markdown API docs with OpenAPI and Scalar

## A. Metadata

Status: `BLOCKED`; implementation is complete, but the full Go suite has
unrelated failures and a clean baseline could not be established.

## B. Requirements

### Problem

The API reference is currently generated from a Go route inventory, handler
inspection, request replays, and manually maintained Markdown. The daemon
renders that Markdown tree at `/docs`. This couples documentation generation,
serving, and API code, and does not provide an interactive API reference.

### Desired behavior

- `GET /docs` and `GET /docs/` serve the Scalar API Reference without credentials.
- `GET /docs/openapi.yaml` serves the exact OpenAPI source used by Scalar,
  without credentials and with a YAML content type.
- Scalar loads the spec using a URL that works at the root and under the
  existing `/admin` mount/reverse-proxy prefix.
- OpenAPI describes the implemented API and Bearer authentication. Login and
  other truly public routes are not marked protected.
- Existing API paths, methods, auth, authorization, validation, status and
  business behavior do not change. Protected API requests still reject absent
  credentials.
- Replace the Markdown generator/renderer and its build/configuration wiring;
  retain unrelated developer documentation and project functionality.

### Acceptance criteria

- [ ] Scalar is the only interactive API documentation UI at `/docs`.
- [ ] OpenAPI YAML is available at `/docs/openapi.yaml`.
- [ ] Both routes are public; a protected API remains protected.
- [ ] OpenAPI 3.x covers the actual routes, request/response shapes, relevant
  status/error behavior, pagination and security without invented routes or
  real secrets.
- [ ] Old generator, Markdown renderer, embedded Markdown tree, docs-only
  configuration/dependencies and stale build/CI checks are removed.
- [ ] README and developer guidance identify `docs/openapi.yaml` and `/docs`.
- [ ] Tests cover the public endpoints, auth isolation, YAML/OpenAPI structure,
  component references and deployment prefix behavior.
- [ ] Normal Go validation passes; any pre-existing failures are reported.

### Out of scope

- Changing API routing, authentication, authorization, request/response
  behavior, business logic, or the admin panel.
- Adding Node/npm, a separate docs server, or an OpenAPI generator that embeds
  endpoint declarations throughout Go handlers.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `internal/gateway/gateway.go` | Routes health/docs before `/api`; `/api` dispatch reaches explicit auth checks. `BasePath` handles mounts. `Config.Docs` is the current docs handler. |
| `internal/gateway/docs.go` | Legacy Markdown allow-list, Goldmark rendering, inline HTML templates, path handling and docs helpers. |
| `internal/gateway/docsnav.go` | Legacy generated Markdown sidebar. |
| `internal/gateway/docs_test.go`, `docsnav_test.go` | Renderer, Markdown traversal/CSP/navigation, and public-docs tests. |
| `cmd/telesync/runtime.go` | Loads `docsite.FS()` or `api.docs_dir`, constructs `NewDocsFS`, mounts it with `/admin`. |
| `internal/runtime/runtime.go` | Passes docs handler and base path into `gateway.New`. |
| `internal/appconfig/config.go`, `docsdir_test.go` | Docs-only `api.docs_dir` configuration and discovery. |
| `internal/apidocs/` | Hand-maintained route/method inventory and route/docs/generator tests. |
| `internal/docsgen/`, `cmd/docsgen/` | Source inspection, route probing, generated Markdown composition and embedding. |
| `internal/docsite/` | `go:embed` of the generated Markdown API docs. |
| `docs/api/` | Generated and handwritten legacy API documentation source/output. |
| `Makefile`, `.github/workflows/ci.yml` | `docs`, `docs-check`, build dependency and docsgen CI check. |
| `README.md`, `PROJECT_BRIEF.md`, `AGENTS.md`, `.agents/skills/api-documentation/`, `.claude/rules/api-documentation.md`, `.agents/memory/ARCHITECTURE.md` | Developer/product guidance currently tied to the generator and Markdown tree. |
| `internal/gateway/scalar_docs_test.go` | New behavior-first test for Scalar, public spec, and auth isolation. |

### Symbols and contracts

- `gateway.New` → `(*Server).ServeHTTP`: strips `BasePath`, serves `/docs` before
  API dispatch, then routes `/api` through protected handler paths. The
  `/api/v1/auth/login` path is dispatched separately and is public.
- `gateway.Config.Docs`, `NewDocsFS`, `MountedHandler`: current docs injection,
  Markdown renderer and mount-prefix support.
- `runtime.DaemonOptions.Docs` and `BasePath`: pass the public docs handler and
  `/admin` mount into the gateway.
- `appconfig.APIConfig.DocsDir` / `EmbeddedDocs`: docs-only override/default.
- `apidocs.Routes`: route patterns used by documentation validation; gateway
  routes themselves are hand-dispatched.

### Dependencies and call paths

- Current serving: `runDaemon` → `docsite.FS` or `gateway.OsDocs` →
  `gateway.NewDocsFS` → `runtime.RunDaemon` → `gateway.New` → public `/docs`
  branch.
- Current generation: `cmd/docsgen` → `internal/docsgen` and `internal/apidocs`
  → Markdown files under `docs/api` → copy into `internal/docsite/files`.
- `goldmark` is directly used by the legacy `internal/gateway/docs.go`; no
  other production use was found during targeted search.
- OpenAPI routes should remain in the pre-auth docs branch. The new test
  exercises docs anonymously and asserts `/api/v1/telegram/official/health`
  still returns 401 anonymously.

### Graphify findings

- Existing graph: 11,333 nodes, 0 edges, 40 non-empty community labels. Targeted
  Graphify queries pointed to `internal/gateway/docs.go`,
  `internal/gateway/docs_test.go`, `internal/apidocs/routes.go`, and
  `cmd/telesync/runtime.go`.
- Graph freshness against baseline `053a02791a90de7defd51391172d88cf0c51cd39`
  cannot be established: the graph build-state has no source commit, and
  repository memory already describes it as stale. Graph conclusions are
  therefore navigation only; the source facts above were verified by reading.
- No dedicated `graph_stats` tool is available in this environment; node/edge/
  community counts were measured from `graphify-out/graph.json`.

### Constraints that apply

- Repository change workflow is Prepare → failing tests → handoff → stop.
  Production changes require explicit user approval naming this handoff.
- Preserve route/auth behavior; no global auth bypass. Use behavior-first Go
  tests and do not hand-edit generated pages.
- Route documentation must be source-separated and deployment-compatible.
- Avoid exposing secrets and avoid introducing a runtime Node/npm requirement.

### Unknowns / risks

- OpenAPI must be authored from the actual route handlers and DTOs; the
  existing route table alone does not describe all schemas, validation or
  conditional status codes. The existing docs provide supplemental information
  but may contain stale claims.
- The exact minimal Scalar integration and relative OpenAPI URL must be
  verified at both `/docs` and `/admin/docs`. A relative spec URL should not
  hardcode scheme, host, port or listener address.
- `docs/openapi.yaml` and Go `embed` placement need to be selected without
  duplicating the spec. Standard `go:embed` cannot refer to parent directories;
  a small Go package located beside the YAML is a likely approach.
- Documentation-only config discovery (`api.docs_dir`), docsgen build targets,
  CI, and agent instructions all need cleanup to avoid dead references.
- Existing suite failures are not established as baseline in this preparation;
  the full suite has not been run.

## D. Implementation plan

1. **`internal/gateway/scalar_docs_test.go` and gateway docs tests** — retain the
   new behavior assertions, replace tests for removed Markdown-specific
   rendering/navigation/traversal behavior, and add spec parsing/reference and
   `/admin` mount cases.
2. **`docs/openapi.yaml` plus a minimal Go docs-serving package** — author the
   OpenAPI 3.x source from the actual handlers and DTOs; embed it with
   `go:embed`; serve only the Scalar page and the YAML endpoint. Use a
   prefix-relative URL; set HTML/YAML content types and no-cache headers. Define
   reusable schemas and Bearer security, with login explicitly public.
3. **`internal/gateway/gateway.go`, `cmd/telesync/runtime.go`,
   `internal/runtime/runtime.go`** — replace the injected Markdown site with the
   small Scalar/OpenAPI handler while keeping `/docs` before protected API
   dispatch and preserving `BasePath` behavior. Do not alter API auth branches.
4. **Remove legacy docs serving/generation** — remove Goldmark-based
   `internal/gateway/docs.go` and `docsnav.go` functionality, `cmd/docsgen`,
   `internal/docsgen`, `internal/apidocs` documentation inventory/generator-only
   tests, `internal/docsite` Markdown copy, and `docs/api/` artifacts. Remove
   `api.docs_dir` config/discovery and its docs-only tests. Confirm each
   dependency and helper is not used elsewhere before removal.
5. **Build/CI/developer guidance** — remove docsgen Makefile and CI steps;
   update README, project/agent architecture instructions, API documentation
   skill/rule, and any active docs workflow to point to OpenAPI YAML and its
   validation rather than the Markdown generator. Preserve unrelated docs under
   `docs/`.
6. **Validate** — run focused gateway/OpenAPI tests, `go test ./...`,
   `go vet ./...`, `go build ./...`, `gofmt -l .`, `git diff --check`, and
   applicable Make/CI checks after their docsgen references are replaced.

### Must not change

- Runtime API route paths/methods and authentication/authorization behavior.
- `gateway.serveAPI`, `serveTelegram`, `requireAuth`, permissions, handler
  validation and business logic, except small docs-only dispatch wiring.
- Admin panel routing/assets or unrelated `docs/` guides.
- Any secret values or real credentials in examples.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `internal/gateway/scalar_docs_test.go` | `TestScalarDocsAndOpenAPIArePublicWithoutOpeningTheAPI` | Requires Scalar at `/docs`, public `/docs/` and YAML spec with correct content type, and a protected Telegram route to remain 401 without credentials. | FAIL (expected behavior absent) | `go test ./internal/gateway -run '^TestScalarDocsAndOpenAPIArePublicWithoutOpeningTheAPI$' -count=1` |

## F. Red-phase evidence

- Command: `go test ./internal/gateway -run '^TestScalarDocsAndOpenAPIArePublicWithoutOpeningTheAPI$' -count=1`
- Exit code: `1`
- Failure excerpt:
  ```
  GET /docs body does not initialize Scalar from "Scalar"
  GET /docs body does not initialize Scalar from "/docs/openapi.yaml"
  GET /docs/openapi.yaml without credentials: status = 404
  GET /docs/openapi.yaml content type = "text/html; charset=utf-8", want YAML
  ```
- Why the failures are genuine Red:
  - The current public Markdown renderer returns HTML at `/docs`, but has no
    Scalar UI.
  - It only publishes Markdown paths, so the required OpenAPI YAML route
    currently returns 404 rather than a public YAML document.
  - The protected API assertion passes: anonymous `/api/v1/telegram/official/health`
    is still rejected. This is the existing behavior to preserve.
- Environment/unrelated failures: none observed in the focused test.

## G. Implementation instructions

1. Verify explicit approval names `.agents/handoffs/scalar-openapi-docs.md`.
   Without it, stop and report `AWAITING_APPROVAL`.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this file, and
   `.agents/skills/tdd-go/SKILL.md`, plus the API documentation skill as updated.
3. Confirm baseline and working tree are sane; rerun the Red test and compare.
4. Implement §D in order; preserve all API contracts/security.
5. Run §H validation and record actual outcomes in §I and §J.

## H. Validation

- Targeted: `go test ./internal/gateway -run 'ScalarDocs|Docs' -count=1`
- Regression: `go test ./... -count=1`
- Static: `gofmt -l .`, `go vet ./...`, `go build ./...`, `git diff --check`
- Documentation: OpenAPI/YAML structure and reference tests; remove obsolete
  docsgen CI/Make checks rather than leaving a competing documentation system.
- Done when: all §B acceptance criteria are met and the actual results are
  recorded; no claim of live/reverse-proxy testing without performing it.

## I. Progress

- [x] Discovery completed
- [x] Plan written
- [x] Tests written (§E)
- [x] Red verified (§F)
- [x] Approved by user
- [x] Implementation started
- [x] Targeted tests passed
- [ ] Regression tests passed
- [x] Validation run complete; unresolved suite failures recorded below

## J. Final notes

Implemented Scalar and a 97-operation OpenAPI route inventory. Focused
OpenAPI/Scalar tests, appconfig/CLI/runtime tests, `go vet ./...`,
`go build ./...`, and `git diff --check` pass. Full `go test ./... -count=1`
fails in unrelated gateway authorization, automation/channel/send/publish
tests and gotd media tests; the baseline is not conclusively established.
Additionally, some operation-specific response `data` schemas and request
bodies remain generic where their exact shape was not established from a typed
DTO. The spec calls this out rather than claiming complete field-level
coverage. These gaps mean the full §B contract-fidelity and clean-suite
acceptance criteria are not yet met; status remains `BLOCKED` pending
completion/triage. Global `gofmt -l .` reports six unchanged files outside
this change; every changed Go file is formatted. No live reverse-proxy or
browser verification was done. No API authentication or business behavior
was intentionally changed.

Follow-up fix: the first Scalar HTML used a custom element that the standalone
bundle did not mount. It now uses the documented `script#api-reference`
`data-url` bootstrap with the standalone bundle pinned to 1.83.0. The focused
Scalar regression test and `go build ./cmd/telesync` pass; a live browser check
is still unavailable.
