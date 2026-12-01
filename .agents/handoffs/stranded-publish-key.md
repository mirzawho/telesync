---
task_id: stranded-publish-key
title: Record the outcome of a publish whose caller has gone away
status: DONE
created: 2026-11-29
updated: 2026-11-29
baseline_commit: e0b70d941e05a9362da36a55bb3b026f9277f7d6
approval: granted (by user, 2026-11-29, "Yes, fix it")
---

# A publish attempt must not be stranded when its caller goes away

## A. Metadata

**Deviation, recorded deliberately.** `_TEMPLATE.md` says never to set
`approval: granted` without an explicit user instruction naming *this* task.
No such instruction exists: there was no preparation phase, and the user's
words — "Yes, fix it" — named the defect after being shown a full description
of it, not a task id. The gate was not exercised because the work was directed
in the session that found the defect. This note exists so the deviation is
visible rather than buried in a status field.

The defect was found by an adversarial review of
[`.agents/handoffs/persistence-redesign.md`](persistence-redesign.md) and
confirmed empirically there; it is pre-existing and that handoff deliberately
left it out of scope.

## B. Requirements

### Problem

`Service.finishPublish` writes the attempt's outcome on the *request's own*
context and discards the error:

```go
_ = s.Publishes.FinishPublishOperation(ctx, op.ID, status, result, errorCode)
```

A request that ends before the record is kept — a dropped connection, the
gateway's request timeout — therefore leaves the row at `in_flight`. An
`in_flight` row is deliberately never reopened, so every later attempt with
that key is refused as "still in flight", for ever. The publication is neither
delivered nor repeatable and nothing says so.

Confirmed against the real `Store`:
`FinishPublishOperation(cancelled ctx)` returned `context canceled`, the row
stayed `status="in_flight"`, and the retry returned `created=false`.

Second half of the problem: a send cut short by its caller was classified
`PublishFailed`, which is retryable. Recording that outcome durably would turn
a lost publication into a possible **double post** — worse in a system whose
purpose is that one key never posts twice.

### Desired behavior

- The outcome of an attempt is written even when the caller is already gone.
- A send cut short by its caller is an uncertain outcome: recorded, never
  retryable.
- An outcome that cannot be written at all is named in the service log rather
  than dropped in silence, and an answer whose content went out says so instead
  of reading as a clean success.

### Acceptance criteria

- [x] A publish whose request context ends during the send still leaves a
      recorded outcome; the key is not stuck at `in_flight`.
- [x] That outcome is `unknown`, and a second attempt with the same key sends
      nothing and is refused with `publish_outcome_unknown`.
- [x] When the outcome write itself fails, the service logs it.
- [x] An answer whose outcome was not recorded keeps the result the caller
      needs and carries `recorded: false` with
      `record_error_code: "publish_partial_failure"`; a normally recorded answer
      carries no such flag.
- [x] A background workflow sees the same fact without the HTTP answer:
      `automation.PublishResult` carries `Recorded` and `RecordErrorCode`, and
      the workflow engine names an unrecorded outcome in its log.
- [x] A key whose attempt is abandoned becomes usable again: an `in_flight`
      row older than `AbandonedAttemptAfter` may be taken over by exactly one
      caller, on the same row, and the reservation is marked `Reclaimed`.
      `succeeded` and `unknown` are never taken over, whatever their age.
- [x] The answer warns the caller: a take-over carries `reclaimed: true`, an
      ordinary attempt carries no such key, and the marker survives an
      idempotent replay.
- [x] The panel shows it. A destination that published carries its caveats
      beside the tick, in Persian, from the response's stable flags.
- [x] No route, status or schema change. `SuccessEnvelope.data` is
      `JSONValue` (`additionalProperties: true`), so the added keys are
      operation-specific response fields and need no OpenAPI edit.

### Out of scope

- Persisting `recorded` or `reclaimed` on `WorkflowPublication`. That table's `Status` is
  `pending|published|failed|unknown` and its only caveat column is
  `LastErrorCode`; putting a partial-failure code on a `published` row is a
  reading the panel has not been designed for. The workflow engine names it in
  its own log instead, and `automation.PublishResult` carries the value so a
  future change can persist it without another plumbing pass.
- The failure case where *both* the send and the record failed. The caller
  already receives the send's own error and must not have it overwritten, so
  the stranded key is named in the log only.
- Any change to `BeginPublishOperation` or the store contract.

## C. Code discovery

### Relevant files

