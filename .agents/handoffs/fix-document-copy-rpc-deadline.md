---
task_id: fix-document-copy-rpc-deadline
title: Investigate document copy deadlines in the publishing path
status: BLOCKED
created: 2026-12-03
updated: 2026-12-03
baseline_commit: 3994f633e9e893e9b221903d5579a386bbcaf2e3
approval: not_requested
---

# Document copy deadline investigation

## A. Metadata

Preparation is incomplete; this is not an implementation-ready handoff.
Approval of another handoff does not authorize implementation of this one.

## B. Requirements

### Problem

Message 3427 (28,023,134-byte APK) produced a destination RPC deadline and
unknown delivery outcome. No deployment logs or authorized test destination
were available here. The exact incident timer and worker stage are unknown.
Do not resend historical unknown items or claim the APK was copied.

### Desired behavior and acceptance criteria

Scope amendment: this handoff repairs **active synchronous media execution**.
It does not promise that an operation survives caller disconnection or process
restart. Durable manual acceptance remains separately required but deferred.

- [ ] Reproduce the issue through publishing, multipart RPC, worker and gotd
  adapter with acknowledged parts and a controlled Telegram transport.
- [ ] A progressing transfer outlives ordinary short request budgets while
  inactivity, cancellation, shutdown and resource limits remain bounded.
- [ ] Manual and bulk copy both work; ordinary RPC retains its short timeout.
- [ ] A stalled part is detected, a pre-publication failure cannot send, and a
  lost publication response is never blindly replayed.
- [ ] Successful publication returns and persists a valid destination ID.
- [ ] Diagnostics accurately distinguish bytes submitted from acknowledged
  bytes, capture sanitized causes and preserve unknown outcomes.
- [ ] Exercise the metadata/size matrix including actual APK only when
  explicitly authorized and to an isolated destination.

### Out of scope

Queue schema, unrelated fencing, migrations, webhook scheduling, APK-specific
workarounds, size-limit increases and changing accounts/backends.
Durable manual-publication acceptance, new job kinds, async responses, new
operation status/cancel routes and storing the edited request for later
execution are explicitly deferred.

## C. Code discovery

### Relevant files and call paths

- Panel manual route: `web/apps/web/app/lib/account-api.ts` calls
  `/api/v1/telegram/accounts/{account_id}/messages/copy`.
  `internal/gateway/telegram_accounts.go:780` starts a request timeout before
  routing to `gateway/publish.go:146` and `publishing.PublishTelegram`.
  The keyed route also sets a deadline in `gateway/gateway.go:522`.
- Bulk copy: account channel copy route enqueues work; `channelcopy/service.go:877-882`
  invokes the same publisher from the queue's context, not the initiating HTTP
  request. Its trace ID is attached to the attempt.
- `publishing/send.go:67-90` downloads and buffers source media;
  `publishing/telegram.go:158-177` sends via destination worker.
  `rpc/client.go:280-325` creates multipart in memory; `rpc/rpc.go:1790-1804`
  sets both HTTP total timeout and response-header timeout, defaults nonpositive
  timeout to 5s, and shares the header-limited transport with the stream client.
- Worker `rpc/rpc.go:1492-1582` decodes multipart; `worker/send.go:18-43`
  calls gotd; `gotdclient/send.go:61-81` uploads then publishes with the same
  context. `worker/server.go:91-97` sets read 15s and write 60s socket deadlines.
  A socket write deadline is not proof of handler cancellation. The public
  HTTP server has a 120s write timeout (`runtime/runtime.go:361-362`).
- Default request timeout is 30s (`appconfig/config.go:36`), not necessarily
  the deployed setting. Send and source buffer limit is 32 MiB.
- Pinned gotd v0.162.0 chooses big uploads only above 10,485,760 bytes.
  At 28,023,134 bytes: 131,072-byte parts, 214 total, default one thread.
  `uploader/big.go` acknowledges each part before the progress callback and
  retries false responses and handles flood waits; absence of progress needs
  bounded detection rather than waiting forever.
- `gotdclient/send.go:66-69` misleadingly reports the submitted byte length
  as uploaded even when upload fails. `publishing/errors.go` retains both
  classified error and original cause via multi-error unwrapping; RPC wire
  conversion and diagnostic sanitization still limit what can be recovered.
- `cmd/telesync/runtime.go:1346-1355` redirects both worker stdout and stderr
  to the daemon process's stderr; deployment log collection may still split,
  filter or discard output. Search for worker events beyond caller return.

### Graphify findings

Graph refreshed to baseline commit; 15,769 nodes and 71,834 edges. Code
extraction is refreshed; SQL parser was missing and document semantic
extraction was not refreshed. Source verification above is authoritative.

### Unknowns / risks

Effective daemon/worker binaries, configuration, selected backend, account
identities, incident event timeline, last acknowledged part, Telegram response,
and whether final publication began are unknown. The trace's total duration is
not upload duration; a missing event is not proof that a stage never ran.
In particular, local timeout mechanism below does not establish incident cause.

### Additional verified connected reproduction (2026-12-03)

