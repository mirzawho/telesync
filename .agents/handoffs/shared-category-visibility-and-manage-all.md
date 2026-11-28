---
task_id: shared-category-visibility-and-manage-all
title: Share category reads and add manage-all permission
status: VERIFYING
created: 2026-11-28
updated: 2026-11-28
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-28)
---

# Share category reads and add manage-all permission

## A. Metadata

Preparation only. The worktree already contains substantial in-progress work,
including the approved category name-scope change. Preserve it all.

## B. Requirements

### Problem

Categories are currently owner-filtered in the API. A user with
`categories.view` sees only their own categories, cannot use another user's
category on their own channel, and receives 404 for another owner's category.
The administrator permission panel has no separate permission for managing
every user's categories.

### Desired behavior

- Keep `categories.view` as the gate for reading categories. A user with it can
  list and read every user's categories.
- A category owner can update and delete their own categories.
- A non-owner cannot update or delete a category unless they have the new
  `categories.manage_all` permission. This permission grants no extra rights
  beyond category management.
- `categories.manage_all` requires `categories.view`, consistent with the
  existing global permission dependency rule.
- Users with `categories.view` can use any visible category on channels they
  themselves may access.
- Reading a shared category must not expose other users' private channels:
  `/categories/{id}/channels` continues to return only channels the caller may
  see.
- The API reports per-category `can_manage` so the panel offers edit/delete
  only when the server authorizes them. Category creation remains gated by
  `categories.create`.

### Acceptance criteria

- [ ] `categories.view` users see categories created by other users in list,
  detail, channel category selection, and may assign them to their own channels.
- [ ] A non-owner without `categories.manage_all` gets 403 for update/delete;
  the owner can update/delete their own category.
- [ ] A user with `categories.manage_all` and `categories.view` can update and
  delete another user's category.
- [ ] The permission is accepted, persisted, returned, and shown as
  «مدیریت همه دسته‌بندی‌ها» in the administrator permission editor and report.
- [ ] Create controls require `categories.create`; per-row edit/delete controls
  follow `can_manage`.
- [ ] Category member listing remains scoped to the caller's own channels.
- [ ] OpenAPI describes the permission and `can_manage` response field.

### Out of scope

- Removing the `categories.view` gate or granting it to every account.
- Changing category name uniqueness by owner, or changing the `categories.create`
  permission's creation behavior.
- Exposing category owners' user IDs or another owner's channels.
- General permission redesign or new routes.

## C. Code discovery

### Verified facts

- Graphify was queried first: `graph_stats` returned 12,408 nodes, 57,031
  edges, 32 communities. Targeted call-context queries located category
  visibility, owner-scoped store methods, the global permission registry, and
  the administrator permission editor. Graph freshness against the dirty
  worktree is unverified; source files were checked directly.
- `internal/gateway/categories.go` routes list/read through `visibleCategories`,
  `getCategoryForActor`, and `categoryAction`. The current list helper
  `listCategoriesForOwner` calls `ListCategoriesForOwner`, which hides other
  owners even when the authorizer has global `categories.view`.
- `categoryAction` currently scopes the lookup to the caller, then permits any
  authenticated owner-scoped write. `updateCategory`/`deleteCategory` use the
  owner-scoped store methods.
- `internal/channelstore/categories.go` exposes `Category.OwnerUserID`,
  `GetCategoryForOwner`, `ListCategoriesForOwner`, and owner/unscoped update and
  delete methods. Unscoped mutations already support service/operator calls.
- `internal/gateway/local_channels.go` checks category visibility before
  assigning category IDs to an authorized channel. A global categories view
  therefore enables shared categories on the caller's own channels.
- `internal/channelstore/category_channels.go` filters category-member rows to
  Telegram accounts owned by the caller. Keep that isolation unchanged.
- `internal/channelstore/permission.go` has global permission registration and
  the `Authorizer`; `internal/gateway/users.go:requireViewForManage` enforces
  view dependencies.
- `web/apps/web/app/lib/admin-permissions.ts` defines labels, dependencies,
  normalization, and permission report groups. The categories tab's permission
  group is in `web/apps/web/app/components/administrators/permissions-dialog.tsx`.
