---
task_id: comprehensive-admin-ui-ux-remediation
title: Telesync — Comprehensive UI/UX Remediation, Design System Enforcement & Independent Verification
status: IMPLEMENTING
created: 2026-11-27
updated: 2026-11-27
baseline_commit: 053a02791a90de7defd51391172d88cf0c51cd39
approval: granted (by user, 2026-11-27; approved by exact task title)
---

# Telesync — Comprehensive UI/UX Remediation, Design System Enforcement & Independent Verification

## A. Metadata

Prepared from the user's comprehensive remediation brief and phase-one audit.
The user explicitly approved the exact task title in the conversation; this
handoff records that authorization. The approved implementation is broad and
will proceed in scoped, test-first slices.

## B. Requirements

Independently audit, remediate, migrate, test, and verify every applicable
Telesync admin route and shared component without changing backend/API/business
behavior or discarding existing user work. The requirements are the user's
2026-11-27 prompt; completion requires evidence for its nine gates. Do not mark
the work fully verified without actual browser inspection, complete adoption
inventory, independent QA, Skill enforcement, and regression results.

Out of scope: backend/business/API/schema changes; production data mutations;
real Telegram publishing or automation side effects; unrelated dirty files.

## C. Code discovery

### Route inventory

Routes declared in `web/apps/web/app/routes.ts`:

`/`, `/login`, `/logout`, `/dashboard`, `/stats`, `/categories`, `/channels`,
`/channels/:id/messages`, `/channels/new`, `/wordpress`, `/administrators`,
`/accounts`, `/automation`, `/automation/webhooks/new`,
`/automation/webhooks/:webhookId/edit`,
`/automation/webhooks/:webhookId`,
`/automation/webhooks`,
`/automation/webhooks/:webhookId/deliveries`,
`/automation/webhooks/:webhookId/deliveries/:deliveryId`,
`/automation/workflows/new`, `/automation/workflows/:workflowId/edit`,
`/automation/workflows/:workflowId`,
`/automation/workflows`,
`/automation/workflows/:workflowId/runs`,
`/automation/workflows/:workflowId/runs/:runId`.

`/` is the panel home route; auth and legacy redirects are not ordinary data
pages. All routes nested in `_panel/layout.tsx` share its shell.

### Consolidated issue inventory (phase-one, source-verified unless noted)

| ID | Requirement / route | Component and exact path | Current → expected | Severity | Assigned | Status / evidence |
| --- | --- | --- | --- | --- | --- | --- |
| UI-01 | DataTable adoption; categories, admins, WordPress, automation runs/deliveries, workflow/webhook lists | Shared table primitives `web/packages/ui/src/components/table.tsx`; route tables in `web/apps/web/app/routes/_panel/{categories,administrators,wordpress,automation-runs,automation-deliveries}.tsx`; `web/apps/web/app/components/automation/{workflows-table,webhooks-table}.tsx` | Typed DataTable adopted by all named standard list tables and the personal AccountList, preserving opaque account row IDs and actions. Timeline/message-history remains domain-specific. | High | Lead | IMPLEMENTED for identified standard tables; panel, accounts, responsive suites |
| UI-02 | Canonical account selector; channel list | `web/apps/web/app/components/channel-explorer/channel-list.tsx`, compatibility facade `components/accounts/account-multi-select.tsx` | Channel list now imports the canonical selector directly; compatibility facade remains for older callers. | Medium | Lead | IMPLEMENTED; channel explorer panel tests |
| UI-03 | Design tokens, typography, density | `web/packages/ui/src/styles/globals.css`, `web/packages/ui/components.json`, `.agents/skills/telesync-admin-ui/SKILL.md` | Semantic typography, weight, spacing, control, table, avatar, badge, and icon utilities are mapped and documented. Font-choice question remains unchanged; adoption and browser visuals remain to verify. | High | Lead | PARTIALLY_IMPLEMENTED; web build |
| UI-04 | Navigation groups and model | `web/apps/web/app/lib/nav.ts`, `routes.ts` | Shared nav catalog now has stable route-derived IDs/orders and ordered groups feeding the sidebar and bottom bar; route declarations remain separately maintained. | Medium | Lead | IMPLEMENTED_UNVERIFIED; responsive tests |
| UI-05 | RTL/accessibility verification; portals and responsive drawer | `components/accounts/telegram-account-selector.tsx`; shared UI dialog/select/combobox/dropdown/toast; `components/bottom-nav.responsive.test.tsx` | RTL root and focused tests exist; open portals/drawer direction, positioning, focus and keyboard behavior lack comprehensive evidence. | High | Lead | IMPLEMENTED_UNVERIFIED; source/test inventory |
| UI-06 | Connection error state; all routes using `PageError` | `web/apps/web/app/lib/page.tsx` | Shared PageError plus collection failures on categories, admins, WordPress, stats, automation histories, and My Accounts render visible error/retry states; remaining route states need independent inventory. | High | Lead | PARTIALLY_IMPLEMENTED; panel tests |
| UI-07 | Dashboard hierarchy | `web/apps/web/app/routes/_panel/dashboard.tsx`; `components/page-header.tsx` | Shared H1 is `text-xl font-semibold`; no route-specific dashboard hierarchy. Visual suitability not browser-verified. | Medium | Lead | IMPLEMENTED_UNVERIFIED |
| UI-08 | Search/filter consistency; categories, WordPress, channels, admins, automation | `components/search-input.tsx`, `components/data-toolbar.tsx`; route toolbar composition | Shared DataToolbar is adopted by categories, WordPress, admins, automation, and both Channel Explorer toolbar rows; route-owned query/filter state remains unchanged. | Medium | Lead | IMPLEMENTED for identified consumers; panel/responsive/automation tests |
| UI-09 | Account selector accessibility | `components/accounts/telegram-account-selector.tsx` | Multiple selector uses a per-instance unique search ID and shared form controls. Keyboard behavior remains unverified in a browser. | Medium | Lead | IMPLEMENTED_UNVERIFIED; selector SSR tests |
| UI-10 | Running application/browser verification | frontend scripts/package | `npm run dev -- --host 127.0.0.1` was attempted; `/dashboard` returned 404. No Playwright/browser automation package was found under `web/`. | High | Lead | BLOCKED; environment evidence |
| UI-11 | Graphify-required discovery | `graphify-out/` | Graph report dates to 2026-11-09; `graphify stats` unsupported and graph_stats unavailable. | Medium | Lead | BLOCKED; source conclusions verified directly |

