---
task_id: global-backend-cors
title: Allow global cross-origin requests through the backend
status: VERIFYING
created: 2026-11-28
updated: 2026-11-28
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-28)
---

# Allow global cross-origin requests through the backend

## A. Metadata

This handoff is approved by the user on 2026-11-28.

## B. Requirements

### Problem

The gateway currently returns responses without CORS headers and routes
preflight `OPTIONS` through normal routing/authentication. Browser clients from
other origins therefore cannot reliably call the API or access media responses.

### Desired behavior

- Apply one CORS middleware around the entire handler returned by
  `gateway.New`, before `Server.ServeHTTP` dispatches, authenticates, validates,
  or serves panel/docs/media routes.
- Accept every origin with `Access-Control-Allow-Origin: *`, and never emit
  `Access-Control-Allow-Credentials`.
- Permit GET, POST, PUT, PATCH, DELETE, HEAD, and OPTIONS; permit arbitrary
  request headers including `Authorization`, `Content-Type`,
  `Idempotency-Key`, and custom names. Explicitly permit `Authorization`.
- Expose `X-Request-Id`, `Content-Disposition`, `Content-Range`,
  `Idempotent-Replay`, and `Retry-After`; set preflight max age to 86400.
- Return 204 for valid preflight requests before auth, route lookup, or body
  validation. Preserve normal authorization and route behavior for non-preflight
  requests.
- Keep this default independent of environment and origin configuration.
- Document the global behavior in `docs/openapi.yaml`.

### Acceptance criteria

- [x] CORS headers exist on successful, unauthorized, validation, not-found,
  method-error, panel/docs, and media/stream responses.
- [x] Valid preflight on API/auth/admin paths returns 204 without credentials
  or body parsing, with requested methods/headers accepted and max age 86400.
- [x] Any origin works; Bearer auth continues to be required by protected
  handlers; no credentials response header is sent.
- [x] CORS behavior is described in the standalone OpenAPI document.
- [x] Focused tests, OpenAPI contract tests, `go test ./...`, `go vet ./...`,
  and `go build ./...` were run; see §J for outcomes.

### Out of scope

- Changing authentication, authorization, permissions, route behavior, frontend
  code, deployment origin policy, or reverse-proxy configuration.
- Adding a CORS dependency or an origin allowlist.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `internal/gateway/gateway.go` | `New` constructs the public handler; `Server.ServeHTTP` dispatches health, docs, login, API, panel, and not-found responses. |
| `internal/gateway/auth.go` | `requireAuth` and authentication path; preserve for ordinary requests. |
| `internal/gateway/panel.go` | Serves panel routes under optional `AdminBasePath`. |
| `internal/gateway/media_stream_test.go` | Existing streamed-media test seam and `streamEnv`. |
| `internal/gateway/cors_test.go` | New behavior-first regression tests; currently fail as expected when run with a temporary Go overlay to work around a separate dirty-tree compile blocker. |
| `internal/runtime/runtime.go` | Installs `gateway.New(...)` as `http.Server.Handler`. |
| `docs/openapi.yaml` | Standalone OpenAPI contract served by `/docs/openapi.yaml`. |
| `internal/gateway/scalar_docs_test.go` | Existing public docs and root-path contract tests. |

### Symbols and contracts

- `gateway.New(gateway.Config) http.Handler` currently returns `*Server`.
- `(*Server).ServeHTTP` handles all gateway paths and its normal response/error
  headers. It currently has no CORS handling.
- `runtime.RunDaemon` assigns the returned handler to `http.Server.Handler`.
- Existing gateway test helpers `newEnv`, `streamEnv`, and `env.session` allow
  direct user-visible handler and streaming tests.

### Dependencies and call paths

- Runtime → `gateway.New` → `Server.ServeHTTP` → route dispatch → auth/handler.
- Runtime → `gateway.New` → `http.Server.Handler`.
- Media path → gateway handler → fake/real worker stream → response writer.
- Planned shape: `gateway.New` returns a standard-library middleware wrapping
  the existing `Server`, so preflight handling runs before dispatch and normal
  responses (including errors/streams) receive CORS headers without route-local
  changes.

