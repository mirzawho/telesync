---
name: telesync-admin-ui
description: Build and extend the Telesync Persian RTL admin panel using its shared UI, route, permission, pagination, and account-selector contracts.
---

# Telesync admin UI

Load this Skill before implementing or reviewing admin-panel UI in `web/apps/web`
or shared UI in `web/packages/ui`. Preserve the existing React Router client
loader/action architecture, API contracts, permissions, account identity, and
user-owned changes.

## Shared page and state contracts

- Use `PageShell` from `app/lib/page.tsx` for a document page that needs the
  shared `PageHeader`. Use `PageHeader` directly when the route already owns its
  outer layout or needs a full-bleed workspace.
- Use `EmptyState`, `ErrorState`, and `LoadingState` from
  `app/components/states.tsx`. Keep forbidden, failed, loading, empty, no-match,
  disconnected, and successful outcomes distinct. Never turn a failed
  collection read into an empty collection.
- Keep fetches, URL state, authorization decisions, and mutations in the route
  loader/action or existing app-resource/session layer. A presentational
  component must not make a second API request or invent permissions.
- Use the existing `ConfirmDialog`, Field/Input/Combobox and button primitives.
  Keep validation and server errors near their form fields and preserve typed
  values on refusal.

## Tables and pagination

- Standard row/column data tables use the typed `DataTable<Row>` from
  `app/components/data-table.tsx`. Define stable column IDs, concise headers,
  row-key extraction, and route-owned cell/action renderers. Keep data, sorting,
  permissions, pagination, and URL state in the route. Use its `loading`,
  `emptyState`, and `errorState` slots without discarding existing rows during
  refresh or recoverable errors. Initial loading uses shared row-shaped
  skeletons; do not add a second table or horizontal scroll wrapper.
- `DataTable` composes semantic primitives from
  `@workspace/ui/components/table`: `Table`, `TableHeader`, `TableBody`,
  `TableRow`, `TableHead`, `TableCell`, and, when needed,
  `TableActionsHead`/`TableActionsCell`. The primitive owns the named,
  keyboard-focusable horizontal scroll region. Set `scrollLabel` when the
  generic label is not sufficiently descriptive. Keep cell content concise and
  truncate/clip long values at the column composition so row density stays
  predictable. Preserve the intentional physical-left sticky actions column in
  RTL; use logical CSS properties for other layout.
- Use `DataToolbar` from `app/components/data-toolbar.tsx` to compose the shared
  `SearchInput`, optional filters, and actions in a wrapping responsive row.
  The route owns submitted search semantics, filter state, and action
  authorization; keep the toolbar presentational.
- Typical list-page composition:

  ```tsx
  <form onSubmit={submitSearch} role="search">
    <DataToolbar
      search={{ value: query, onChange: setQuery, placeholder: "جستجو…" }}
      filters={<StatusFilter value={status} onChange={setStatus} />}
      actions={canCreate ? <CreateButton /> : null}
    />
  </form>
  <DataTable
    rows={rows}
    columns={columns}
    getRowKey={(row) => row.id}
    loading={isRefreshing}
    errorState={refreshError ? <InlineRecovery /> : undefined}
  />
  <DataPagination pagination={routeOwnedPagination} />
  ```

  This is a composition sketch: each route supplies its real filter, permission,
  query, error-recovery, and pagination contract; do not copy placeholder
  handlers/data as product behavior.
- Use `EmptyState` from `app/components/states.tsx` for the one canonical empty
  presentation. Choose `variant="compact"` inside a table/list surface and
  `"standard"` for page-level emptiness; supply contextual copy or an action
  only when the route has a real recovery/creation path.
- Keep row actions in the shared table structure. Preserve the intentional
  physical-left sticky actions column in RTL; use logical CSS properties for
  other layout.
- Use `DataPagination` from `app/components/data-pagination.tsx` for numbered
  server-paged lists:

  ```tsx
  <DataPagination
    pagination={{
      kind: "known-total",
      page,
      pageSize,
      pageItemCount: rows.length,
      total,
      totalPages, // optional; prefer the API's explicit value when supplied
      allowedPageSizes, // route-owned, bounded by this endpoint's limit
      onPageChange,
      onPageSizeChange,
    }}
  />
  ```

  `DataPagination` is the only pager for numbered server-paged lists. It uses
  `@workspace/ui/components/pagination` and `select`; do not add a competing
  pager or native page-size `<select>`. Routes own page-size options and must
  keep every option within the endpoint's maximum (currently at most 100 where
  `rpc.MaxPerPage` applies). Persist the selected size as `per_page`, reset
  `page` to 1 when size/search/filter changes, and preserve unrelated URL state.
  Prefer API-provided `total_pages`; do not derive a displayed page count or
  last-page control when it is absent. When the API has no total, use
  `kind: "unknown-total"` and pass only supported `previousPage`/`nextPage`;
  never infer a total or expose first/last controls. Disable controls while
  navigation is pending, and correct a stale page after a collection shrinks
  when metadata allows it (`pageCorrectionHref` in `app/lib/pagination.ts`).