`internal/gotdclient/publishing_deadline_integration_test.go` connects the real
`publishing.PublishTelegram` through `rpc.Client.SendMessage`, the multipart
handler, `worker.Service.SendMessage`, `gotdclient.Manager.SendMessage`, and
the pinned uploader to a `tgtest` MTProto server. Source message/media and
destination capability lookup are test doubles; SQLite, all sending
components, and the controlled MTProto protocol endpoint are real. With a
1-second RPC budget it completes 24 parts and observes sendMedia and ID 4321.
With a 100-ms RPC budget it is Red after the server successfully wrote eight
part responses, before it observes sendMedia. Because the default uploader is
single-threaded, subsequent part requests demonstrate that earlier responses
were received; the test does not instrument the actual uploader callback.
The error returned through publishing is sanitized and does not independently
identify which of the client's simultaneous timers fired.

Four additional connected cases send 28,023,134 synthetic bytes across the
same production path, exercising `upload.saveBigFilePart`, 214 parts, actual
received bytes, `.apk`/`.bin` and two MIME types independently. Each receives
ID 4321 and persists a succeeded idempotency record. These cases complete under
a generous test budget and do not establish that the real APK succeeds or that
the media path survives a short budget. Source and capability lookup remain
test doubles. Additional connected cases for 1 KiB, 10 MiB and 10 MiB + 1
passed, including verification of the small/big method boundary.

The connected `lost_publication_response` case has the controlled server
observe sendMedia and delay its response beyond the RPC deadline. The first
call returns unknown; the same idempotency key returns unknown on a second
call without a second sendMedia. This simulates uncertainty; it does not
assert the remote destination actually stored a message.

The existing isolated RPC acceptance test exposes `Client.Timeout exceeded
while awaiting headers`. A separate net/http transport test with no short
total timeout independently proves `ResponseHeaderTimeout` expires after
the complete request is received, but it does not configure the actual RPC
constructor separately. The production constructor couples both timers.
`TestSocketWriteDeadlineDoesNotItselfCancelHandlerContext` separately uses a
short-timeout Go HTTP server and observes an uncanceled request context after
the write deadline, followed by a failed response. It does not call
`worker.Serve`, whose deadlines remain hard-coded.
Explicit client cancellation reached the fake upload handler's context and
prevented its simulated publication; this is not a process-shutdown test.
Real worker/gotd upload rejection returned an error without sendMedia.

`go test ./internal/gateway -run '^TestAccount' -count=1` cannot compile due
to existing `stats_hardware_expanded_test.go` references to missing
`NetworkCounters`, `NetworkCounterSnapshot`, and `NetworkInterfaceCounter`.
This is a local test infrastructure blocker, not a Red for this task.

## D. Investigation and implementation plan

1. Extend the connected test to prove actual uploader progress callback
   reporting rather than just server response writes. Preserve
   the existing exact-size metadata and delayed sendMedia/idempotency tests.
2. Independently test enclosing gateway, RPC total and response-header
   timeouts, worker socket timeouts and context propagation. Exercise a stalled
   part, cancellation, shutdown and lost final response. Establish which
   changes are necessary before prescribing implementation.
3. Design the smallest bounded-progress execution path, without changing
   shared transport fields or detaching untracked work. Preserve unknown
   outcome and idempotency protections; prove both entry paths.
4. Add safe trace-correlated progress, correct byte counts and wrapped-cause
   diagnostics; do not expose credentials or assume missing logs prove state.
5. Once tests, exact contracts and reproduction are complete, change status to
   `AWAITING_APPROVAL`; stop until user explicitly approves this named handoff.

### Provisional file-level design, not an approved implementation contract

The more specific focused contract below supersedes this earlier summary where
they differ. The user scoped durable manual acceptance out of this delivery.

- `internal/rpc/rpc.go`, `internal/rpc/client.go`: use a separate immutable
  media execution transport/client, not per-request shared mutation, to avoid
  both total and response-header short limits on media sends. Keep ordinary
  requests bounded; bound connection and body transfer independently. A
  zero constructor timeout is not sufficient.
- `internal/gotdclient/send.go`: attach gotd `WithProgress` to confirmed part
  acknowledgements; remove the misleading failed `uploaded_bytes`, distinguish
  submitted from confirmed bytes, and design a cancellable tracked inactivity
  watchdog that is reset only by acknowledged progress. Bound the final
  `MessagesSendMedia` phase separately; a lost response remains unknown.
- `internal/worker/server.go` and handler: address the 60s write socket
  deadline without treating socket timeout as context cancellation. Verify a
  request-scoped approach to allowing a healthy long-running operation while
  retaining bounded read/inactivity behavior and shutdown. Tests currently
  cannot shorten `Serve`'s hard-coded deadlines: a smallest possible seam is
  an internal constructor or options for its `http.Server` timeouts, preserving
  existing public `Serve` behavior, or a test of a factored handler with a
  separately configured real `http.Server`. Select only after testing.
- `internal/gateway/telegram_accounts.go`, `gateway/gateway.go`, and
  `internal/runtime/runtime.go`: the account and keyed manual paths currently
  impose an enclosing deadline and the HTTP server has a 120s write deadline.
  A synchronous request can retain its original request context for copy and
  use request-scoped socket handling, but this must be validated for
  disconnect, server shutdown, proxy/client behavior and idempotency. Such a
  synchronous operation is not durable. Bulk `queue.Runner.Execute` already
  passes a cancelable job context renewed with its lease; prove behavior
  under shutdown and claim loss instead of replacing that context.