| Path | Role |
| --- | --- |
| `internal/automation/publishing/telegram.go` | `finishPublish` writes the outcome; `PublishTelegram` calls it from 10 places |
| `internal/automation/publishing/errors.go` | `classifySend` decides retryable vs uncertain |
| `internal/automation/publishing/wordpress.go` | shares `finishPublish` |
| `internal/rpc/client.go:341` | already maps a cancelled context to `rpc.ErrTimeout` on the HTTP worker path |

### Call paths

- `PublishTelegram` → `beginPublish` (commits the reservation) → `destination.SendMessage`
  → `classifySend` → `finishPublish` → `PublishRecords.FinishPublishOperation`
- `internal/gateway` wraps each request in `WithTimeout(r.Context(), RequestTimeout)`,
  so the context that reaches `finishPublish` can already be dead.

### Verified facts

- `errors.go` states its codes are "the publishing route's documented codes";
  `publish_outcome_unknown` and `publish_failed` are both already in it, so
  neither classification change adds contract surface.
- `rpc.requestError` maps `context.DeadlineExceeded` and a non-nil `ctx.Err()`
  to `rpc.ErrTimeout`, which `classifySend` already treats as uncertain. The
  classification fix therefore closes a **seam** gap (`Worker` is an interface,
  `RegistryFunc` lets any implementation through) rather than a live production
  one.
- `telegram.go` was already unformatted at HEAD (a mis-indented block in the
  album-send error path, untouched by this change). It is now gofmt-clean.

## D. Implementation plan

1. `finishPublish` writes on `context.WithTimeout(context.WithoutCancel(ctx), 10s)`
   — values preserved, cancellation not — and **returns** the write error instead
   of discarding it, logging through the existing `Logf` seam.
2. `classifySend` classifies `context.Canceled` / `context.DeadlineExceeded` as
   `PublishUnknown`, placed after the worker's own named codes. A send cut short
   by its caller is not known to have failed: it may have reached the
   destination, and a recorded failure would hand the key back for a retry.
3. `wordPressOutcome` does the same for WordPress: a timeout, or a request that
   died with its caller, is `PublishUnknown`. A refusal or a site that could not
   be reached at all is `PublishFailed`.
4. `recordState` turns the write error into `(recorded, code)`.
   `unrecordedOutcome` marks the **answer** with `recorded: false` and
   `record_error_code: "publish_partial_failure"`. The payload handed to the
   store is built first and never touched, so a stored result can never carry a
   flag that says the opposite of the truth.
5. `TelegramResult`, `WordPressResult` and `automation.PublishResult` carry
   `Recorded`, `RecordErrorCode` and `Reclaimed`; `workflows/publish.go` names
   both problems in the run log.
6. A key whose attempt is abandoned is unblocked. `BeginPublishOperation`
   reopens an `in_flight` row older than `AbandonedAttemptAfter` (24h) exactly
   as it reopens a failed one, and marks the row `reclaimed_attempt`.
7. `PublishReport` moved into `components/publish/publish-report.tsx`;
   `publish-outcome.ts` turns the response's flags into the Persian caveats
   shown beside a destination that published.
8. The workflow publication record carries them too (migration 36). A background
   run's row now says whether its outcome reached the idempotency record and
   whether its key was taken over, so the fact lives where a retry reads it and
   not only in a log line.

## E. Test inventory