Other inspected baseline facts: `DataPagination` exists and is used by
categories, administrators, automation overview, runs, and deliveries; it
distinguishes known/unknown totals. Navigation filtering is centralized and
deny-by-default for guarded entries. The Skill exists and `AGENTS.md` points UI
work to it, but does not document a full canonical catalog, list-page example,
or all requested design-token and form/filter conventions. These facts do not
establish full compliance or browser correctness.

### Supplemental independent audit findings (2026-11-27)

| ID | Requirement / route | Component and exact path | Current → expected | Severity | Assigned | Status / evidence |
| --- | --- | --- | --- | --- | --- | --- |
| UI-12 | Canonical DataTable; all standard tables | Route-composed tables in `_panel/categories.tsx`, `wordpress.tsx`, `administrators.tsx`, `automation-runs.tsx`, `automation-deliveries.tsx`, plus `components/automation/{workflows-table,webhooks-table}.tsx` and `components/accounts/account-list.tsx` | Shared typed DataTable is used by every identified standard list, including runs, deliveries, and accounts; message history/timeline stays domain-specific. | High | Lead / Data components | IMPLEMENTED for identified standard lists; responsive, panel, and accounts tests |
| UI-13 | Canonical account selection; channel workspace and channel copy dialog | `components/channel-explorer/channel-list.tsx`, `components/accounts/account-multi-select.tsx`, `components/channel-explorer/channel-copy-dialog.tsx` | Channel list uses canonical multiple selector; copy dialog uses canonical personal-account selector with safe labels and shared Select for destination channel. Interactive dialog verification remains outstanding. | High | Account / page migration | IMPLEMENTED_UNVERIFIED; source + panel tests |
| UI-14 | Canonical account identity; accounts, dashboard, channel information | `components/accounts/account-option.tsx`, `components/accounts/account-list.tsx`, `_panel/dashboard.tsx`, `components/channel-explorer/channel-information-dialog.tsx` | Dashboard account cards and channel-information account summaries reuse `TelegramAccountIdentity`; account-list profile/detail layouts remain purpose-specific. | Medium | Account / page migration | IMPLEMENTED for repeated identity compositions; panel/responsive/accounts tests |
| UI-15 | Canonical search/filter toolbar; categories, WordPress, channels, admins, automation | `components/data-toolbar.tsx` and route toolbar compositions | Shared toolbar owns wrapping search/filter/action layout while forms, URL state, filter controls, and route actions remain caller-owned; automation preserves filter-before-search order. | Medium | Data components / page migration | IMPLEMENTED for identified consumers; panel/responsive/automation tests |
| UI-16 | Collection read errors; categories, admins, WordPress, stats, automation, accounts | `_panel/{categories,administrators,wordpress,stats,automation,automation-runs,automation-deliveries,my-accounts}.tsx`, `components/states.tsx`, `lib/page.tsx` | Named collection failures now remain distinct from forbidden/empty and show recovery; complete all-route error inventory and live retry behavior remain unverified. | High | Feedback / page migration | PARTIALLY_IMPLEMENTED; panel tests |
| UI-17 | Navigation groups; all panel routes | `app/lib/nav.ts`, `_panel/layout.tsx`, `components/bottom-nav.tsx` | Shared nav model now has explicit stable item IDs/orders and ordered named groups consumed by both renderers. | Medium | Navigation | IMPLEMENTED_UNVERIFIED; responsive tests |
| UI-21 | Navigation permission loading; all panel routes | `app/lib/nav.ts`, `_panel/layout.tsx`, `components/bottom-nav.tsx` | Gated destinations fail closed when access summary is missing; explicit ungated entries remain available. | High | Navigation | IMPLEMENTED; navigation tests |
| UI-18 | Account-selector accessibility and responsive channel timeline | `components/accounts/telegram-account-selector.tsx`, `components/channel-explorer/message-item.tsx` | Selector IDs are unique and triggers meet 44px target; mobile overflow item is also 44px. Message-bubble narrow-width behavior and browser focus/portal behavior remain to verify. | Medium | Account / page migration | IMPLEMENTED_UNVERIFIED; responsive tests |
| UI-19 | shadcn Select consistency and canonical primitives | `_panel/stats.tsx`, `components/channel-explorer/channel-copy-dialog.tsx`, `components/automation/option-combobox.tsx`, `components/channel-explorer/channel-message-composer.tsx` | Stats range now uses shared Select; channel-copy already uses shared Select; no native `<select>` remains in app TSX source. Other native controls need applicability review. | Medium | Design system / page migration | PARTIALLY_IMPLEMENTED; source scan and panel tests |
| UI-20 | API contract fact for pagination metadata | `docs/openapi.yaml`, `app/lib/api.ts`, gateway numbered-list handlers | Frontend/gateway use `total_pages`; generic OpenAPI `meta` schema omits it. UI task does not authorize changing API contracts; report as existing documentation mismatch and keep out of scope unless separately approved. | Low | Lead / API documentation owner | BLOCKED; independent data audit |

