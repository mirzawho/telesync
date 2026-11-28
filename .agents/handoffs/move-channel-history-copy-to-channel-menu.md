---
task_id: move-channel-history-copy-to-channel-menu
title: Move channel history copy into the channel row menu
status: VERIFYING
created: 2026-11-28
updated: 2026-11-28
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-28)
---

# Move channel history copy into the channel row menu

## A. Metadata

See frontmatter. The baseline working tree is heavily modified; preserve every
existing edit and generated asset.

## B. Requirements

### Problem

The original request moved «کپی تاریخچه» from the selected channel header into
the per-channel menu in `ChannelListItem` (`channel-list.tsx`, around lines
377–411). After the row-menu implementation, the user clarified that the
action should remain available in both places.

### Desired behavior

- «کپی تاریخچه» is available from both the channel row's operations menu and
  the selected channel header's operations menu.
- Selecting it opens the existing durable history-copy dialog with that row's
  source account, Telegram channel ID, and title.
- The header offers the same copy action for readable, account-bound channels.
- The source account remains explicit and isolated; no fallback account/client
  is selected.
- Preserve the existing read-access gate. The list-row `Channel` contract does
  not contain Telegram `permissions.read`; the route must refresh the exact
  managed-channel detail and verify account/client/channel identity before
  opening the dialog.

### Acceptance criteria

- [x] The row menu exposes «کپی تاریخچه» for eligible channels and opens the
  existing `ChannelCopyDialog` for that exact source.
- [x] The channel header offers history copy only for readable, fully scoped
  channels and opens the same dialog.
- [x] A row-menu click does not also select/navigate the channel.
- [x] Read access and account isolation remain enforced; legacy rows without an
  account identity cannot borrow another account.
- [x] No API, storage, permission-policy, or Telegram behavior changes.

### Out of scope

- Changing the existing durable copy workflow, API, or dialog fields.
- Changing copy eligibility or relaxing the current read-access gate.
- Rebuilding embedded panel assets, which are already extensively dirty.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `web/apps/web/app/components/channel-explorer/channel-list.tsx` | `ChannelListPane` maps account-scoped rows to `ChannelListItem`; its row dropdown contains channel actions. |
| `web/apps/web/app/components/channel-explorer/channel-messages-pane.tsx` | Header operations menu, gated by complete identity and read permission. |
| `web/apps/web/app/components/channel-explorer/channel-copy-dialog.tsx` | Existing durable-copy UI; needs source account ID, Telegram channel ID, and title. |
| `web/apps/web/app/lib/channel-copy-source.ts` | Resolves refreshed row detail only when identity and Telegram read permission match. |
| `web/apps/web/app/lib/types.ts` | `Channel` list rows have local row ID, client key, optional account ID, and Telegram channel ID, but no permissions; `ChannelDetail` has `permissions.read`. |
| `web/apps/web/app/components/channel-explorer.test.tsx` | Existing combined list/message-pane behavior tests; suitable place for the menu/header assertions. |
| `web/apps/web/app/routes/_panel/channels.tsx` | Owns the list and renders the information dialog; currently supplies row callbacks. |
| `web/apps/web/app/routes/_panel/channel-messages.tsx` | Loads account-bound `ChannelDetail` and supplies it to the messages pane. |

### Symbols and contracts

- `ChannelListPane({ channels, onInformation, onEditCategories, onDelete, ... })`
  maps rows and passes row callbacks to `ChannelListItem`.
- `ChannelListItem({ channel, account, ... })` has a dropdown and an absolutely
  positioned row link; its menu container is above the row hit target.
- `ChannelMessagesPane` displays the header operations menu; the messages route
  owns the dialog and supplies an action using its freshly loaded detail.
- `resolveChannelHistoryCopySource(row, detail)` verifies account, client,
  Telegram channel identity, and read permission before returning dialog input.
- `ChannelCopyDialog` accepts `sourceAccountID`, `sourceChannelID`, and
  `sourceTitle`; it independently selects a destination account/channel.

### Dependencies and call paths

- Current: `channel-messages` route loader → `ChannelMessagesPane` → header
  operations menu → route-owned `ChannelCopyDialog` → existing account-scoped
  durable-copy API. The channel list has its own row menu.
- Desired: channel row menu → route-owned fresh local-detail read → identity
  and `permissions.read` check → existing `ChannelCopyDialog` with that row's
  source identity; header menu → same dialog using the route's freshly loaded
  account-bound detail. The row action does not navigate or select the row.
- `channels.tsx` owns both the list and the copy dialog. The row list does not
  provide `permissions.read`; the local detail endpoint does.

### Graphify findings

- `graph_stats` returned 12,408 nodes, 57,031 edges, and 32 communities.
- `get_neighbors(channel-list.tsx)` identifies `ChannelListPane` (L40),
  `ChannelListItem` (L261), `DropdownMenu*`, and the combined
  `channel-explorer.test.tsx` consumer.
- Graphify maps `channel-messages-pane.tsx` as the owner of the header/dialog
  path, but its query did not return a precise copy-dialog call edge. Source
  inspection verified the relationship.
- The graph's exact freshness relative to HEAD is unverified: this worktree has
  extensive pre-existing changes, including both affected components, and the
  Graphify server did not report a graph baseline commit.

### Constraints that apply

