---
task_id: redesign-channel-information-dialog
title: Redesign the channel information dialog as a compact action dialog
status: AWAITING_APPROVAL
created: 2026-11-28
updated: 2026-11-28
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: not_requested
---

<!-- Status values: DISCOVERING | PLANNING | WRITING_TESTS | AWAITING_APPROVAL |
     APPROVED | IMPLEMENTING | VERIFYING | DONE | BLOCKED
     approval: not_requested | granted (by <who>, <date>) | blocked -->

# Redesign the channel information dialog as a compact action dialog

## A. Metadata

See frontmatter. The worktree has extensive pre-existing modifications,
including the target dialog and route, an untracked existing history-copy
dialog, and generated panel assets. Preserve them and make only the approved,
task-scoped edits.

## B. Requirements

### Problem

`ChannelInformationProfile` currently shows a description, warning/verification
markers, a copy-ID action, a “more” menu (including delete/category editing),
and an accordion with channel/account/capability metadata. This is larger and
more information-oriented than the requested operational dialog.

### Desired behavior

- Keep only the channel avatar, title, username, and subscriber/member count as
  profile identity.
- Remove the extra-information accordion, its contents/toggle, copy-ID, and
  “more” action from this dialog. Do not alter API/data/backend contracts.
- Show three equal-width, icon-over-label actions in one RTL row when
  permitted: «مشاهده» (`Eye`), «ویرایش دسته‌بندی» (`FolderPen`), and
  «کپی محتوا» (`Copy`).
- Keep view gated by the current channel `permissions.read`; keep category
  editing on the existing route-owned category editor and existing update
  authorization; keep history-copy gated by read access and exact account/client/
  Telegram-channel identity.
- «کپی محتوا» only opens the existing `ChannelCopyDialog` configuration UI.
  It must not submit or start a copy operation directly.
- Keep dialog height content-driven and compact, retain the existing design
  system styling, RTL, light/dark themes, and small-screen behavior.
- Remove dialog-only state/imports made obsolete by the removed UI.

### Acceptance criteria

- [ ] Only the four requested channel identity elements remain in the profile.
- [ ] No channel ID/type/membership/management/account/capability metadata or
  accordion/toggle is rendered in this dialog.
- [ ] Exactly the permitted primary actions appear, in the requested order,
  with the requested Lucide icons and equal-width controls in one row.
- [ ] View remains read-permission-gated; category editing opens the current
  category editor; history copy opens the existing setup dialog after the
  existing exact-identity/read check.
- [ ] The copy setup dialog is shown without creating a copy operation until
  the user explicitly submits its settings.
- [ ] Dialog/loading states do not reserve fixed or unnecessary vertical space.
- [ ] Focused panel tests, app typecheck/build, formatting, and scoped diff check
  are run and their results recorded. No embedded generated assets are
  overwritten.

### Out of scope

- Any API, backend, DTO, database, or permission-policy changes.
- Changes to the category editor or history-copy implementation/API.
- Changes to the separate channel-list menu or pages outside this dialog.
- Rebuilding/pruning `internal/panel/files` while that generated tree is dirty.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `web/apps/web/app/components/channel-explorer/channel-information-dialog.tsx` | `ChannelInformationProfile` renders the current profile/actions/accordion; `ChannelInformationDialog` loads channel detail and account data. |
| `web/apps/web/app/components/channel-explorer/channel-information-dialog.test.tsx` | SSR tests for profile content, permissions, actions, and dialog state; contains the new behavior-first assertions. |
| `web/apps/web/app/routes/_panel/channels.tsx` | Owns `information`, `editing`, and `copyHistorySource`; renders the existing category editor and `ChannelCopyDialog`. |
| `web/apps/web/app/components/channel-explorer/channel-copy-dialog.tsx` | Existing history-copy setup and operation UI; it starts a copy only from its explicit form submit. This file is untracked in the current worktree; preserve it. |
| `web/apps/web/app/lib/channel-copy-source.ts` | Existing exact source-identity/read-permission resolver used before opening history copy. |
| `web/apps/web/app/components/category-multi-select.tsx` | Existing multi-category selector used by the route-owned editor. |
| `web/apps/web/app/components/channel-explorer/channel-list.tsx` | Existing separate channel-list actions; not a target for this dialog-only change. |
| `web/apps/web/scripts/test-panel.mjs` | Existing node:test/esbuild panel runner includes the dialog test. |

### Symbols and contracts