The audit used seven separate read-only agents plus direct route/source checks.
The route inventory is the exact `routes.ts` inventory above, including legacy
redirects and the child message-history route. Data API review confirmed five
numbered list views use `page`/`per_page` and explicit totals; WordPress's full
collection is unpaginated, Channel Explorer is a filtered list after
`listAll`, and message history has domain-specific timeline navigation. These
distinctions must remain explicit in migrations.

Running-app check: `npm run dev -- --host 127.0.0.1` started at `/admin/` and
`curl http://127.0.0.1:5173/admin/` returned HTTP 200 with the expected Persian
RTL SPA shell. The harness terminated the dev process at its command timeout.
No browser executable or automation runner was available, so no route rendering,
interactive, screenshot, computed-style, responsive, or keyboard verification
is claimed. `graphify stats` is unsupported and `graph_stats` is unavailable;
the saved graph was queried but is stale against current HEAD.

### Phase-one independent review

Seven independent read-only audits covered architecture, shadcn/design system,
routes/product UX, data presentation, RTL/accessibility, navigation/permissions,
and previous implementation/Skill. An additional inventory pass mapped routes
and major consumers, and a future-Skill simulation checked actual import paths.
No production files were modified during the audit. Auditors are not considered
independent QA of future implementation.

Graphify report is stale relative to HEAD; required stats operation unavailable.
Conclusions above use direct source inspection. Current worktree is extensively
modified and contains dirty generated panel assets; preserve them.

## D. Implementation plan

1. Before production edits, finalize the shared design contract and issue/route
   acceptance matrix from the complete source inventory; inspect existing
   primitives/catalog before adding abstractions.
2. Add behavior-first tests for each corrective contract and capture genuine Red
   results before implementation.
3. Correct shared foundations in non-overlapping ownership units: tokens/Skill;
   shell/navigation; data-table/pagination/filter; account selector/identity;
   state/forms/feedback. Review interfaces and tests before migrations.
4. Migrate every applicable route and component, retaining route-owned data,
   permission and API semantics. Record each route and consumer's status.
5. Run relevant test/build/typecheck/lint checks; do not run the embed mirror/
   prune script over dirty generated assets without a safe ownership strategy.
6. Independently review architecture, visual quality, RTL/accessibility,
   functionality/permissions, Skill, and adversarial completion.
7. Remediate every valid finding; rerun checks and repository-wide adoption
   scans. Record browser limitations rather than claiming visual verification.

### Must not change