### Graphify findings

- Graph stats returned 12,408 nodes, 57,031 edges, 32 communities, 92%
  extracted. A targeted call-context query located `Server.ServeHTTP`,
  `gateway.New`, auth, and handler nodes.
- The saved graph was modified in the existing working tree; freshness against
  the baseline commit is not independently established. Source reads are the
  authority for the findings above.

### Constraints that apply

- `AGENTS.md` mandates prepare → Red → handoff → stop; implementation needs
  explicit user approval naming this handoff.
- Use standard-library middleware, preserve authorization and route behavior,
  update `docs/openapi.yaml` for the public behavior, and do not change
  unrelated code.
- Existing worktree is extensively modified/untracked. Do not overwrite,
  revert, regenerate, or “clean up” any of it.

### Unknowns / risks

- No repository reverse-proxy CORS directives were found in the config/document
  search. A separately managed proxy may still add or overwrite CORS headers;
  deployment topology is unknown.
- Full-package test execution currently fails to compile because the existing
  untracked `internal/gateway/stats_hardware_expanded_test.go` refers to absent
  `HardwareResourceSample.NetworkCounters`, `NetworkCounterSnapshot`, and
  `NetworkInterfaceCounter`. Do not edit that unrelated test as part of this
  task.
- Confirm the browser-compatible handling of arbitrary requested headers:
  wildcard header syntax alone does not authorize `Authorization`; ensure the
  final allow-header response explicitly covers it while supporting custom
  names.

## D. Implementation plan

1. `internal/gateway/gateway.go` — add a standard-library global CORS wrapper
   around the `Server` returned by `New`. Set wildcard origin, explicit
   permitted methods and exposed headers, max-age, and allowed headers (including
   Authorization); do not set credentials. Intercept valid preflight before
   dispatch/auth/body validation and return 204. Do not duplicate route-local
   headers.
2. `internal/gateway/cors_test.go` — keep the existing regressions and expand
   where needed for error response classes and successful/non-successful
   representative routes. Ensure protected requests without a token still fail
   with their existing status and streamed media still transfers its body.
3. `docs/openapi.yaml` — amend the API description with global wildcard CORS,
   allowed methods/headers, exposed response headers, preflight behavior/max-age,
   and the absence of credentials support.
4. Run the focused tests, docs/OpenAPI tests, broader Go tests, vet, and build.
   Record unrelated baseline blockers without changing those files.

### Must not change

- Authentication/authorization handlers or permission checks.
- Media handlers/stream semantics, route registration, frontend, or API
  response contracts other than CORS response headers.
- Proxy/deployment configuration or generated documentation/pages.
- Any pre-existing dirty or untracked files except the handoff, memory notes,
  and the new CORS regression test.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `internal/gateway/cors_test.go` | `TestCORSPreflightIsGlobalAndUnauthenticated` | Arbitrary origin, login/protected/admin-prefix paths, no auth/body validation, methods/headers/max-age | FAIL (expected; CORS absent) | `go test ./internal/gateway -run TestCORS -count=1` |
| `internal/gateway/cors_test.go` | `TestCORSHeadersCoverSuccessAndErrorsWithoutChangingAuthorization` | Bearer success, unauthorized, 400, 404, 405, response headers | PASS with temporary overlay | same |
| `internal/gateway/cors_test.go` | `TestCORSHeadersCoverMediaStreamingResponse` | Streamed media body and CORS response headers | PASS with temporary overlay | same |
| `internal/gateway/cors_test.go` | `TestCORSHeadersCoverPanelDocsAndServerErrors` | Panel/docs success and 403/429/500 response headers | PASS with temporary overlay | same |
| `docs/cors_openapi_test.go` | `TestOpenAPIDocDescribesGlobalCORSBehavior` | Ensures standalone contract documents wildcard, methods, headers, expose list, preflight/max-age, no credentials | PASS | `go test ./docs -run '^TestOpenAPIDocDescribesGlobalCORSBehavior$' -count=1` |
| `internal/gateway/scalar_docs_test.go` | `TestScalarDocsAndOpenAPIArePublicWithoutOpeningTheAPI` | Existing docs remain public while API stays protected | Not run in this preparation | `go test ./internal/gateway -run 'ScalarDocs|OpenAPI' -count=1` |

