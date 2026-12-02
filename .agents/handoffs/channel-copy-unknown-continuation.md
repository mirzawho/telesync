---
task_id: channel-copy-unknown-continuation
title: Continue channel copies safely after uncertain deliveries
status: IMPLEMENTING
created: 2026-12-01
updated: 2026-12-01
baseline_commit: c3fabcabd48b751ac41fafd5d429dd0892dcc45d
approval: granted (by user, 2026-12-01)
---

<!-- Status values: DISCOVERING | PLANNING | WRITING_TESTS | AWAITING_APPROVAL |
     APPROVED | IMPLEMENTING | VERIFYING | DONE | BLOCKED
     approval: not_requested | granted (by <who>, <date>) | blocked -->

# Continue channel copies safely after uncertain deliveries

## A. Metadata

The approved queue-continuation and pending-only recovery behavior is implemented
and its focused tests pass. The document incident's lower-level cause remains
unavailable, so this handoff stays blocked from full completion rather than
authorizing a speculative document-pipeline change.

## B. Requirements

### Problem

The supplied job evidence shows a copy operation with earlier sent items, one
`publish_outcome_unknown` item, and later pending items. Source inspection
confirms that a publish-unknown result marks the operation `unknown` and returns
from `copyItemBatch`; `Execute` treats `unknown` as terminal. Recovery of an
item left `sending` also marks the whole operation unknown and returns before
processing pending items. Existing tests assert both stop behaviors.

The exact cause of the document's unknown publish outcome is not established.
The evidence contains the queue-level code and attempt count, not the underlying
worker/gotd response or a confirmed destination observation. The source pipeline
does carry document bytes, source filename, MIME type, and message semantics;
new focused preservation and error-classification tests pass. No document
production code change is justified without a reproduction or the lower-level
incident record.

### Desired behavior

- Once an item is marked unknown, never resend that item automatically, but
  continue processing later pending items.
- On recovery, convert in-flight `sending` items to unknown, preserve sent and
  unknown records, and continue only with pending items.
- Allow an owner to resume an already-terminal unknown operation only when
  pending items remain; do not reset sent, failed, or unknown item outcomes.
- Preserve operation counters and end with `unknown` if any uncertain item
  remains; otherwise use partial failure if confirmed failures remain, else
  completed.
- Preserve document bytes, filename, MIME type, Telegram document semantics,
  caption, and entities. Classify pre-send source failures and named Telegram
  refusals as failures; keep unknown for cases where Telegram may have accepted
  the send.
- Do not claim exactly-once delivery, alter pagination, change production data,
  or blindly retry unknown sends.

### Acceptance criteria

- [x] An unknown item followed by pending items leaves the unknown untouched,
  sends all later pending items, and produces correct final status/counters.
- [x] A confirmed failure does not block later pending items and is counted as
  failed rather than unknown.
- [x] Recovery of a `sending` item records it unknown and sends pending items
  only.
- [x] An existing unknown operation can resume pending items without resending
  sent/unknown/failed items; it remains unknown after completion if uncertainty
  remains.
- [x] Document publishing preserves bytes, filename, MIME type, caption,
  entities, and document media kind; deterministic pre-send failures are not
  reported as unknown.
- [ ] The actual incident-specific document failure is reproduced or explained
  from sanitized lower-level evidence before changing document production code.
- [x] OpenAPI/API tests and the queue-detail UI describe and expose the safe
  resume action; unknown deliveries remain clearly caveated.

### Out of scope

- Pagination/discovery changes.
- Retrying or resetting unknown items.
- Manual production database edits, live sends, or destination reconciliation
  during development.
- Exactly-once delivery guarantees.
- A speculative fix to gotd upload, Telegram response parsing, or timeout
  handling without incident-specific evidence.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `internal/channelcopy/service.go` | Durable execution, unknown handling, terminal status, resume service |
