---
task_id: category-name-owner-isolation
title: Allow category names to repeat across isolated owners
status: VERIFYING
created: 2026-11-28
updated: 2026-11-28
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-28)
---

# Allow category names to repeat across isolated owners

## A. Metadata

See frontmatter. This handoff was prepared against a dirty working tree.
Preserve all unrelated and in-progress changes.

## B. Requirements

### Problem

The categories API filters lists by `owner_user_id`, but SQLite still enforces
the original global `UNIQUE(name)` constraint. An owner can therefore receive an
empty list and still get `409 conflict` when creating a name used only by a
different, invisible owner.

### Desired behavior

- Category names are unique ignoring case within one owner, not across isolated
  owners.
- Different owners can create categories with the same name and see only their
  own rows.
- Existing same-owner duplicate detection and ownerless/operator behavior are
  preserved, including retaining category rows when a user is deleted.

### Acceptance criteria

- [x] The new cross-owner HTTP regression passes: both owners can create the
  same name and the second owner initially lists no first-owner category.
- [x] Duplicate names within one owner still return `409 conflict`.
- [x] Existing categories and all referencing assignments/permissions/site
  category links survive the schema migration, and deleting an owner does not
  fail because its categories now share names with the operator scope.
- [x] Focused category store/gateway tests and relevant migration tests pass.

### Out of scope

- Changing category visibility or authorization rules.
- Exposing hidden category names or IDs in conflict responses.
- Changing route/request/response shapes.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `internal/gateway/categories.go` | Owner-aware create/list and duplicate-error mapping. |
| `internal/gateway/categories_test.go` | HTTP contract tests; added the failing cross-owner regression. |
| `internal/channelstore/categories.go` | Owner-scoped store methods; maps SQLite unique violations to `ErrDuplicateName`. |
| `internal/channelstore/migrate.go` | Migration v2 creates global `UNIQUE(name)`; v24 adds nullable `owner_user_id`. |
| `docs/openapi.yaml` | Standalone API contract; currently uses generic category-route descriptions. |
| `.agents/memory/DECISIONS.md` | D33 records global case-insensitive uniqueness; resource ownership behavior is also present in the current worktree. |

### Symbols and contracts

- `Server.createCategory()` calls `CreateCategoryForOwner` when available.
- `Server.visibleCategories()` lists through `ListCategoriesForOwner`.
- `Store.CreateCategoryForOwner()` inserts the owner ID but still hits the
  global unique constraint.
- `Store.ListCategoriesForOwner()` filters categories by owner, so a colliding
  category can be invisible to the caller.
- `categoryWriteError()` maps `ErrDuplicateName` to HTTP 409.

### Dependencies and call paths

- `POST /api/v1/local/categories` → owner-aware gateway create → SQLite insert
  → global unique-name constraint → `ErrDuplicateName` → HTTP 409.
- `GET /api/v1/local/categories` → owner-aware list → `owner_user_id` filter →
  empty list for the other owner.

### Graphify findings

- `graph_stats` returned 12,408 nodes, 57,031 edges, and 32 communities.
- Targeted queries linked the category HTTP handler, owner-aware store methods,
  category tests, and SQLite schema.
- Graph freshness against the dirty working tree is unverified; source was
  inspected directly. Graphify output/cache files are pre-existing/untracked and
  must be preserved.

### Constraints that apply

- Preserve owner isolation, category authorization, existing assignments and
  dependent records.
- Schema changes require a new migration; never edit an applied migration.
- Behavior-first Go tests; do not change production code before approval of
  this handoff.
- Route and payload shapes remain unchanged, but the documented uniqueness
  behavior must be updated in `docs/openapi.yaml` and its contract test.

### Unknowns / risks

- SQLite cannot drop the table-level unique constraint directly. The
  implementation must safely rebuild the category schema and preserve all
  referencing tables/foreign keys (including channel assignments, WordPress
  category links, and category permission rows). Verify the exact current
  migration version before selecting the next version.
- D33 documents globally unique names; implementation should update that
  decision to owner-scoped uniqueness and state the ownerless/operator rule.
- The dirty working tree includes in-progress changes to these source/test files
  and extensive unrelated generated/test work; changes must be additive and
  narrowly scoped.

## D. Implementation plan

1. **`internal/channelstore/migrate.go`** — add a new migration after the actual
   latest migration. Replace the global unique constraint with a
   case-insensitive owner-scoped unique constraint/index. Persist the original
   name scope separately from nullable ownership so deleting a user can retain
   categories without moving their unique-name scope or violating the new
   constraint. Preserve every category row and all dependent rows/foreign-key
   behavior.
2. **`internal/channelstore/categories.go`** — ensure owner-scoped create/update
   duplicate checks and SQLite errors match the new constraint; preserve
   ownerless operator semantics.
3. **`internal/channelstore/categories_test.go`** — add migration-preservation
   and owner-scoped uniqueness tests, including same-owner rejection and
   cross-owner acceptance.
4. **`docs/openapi.yaml` and its contract test** — document owner-scoped,
   case-insensitive name uniqueness.
5. **`.agents/memory/DECISIONS.md`** — supersede/update D33 for scoped
   uniqueness; update `STATE.md` and append `LOG.md` with verified results.

### Must not change