- Preserve `publishing/telegram.go` idempotency and unknown handling. Extend
  trace-correlated worker diagnostics with safe causes and progress. Exact
  wire/control protocol and watchdog contracts remain unchosen until tests
  establish how stalled worker/transport failures are bounded.

### Focused inactivity and lifecycle contract (preparation 2026-12-03)

The following is a concrete proposed contract, **not proof that all boundaries
are tested**. Existing implementation remains unchanged.

* Add `runtime.upload_inactivity_timeout` as a positive duration in
  `internal/appconfig/config.go`, default `2m`, validated as greater than zero
  and at most `24h`; a missing value takes the default, invalid values reject
  configuration. This is a policy choice, not historical incident evidence.
  Pass it to each account's manager using `gotdclient.ManagerOptions` in both
  `cmd/telesync/runtime.go` worker construction paths. A direct test option may
  use millisecond intervals; do not lower production validation for tests.
* In `gotdclient/send.go`, the **worker manager** owns the upload watchdog,
  bound to the existing request/lifecycle context. Proposed internal API:
  `newUploadProgressGuard(parent context.Context, interval time.Duration)
  (*uploadProgressGuard, context.Context)`, with guard implementing
  `uploader.Progress`, `Stop()` (idempotent, waits for tracked watchdog),
  `Done() <-chan struct{}` and sentinel `ErrUploadInactivity`. Use
  `context.WithCancelCause`; on timer expiry set the sentinel as cause,
  cancel upload and join watchdog. On success or failure stop/join it **before**
  sendMedia. Parent cancellation never becomes a positive upload failure.
  Track unique acknowledged part IDs with a synchronized set and confirmed
  bytes; only a newly confirmed part resets the timer. `ProgressState.Part`
  uses different zero/one-based conventions in gotd big/small upload, so
  interpret it consistently per upload mode. Use total and actual last-part
  length; do not multiply final parts indiscriminately. No total upload bound.
* Flood-wait policy: pinned `uploader/small.go` and `big.go` call
  `tgerr.FloodWait` internally **before** the progress callback and give no
  callback indicating scheduled wait. Wrap the uploader's two-method
  `uploader.Client` around the same `*tg.Client`: intercept
  `tgerr.AsFloodWait`, record safe wait seconds, and return a non-unwrapping
  typed `tgapi.FloodWait` to the uploader, so the uploader does not silently
  sleep past the inactivity bound. Stop the upload as a positively
  pre-publication rate-limited outcome, preserve retry-after through existing
  `FloodSeconds()` handling, and let existing queue policy decide scheduling.
  Never reset the watchdog for duplicate parts, a heartbeat, or flood waiting.
  Test both small and big part calls and cancellation; verify no premature
  automatic replay after any publication begins.
  Exact wrapper seam: `func newFloodAwareUploadClient(next uploader.Client) uploader.Client`
  in `internal/gotdclient`; each method calls the corresponding `next` method
  once, converts only `tgerr.AsFloodWait` to `tgapi.FloodWait` with the exact
  seconds and no `Unwrap` to the underlying `*tgerr.Error`, and returns all
  other errors unchanged. In gotd v0.162.0, `tgerr.AsType` uses `errors.As`;
  because the converted error has no `*tgerr.Error` in its chain,
  `tgerr.FloodWait` returns `(false, err)`, and both uploader loops exit rather
  than sleep/retry. `classifySendError`/`ClassifyError` must leave the wrapped
  `tgapi.FloodWait` discoverable by `errors.As` and worker's existing
  `FloodSeconds()` handling must preserve the duration. Never apply this to
  an error from final sendMedia, which remains potentially uncertain.
* On a **confirmed** inactivity abort before sendMedia, map a dedicated
  internal worker RPC sentinel/code through `worker/send.go` and
  `rpc/rpc.go`, with `errors.Is` preserved in the caller, then to existing
  public `publish_media_upload_failed` in `publishing/errors.go`. Never infer
  pre-publication status from absence of a log; if worker crashes or transport
  closes before an explicit pre-publication response, use unknown. Preserve
  sanitized errors and multi-error traversal. Confirmed counters and stage
  logs must distinguish preparation, bytes received by worker, submitted
  bytes, acknowledged bytes/part, publish invocation and response; unknown
  remains unknown. No public error code needs to change.
* For final sendMedia, stop the upload watchdog first, use a separately
  bounded child context for the final RPC based on the ordinary configured
  request budget, and preserve unknown for any cancellation/lost response
  once invocation may have begun. Never auto-replay such results.
* Manual execution remains synchronous. In account-scoped and keyed
  `gateway/telegram_accounts.go:accountsResource` and
  `gateway/gateway.go:serveTelegram` preserve the original HTTP request
  context separately before deriving the ordinary short lookup context.
  Account resolution, validation and authorization use the bounded context.
  Route only `POST .../messages/copy` to the original request's cancellation
  context for media execution, retaining account/actor/store scope values
  added by routing; do not make a child of the expired bounded context and
  do not use `context.Background` or `WithoutCancel`. Add short child
  contexts to source/destination metadata resolution and to lightweight calls.
  A caller disconnect or explicit cancellation
  cancels the worker; runtime shutdown also must cancel active request
  contexts using a daemon lifecycle parent (not an untracked background
  context). The API neither returns early nor claims durable acceptance.
  Clients/proxies must keep their own connection alive; lost responses remain
  unknown. Verify idempotency and permissions stay unchanged.