| `internal/channelcopy/service_test.go` | Queue tests, fixture publisher, recovery and retry behavior |
| `internal/channelstore/channel_copy.go` | Item outcome counters and state-checked pause/resume/retry transitions |
| `internal/automation/publishing/send.go` | Source-media read and request assembly |
| `internal/automation/publishing/telegram.go` | Publish preparation/send lifecycle and persistence |
| `internal/automation/publishing/errors.go` | Send error classification, including unknown outcomes |
| `internal/automation/publishing/voice_test.go` | New document preservation and error-classification tests |
| `internal/gotdclient/send.go` | Upload, document construction, Telegram send, response extraction |
| `internal/gotdclient/send_media_internal_test.go` | Existing native document filename/media construction test |
| `internal/rpc/rpc.go` | Bounded media buffering, 32 MiB send limit, truncated-stream detection |
| `internal/rpc/client.go` | Worker request timeout/unavailable classification |
| `internal/gateway/channel_copy.go` | Owner-authorized existing resume endpoint |
| `docs/openapi.yaml` | Resume contract currently describes paused-only resume |
| `web/apps/web/app/routes/_panel/copy-queue-detail.tsx` | Queue-detail controls; resume is currently shown only for paused operations |

### Symbols and contracts

- `Service.copyItemBatch()` — a failed publish advances to the next group, but
  `publish_outcome_unknown` records unknown, marks the parent terminal, and
  returns.
- `Service.Execute()` — in-flight recovery marks sending items unknown, marks
  the parent terminal, and returns; terminal operations are not executed again.
- `Service.Resume()` / `Store.ResumeChannelCopyOperation()` — currently resume
  paused operations only.
- `Store.SetChannelCopyItemOutcomes()` — `completed_items` counts sent items;
  failed and unknown have separate counters.
- `Service.buildSend()` — reads source attachment before the destination send,
  then carries source kind/name/MIME and bytes into `rpc.SendRequest`.
- `Manager.SendMessage()` / `sendMediaInput()` — uploads bytes, builds the
  Telegram media input, and sends it; documents keep their filename and
  document attributes.
- `classifySend()` — named refusal and source errors are distinct from
  `rpc.ErrTimeout`/`rpc.ErrUnavailable`, which are unknown because the send may
  have reached Telegram.

### Dependencies and call paths

- Queue: durable job → `Execute()` → discovery/items → `copyItemBatch()` →
  `Publisher.PublishTelegram()` → per-item outcome/counters.
- Source media: `buildSend()` → source worker `Media()` stream → bounded
  `MediaStream.ReadAll()` → `destination.SendMessage()` → worker RPC →
  `Manager.SendMessage()` → gotd uploader and `MessagesSendMedia`.
- Recovery: owner-scoped gateway `resume` route → `Service.Resume()` →
  store state transition → durable run. Current API route exists but currently
  accepts paused operations only.
- The queue-detail page currently shows resume only for `paused`; unknown is
  terminal in the UI and can only be archived.

### Graphify findings

- Graphify reports 12,408 nodes, 57,031 edges, and 32 communities. Its saved
  provenance is stale (`887910fd`, versus baseline
  `c3fabcabd48b751ac41fafd5d429dd0892dcc45d`). The targeted traversal was noisy;
  all load-bearing facts above were verified in source.
- An incremental Graphify update was attempted but could not extract changed
  non-code files without a configured semantic backend. Its incidental cache
  change was restored; Graphify output is otherwise untouched.

### Constraints that apply

- Unknown sends are never blindly retried, and exactly-once delivery is not
  promised.
- Do not reset sent or unknown items when recovering a job.
- Reads do not publish; development must use synthetic fixtures only.
- Route-contract behavior changes require synchronized OpenAPI and contract
  tests.
- Preserve native media metadata and close media streams. Do not change
  pagination.

### Unknowns / risks

- No worker/gotd log, lower-level publish result, or live destination
  observation was available for the supplied document item. The generic queue
  code cannot distinguish a request timeout, lost response, worker transport
  failure, or another unknown-producing path.
- Whether a production queue-detail resume button should require a confirmation
  dialog is a UX choice; if added, it must state that unknown items remain
  uncertain and are not resent.
- Existing unknown operations can safely continue only if the resume transition
  preserves all non-pending item states and is guarded against concurrent runs.

## D. Implementation plan

1. **`internal/channelcopy/service.go`** — change in-flight recovery to record
   unknown item outcomes without returning; change the unknown publish branch to
   advance past that group without terminalizing the parent mid-run. Keep the
   existing final status precedence, so unknown wins only after remaining
   pending items are handled.
2. **`internal/channelstore/channel_copy.go`** — extend the guarded resume
   transition to permit an unknown operation only when discovery is complete
   and at least one pending item remains. Preserve all item outcomes and
   counters; do not reset failures as part of this action.