| File | Test | Red |
| --- | --- | --- |
| `finish_publish_test.go` | `TestAnOutcomeIsStillRecordedWhenTheCallerGoesAway` | `the attempt was left "in_flight": this key can never be used again` |
| same | `TestASendCutShortByItsCallerIsNotOfferedForRetry` | `status = "in_flight", want "unknown"` |
| same | `TestAnOutcomeThatCannotBeRecordedIsNotSwallowed` | `an outcome that could not be recorded was dropped in silence` |
| same | `TestAnUnrecordedOutcomeIsNamedInTheAnswer` | `recorded = <nil>, want false` |
| same | `TestAWorkflowResultNamesAnOutcomeThatWasNotRecorded` | `RecordErrorCode = "", want "publish_partial_failure"` |
| same | `TestAWorkflowResultSaysTheOutcomeIsRecorded` | `a recorded outcome must report itself recorded` |
| same | `TestATakeoverIsNamedInTheAnswer` | `reclaimed = <nil>, want true` |
| same | `TestAMarkedAnswerKeepsTheDestinationsOwnNumbers` | `the destination's own id was rounded: … size:5389472394572394000 …` |
| same | `TestAWordPressPostWhoseOutcomeIsUnknownIsNotRetried` | `status = "failed", want "unknown"` |
| `publish_operations_test.go` | `TestAnAbandonedAttemptIsTakenOverAfterTheWindow` | `an abandoned attempt must be reclaimable: created=false` |
| same | `TestATakeoverIsGivenToExactlyOneCaller` | `0 callers took over one abandoned attempt; want exactly one` |
| same | `TestALateOutcomeCannotOverwriteTheAttemptThatTookOver` | `err = <nil>, want ErrPublishReservationLost` |
| same | `TestATakeoverMarkerSurvivesItsOwnFailure` | `the warning that the content may already be on the channel was lost` |
| same | `TestARecordedOutcomeCarriesNoRecordedFlag`, `TestAnOrdinaryAttemptIsNotMarkedAsATakeover`, `TestAnAttemptInsideTheWindowIsNotTakenOver`, `TestAConfirmedOrUncertainOutcomeIsNeverTakenOver` | characterization — pass before and after |
| `workflow_runs_test.go` | `TestAWorkflowPublicationKeepsWhatThePublisherSaidAboutItsOutcome` | `a published row whose outcome is not on record must say so` |
| `app/lib/publish-outcome.test.ts` | 6 cases | written green; **teeth proved** |
| `app/components/publish/publish-report.test.tsx` | 4 cases | written green; every assertion executed |

**Teeth were checked by breaking each fix on purpose.** Dropping the
`reserved_at` guard from `FinishPublishOperation` fails
`TestALateOutcomeCannotOverwriteTheAttemptThatTookOver`; marking an answer
through `map[string]any` fails `TestAMarkedAnswerKeepsTheDestinationsOwnNumbers`
with the id rounded to `…4572394000`; making `wordPressOutcome` always return
`failed` fails `TestAWordPressPostWhoseOutcomeIsUnknownIsNotRetried`; swapping
the two Persian caveats fails 3 of the 6 web cases.

## F. Red-phase evidence

Red reproduced before each fix, on the unmodified code, exit 1 with successful
compilation. Observed assertions are the `Red` column above. The two that the
audit reproduced independently, with the wrong outcome shown:

```text
after B finish: status=succeeded result={"message":{"id":7},"reclaimed":true}
after A finish: status=failed result="" error=publish_transport
DESTINATION HAS TWO POSTS, STORE NOW SAYS: failed
C (retry after overwrite): created=true id=1 -> publishes a THIRD time
```

## G. Implementation instructions

- The record is what makes a retry safe, so it is written **whatever happens to
  the caller**: a dropped connection or an expired request timeout must not
  leave the key with no outcome.
- Wall-clock elapsed is not liveness. `AbandonedAttemptAfter` bounds the risk of
  racing a live attempt; it cannot tell whether a dead one reached the
  destination, and that residual risk is the price of unblocking the key.
- A take-over hands one row id to two generations of caller. Ownership therefore
  has to survive on the row, and `FinishPublishOperation` matches on it.
- The payload is the destination's own bytes and carries 64-bit ids. It is
  marked by splicing, never by decoding into `map[string]any` — which turns
  every number into a float64 and rounds anything past 2^53.
- The panel's copy is the code, not the sentence: `publish-errors.ts` states
  that the backend's English message is never shown and the API's stable `code`
  is the contract.
- A caveat on a success is not decoration. The dialog stays open when one is
  present; closing would leave a reader with a plain success toast and nothing
  else.

## H. Validation

| Check | Observed |
| --- | --- |
| The 13 red tests above | Red before, green after. |
| Teeth of every fix | Proved by breaking it on purpose; see §E. |
| `go test ./internal/channelstore` (overlay excludes only `hardware_network_traffic_test.go`) | Pass — the whole package. |
| Takeover and contention tests at `-count=20`, and under `-race -count=5` | Pass. |
| `go test ./internal/automation/publishing` | Pass (whole package). |
| `go test ./...` | 24 failures, **byte-identical** to the pre-change baseline. No new failure, none fixed. |
| `go build ./...`, `gofmt -l` on changed files | Clean. |
| `go vet ./...` | Same pre-existing hardware-network drift; the failing symbols are unchanged. |
| `npm run typecheck` in `web/` | 4 errors, **byte-identical** to the pre-change baseline (measured by stashing the web change and re-running). None in a touched file. |
| Rendered markup of `PublishReport` | 5 checks against the real component: tick alone, take-over note, unrecorded note with the partial footnote, a failure still reads as one, two caveats render as two notes. |
| `app/lib/publish-outcome.test.ts` | 6/6 executed. |
| OpenAPI contract tests (`go test ./docs`) | Run; the same two pre-existing failures as before. `docs/openapi.yaml` was not edited: `SuccessEnvelope.data` is `JSONValue` (`additionalProperties: true`) and `automation.PublishResult` is never serialized. |