- `web/apps/web/app/routes/_panel/categories.tsx` currently uses
  `me.access.categories` for both creation and every row's actions. Verified
  `me.access.categories` is `categories.view`, not `categories.create`.
  Split those capabilities and use per-row `can_manage`.
- `docs/openapi.yaml` documents category operations and response schemas;
  adding `can_manage` and a permission requires updating this contract and
  contract tests.
- Clarification from the user: preserve `categories.view` as the read gate;
  expand what users holding it can read to all categories.

### Test seams and Red evidence

- Gateway tests use real SQLite through `accountEnv` in
  `internal/gateway/categories_test.go`.
- `TestCategoriesAreReadableByAllViewersButWritableOnlyByOwner` checks shared
  reads, per-row `can_manage`, owner-only writes, and 403 for another owner.
- `TestManageAllCategoriesCanUpdateAndDeleteAnotherOwnersCategory` checks the
  new override through real API and SQLite.
- `TestUserCanUseAnotherOwnersCategoryOnTheirOwnChannel` covers category use
  through the existing channel route.
- `TestManageAllCategoriesPermissionRequiresCategoryView` covers permission
  validation and persistence through the users API.
- `web/apps/web/app/components/administrators/administrators.test.tsx` and
  `web/apps/web/app/lib/admin-permissions.test.ts` check that the new permission
  is selectable, labeled, reported, and depends on category view.
- The gateway overlay at
  `/private/var/folders/bf/3vs5mcfd79b4gpgd0qxln7dw0000gn/T/opencode/category-red-overlay/overlay.json`
  excludes only the unrelated untracked hardware test referencing missing
  APIs. Do not modify that test as part of this task.

### Unknowns / risks

- Existing dirty-tree OpenAPI and frontend source may have unrelated
  inconsistencies; validate only the scoped change and report broader failures
  honestly.
- `can_manage` is a new response field. Keep it a per-request capability result
  and do not reveal owner IDs.
- Same-name categories from different owners remain valid by the already
  approved owner-scoped uniqueness behavior; the UI must tolerate duplicate
  names.

## D. Implementation plan

1. **`internal/channelstore/permission.go` and tests** — register
   `categories.manage_all`; expose an explicit authorization query for it
   instead of treating `categories.create` as manage-all.
2. **`internal/gateway/users.go` and tests** — require `categories.view` for
   `categories.manage_all`; verify the permission is persisted and returned.
3. **`internal/gateway/categories.go` and handler tests** — list/read all
   categories for callers with global category view; resolve category rows
   without owner filtering for reads/writes; authorize writes only for the
   category owner, operator, or manage-all permission. Use unscoped store
   mutations only after manage-all authorization. Return `can_manage` computed
   from the authenticated caller on category responses.
4. **`internal/gateway/local_channels.go` and tests** — shared category view
   permits assignment on the caller's authorized channels; preserve member
   list channel-owner isolation.
5. **`web/apps/web/app/lib/types.ts`, `lib/admin-permissions.ts`,
   `components/administrators/permissions-dialog.tsx`, and tests** — add
   permission type/label/group/dependency/reporting.
6. **`web/apps/web/app/routes/_panel/categories.tsx` and tests** — use
   `categories.create` for create controls and `can_manage` for row actions.
7. **`docs/openapi.yaml` and contract tests** — describe shared category reads,
   owner/manage-all write authorization, `categories.manage_all`, and
   `can_manage`.
8. Update `.agents/memory/DECISIONS.md` if a new lasting authorization decision
   is recorded, then update `STATE.md` and append `LOG.md`.

### Must preserve

- `categories.view` remains mandatory for category reads; no implicit view
  right is created by ownership or manage-all.
- `categories.create` controls creation, not editing/deleting every category.
- Explicit channel/account ownership isolation and the user-scoped channel list
  returned by category member routes.
- HTTP routes, existing response envelope, category uniqueness scope, foreign
  keys, and all unrelated dirty/generated work.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `internal/gateway/categories_test.go` | `TestCategoriesAreReadableByAllViewersButWritableOnlyByOwner` | Shared list/read, per-row capability, and 403 for non-owner writes. | FAIL (missing `can_manage`; current list is owner-scoped) | `go test -overlay /private/var/folders/bf/3vs5mcfd79b4gpgd0qxln7dw0000gn/T/opencode/category-red-overlay/overlay.json ./internal/gateway -run '^TestCategoriesAreReadableByAllViewersButWritableOnlyByOwner$' -count=1` |