* `rpc.NewClientWithDialer` adds a separately constructed immutable media
  transport/client for `SendMessage` with media: no total or response-header
  timeout; retain dial/connection bounds and caller cancellation. Ordinary
  methods keep their current bounds. Worker receipt remains bounded by its
  read limits; do not use response traffic or worker heartbeats as upload
  progress. For sending without media retain the ordinary client.
* `worker.Serve` must keep its normal read/header/idle and control-response
  deadlines. Add `ServerTimeouts{ReadHeader, Read, Write, Idle time.Duration}`
  and `ServeWithOptions(ctx context.Context, ln net.Listener, handler
  http.Handler, timeouts ServerTimeouts) error`; existing `Serve` delegates
  with its unchanged defaults. Request-scoped media handler uses
  `http.NewResponseController(w).SetWriteDeadline(time.Time{})` before starting
  a potentially long media send, failing before upload if unsupported; bound
  receiver/read phase and watchdog separately, and do not flush success early.
  Keep ordinary control responses under the existing write deadline. During
  worker shutdown cancel active handler contexts immediately, then join
  handlers/watchdogs within shutdown grace; never replace the parent context
  wholesale. `internal/runtime/runtime.go` must similarly eliminate the
  public server's 120s response write cutoff **only for manual copy** while
  preserving shutdown/disconnect semantics. Test unsupported controllers and
  request deadline-setting errors before any external publication.
* Bulk `queue.Runner.Execute` remains owner: its job context cancels on
  shutdown or renewal failure and `channelcopy.Service.Execute` passes it
  through. Do not detach to an untracked goroutine, add tables, rework fencing,
  or equate lease renewal with upload progress.

| Component | Exact target / contract | Test evidence or remaining test |
| --- | --- | --- |
| Media RPC | `rpc.NewClientWithDialer`, `postMultipart` separate immutable media client | existing multipart acceptance Red; ordinary health timeout PASS; body-write and unresponsive-worker controls PASS under old timeout |
| Manual lifecycle | `accountsResource`, `serveTelegram`, `runtime.Run` request parent/write deadline | `TestAccountManualCopyProgressOutlivesOrdinaryRequestBudget` Red; disconnect/shutdown and socket tests still needed |
| Worker server | `Serve` delegates to `ServeWithOptions` signature above; per-request media write deadline | tagged media and ordinary control tests not compiled |
| Worker progress | `Manager.SendMessage`, guard API above, gotd callback | tagged inactivity/progress/duplicate tests, not compiled; end-to-end watchdog test still needed |
| Shutdown | `Serve` lifecycle cancellation | `TestWorkerShutdownCancelsInFlightMedia` Red; guard cleanup still needs integrated test |
| Bulk ownership | `queue.Runner.Execute` → `channelcopy.Service.Execute` | connected upload lease-loss and queue shutdown PASS; watchdog cleanup in connected case awaits proposed API |
| Errors and metrics | `worker.Service.mapSendError`, `rpc` wire classifier, `publishing.classifySend`, `gotdclient.SendMessage` | existing telemetry Red; dedicated inactivity wire and sanitized-chain test still needed |
| Publication safety | `publishing.PublishTelegram` idempotency | connected lost response/no replay PASS; tagged actual adapter watchdog no-send test awaits new API |

### New preparation-only tests and actual results

* `go test ./internal/gateway -run '^TestAccountManualCopyProgressOutlivesOrdinaryRequestBudget$' -count=1 -v`:
  genuine Red, 409 unknown after two simulated progress events. This isolates
  the actual account route, but substitutes the worker and does not simulate
  MTProto acknowledgements.
* `go test ./internal/gateway -run '^TestAccountManualCopyDisconnectCancelsWorker$' -count=1 -v`:
  PASS for canceled request context reaching the substituted worker through
  the account route; this does not use a real network disconnect.
* `go test ./internal/channelcopy -run '^TestBulkCopyHandlerKeepsJobContextForProgressAndCancellation$' -count=1 -v`:
  PASS for progress and cancel; actual channelcopy handler, test publisher,
  not connected real uploader.
* `go test ./internal/automation/queue -run '^TestLeaseLossCancelsRunningHandler$' -count=1 -v`:
  PASS; actual queue renewal cancellation, synthetic handler, not watchdog.
* `go test ./internal/worker -run '^TestWorkerShutdownCancelsInFlightMedia$' -count=1 -v`:
  genuine Red: actual `worker.Serve` shutdown does not cancel active request
  within 300 ms; fake Telegram upload. Cleanup closes the client and joins the
  server. This does not establish a production-safe grace policy by itself.
* `go test -tags upload_inactivity_contract ./internal/gotdclient -run '^TestUpload(InactivityGuard|ProgressAcross|GuardStops)' -count=1`:
  does **not compile** because `newUploadProgressGuard` and
  `ErrUploadInactivity` do not yet exist. The tagged stall, multi-interval,
  parent cancellation and duplicate-ack assertions have not executed. The
  stall test uses a real uploader with a controlled part client; it does not
  yet assert sendMedia count through the production adapter.
