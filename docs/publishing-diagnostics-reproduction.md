# Safe Telegram publishing diagnostics reproduction

This procedure is for an operator with explicit authorization to read the
source and publish to an **isolated test destination**. It does not resend an
unknown production item. Do not point `DESTINATION_*` at production.

## Manual-copy timeout and historical unknown outcomes

The panel's manual account-copy request does not use the ordinary 15-second
browser API timeout. Caller disconnects and other failures can still leave a
publication unresolved; this synchronous request is not durable.

The original curl request with idempotency key
`pub-acc_yyg8sbsnaebfyqkrd1rnsd1z00-1-2934-135-ib50bo` is expected to return
the historical unknown outcome for the same owner, account and unchanged
payload. It does not exercise a fresh upload and must not be used to judge the
timeout fix. Do not reset or delete its reservation, or retry its publication
under a replacement key. Its actual delivery is not established by this fix.

The panel normally derives keys deterministically from publication details. For
a stored unknown replay, it offers an explicitly confirmed separate copy for
that destination. This may duplicate a message and does not resolve the old
outcome. Its new key is kept in browser local storage for retries and reloads;
clearing browser storage loses that local association. A fresh key can cause a
new publication; it is not a harmless reset.

For a future live test, obtain explicit publication authorization, choose an
isolated test destination and create a separately identifiable new operation.
Observe the browser request past 15 seconds and the confirmed destination
message; do not infer delivery from an unknown response. Preserve the old
operation and do not test against its original destination without separate
authorization and consideration of the possible earlier delivery.

## 1. Verify the running build and safe configuration facts

On the deployment host:

```sh
telesync version
```

The output contains the application version and embedded source revision.
For Docker builds, pass `--build-arg REVISION="$(git rev-parse --short HEAD)"`
when building; otherwise the revision is reported as `unknown`.

Read only the relevant non-secret configuration value from the operator's
configuration file (do not print or attach the entire file):

```sh
jq -r '.api.request_timeout // "30s (default)"' "$TELESYNC_CONFIG"
```

The effective media transfer bound remains `32 MiB`
(`rpc.MaxSendMediaBytes`). To check the applied local database migration:

```sh
sqlite3 "$TELESYNC_DATA_DIR/channels.db" \
  'SELECT MAX(version) FROM schema_version;'
```

The diagnostics migration is version `39`. These commands are read-only.

## 2. Read source metadata

Set the account and channel IDs using the operator's normal secret/session
handling. Do not put bearer tokens in shell history:

```sh
export BASE_URL='https://telesync.example'
read -r -s TOKEN
export SOURCE_ACCOUNT_ID='acc_...'
export SOURCE_CHANNEL_ID='123456789'
```

Read source message `3427` using the existing account-scoped endpoint:

```sh
curl --fail --silent --show-error \
  -H "Authorization: Bearer ${TOKEN}" \
  "${BASE_URL}/api/v1/telegram/accounts/${SOURCE_ACCOUNT_ID}/channels/${SOURCE_CHANNEL_ID}/messages/3427"
```

Record only the safe media metadata needed for comparison: normalized type,
MIME type, declared byte size, and document attributes exposed by the API.
Do not record the filename or caption unless the operator's existing access
policy permits it.

## 3. Use an isolated destination and one-message jobs

Have the operator verify that the test destination is isolated, writable by the
selected account, and explicitly approved for diagnostic sends. Use a distinct
idempotency key for each one-message test. Run a known-working photo and a
known-working small document as separate one-item jobs first, then message
`3427` only if its source is authorized and the isolated test is approved.

Example for the single source message `3427`:

```sh
export DESTINATION_ACCOUNT_ID='acc_...'
export DESTINATION_CHANNEL_ID='987654321'
export IDEMPOTENCY_KEY="diag-3427-$(date -u +%Y%m%dT%H%M%SZ)"

curl --fail --silent --show-error \
  -X POST \
  -H "Authorization: Bearer ${TOKEN}" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: ${IDEMPOTENCY_KEY}" \
  --data "{\"destination\":{\"account_id\":\"${DESTINATION_ACCOUNT_ID}\",\"channel_id\":\"${DESTINATION_CHANNEL_ID}\"},\"range\":{\"kind\":\"message_ids\",\"start_id\":3427,\"end_id\":3427}}" \
  "${BASE_URL}/api/v1/telegram/accounts/${SOURCE_ACCOUNT_ID}/channels/${SOURCE_CHANNEL_ID}/messages/copy"
```

Take `operation_id` from the response. Do not create a range job covering the
whole channel. If the result is `unknown`, do not retry or resend the item.

## 4. Retrieve the attempt trace and diagnostics

```sh
export OPERATION_ID='<operation_id from the accepted response>'

curl --fail --silent --show-error \
  -H "Authorization: Bearer ${TOKEN}" \
  "${BASE_URL}/api/v1/copy-jobs/${OPERATION_ID}/errors?per_page=100"
```

The item includes the latest `diagnostics.trace_id`. For its bounded attempt
history:

```sh
export SOURCE_MESSAGE_ID=3427
curl --fail --silent --show-error \
  -H "Authorization: Bearer ${TOKEN}" \
  "${BASE_URL}/api/v1/copy-jobs/${OPERATION_ID}/messages/${SOURCE_MESSAGE_ID}/diagnostics?limit=20"
```

Items created before migration `39` legitimately have no diagnostic history.
Null fields mean the value was not observed; they do not establish that the
operation did or did not reach Telegram.

## 5. Correlate gateway and worker events

Use the actual deployment service name and the incident time window:

```sh
journalctl -u telesync --since '<start time with timezone>' \
  --until '<end time with timezone>' |
  grep -F -- "${TRACE_ID}"
```

The same trace ID is propagated to source and destination worker processes and
the gotd publishing boundary. If workers have separate service units or
container logs, query each worker's logs with the same trace ID and time window.
Keep logs access-controlled; attach only sanitized events and error types to an
incident.

Compare, in order: source message fetch; source media resolution/download;
multipart encode and destination request; worker receipt/decode; Telegram media
upload; `messages.sendMedia` invocation and returned response; response parsing;
destination message ID extraction; durable result and queue finalization. The
gotd invocation-start event is **not** proof that Telegram received the request.
An absent worker completion event means it was not observed by the log collector,
not that the operation failed or succeeded.

## 6. Compare controlled cases

Run the known-working photo, small document, and authorized `3427` copy as
separate test jobs to the same isolated destination. Compare trace-correlated
stage durations, document declared/downloaded/uploaded byte observations, RPC
timeout logs, Telegram response type, acknowledgement, and destination ID.
Do not infer a timeout source when the logs mark it `undetermined`, and do not
claim a root cause or delivery outcome without an observed acknowledgement or
authorized destination-history verification.