| `internal/gateway/categories_test.go` | `TestManageAllCategoriesCanUpdateAndDeleteAnotherOwnersCategory` | Manage-all permission permits another owner's edit/delete. | FAIL (permission not registered/persistable yet) | `go test -overlay /private/var/folders/bf/3vs5mcfd79b4gpgd0qxln7dw0000gn/T/opencode/category-red-overlay/overlay.json ./internal/gateway -run '^TestManageAllCategoriesCanUpdateAndDeleteAnotherOwnersCategory$' -count=1` |
| `internal/gateway/categories_test.go` | `TestCategoryNamesCanBeReusedAcrossOwners` | Confirms shared listing does not undo owner-scoped name uniqueness. | FAIL (list remains owner-scoped) | `go test -overlay /private/var/folders/bf/3vs5mcfd79b4gpgd0qxln7dw0000gn/T/opencode/category-red-overlay/overlay.json ./internal/gateway -run '^TestCategoryNamesCanBeReusedAcrossOwners$' -count=1` |
| `internal/gateway/category_channels_test.go` | `TestUserCanUseAnotherOwnersCategoryOnTheirOwnChannel` | Caller with categories.view can assign a category created by another user to their own channel. | FAIL (current scoped category lookup returns 404) | `go test -overlay /private/var/folders/bf/3vs5mcfd79b4gpgd0qxln7dw0000gn/T/opencode/category-red-overlay/overlay.json ./internal/gateway -run '^TestUserCanUseAnotherOwnersCategoryOnTheirOwnChannel$' -count=1` |
| `internal/gateway/users_test.go` | `TestManageAllCategoriesPermissionRequiresCategoryView` | New permission is recognized, requires view, and persists through the permission endpoint. | FAIL (currently unknown global permission) | `go test -overlay /private/var/folders/bf/3vs5mcfd79b4gpgd0qxln7dw0000gn/T/opencode/category-red-overlay/overlay.json ./internal/gateway -run '^TestManageAllCategoriesPermissionRequiresCategoryView$' -count=1` |
| `web/apps/web/app/components/administrators/administrators.test.tsx` | `category permissions offer manage-all separately from ordinary management` | Permission editor includes a separate manage-all option. | FAIL (no option rendered yet) | `node scripts/test-administrators.mjs` |
| `web/apps/web/app/lib/admin-permissions.test.ts` | `manage-all categories is selectable, reported, and depends on category view` | Permission draft preserves/labels the permission and applies view dependency. | FAIL (normalizer discards unknown permission) | `node scripts/test-administrators.mjs` |

## F. Red-phase evidence

- Focused category list/create test command:
  `go test -overlay /private/var/folders/bf/3vs5mcfd79b4gpgd0qxln7dw0000gn/T/opencode/category-red-overlay/overlay.json ./internal/gateway -run '^(TestCategoriesAreReadableByAllViewersButWritableOnlyByOwner|TestManageAllCategoriesCanUpdateAndDeleteAnotherOwnersCategory|TestCategoryNamesCanBeReusedAcrossOwners)$' -count=1`
- Exit code: `1` (expected missing behavior):
  - owner create response has no `can_manage`;
  - `categories.manage_all` is rejected by the store as unknown;
  - the second owner still sees an empty list.
- Permission API focused command:
  `go test -overlay /private/var/folders/bf/3vs5mcfd79b4gpgd0qxln7dw0000gn/T/opencode/category-red-overlay/overlay.json ./internal/gateway -run '^TestManageAllCategoriesPermissionRequiresCategoryView$' -count=1`
- Exit code: `1`; the unknown permission is rejected before category-view dependency validation.
- Shared category assignment command:
  `go test -overlay /private/var/folders/bf/3vs5mcfd79b4gpgd0qxln7dw0000gn/T/opencode/category-red-overlay/overlay.json ./internal/gateway -run '^TestUserCanUseAnotherOwnersCategoryOnTheirOwnChannel$' -count=1`