* `go test -tags upload_inactivity_contract ./internal/worker -run '^TestWorkerServeMediaOutlivesSocketWriteDeadline$' -count=1`:
  does **not compile** until `worker.ServeWithOptions` and
  `worker.ServerTimeouts` above exist. Not an executed server deadline test.
* `internal/gotdclient/stalled_upload_integration_contract_test.go` specifies
  `TestWorkerGotdStalledUploadReturnsPrePublicationCause` against the real
  RPC, worker, gotd and tgtest boundary. It requires the new manager option
  `UploadInactivityTimeout time.Duration` and `rpc.ErrUploadInactivity`,
  both absent today; it has **not executed**. It asserts initial part responses,
  a stalled part, the explicit pre-publication cause and zero sendMedia calls.
  The tagged watchdog unit contract additionally requires `newUploadProgressGuard`,
  `ErrUploadInactivity`, `Done()` and `Stop()`.
* Gateway compatibility repair: only
  `internal/gateway/stats_hardware_expanded_test.go` was changed. The unrelated
  lifetime-network test now detects absent fixture support and **skips**
  explicitly; when the field exists, reflection populates the original fixture
  and retains its original assertions. No hardware production code changed.
  `go test ./internal/gateway -run '^TestHardwareCurrentIncludesPersistentLifetimeNetworkTraffic$' -count=1 -v`
  compiled and SKIPPED, not passed. The existing account publish test passed.

### Must not change

Client/backend routing, historical unknown items, permissions, media cap,
contents, filename semantics and unrelated user changes.

### Deferred requirement: durable manual acceptance

Scope amendment: durable manual-publication acceptance is **deferred**, not an
acceptance criterion or dependency of the focused active-media fix. No new
job kind, status/cancel route, publication table or asynchronous 202 response
is authorized by this handoff. The synchronous route may be canceled when the
client disconnects and must never be described as durable. The longer-lived
manual context remains attached to request cancellation and daemon shutdown.
Bulk remains owned by the existing queue.

The current `/api/v1/telegram/accounts/{account_id}/messages/copy` is a
synchronous HTTP operation. It has **no durable background acceptance** before
its response. `TestAccountManualCopyDisconnectCancelsWorker` and
`TestCurrentManualCopySocketDisconnectBeforeDurableAcceptanceCancelsWorker`
describe the current pre-acceptance synchronous contract only. They are not
acceptance tests for request-independent work and must not be used to require
cancellation after durable acceptance.

The following table describes the **future deferred** background operation,
not the synchronous behavior being implemented by this handoff:

| Event | Required owner and action | Evidence / result / retry |
| --- | --- | --- |
| Validation before acceptance | HTTP request context owns validation; disconnect cancels it | No accepted operation and no publication; a new request is safe only when no acceptance occurred. |
| Future accepted background media execution | Durable queued operation, owned by queue claim and destination account | An atomic durable request + job reservation must exist before acknowledgement; observable operation ID/status and stable idempotency identity required. This is deferred. |
| Browser/socket disconnect after acceptance | Queue owner continues; disconnect is not explicit cancellation | Durable status remains queryable; no blind resend while outcome is unknown. |
| Ordinary HTTP budget expires after acceptance | Queue owner continues; HTTP response may be lost | Re-query same key/operation; do not infer send failure. |
| Explicit operation cancellation | Authorized owner requests cancellation; job/worker context is canceled | Record cancellation only if positively pre-publication; otherwise retain unknown and do not replay. |
| Worker/daemon shutdown | Lifecycle cancellation propagates to tracked job and watchdog | Persist or conservatively recover outcome; cancellation cannot undo a send already accepted by Telegram. |
| Queue ownership loss | Existing queue claim cancellation stops active upload | If publication could have started, quarantine/unknown; no automatic replay. |
| Lost final publication response | Queue/operation owns reconciliation | Store unknown and block automatic retry even if caller disconnected. |

For the deferred requirement, `channelstore.PublishOperation` stores a hash and result, not the
edited request; `automation.Job` has no request payload;
`channelstore.ChannelCopyOperation` records range/snapshot, and bulk
`requestFor` builds content from the source rather than preserving the manual
edited `publishing.Request` (text/entities/options). Simply wrapping manual
copy as a bulk range would lose user intent. A minimal durable slice must
atomically store the complete authorized request and enqueue an owner-scoped
single-publication job, persist stable publication identity, provide status
and explicit cancel, and recover incomplete sends conservatively. It may
require an additive migration because the inspected records do not store the
request. The exact schema/transaction, enqueue-repair, cancellation race
protocol, status/cancel HTTP shapes and synchronous compatibility strategy
are **not yet specified**, and are not blockers to the active-transfer fix.
Do not silently detach a goroutine or claim the
existing queue already supplies these guarantees. This is a focused dependency,
not authorization to restart the broader transfer roadmap. Any new/changed
HTTP status, polling or cancellation contract requires
`.agents/skills/api-documentation/SKILL.md`, `docs/openapi.yaml` and the
associated contract tests; an unavoidable schema change requires a new
migration, never modification of an applied migration.

## E. Test inventory