- Backend/API/database/authz/Telegram/automation/publishing semantics.
- Existing route behavior, user data, user-owned changes, or dirty generated
  assets without explicit safe scope.
- shadcn/ui architecture by introducing a competing framework.

## E. Test inventory

No comprehensive remediation tests have been written yet. Existing relevant
tests include `web/apps/web/app/components/data-pagination.test.tsx`,
`components/accounts/accounts.test.tsx`,
`components/bottom-nav.responsive.test.tsx`,
`components/empty-state-surface.responsive.test.tsx`,
route-level responsive tests, and `web/packages/ui/src/components/table.responsive.test.tsx`.
The failed single-title SSR Red is tracked separately in
`.agents/handoffs/simplify-admin-header-page-titles.md` and covers only that
small header request; it is not sufficient Red evidence for this broader task.

## F. Red-phase evidence

Red evidence was captured in scoped slices before implementation (including the
DataTable row-attribute contract). This broad implementation has since added
behavioral tests and implementation across several slices; it is not a claim
that every inventory row had a distinct Red run.

## G. Implementation instructions

1. Approval is recorded for the exact task title the user explicitly approved.
   Continue with scoped, test-first implementation while preserving unrelated
   dirty work.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this handoff, and
   `.agents/skills/telesync-admin-ui/SKILL.md`.
3. Preserve all unrelated dirty work; establish file ownership before parallel
   implementation and do not let agents edit shared files concurrently.
4. Follow the phase ordering and evidence requirements in the user's
   comprehensive 2026-11-27 prompt.

## H. Validation

- Frontend: `npm test`, `npm run typecheck`, `npm run build` in `web/apps/web`;
  UI package checks and focused formatting.
- Static: `git diff --check`; inspect dependency and generated-asset diffs.
- Browser: all routes/states and responsive matrix from the user prompt, only if
  browser automation becomes available; otherwise record BLOCKED.
- Acceptance: complete route/component adoption matrices, independent QA, and
  future-feature simulation. Never report FULLY_VERIFIED_COMPLETE with blocked
  applicable gates.

## I. Progress

- [x] Phase-one read-only audit and route inventory
- [x] Shared component/design contract gaps recorded
- [x] Scoped behavior-first tests added and Red verified for implemented slices
- [x] Explicit approval naming this handoff by exact task title
- [x] Implementation started (header-title slice)
- [ ] Independent QA and remediation loop complete
- [ ] Final verification / adoption matrix complete

## J. Final notes

### Current approved remediation slice — 2026-11-27

Shared contracts reviewed and tightened: typed `DataTable` retains existing rows
during refresh/recoverable errors, uses row-shaped skeletons for initial load,
and composes canonical compact `EmptyState`; semantic table tokens set 44px row
density. `DataToolbar`, compact/standard `EmptyState`, stable grouped navigation,
fail-closed gated destinations, and the 44px mobile overflow target are in place.
All identified standard list tables—categories, administrators, WordPress,
workflows, webhooks, runs, deliveries, and accounts—use the typed table.
`DataToolbar` is adopted by categories, administrators, WordPress, automation,
and the Channel Explorer search and filter rows. Dashboard account cards and
channel-information account summaries reuse `TelegramAccountIdentity`. Stats
uses shared Select and named collection read errors show recovery. Source and
tests establish that `/stats` is intentionally ungated (route tests allow
authenticated access without optional stats permission; `nav.ts` marks it
ungated); older handoff wording claiming `stats.view` gating was inaccurate.

Latest evidence: panel 246/246, responsive 68/68, accounts 155/155, web
typecheck, production web build, focused Prettier, and `git diff --check` pass.
Automation is 210/216; the six workflow/webhook server-picker assertions remain
tracked by `.agents/handoffs/remove-automation-telegram-server-picker.md`.
Source scan found no native `<select>` in app TSX and no route-owned raw table
markup; timelines remain domain-specific. Browser visual/keyboard/portal and
full responsive-matrix verification remain unavailable. Independent QA and the
remaining route/error-state audit are still open; do not report the broad task
complete.

Phase one is complete. The first implementation slice removes the static
dashboard breadcrumb from the shared header and bolds the current title;
`page-header.test.tsx`, panel tests (231/231), and production build pass.
Typecheck is blocked by the two existing workflow test fixture errors recorded
in `STATE.md`. Browser inspection remains unavailable; the dev server runs at
`/admin/` but the bounded process timed out, and a prior `/dashboard` probe used
the wrong base path. To make the requested title change reach the embedded
application without mirroring/pruning dirty assets, only the relevant existing
layout and page-header chunks were surgically updated. Remaining audit items are
not implemented or fully verified; do not report this broad task complete.
