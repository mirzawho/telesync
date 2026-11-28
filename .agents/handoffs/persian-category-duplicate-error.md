---
task_id: persian-category-duplicate-error
title: Localize duplicate-category conflict message to Persian
status: AWAITING_APPROVAL
created: 2026-11-28
updated: 2026-11-28
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: not_requested
---

# Localize duplicate-category conflict message to Persian

## A. Metadata

Preparation only. The worktree already contains approved/in-progress category
ownership changes and extensive unrelated work; preserve them.

## B. Requirements

### Problem

Duplicate category creation currently returns the English message
`A category with that name already exists.` The user wants this message in
Persian.

### Desired behavior

- Duplicate category create/update errors return
  `دسته‌ای با این نام از قبل وجود دارد.`
- The response remains HTTP 409 with code `conflict`; only the message changes.

### Acceptance criteria

- [ ] A duplicate category create returns the exact Persian message.
- [ ] Duplicate update errors use the same Persian message.
- [ ] HTTP status, error code, and response shape remain unchanged.

### Out of scope

- Translating other API errors.
- General Accept-Language negotiation or an i18n framework.
- Changing category uniqueness, storage, or ownership behavior.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `internal/gateway/categories.go` | `categoryWriteError()` maps `ErrDuplicateName` to 409 and currently supplies the English message. |
| `internal/gateway/categories_test.go` | `TestCreateCategoryRejectsADuplicateName` checks duplicate HTTP behavior; added the exact-message assertion. |

### Symbols and contracts

- `Server.categoryWriteError()` handles duplicate errors from create and update
  and emits `CodeConflict`.
- The response already contains `error.code`, `error.message`, and
  `error.request_id`; no shape change is required.

### Dependencies and call paths

- POST/PUT category handler → `categoryWriteError()` →
  `ErrDuplicateName` → HTTP 409 JSON error.

### Graphify findings

- `graph_stats`: 12,408 nodes, 57,031 edges, 32 communities.
- Targeted call-context query connected `categoryWriteError()` to the category
  create/update handlers.
- Graph freshness against the dirty worktree is unverified; relevant source and
  tests were checked directly.

### Constraints that apply

- Preserve the current HTTP status, code, response shape, and safe error
  handling.
- Behavior-first Go test; no route, schema, or OpenAPI shape change is expected.
- Do not change production code before explicit approval of this handoff.

### Unknowns / risks

- There is no general language-negotiation mechanism. This request is specifically
  to return Persian for this duplicate-category error, independent of the
  supplied `Accept-Language` preferences.

## D. Implementation plan

1. **`internal/gateway/categories.go`** — replace only the duplicate-category
   message with the requested Persian text; preserve status and code.
2. **`internal/gateway/categories_test.go`** — keep the exact-message assertion
   and verify duplicate create/update still return 409 `conflict`.

### Must not change

- Category route, status, error code, JSON envelope, or any other error message.
- Existing dirty source or generated files outside this scope.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `internal/gateway/categories_test.go` | `TestCreateCategoryRejectsADuplicateName` | Confirms duplicate create remains 409/conflict and asserts the Persian message. | FAIL (genuine Red with overlay; standard command is blocked by an unrelated untracked hardware test) | `go test -overlay /private/var/folders/bf/3vs5mcfd79b4gpgd0qxln7dw0000gn/T/opencode/category-red-overlay/overlay.json ./internal/gateway -run '^TestCreateCategoryRejectsADuplicateName$' -count=1` |

## F. Red-phase evidence

- Standard command:
  `go test ./internal/gateway -run '^TestCreateCategoryRejectsADuplicateName$' -count=1`
- Standard command is blocked during compilation by the pre-existing
  untracked `internal/gateway/stats_hardware_expanded_test.go`, which refers to
  missing `NetworkCounters`, `NetworkCounterSnapshot`, and
  `NetworkInterfaceCounter`.
- A temporary Go overlay replaces only that unrelated test file; no production
  or unrelated source was changed.
- Command:
  `go test -overlay /private/var/folders/bf/3vs5mcfd79b4gpgd0qxln7dw0000gn/T/opencode/category-red-overlay/overlay.json ./internal/gateway -run '^TestCreateCategoryRejectsADuplicateName$' -count=1`
- Exit code: `1` (expected assertion failure).
- Failure excerpt:
  ```
  --- FAIL: TestCreateCategoryRejectsADuplicateName
      categories_test.go:342: message = "A category with that name already exists.", want Persian duplicate-name message
  ```
- This is a genuine Red: the test compiles, and the existing status/code
  assertions pass; only the requested message assertion fails.

## G. Implementation instructions

1. Verify the user explicitly approved this handoff by name. Otherwise stop.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this handoff,
   and `.agents/skills/tdd-go/SKILL.md`.
3. Confirm the baseline and inspect the dirty diff; preserve all existing work.
4. Re-run the §F Red command, implement §D, and run focused tests.
5. Record actual validation results in §I and §J.

## H. Validation

- Targeted: focused duplicate-category test and related category gateway tests,
  using the narrow overlay only if the unrelated compile blocker remains.
- Regression: `go test ./internal/gateway -count=1` (record existing dirty-tree
  failures accurately).
- Static: changed Go files formatted; `go build ./...`; `git diff --check`.
- Done when all §B criteria pass and actual results are recorded.

## I. Progress

- [x] Discovery completed
- [x] Plan written
- [x] Tests written (§E)
- [x] Red verified (§F)
- [ ] Approved by user
- [ ] Implementation started
- [ ] Targeted tests passed
- [ ] Regression tests passed
- [ ] Validation complete → status `DONE`

## J. Final notes

Preparation only. Added one assertion to an already-dirty gateway test file;
production code remains unchanged for this request. Await explicit approval
naming this handoff.