| Test | Result | Scope |
| --- | --- | --- |
| `TestProgressingMediaUploadOutlivesOrdinaryRPCBudget` | FAIL, genuine Red | Multipart RPC client/handler, real gotd uploader, controlled part acknowledgements; substitutes worker and MTProto transport; not full publishing path. |
| `TestPinnedUploaderDocumentSizesAndNames` | PASS | Real uploader with fake part client: 1 KiB, 10 MiB, 10 MiB+1, 28,023,134 bytes with `.apk` and `.bin`. Not a MIME or worker test. |
| `TestProgressingMediaUploadControl` | PASS | Same multipart/uploader responder and fixture with longer control budget. |
| `TestPublishingMultipartWorkerGotdProgressDeadline` | control PASS; ordinary-budget FAIL | Real publishing, multipart RPC, worker and gotd manager; fake source and destination capability lookup; tgtest protocol endpoint. |
| `TestPublishingMultipartWorkerGotdProgressDeadline/lost_publication_response` | PASS | Controlled sendMedia invocation with delayed response; existing publishing idempotency returns unknown and does not repeat the call. |
| `TestWorkerGotdUploadRejectionNeverInvokesPublication` | PASS | Real worker, RPC, gotd and tgtest rejection; zero observed sendMedia. |
| `TestFailedUploadDiagnosticsDoNotClaimSubmittedBytesWereUploaded` | FAIL | Real gotd upload failure logs `uploaded_bytes=7` for seven submitted bytes, despite no acknowledgement. |
| `TestMultipartUploadExplicitCancellationReachesWorker` | PASS | Multipart RPC request cancellation reaches fake upload handler; no simulated publication. |
| `TestResponseHeaderTimeoutIndependentOfTotalBudget` | PASS | Isolated Go transport header timeout; total client timeout is larger. |
| `TestSocketWriteDeadlineDoesNotItselfCancelHandlerContext` | PASS | Real net/http socket deadline control; does not execute worker.Serve. |
| Existing `TestCopyUnknownDeliveryIsTerminalAndNotAutomaticallyRetried`, `TestCopyCanResumePendingItemsFromAnUnknownOperationWithoutResending`, `TestCopyRecoversAnInFlightItemAsUnknownWithoutResending` | PASS | Real channelcopy logic with test publisher; not a lost Telegram response. |
| Existing `TestDocumentPublishFailuresDistinguishPreparationRefusalAndUnknown`, `TestUnverifiedStickerResultIsUnknownAndIsNotRetried` | PASS | Publishing tests using existing fake worker, not a real lost response. |

## F. Red-phase evidence

### Preparation classification audit

Categories are A executed behavioral Red, B executed passing control,
C written contract awaiting a specified missing API, D unwritten/incomplete,
E environmental or unrelated compilation failure, F skipped.

| Category | Test or coverage |
| --- | --- |
| A | `TestProgressingMediaUploadOutlivesOrdinaryRPCBudget`; `TestPublishingMultipartWorkerGotdProgressDeadline/ordinary_budget`; `TestFailedUploadDiagnosticsDoNotClaimSubmittedBytesWereUploaded`; `TestAccountManualCopyProgressOutlivesOrdinaryRequestBudget` (current synchronous path); `TestWorkerShutdownCancelsInFlightMedia`; `TestWorkerShutdownCancelsConnectedGotdUpload`; `TestMediaDeadlinePolicyFailureDoesNotInvokeWorker`. |
| B | Connected control, exact-size/name/MIME and threshold matrix, lost-response/no replay, upload rejection, cancellation, header/socket controls, `TestOrdinaryHealthRPCRetainsShortTimeout`, `TestQueueOwnershipLossCancelsConnectedWorkerUpload`, synthetic bulk context control, manual request-context cancellation and `TestCurrentManualCopySocketDisconnectBeforeDurableAcceptanceCancelsWorker`. The latter two describe the current pre-acceptance synchronous contract only. |
| C | `upload_inactivity_contract_test.go` guard tests; `stalled_upload_integration_contract_test.go` stalled-upload test; `server_media_deadline_contract_test.go` Serve test. Missing symbols and limitations follow below. These were **not executed**. |
| D | Connected daemon process shutdown; watchdog cleanup under connected lease-loss/shutdown; private RPC body-write/read stall bounds; flood-wait tests require the tagged wrapper seam (category C), and ordinary worker control-server test is now written under the existing `ServeWithOptions` seam (category C). Durable manual acceptance/storage/status/cancel tests are explicitly deferred and not blockers. |
| E | Prior gateway hardware test compile mismatch; locally isolated by a test-only conditional skip, not by a production fix. Full gateway suite remains unrun. An exhaustive `-gcflags=all=-e` contract compile exited 1 when the harness output file could not be written: `No space left on device`; it did not provide a complete diagnostic. This is separate from the observed ordinary tagged compile errors. |
| F | `TestHardwareCurrentIncludesPersistentLifetimeNetworkTraffic`: `NetworkCounters` field absent. Prior to the test-only change the package failed compilation, not a skip. The lifetime persistence/traffic assertions do not run; this change was necessary for focused gateway validation in this checkout and is not hardware coverage. |

### C: missing API compile contracts