- Preserve the current account identity and read-access gate; never use a
  server filter or another account as a fallback.
- Keep presentation changes in existing Channel Explorer components and
  callbacks; do not change API contracts or permission policy.
- Preserve the existing uncommitted changes in affected files and the generated
  embedded panel tree.
- Admin UI must retain RTL, keyboard-accessible menu names, and click isolation
  from the row navigation link.

### Unknowns / risks

- A list row does not carry permissions. On demand, use
  `refreshAppResource(token, /local/channels/{local_id})` from the route and
  check exact account, client, remote channel, and `read` capability before
  opening the dialog. Do not navigate to the row or fetch from a presentational
  component.
- The affected UI files already contain substantial uncommitted edits; merge
  changes surgically.

## D. Implementation plan

1. `web/apps/web/app/lib/channel-copy-source.ts` — resolve a copy source only
   when the refreshed local detail matches the row's account/client/Telegram
   identity and grants read access; test positive and denied cases.
2. `web/apps/web/app/components/channel-explorer/channel-list.tsx` — add a
   row-level history-copy callback and menu item, wired so a click does not
   activate the row link.
3. `web/apps/web/app/routes/_panel/channels.tsx` — refresh the local detail by
   local row ID, resolve the source with §1, and own the existing dialog. Keep
   network/authorization state in the route; do not navigate.
4. `web/apps/web/app/components/channel-explorer/channel-messages-pane.tsx` —
   provide the header operations menu for readable, fully scoped channels.
5. `web/apps/web/app/components/channel-explorer.test.tsx` — cover row-menu
   eligibility, legacy rows, exact identity/read-gate resolution, and header
   menu availability.

### Must not change

- `ChannelCopyDialog` API calls, account selection, operation state, or range
  semantics.
- API/backend permissions, channel visibility policy, or account resolution.
- Existing uncommitted list/message pane changes unrelated to this task.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `web/apps/web/app/components/channel-explorer.test.tsx` | `channel message header offers history copy only for readable scoped channels`; `channel row menu exposes history copy for an account-scoped channel`; `channel row menu does not offer history copy for an account-less legacy row`; `history copy uses only the matching account-scoped readable channel` | Assert header and row entry points, legacy exclusion, exact identity, and read gate. | New assertions pass after implementation; panel suite has unrelated failures | `node scripts/test-panel.mjs` from `web/apps/web` |

## F. Red-phase evidence

- Before production edits, `node scripts/test-panel.mjs` exited 1. The new
  header-removal and account-scoped row assertions failed against the old UI;
  the account-less-row assertion passed. This is a genuine Red for the missing
  behavior. That run also exposed unrelated message-action positioning and
  lifetime-network-total failures.
- The resolver's additional account/channel/read matrix test was added with
  the pure resolver during implementation, so it has no separate pre-code Red
  run. It passes in the post-change panel run.
- After the user clarified that copy should remain in the list and also appear
  in the header, the updated header assertion failed before the header menu was
  implemented; it passes afterward.

## G. Implementation instructions

1. Implement only after the user explicitly approves this handoff by name.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this file, and
   `.agents/skills/telesync-admin-ui/SKILL.md`.
3. Re-check affected files' working-tree edits; do not discard or replace them.
4. The approved implementation is in place: the list route refreshes the local
   detail without navigating, checks exact identity and read permission through
   `resolveChannelHistoryCopySource`, then opens the existing dialog. The menu
  action itself cannot activate the row link. The messages route opens that
  same dialog from its freshly loaded account-bound detail; the header menu is
  shown only for complete identity and read permission.
5. Run the focused UI test, app typecheck/build as appropriate, focused
   formatting, and `git diff --check`; report existing dirty-tree failures
   without attributing them to this change.

## H. Validation

- Targeted: `node scripts/test-panel.mjs` from `web/apps/web` (focused execution
  if supported by the runner).
- Static: `npm run typecheck` and `npm run build` in `web/apps/web`, scoped
  Prettier, and `git diff --check`.
- Do not rebuild `internal/panel/files` as routine validation: the generated
  tree has extensive unrelated changes. Any asset synchronization requires
  inspecting the script effects and preserving those files.

## I. Progress

- [x] Discovery completed (Graphify freshness limitation recorded)
- [x] Plan written
- [x] Tests written (§E)
- [x] Red verified (§F)
- [x] Approved by user
- [x] Implementation started
- [x] Targeted behavior assertions pass
- [ ] Regression tests passed
- [ ] Validation complete → status `DONE`

## J. Final notes

Implementation is complete; validation remains open. The channel list route
refreshes account-owned local detail on request and opens the dialog only when
the fresh detail matches the row and has Telegram read access; it does not
navigate. The channel header offers the same action from its freshly loaded,
account-bound detail. The panel suite reports
the new assertions passing but exits 1 on unrelated message-action positioning
and lifetime-network-total assertions. `npm run build` passes. `npm run
typecheck` reports existing errors in `channel-information-dialog.tsx:376` and
`stats.test.tsx:300,373`. Prettier check reports the already dirty test/list/
pane/channels files. Scoped `git diff --check` and Prettier for the new resolver
pass; repository-wide `git diff --check` reports trailing whitespace in
unrelated `account-option.tsx` and `permissions-dialog.tsx`. No embedded assets,
API behavior, or account/permission contracts changed. Existing edits in the
dirty worktree were preserved.