3. **`internal/channelcopy/service.go`** — use the guarded transition in
   `Resume()`, enqueue a new run, and restore the prior terminal state if enqueue
   fails. Ensure a replayed/stale run number cannot claim the operation.
4. **`internal/gateway/channel_copy.go`, `docs/openapi.yaml`, and contract
   tests** — keep the existing owner-authorized resume route and document its
   safe pending-only behavior for unknown operations. The existing gateway route
   required no production change.
5. **`web/apps/web/app/routes/_panel/copy-queue-detail.tsx`** — expose an
   explicit resume-pending action when an unknown operation has pending items;
   preserve existing paused resume and failed-item retry semantics. Add a
   visible caveat that uncertain items are not retried.
6. **Document incident diagnosis** — before any document-specific production
   fix, obtain sanitized worker/RPC/publish evidence or a deterministic
   reproduction. Keep the existing document pipeline unchanged if that evidence
   does not identify a defect.
7. **Validate** — run focused channelcopy/channelstore/gateway/OpenAPI tests,
   focused publishing and gotd document tests, queue-detail UI tests, then the
   smallest relevant regression/build checks. Do not run any live sends.

### Must not change

- `internal/gotdclient/send.go` or media upload behavior without evidence
  explaining the incident.
- `internal/rpc.MaxSendMediaBytes`, source pagination, or discovery ordering.
- Any production data, existing destination messages, credentials, or account
  routing.
- The automatic no-retry rule for unknown items.

## E. Test inventory

| File | Test name | Purpose | Current result | Run command |
| --- | --- | --- | --- | --- |
| `internal/channelcopy/service_test.go` | `TestCopyContinuesAfterUnknownOrFailedItem` | Unknown/failed item does not stop later items; status and counters stay accurate | PASS | `go test ./internal/channelcopy -run '^TestCopyContinuesAfterUnknownOrFailedItem$' -count=1` |
| `internal/channelcopy/service_test.go` | `TestCopyCanResumePendingItemsFromAnUnknownOperationWithoutResending` | Existing unknown operation resumes pending only, preserving sent/unknown state | PASS | `go test ./internal/channelcopy -run '^TestCopyCanResumePendingItemsFromAnUnknownOperationWithoutResending$' -count=1` |
| `internal/channelcopy/service_test.go` | `TestCopyCannotResumeUnknownOperationWithoutPendingItems` | Rejects an unknown operation with no pending work | PASS | `go test ./internal/channelcopy -run '^TestCopyCannotResumeUnknownOperationWithoutPendingItems$' -count=1` |
| `internal/channelcopy/service_test.go` | `TestCopyRecoversAnInFlightItemAsUnknownWithoutResending` | Recovery marks in-flight unknown but still sends later pending item | PASS | `go test ./internal/channelcopy -run '^TestCopyRecoversAnInFlightItemAsUnknownWithoutResending$' -count=1` |
| `internal/automation/publishing/voice_test.go` | `TestDocumentPublishingPreservesAttachmentAndCaption` | Source bytes, filename, MIME, document kind, caption, and entities survive preparation | PASS | `go test ./internal/automation/publishing -run '^TestDocumentPublishingPreservesAttachmentAndCaption$' -count=1` |
| `internal/automation/publishing/voice_test.go` | `TestDocumentPublishFailuresDistinguishPreparationRefusalAndUnknown` | Source media read failure, named destination refusal, and timeout map to distinct outcomes | PASS | `go test ./internal/automation/publishing -run '^TestDocumentPublishFailuresDistinguishPreparationRefusalAndUnknown$' -count=1` |
| `internal/gotdclient/send_media_internal_test.go` | `TestDDocumentKeepsTheSendersFileName` | Existing adapter-level native document filename contract | PASS | `go test ./internal/gotdclient -run '^TestDDocumentKeepsTheSendersFileName$' -count=1` |

## F. Red-phase evidence

- Command:
  `GOCACHE=/Volumes/NVME/Projects/Mirza/.opencode-gocache GOTMPDIR=/Volumes/NVME/Projects/Mirza/.opencode-gotmp go test ./internal/channelcopy -run 'TestCopy(CanResumePendingItemsFromAnUnknownOperationWithoutResending|ContinuesAfterUnknownOrFailedItem|RecoversAnInFlightItemAsUnknownWithoutResending)$' -count=1`