- `ChannelInformationProfile({ detail, localChannelId, account, onCopyId,
  onView, onEditCategories, onDelete })` currently builds view/copy-ID/more
  actions and renders the accordion plus description/markers.
- `ChannelInformationDialog` fetches `ChannelDetail` by
  `(accountId, telegramChannelId)` and separately fetches `TelegramAccount` for
  the accordion. After removal, account fetching/state and the clipboard helper
  are dialog-only and can be removed, while the channel-detail fetch remains
  needed for permissions and the subscriber count.
- `Channels()` owns `requestHistoryCopy(channel)`: it refreshes
  `/local/channels/{local_id}`, validates exact identity and read access through
  `resolveChannelHistoryCopySource`, then sets `copyHistorySource`.
- `Channels()` renders the existing `ChannelCopyDialog` from that state using
  its existing `sourceAccountID`, `sourceChannelID`, and `sourceTitle`
  contract.
- The existing category editor is route-owned and uses `CategoryMultiSelect`;
  its save posts the existing `categories` intent. The info dialog's current
  callback closes the info dialog and sets the existing `editing` state.
- The existing list history-copy path refreshes the local managed-channel
  detail and checks the exact identity/read capability before opening the
  dialog. Keep this gate; do not infer rights from the currently selected
  server/account filter.

### Dependencies and call paths

- View: info dialog → `ChannelInformationProfile` → existing `onView` route
  navigation. Channel detail `permissions.read` controls availability.
- Category: info dialog → existing route callback → `editing` state →
  existing category editor → existing route action/authorization.
- History copy: info dialog → existing route `requestHistoryCopy(information)`
  → refresh local detail → `resolveChannelHistoryCopySource` exact identity +
  read gate → `copyHistorySource` → existing `ChannelCopyDialog`. The user
  chooses destination/range and only its form submit starts the operation.
- The current detail profile occupies a flex/scrolling region and has generous
  top/bottom padding; its description and accordion add body height. The loaded
  profile should size to content rather than fill the dialog's max-height.

### Graphify findings

- `graph_stats`: 12,408 nodes, 57,031 edges, 32 communities (92% extracted).
- Graphify locates `ChannelInformationDialog`, `ChannelInformationProfile`,
  `Channels`, `ChannelListPane`, and shared `DialogContent`/`Button` nodes.
  Targeted traversal was broad/truncated and did not establish all callbacks;
  source inspection verified the exact route/category/copy paths above.
- Graph baseline/freshness against current HEAD is unverified. The graph lacks
  a reported baseline commit and the affected UI/route files have substantial
  working-tree edits.

### Constraints that apply

- Follow `.agents/skills/telesync-admin-ui/SKILL.md`: use shared components,
  accessible button names/focus, logical responsive styles, and preserve RTL.
- Preserve existing source identity and authorization checks; no permission
  inference or silent account fallback.
- Keep API/backend/data contracts untouched.
- Preserve dirty source and generated files; do not run the mirror/prune
  pipeline on the dirty embedded asset directory.
- Per repository workflow, stop after this handoff. Implementation requires
  explicit user approval naming this file.

### Unknowns / risks

- The dialog and route already contain uncommitted changes, and the existing
  history-copy dialog is untracked. Review live diffs before implementation;
  surgically preserve all unrelated edits.
- Whether verified/scam/fake markers and the description belong in the final
  identity-only profile: the user's “only” list excludes them, so the plan
  removes them from this dialog without changing returned data.
- The copy action should only be offered when read is true and the route
  callback exists; the refreshed local-detail resolver remains the final
  authorization/identity check.
- SSR tests can assert content, icon markup, order, and layout classes; actual
  rendered geometry, theme, keyboard, and small-screen visual behavior require
  browser verification not available from the test runner alone.

## D. Implementation plan

1. `web/apps/web/app/components/channel-explorer/channel-information-dialog.test.tsx`
   — keep the new SSR regression assertions for identity-only content, absent
   metadata, exact action labels/order/icons, and one three-column row. Add or
   adjust assertions for unreadable channels and compact layout only where the
   existing SSR seams can prove them.
2. `web/apps/web/app/components/channel-explorer/channel-information-dialog.tsx`
   — remove accordion/metadata/account/clipboard imports, helpers, state, and
   fetch; remove description/verification/warning content from this dialog;
   render a compact intrinsic-height profile with only permitted actions.
   Keep `fetchDetail`, existing view navigation, and route-owned callback
   contracts. Pass an `onCopyHistory` callback prop into the profile and gate it
   with the fetched detail's `permissions.read`.