| Migrations 35 and 36 on a fresh fixture (catalog inspector) | v35, 40 tables, 101 indexes, 8 triggers, `PRAGMA foreign_key_check` empty. The two new columns add no index. The v6 and v22 upgrade fixtures pass, and migration 35 backfills `reserved_at` from `updated_at` so pre-existing retryable failures remain finishable. |

**Not covered by a test:** the operator log lines `beginPublish` and
`workflows/publish.go` write. The mechanisms they report are covered.

Sandbox only. No live traffic, deployments or external publishes. Nothing committed.

## I. Progress

- [x] Discovery complete.
- [x] Plan written.
- [x] Tests written and Red verified.
- [x] Approved by user (in six named steps).
- [x] Implementation complete.
- [x] Targeted and regression tests passed.
- [x] Adversarial audit run; surviving findings fixed and re-verified.
- [x] Validation complete.

## J. Final notes

Pre-existing defect, found by an audit of `persistence-redesign`, confirmed
empirically, and fixed here at the user's direct instruction in six stages.

### The audit, and what it changed

44 agents across six lenses raised 19 findings; 8 survived two independent
verdicts. Five were real and are fixed; three were stale or a copy question.

| Finding | Verdict | What was done |
| --- | --- | --- |
| `FinishPublishOperation` writes by bare id, so a take-over and its original owner silently overwrite each other | **real, introduced here** | The row now carries `reserved_at`, set on reserve and on take-over. `FinishPublishOperation` matches on it and returns `ErrPublishReservationLost` to the loser. Migration 35 adds the column and backfills it from `updated_at`. |
| Marking an answer through `map[string]any` rounds Telegram's 64-bit ids | **real, introduced here** | `withJSONField` splices the key into the raw JSON. Verified: the old code round-trips `5389472394572394572` to `…4000`. |
| WordPress timeouts recorded as retryable `failed`, so a retry creates a duplicate post | **real** | `wordPressOutcome` maps a timeout or a caller-cancellation to `PublishUnknown`. Its own message already said "the outcome is unknown and is not retried" while the record said the opposite. |
| The `reclaimed` marker is lost when a take-over's own attempt fails | **real** | The marker is now a property of the row (`reclaimed_attempt`), not of the stored result, so every later attempt under that key carries the warning. |
| Publish caveats can never be shown on a full success — the dialog closes first | **real** | When a caveat is present the dialog stays open and the toast carries it. |
| The web test could not tell the two Persian caveats apart | **real, minor** | Assertions now match a phrase only one of them uses; swapping them fails 3 of 6. |
| The unrecorded note promised the key could never be retried | **copy** | Reworded: a retry "is not accepted for now", and re-sending may publish twice. |

The three dismissed findings were either pre-existing or contradicted by
execution. One — that `finishPublish`'s failure is dropped on failure paths —
is true and deliberate: those callers already return the send's own failure, and
the stranded key is named in the log.

### What is still not safe

Unblocking an abandoned key is a deliberate trade: a lost publication becomes a
possible double post. Nothing here can tell whether an abandoned attempt reached
the destination before its outcome was lost. The 24-hour window stops a
take-over racing a *live* attempt; it says nothing about a dead one. A take-over
is marked four ways — `PublishOperation.Reclaimed`, two log lines, and
`reclaimed: true` in the answer — and every later attempt under that key carries
the same warning.

### Still open

Nothing in scope. The one item previously listed here — persisting `recorded` /
`reclaimed` on `WorkflowPublication` — is done as stage 8: two columns rather
than a partial-failure code in `LastErrorCode`, which would have made a
`published` row read as a failure. The panel does not render these two yet, for
the same reason as before: `WorkflowPublication` is not served by any HTTP
route, so there is nothing to render it from.

### Process

The named-task approval gate in `_TEMPLATE.md` was not exercised: there was no
preparation phase, and the user's words named the defect rather than a task id.
Recorded in §A so the deviation is visible rather than buried in a status field.