## F. Red-phase evidence

- Standard command: `go test ./internal/gateway -run 'TestCORS' -count=1`
- Exit code: `1` before tests execute because unrelated untracked
  `internal/gateway/stats_hardware_expanded_test.go` does not compile against
  the current channelstore types:
  ```
  unknown field NetworkCounters in struct literal of type channelstore.HardwareResourceSample
  undefined: channelstore.NetworkCounterSnapshot
  undefined: channelstore.NetworkInterfaceCounter
  ```
- Isolated Red command: same package/test selection with a temporary Go
  `-overlay` substituting only that unrelated untracked test file with
  `package gateway_test`; the source tree was not changed by the overlay.
- Isolated command exit code: `1`, with the CORS assertions failing because
  preflight returns normal router statuses (405/401), and success/error/media
  responses lack `Access-Control-Allow-Origin` and exposed headers.
- Why genuine Red: test code compiles and reaches assertions; the current gateway
  does not have global CORS behavior. Authorization assertions continue to
  confirm the existing unauthorized status.
- Environment/unrelated failure: the unmodified standard command is blocked by
  the pre-existing missing hardware test contracts above. The overlay Red is
  useful behavioral evidence, not a claim that the package builds cleanly.

## G. Implementation instructions

1. Verify explicit user approval naming
   `.agents/handoffs/global-backend-cors.md`; otherwise stop.
2. Read the implement-handoff workflow, this handoff, and named API
   documentation/TDD skills. Check `git status` and preserve the dirty tree.
3. Re-run the §F Red command. If the unrelated compile blocker persists, use the
   temporary overlay only to execute the focused behavior tests and report both
   outcomes.
4. Implement §D in order without changing existing unrelated files.
5. Record test and validation results in §I/§J and update STATE/LOG.

## H. Validation

- Targeted: `go test ./internal/gateway -run 'TestCORS|ScalarDocs|OpenAPI' -count=1`
- Docs contract: `go test ./docs ./internal/gateway -run 'OpenAPI|ScalarDocs' -count=1`
- Regression: `go test ./...`
- Static/build: `gofmt -l <changed Go files>`, `go vet ./...`, `go build ./...`
- Done when CORS criteria in §B are met, authorization remains intact, docs
  describe the behavior, and actual verification outcomes are recorded.

## I. Progress

- [x] Discovery completed
- [x] Plan written
- [x] Tests written (§E)
- [x] Red verified (§F)
- [x] Approved by user
- [x] Implementation started
- [x] Targeted tests passed (using the documented temporary overlay for gateway)
- [ ] Regression tests passed
- [ ] Validation complete → status `DONE`

## J. Final notes

Implemented global standard-library middleware in `gateway.New` wrapping
`Server`; it sets CORS response headers before dispatch and handles valid
preflight before authentication/routing. It permits requested custom headers
with explicit Authorization, lists the requested methods and exposed headers,
sets 86400 max-age, and never enables credentials. The standalone OpenAPI
description and focused contract test were updated.

Focused gateway CORS and Scalar-doc tests pass with a temporary Go overlay
substituting only the unrelated untracked
`internal/gateway/stats_hardware_expanded_test.go` (which otherwise prevents
package compilation). The CORS OpenAPI test passes. The normal combined docs /
gateway command is not green: it hits that missing hardware-test API, existing
canonical local-channel path assertions, and hardware-totals contract failures.
`go test ./...` is not green due to missing hardware counter APIs in dirty
untracked tests, workflow fixtures lacking required names, the same OpenAPI
failures, and a gotd sticker readback failure. `go vet ./...` is blocked by the
same missing test APIs. `go build ./...`, scoped `gofmt -l`, and `git diff
--check` pass. No external reverse-proxy CORS configuration was discoverable;
separately managed proxy behavior remains unknown. Handoff remains `VERIFYING`
because full regression/vet are blocked by the pre-existing dirty tree.