3. `web/apps/web/app/routes/_panel/channels.tsx` — wire the information dialog's
   copy action to close the info dialog and call the existing
   `requestHistoryCopy(information)` path; retain the existing category editor
   callback. Do not add a parallel copy or category implementation.
4. Run the panel suite and app typecheck/build, then scoped Prettier and
   `git diff --check`. Inspect the final diff and ensure unrelated dirty files
   and embedded generated assets are unchanged.

### Must not change

- API/backend/data contracts, permission policy, category editor behavior, or
  copy-history request semantics.
- Separate list-menu/page actions and unrelated route behavior.
- Existing channel-copy implementation and its dialog contents.
- Other uncommitted changes or generated assets.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `web/apps/web/app/components/channel-explorer/channel-information-dialog.test.tsx` | `channel profile keeps only the channel identity and primary actions`; `primary actions are rendered as three equal-width buttons in RTL order`; `profile omits secondary verification and warning metadata`; `channel account identity and Telegram capabilities are not shown in the dialog` | Assert the compact identity/action-only UI and removals. | New assertions fail against current profile; see §F. | `node scripts/test-panel.mjs` from `web/apps/web` |
| Existing `channel-information-dialog.test.tsx` tests | Loading/error, username/count, permission gating and channel identity invariants | Protect preserved behavior. | Executed in the same panel run; note broad suite has unrelated failures. | `node scripts/test-panel.mjs` from `web/apps/web` |

## F. Red-phase evidence

- Command: `node scripts/test-panel.mjs` from `web/apps/web`
- Exit code: `1`.
- The runner compiled its test bundles and the new assertions reached runtime.
- Failure excerpts:
  ```
  channel profile keeps only the channel identity and primary actions
    expected doesNotMatch /خط اول|توضیحات/ — current profile still renders the description
  primary actions are rendered as three equal-width buttons in RTL order
    expected labels مشاهده → ویرایش دسته‌بندی → کپی محتوا — current UI renders مشاهده → کپی شناسه → بیشتر
  profile omits secondary verification and warning metadata
    expected markers absent — current UI still renders the verified/fake markers
  channel account identity and Telegram capabilities are not shown in the dialog
    expected account summary/capabilities absent — current accordion still renders them
  ```
- Genuine Red: each test checks requested absent/present user-visible content
  that the current implementation does not yet provide.
- The same run reports unrelated failures in
  `chat-layout.test.tsx` (existing message-action positioning assertion) and
  `stats.test.tsx` (lifetime network totals fixture/section); these are also
  reported in current `.agents/memory/STATE.md` and are not part of this task.
  The panel command exits nonzero; no suite pass is claimed.
- No production code was changed for this task.

## G. Implementation instructions

1. Verify the user explicitly approved this exact handoff by name. If not, stop
   with `AWAITING_APPROVAL`.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this file, and
   `.agents/skills/telesync-admin-ui/SKILL.md`.
3. Inspect current diffs for the dialog, route, tests, and existing untracked
   `channel-copy-dialog.tsx`; preserve work not attributable to this task.
4. Re-run §F before production edits and compare the failure evidence.
5. Execute §D in order. Keep all application permission decisions in the
   existing route/backend path; no direct copy submission from the new action.
6. Run §H and record actual outcomes in §I and §J. Do not claim browser geometry
   or visual verification without an authenticated browser check.

## H. Validation

- Targeted: `node scripts/test-panel.mjs` from `web/apps/web`.
- Frontend: `npm run typecheck` and `npm run build` from `web/apps/web`.
- Formatting: focused `npx prettier --check` on changed TS/TSX files.
- Diff: scoped `git diff --check`; inspect the working-tree diff.
- Done when §B acceptance criteria are verified, with unrelated suite blockers
  reported accurately. Do not mirror/prune embedded assets without separately
  checking their dirty state and obtaining authorization for that generated
  output.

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

Preparation only. Changed the existing channel-information SSR tests to express
the requested identity/action-only behavior. `node scripts/test-panel.mjs`
exited 1 with the new assertions failing against current UI; it also exposed
the existing message-action-positioning and lifetime-network-total failures.
No production code was edited. Graph freshness is unverified. No browser check,
typecheck, build, or generated-asset synchronization was performed. Preserve
the dirty tree and generated assets.