1. Package `internal/gotdclient`: unexported
   `func newUploadProgressGuard(parent context.Context, interval time.Duration) (*uploadProgressGuard, context.Context)`;
   type `uploadProgressGuard` implements
   `Chunk(context.Context, uploader.ProgressState) error`, `Stop()` and
   `Done() <-chan struct{}`; sentinel `var ErrUploadInactivity error`. The
   returned context carries cancellation causes, the watchdog deduplicates
   acknowledged progress and Stop joins it. Implementation step: worker
   progress/watchdog contract in §D. Tests in
   `internal/gotdclient/upload_inactivity_contract_test.go`:
   `TestUploadInactivityGuardStopsStallBeforePublication`,
   `TestUploadProgressAcrossSeveralInactivityIntervals`,
   `TestUploadGuardStopsOnParentCancellation`,
   `TestDuplicateAcknowledgementDoesNotResetInactivity`; additionally
   `TestFloodAwareUploaderReturnsWaitWithoutInternalRetry` requires
   `func newFloodAwareUploadClient(next uploader.Client) uploader.Client`.
   Actual compile diagnostics: `undefined: newUploadProgressGuard` and
   `undefined: ErrUploadInactivity` and, after adding the flood test,
   `undefined: newFloodAwareUploadClient`. After implementation run
   `go test -tags upload_inactivity_contract ./internal/gotdclient -run '^Test(UploadInactivityGuard|UploadProgressAcross|UploadGuardStops|DuplicateAcknowledgement|FloodAwareUploader)' -count=1`.
2. Package `internal/gotdclient` `ManagerOptions` field
   `UploadInactivityTimeout time.Duration`; package `internal/rpc` sentinel
   `var ErrUploadInactivity error`, mapped from a positively identified
   pre-publication inactivity wire code. Implementation steps: manager wiring
   and error/metrics in §D. Test
   `internal/gotdclient/stalled_upload_integration_contract_test.go`:
   `TestWorkerGotdStalledUploadReturnsPrePublicationCause`. Run
   `go test -tags upload_inactivity_contract ./internal/gotdclient -run '^TestWorkerGotdStalledUploadReturnsPrePublicationCause$' -count=1`.
   The command currently stops on the package-internal missing guard symbols
   above, before the external test package is compiled; the absent option and
   sentinel are verified by source inspection but further compile errors
   cannot yet be ruled out. Therefore this test is **C with incomplete
   compile verification**, not a passing test.
3. Package `internal/worker`:
   `type ServerTimeouts struct { ReadHeader, Read, Write, Idle time.Duration }`
   and `func ServeWithOptions(ctx context.Context, ln net.Listener, handler http.Handler, timeouts ServerTimeouts) error`.
   `Serve` delegates with its existing defaults; media-only response deadline
   adjustment must fail safely before starting upload when unsupported.
   Implementation step: worker server in §D. Test
   `internal/worker/server_media_deadline_contract_test.go`:
   `TestWorkerServeMediaOutlivesSocketWriteDeadline` and
   `TestWorkerServeOrdinaryControlRetainsWriteDeadline`. Actual compile errors:
   `undefined: worker.ServeWithOptions`, `undefined: worker.ServerTimeouts`.
   Run `go test -tags upload_inactivity_contract ./internal/worker -run '^TestWorkerServe(MediaOutlivesSocketWriteDeadline|OrdinaryControlRetainsWriteDeadline)$' -count=1`
   after implementation. Those are the only errors reported for this package,
   but subsequent compilation and behavior cannot be guaranteed in advance.

Additional run evidence:
`go test ./internal/gotdclient -run '^TestQueueOwnershipLossCancelsConnectedWorkerUpload$' -count=1 -v`
PASS: actual queue `Runner.Execute`, real RPC, worker, gotd and tgtest; queue
renewal store is a controlled test double. A failed renewal cancels the
connected stalled upload; no sendMedia observed.
`go test ./internal/gotdclient -run '^TestWorkerShutdownCancelsConnectedGotdUpload$' -count=1 -v`
is a genuine Red: actual `worker.Serve` cancellation fails to stop the
connected gotd upload within 400ms. Controlled stalled Telegram part, no
claim that shutdown can reverse a publication.
`go test ./internal/gotdclient -run '^TestQueueShutdownCancelsConnectedWorkerUpload$' -count=1 -v`
PASS: canceling the actual queue runner's parent cancels RPC and worker/gotd
upload before sendMedia; renewal store is a controlled test double. This does
not start the full daemon or prove a future watchdog is cleaned up.
`go test ./internal/rpc -run '^TestOrdinaryHealthRPCRetainsShortTimeout$' -count=1 -v`
PASS. `go test ./internal/rpc -run '^TestMediaDeadlinePolicyFailureDoesNotInvokeWorker$' -count=1 -v`
is Red: unsupported response deadline controller currently produces HTTP
200 and invokes the test backend once, rather than failing before invocation.
`go test ./internal/gateway -run '^TestCurrentManualCopySocketDisconnectBeforeDurableAcceptanceCancelsWorker$' -count=1 -v`
PASS over a real local client socket; this asserts the **current
pre-acceptance synchronous** behavior only. None of these tests asserts that
an accepted durable job stops on socket disconnect.

The preparation workflow permits C with an exact contract; missing production
symbols alone are not a blocker. The durable accepted-operation contract is
deferred. Unresolved in-scope transport-stall behavior and the D tests remain
genuine preparation gaps.