- Exit code: `1`; PUT returns 404 `No category has that id.` because category lookup is owner-scoped.
- Frontend command: `node scripts/test-administrators.mjs`; exit code `1`.
  Existing 30 tests pass; the two new assertions fail because the permission is
  absent from the category tab and permission normalizer.
- These are assertion/setup failures reaching the existing behavior, not
  compilation failures. No production code changed.

## G. Implementation instructions

1. Verify explicit user approval naming this handoff. Otherwise stop.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this handoff,
   `.agents/skills/tdd-go/SKILL.md`, `.agents/skills/telesync-admin-ui/SKILL.md`,
   and `.agents/skills/api-documentation/SKILL.md`.
3. Inspect the dirty diff and preserve unrelated work; rerun the Red tests.
4. Implement in small steps and keep Go/API/UI tests behavior-first.
5. Record actual focused, broader, build, and typecheck results in §I and §J.

## H. Validation

- Go targeted tests listed in §E using the existing narrow overlay if the
  unrelated untracked hardware test still prevents compilation.
- Relevant full packages: `go test ./internal/channelstore`,
  `go test ./internal/gateway` (record baseline/dirty-tree blockers honestly).
- Contract tests: `go test ./docs ./internal/gateway -run 'OpenAPI|ScalarDocs' -count=1`.
- Frontend: `node scripts/test-administrators.mjs`, relevant panel/category
  tests, `npm run typecheck` from `web/`.
- Static: gofmt changed Go files, `go build ./...`, scoped `git diff --check`.
- Done only when the §B behavior is implemented and all actual results are
  recorded; a sandbox or overlay exclusion must be disclosed.

## I. Progress

- [x] Discovery completed
- [x] Plan written
- [x] Tests written (§E)
- [x] Red verified (§F)
- [x] Approved by user
- [x] Implementation started
- [x] Targeted tests passed
- [x] Regression tests passed
- [ ] Validation complete → status `DONE`

## J. Final notes

User approved this handoff by name on 2026-11-28. Implementation is complete;
broader validation remains limited by the unrelated dirty-tree failures recorded
below. Preserve all pre-existing dirty files and generated assets.

## K. Implementation and validation results

- Registered `categories.manage_all`, made it require `categories.view`, and
  changed category list/detail/assignment lookup to support shared reads while
  retaining explicit view denies and visible-channel filtering.
- Category update/delete now require category visibility plus ownership or
  manage-all. The category DTO includes caller-specific `can_manage`; the panel
  uses it for per-row actions and exposes manage-all in the administrator
  permission editor/report.
- Updated the OpenAPI category read/write descriptions and response schema.
- Passed focused gateway regressions for shared list/read and owner-only writes,
  manage-all update/delete, cross-owner category assignment, owner-scoped names,
  and the permission dependency. Command used the existing narrow overlay:
  `go test -overlay /private/var/folders/bf/3vs5mcfd79b4gpgd0qxln7dw0000gn/T/opencode/category-red-overlay/overlay.json ./internal/gateway -run '^(TestCategoriesAreReadableByAllViewersButWritableOnlyByOwner|TestManageAllCategoriesCanUpdateAndDeleteAnotherOwnersCategory|TestCategoryNamesCanBeReusedAcrossOwners|TestUserCanUseAnotherOwnersCategoryOnTheirOwnChannel|TestManageAllCategoriesPermissionRequiresCategoryView)$' -count=1`.
- Passed `node scripts/test-administrators.mjs` (32/32), the category responsive
  test (6/6), focused OpenAPI tests, `go build ./...`, and scoped
  `git diff --check`.
- Broader checks remain blocked by unrelated dirty-tree failures: channelstore
  and gateway package tests compile untracked hardware tests that reference
  missing APIs; full docs/OpenAPI checks also report stale canonical
  local-channel/hardware contracts; `npm run typecheck` reports unrelated
  channel-explorer prop and hardware stats fixture errors. The all-responsive
  suite had 70/71 pass; its lone failure expects an older dashboard heading.
- Handoff remains `VERIFYING` pending broader regression validation; no claim of
  a complete Go/docs/frontend test-suite pass.