- Keep cursor/message-history navigation domain-specific; do not force it into a
  numbered list pager. WordPress's site collection is currently unpaginated.

## Telegram account identity and selection

- Use `TelegramAccountSelector` from
  `app/components/accounts/telegram-account-selector.tsx` with its discriminated
  `mode: "single" | "multiple"` API. Single mode takes `value` and `onChange`;
  multiple mode takes `selected`, `onToggle`, and `onSelectAll`, plus optional
  loading/error/retry state.
- The selector receives the already-scoped account list. Callers own
  eligibility, account scoping, and any connected-only restriction. Preserve
  opaque `account.id` values. A missing/stale ID selects nothing; never silently
  substitute the first account.
- Use `TelegramAccountIdentity` and account helpers from
  `app/components/accounts/account-option.tsx` and
  `app/lib/telegram-account.ts` for safe labels and status. Do not use a phone
  number or opaque ID as a visible identity, or conflate a Telegram account
  with its server definition.
- `AccountCombobox` and `AccountMultiSelect` remain compatibility façades for
  older consumers; new UI should use the canonical selector.

## Navigation, RTL, and accessibility

- `app/lib/nav.ts` is the one navigation configuration. Sidebar and
  `BottomNav` consume the same permission-filtered item set and active-route
  matcher. Keep permissions deny-by-default and preserve server authorization.
  `/auth/me` does not expose WordPress per-site view grants, so do not hide
  WordPress navigation based only on missing global access. WordPress write
  controls require global `wordpress.create`; the API remains authoritative.
- The document root is Persian RTL. Prefer logical spacing/position utilities.
  Use `dir="ltr"` for URLs, usernames, and other known LTR values; use
  `dir="auto"` for free-form mixed-direction text. Keep icons decorative when
  their control already has an accessible name.
- Every control needs a stable accessible name, visible focus, and an adequate
  keyboard target. Portaled controls must retain RTL direction and usable
  keyboard dismissal. Scrollable tables and panes must be reachable by
  keyboard.
- Do not replace a native semantic table with cards solely for narrow screens;
  use the shared horizontal scroller and verify it at narrow widths.
- Shared semantic token utilities are available as `text-admin-body`,
  `text-admin-heading`, `text-admin-title`, `text-admin-caption`,
  `font-admin-body`, `font-admin-emphasis`, `font-admin-heading`,
  `font-admin-title`, `gap-admin-control-gap`, `gap-admin-inline-gap`,
  `gap-admin-section-gap`, `gap-admin-page-gap`, `h-admin-control`,
  `h-admin-control-sm`, `h-admin-control-lg`, `px-admin-table-cell-inline`,
  `py-admin-table-cell-block`, `h-admin-table-head`, `h-admin-table-row`,
  `size-admin-avatar`, and `size-admin-icon`/`size-admin-icon-sm`. Prefer these
  semantic utilities for new shared density/typography contracts; do not create
  a second token namespace or redefine colors locally.

## Verification and generated assets

- Add behavior-first tests to the nearest existing runner:
  `node scripts/test-panel.mjs`, `node scripts/test-automation.mjs`,
  `node scripts/test-accounts.mjs`, or `node scripts/test-responsive.mjs`.
- Run `npm run typecheck` and `npm run build` in `web/apps/web`, UI typecheck in
  `web/packages/ui`, focused Prettier checks, and `git diff --check` for relevant
  changes. Report existing or unrelated failures exactly; do not call a partial
  or sandbox-skipped check a pass.
- `web/scripts/build-panel.mjs` mirrors and prunes generated assets under
  `internal/panel/files`. Inspect its exact effects and the working tree first;
  never overwrite or remove user-owned generated files as routine cleanup.
- Do not change API/backend behavior, permission policy, Telegram/WordPress
  workflows, or route query semantics to simplify presentation.