- Exit code: `1` (compiled; assertions failed on missing behavior).
- Failure excerpt:
  ```
  TestCopyContinuesAfterUnknownOrFailedItem/unknown:
    publisher calls = 2, want all 3 items attempted
  TestCopyCanResumePendingItemsFromAnUnknownOperationWithoutResending:
    Resume ... err=Only a paused copy can be resumed.
  TestCopyRecoversAnInFlightItemAsUnknownWithoutResending:
    status="unknown" ... publisher_calls=0
  ```
- Why each failure is a genuine Red:
  - `TestCopyContinuesAfterUnknownOrFailedItem` verifies a later eligible item
    was not attempted after the ambiguous item; the confirmed-failure case
    already continues.
  - `TestCopyCanResumePendingItemsFromAnUnknownOperationWithoutResending`
    verifies the current paused-only state guard rejects a safe pending-only
    recovery.
  - `TestCopyRecoversAnInFlightItemAsUnknownWithoutResending` verifies recovery
    leaves a pending item unsent while preserving the in-flight item as unknown.
- Document preservation and deterministic error-classification tests compile and
  pass against unchanged production code; they do not prove the actual document
  incident's cause.
- Environment/unrelated failures: the first Go test attempt used the default
  cache/temp volume, which had only 163 MiB free and failed during link. Re-running
  with cache/temp directories on the project volume completed and produced the
  Red results above.

## G. Implementation instructions

1. Approval names this handoff. It authorizes the verified queue continuation
   and safe recovery work, not a document-specific production fix.
2. Read `AGENTS.md`, `.agents/workflows/implement-handoff.md`, this file, and
   `.agents/skills/tdd-go/SKILL.md`. For the queue-detail UI, also load
   `.agents/skills/telesync-admin-ui/SKILL.md`.
3. Confirm the baseline commit and clean task scope; rerun the recorded Red
   tests.
4. Implement §D in order. Never reset/resend sent or unknown items.
5. Keep the document root-cause criterion blocked until incident-specific
   evidence explains why that item became unknown. Do not infer the cause from
   the passing synthetic document tests.
6. Run §H validation and record actual results in §I and §J.

## H. Validation

- Targeted: channelcopy, channelstore, gateway resume/OpenAPI contract,
  publishing document, gotd document-media, and queue-detail tests.
- Regression: `go test ./...`; frontend automation/panel suite and
  `npm run typecheck` if the UI is touched.
- Static: `gofmt -l .`, `go vet ./...`, `go build ./...`, focused OpenAPI
  contract tests, frontend build/typecheck, and `git diff --check`.
- Done only when all acceptance criteria, including incident-specific
  document-root evidence, are satisfied. If that evidence is unavailable, report
  the queue continuation work separately and leave document diagnosis open.

## I. Progress

- [x] Discovery completed
- [x] Plan written
- [x] Tests written (§E)
- [x] Red verified (§F) — queue assertions fail against unchanged production
- [x] Approved by user
- [x] Implementation started
- [x] Targeted tests passed: channelcopy, focused OpenAPI contract, document
  publishing preservation/classification, gotd document filename, and queue UI.
- [ ] Regression tests passed: broader channelstore/gateway/docs and panel suites
  are blocked/failing on unrelated pre-existing tree drift; details below.
- [ ] Validation complete → status `DONE` (document incident evidence remains
  unavailable; handoff stays `BLOCKED`).

## J. Final notes

Queue service/store, OpenAPI, and queue-detail UI changes are implemented.
`go build ./...`, focused channelcopy tests, focused OpenAPI contract,
document-preservation/classification tests, gotd filename test, queue UI test,
and `git diff --check` pass. Broad Go package tests cannot currently pass:
channelstore/gateway test compilation references unrelated missing hardware
network APIs; docs broader tests have unrelated local-channel and hardware
contract failures; a gotd broader suite has an unrelated sticker readback
failure. `npm run typecheck` has four unrelated diagnostics in
channel-information/Stats; the full panel runner has unrelated existing
channel-information/chat-layout/hardware assertion failures. No production data
or live Telegram destination was changed or used. Exact document incident cause
remains unknown; request sanitized worker/RPC/publish evidence before changing
that pipeline.