- Category route paths, payloads, response envelopes, and permission checks.
- Existing category IDs, assignments, WordPress category links, permission
  assignments, and unrelated migrations.
- Any pre-existing dirty source or generated files outside this scope.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `internal/gateway/categories_test.go` | `TestCategoryNamesCanBeReusedAcrossOwners` | Owner A's hidden category must not reserve its name in owner B's isolated list/create namespace; same-owner duplicates remain 409. | PASS (overlay excludes only unrelated untracked hardware test) | `go test -overlay /private/var/folders/bf/3vs5mcfd79b4gpgd0qxln7dw0000gn/T/opencode/category-red-overlay/overlay.json ./internal/gateway -run '^TestCategoryNamesCanBeReusedAcrossOwners$' -count=1` |
| `internal/channelstore/categories_test.go` | `TestCategoryNamesAreUniqueWithinOwner` | Store accepts duplicate names across owners, rejects same-owner create/update duplicates, and allows cross-owner rename. | PASS (overlay excludes only unrelated untracked hardware test) | `go test -overlay /private/var/folders/bf/3vs5mcfd79b4gpgd0qxln7dw0000gn/T/opencode/category-red-overlay/overlay_channelstore.json ./internal/channelstore -run '^TestCategoryNamesAreUniqueWithinOwner$' -count=1` |
| `internal/channelstore/category_name_scope_migration_test.go` | `TestCategoryNameScopeMigrationPreservesReferencesAndScopesUniqueness` | Preserves category fields and all dependent references; validates foreign keys, scoped uniqueness, and owner deletion. | PASS (overlay excludes only unrelated untracked hardware test) | `go test -overlay /private/var/folders/bf/3vs5mcfd79b4gpgd0qxln7dw0000gn/T/opencode/category-red-overlay/overlay_channelstore.json ./internal/channelstore -run '^TestCategoryNameScopeMigrationPreservesReferencesAndScopesUniqueness$' -count=1` |
| `docs/openapi_test.go` | `TestOpenAPICategoryNameUniquenessIsOwnerScoped` | Public API documentation states case-insensitive name uniqueness is within the caller's owner scope. | PASS | `go test ./docs -run '^TestOpenAPICategoryNameUniquenessIsOwnerScoped$' -count=1` |

## F. Red-phase evidence

- Standard command:
  `go test ./internal/gateway -run '^TestCategoryNamesCanBeReusedAcrossOwners$' -count=1`
- Standard command result: blocked at compile by pre-existing
  `internal/gateway/stats_hardware_expanded_test.go`, which refers to missing
  `HardwareResourceSample.NetworkCounters`, `NetworkCounterSnapshot`, and
  `NetworkInterfaceCounter`.
- To isolate that unrelated test without modifying it, a temporary Go overlay
  maps only that file to an empty `gateway_test` package. Overlay files are in
  `/private/var/folders/bf/3vs5mcfd79b4gpgd0qxln7dw0000gn/T/opencode/category-red-overlay/`.
- Command:
  `go test -overlay /private/var/folders/bf/3vs5mcfd79b4gpgd0qxln7dw0000gn/T/opencode/category-red-overlay/overlay.json ./internal/gateway -run '^TestCategoryNamesCanBeReusedAcrossOwners$' -count=1`
- Exit code: `1` (expected behavior failure).
- Failure excerpt:
  ```
  --- FAIL: TestCategoryNamesCanBeReusedAcrossOwners
      categories_test.go:148: other create = 409: {"error":{"code":"conflict","message":"A category with that name already exists.",...}}, want 201
  ```
- Why this is a genuine Red:
  - The test creates the same Persian category name for two separate accounts.
    The second account's list is empty, but create returns 409 due to the
    database-wide constraint.
- Environment/unrelated failures: the normal focused command is blocked by the
  unrelated untracked hardware test described above; the overlay run reaches
  the intended assertion and confirms Red.

## G. Implementation instructions

1. Verify the user explicitly approved this handoff by name. Otherwise stop.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this handoff,
   and `.agents/skills/tdd-go/SKILL.md`.
3. Confirm the baseline commit and inspect the current dirty diff before editing;
   preserve all existing user work.
4. Re-run the recorded Red test. Continue with migration and tests in §D.
5. Run §H validation and record actual outcomes in §I and §J.

## H. Validation

- Targeted: category store uniqueness/migration tests and
  `TestCategoryNamesCanBeReusedAcrossOwners`; include existing duplicate tests.
- Regression: `go test ./internal/channelstore ./internal/gateway -count=1`
  (use a narrow overlay only if the known unrelated test compile blocker still
  applies).
- Static: changed Go files formatted; `git diff --check`; `go build ./...`.
- Done when all §B acceptance criteria are verified and actual results are
  recorded below.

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

Implemented migration v31 with a persistent `name_scope_user_id`; this immutable
scope keeps user deletion from moving retained categories into the operator
name scope. The existing `owner_user_id` still controls visibility. Targeted
category and OpenAPI tests pass. Full channelstore tests pass with an overlay
excluding only the unrelated untracked hardware test. Full gateway/docs/
repository validation remains blocked or red on dirty-tree API fixtures; those
results are not proven clean-baseline failures. See `.agents/memory/STATE.md`
and `.agents/memory/LOG.md`.