### In-scope transport stall gap

The existing short `http.Client.Timeout` is presently the **only demonstrated
bound** in `TestUnresponsiveMediaWorkerDoesNotHangIndefinitely` and
`TestMediaRPCStalledBodyWriteRemainsBounded`: both PASS against the old
implementation, but do not distinguish a stalled private RPC from a healthy
upload. A separate media transport with both timeouts removed could wait
forever if the worker stops reading a multipart body or is wedged after receipt
but before starting its upload watchdog. `ResponseHeaderTimeout` cannot simply
be kept: it also interrupts healthy upload while the worker is preparing its
final answer. The current §D statement “retain dial/connection bounds” does not
specify a complete read/write inactivity mechanism, ownership, or a protocol
that permits the caller to distinguish confirmed progress from silence. This
is a safety/implementation-contract blocker, not a need for durable manual
acceptance. Preserve these two bounded-wait tests; add tests proving real
progress is not penalized while stalled body and unresponsive worker are
bounded before selecting an exact mechanism. Do not equate worker heartbeats
with Telegram progress or flush a successful response early.

Command:
`go test ./internal/rpc -run '^TestProgressingMediaUploadOutlivesOrdinaryRPCBudget$' -count=1 -v`

Exit 1:
```
progressing upload failed after 8 acknowledged parts: rpc: worker did not answer in time: Post "http://worker/messages": context deadline exceeded (Client.Timeout exceeded while awaiting headers)
```

The test sends 3 MiB via actual multipart RPC, feeds decoded bytes to the real
pinned uploader and acknowledges parts every 10ms; its 100ms HTTP client
timeout interrupts progress. The successful ID is synthetic, not a Telegram
publication. This establishes only the HTTP total timeout mechanism in the
test; it does not independently establish response-header timeout, worker
write timeout, manual/bulk lifecycle behavior or incident-specific root cause.

`go test ./internal/rpc -run '^TestPinnedUploaderDocumentSizesAndNames$' -count=1 -v`
passed all five cases. This does not test MIME handling or the actual APK.

Additional Red commands:
`go test ./internal/gotdclient -run '^TestPublishingMultipartWorkerGotdProgressDeadline$' -count=1 -v`
failed only ordinary_budget after 8 part responses; control passed with 24
parts and destination ID 4321.
`go test ./internal/gotdclient -run '^TestFailedUploadDiagnosticsDoNotClaimSubmittedBytesWereUploaded$' -count=1 -v`
failed on a real uploader rejection because the logged failed event reported
`uploaded_bytes=7`.

The exact-size matrix passed:
`go test ./internal/gotdclient -run '^TestPublishingMultipartWorkerGotdProgressDeadline/incident_size_' -count=1 -v`.
The socket control passed:
`go test ./internal/worker -run '^TestSocketWriteDeadlineDoesNotItselfCancelHandlerContext$' -count=1 -v`.
Connected threshold cases passed:
`go test ./internal/gotdclient -run '^TestPublishingMultipartWorkerGotdProgressDeadline/(small|threshold|above_threshold)$' -count=1 -v`.

The two integration failures are genuine assertion failures against unchanged
production code. They do not yet constitute the complete safety test suite.

## G. Implementation instructions

BLOCKED: finish the missing reproduction and Red tests before requesting
approval. Do not edit production behavior under this handoff yet. Explicit
approval must name this file; then follow `.agents/workflows/implement-handoff.md`.
Next executable step: define and test how a private media RPC detects a stalled
body write or a worker stuck before its upload watchdog starts without
mistaking a healthy upload for inactivity, then complete daemon shutdown and
connected watchdog-cleanup tests. `TestWorkerServeOrdinaryControlRetainsWriteDeadline`
is written behind the documented existing worker server seam. Durable manual
acceptance is deferred and not a blocker; historical logs are not a blocker.

## H. Validation

Run the two commands above, expanded end-to-end targeted tests, affected RPC,
worker, gotd, publishing, channelcopy and gateway suites, `go test ./...`,
`go vet ./...`, `go build ./...`, and formatting/diff checks. Report existing
unrelated failures separately. Verify a live result only with explicit
authorization and an isolated destination, including filename, size and hash.

## I. Progress

- [ ] Discovery completed
- [ ] Plan complete and implementation-ready
- [ ] Complete production-path tests written
- [x] Partial Red verified
- [ ] Approved by user
- [ ] Implementation started
- [ ] Targeted tests passed
- [ ] Regression tests passed
- [ ] Validation complete

## J. Final notes

Preparation preflight on 2026-12-03: baseline matches HEAD, working-tree changes
were reviewed and existing unrelated `.dockerignore`/`.gitignore` left intact;
the original RPC Red was rerun and still fails after eight acknowledged parts.
The connected control and uncertain-response case passed, its ordinary-budget
case remains Red. `git diff --check` passed and changed Go files were formatted.
No implementation authorization was requested or recorded; the implementation
gate was not attempted because this handoff remains incomplete.

No live credentials, runtime logs, actual APK, or isolated-destination
authorization were supplied. No production code, worker, Telegram message,
queue record or deployment was changed. Existing `.dockerignore` and
`.gitignore` modifications were left untouched.
