import assert from "node:assert/strict"
import { test } from "node:test"

import {
  cancelChannelHistoryCopy,
  controlCopyJob,
  createChannelHistoryCopy,
  getCopyItemDiagnostics,
  getCopyJob,
  getCopyQueueSummary,
  getChannelHistoryCopy,
  listCopyJobItems,
  listCopyJobs,
  pauseChannelHistoryCopy,
  resumeChannelHistoryCopy,
  type ChannelCopyRequest,
} from "@/lib/channel-copy-api"

const accountID = "acc_aaaaaaaaaaaaaaaaaaaaaaaaaa"
const sourceChannelID = "9007199254740993"
const operationID = "copy_123"

function installFetch(responseData: unknown) {
  const originalWindow = globalThis.window
  const originalFetch = globalThis.fetch
  const requests: Array<{ url: string; init: RequestInit }> = []
  globalThis.window = { location: { origin: "https://panel.test" } } as Window &
    typeof globalThis
  globalThis.fetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
    requests.push({ url: String(input), init: init ?? {} })
    return new Response(JSON.stringify({ data: responseData, meta: {} }), {
      status: 200,
      headers: { "Content-Type": "application/json" },
    })
  }) as typeof fetch
  return {
    requests,
    restore: () => {
      globalThis.window = originalWindow
      globalThis.fetch = originalFetch
    },
  }
}

test("channel history copy preserves int64 IDs and carries the inclusive range/idempotency key", async () => {
  const request: ChannelCopyRequest = {
    destination: {
      account_id: "acc_bbbbbbbbbbbbbbbbbbbbbbbbbb",
      channel_id: "9007199254740995",
    },
    range: { kind: "message_ids", start_id: 42, end_id: 51 },
  }
  const accepted = {
    operation_id: operationID,
    status: "queued",
    status_url: "/api/v1/telegram/accounts/status",
    snapshot_max_message_id: 100,
  }
  const fetch = installFetch(accepted)
  try {
    assert.deepEqual(
      await createChannelHistoryCopy(
        accountID,
        sourceChannelID,
        request,
        "copy-intent",
        { token: "token" }
      ),
      accepted
    )
    const sent = fetch.requests[0]
    assert.equal(
      sent.url,
      `https://panel.test/api/v1/telegram/accounts/${accountID}/channels/${sourceChannelID}/messages/copy`
    )
    assert.equal(sent.init.method, "POST")
    assert.equal(
      new Headers(sent.init.headers).get("Authorization"),
      "Bearer token"
    )
    assert.equal(
      new Headers(sent.init.headers).get("Idempotency-Key"),
      "copy-intent"
    )
    assert.deepEqual(JSON.parse(String(sent.init.body)), request)
  } finally {
    fetch.restore()
  }
})

test("date copy and operation controls use the source-account-bound operation route", async () => {
  const fetch = installFetch({ operation_id: operationID, status: "running" })
  const base = `https://panel.test/api/v1/telegram/accounts/${accountID}/channels/${sourceChannelID}/messages/copy`
  try {
    await createChannelHistoryCopy(
      accountID,
      sourceChannelID,
      {
        destination: {
          account_id: "acc_bbbbbbbbbbbbbbbbbbbbbbbbbb",
          channel_id: "902",
        },
        range: {
          kind: "dates",
          start_at: "2026-01-01T00:00:00+03:30",
          end_at: "2026-01-02T00:00:00Z",
        },
      },
      "date-intent"
    )
    assert.deepEqual(JSON.parse(String(fetch.requests[0].init.body)).range, {
      kind: "dates",
      start_at: "2026-01-01T00:00:00+03:30",
      end_at: "2026-01-02T00:00:00Z",
    })
    await getChannelHistoryCopy(accountID, sourceChannelID, operationID)
    assert.equal(fetch.requests[1].url, `${base}/${operationID}`)
    assert.equal(fetch.requests[1].init.method, "GET")
    await pauseChannelHistoryCopy(accountID, sourceChannelID, operationID)
    await resumeChannelHistoryCopy(accountID, sourceChannelID, operationID)
    await cancelChannelHistoryCopy(accountID, sourceChannelID, operationID)
    for (const [index, action] of ["pause", "resume", "cancel"].entries()) {
      assert.equal(
        fetch.requests[index + 2].url,
        `${base}/${operationID}/${action}`
      )
      assert.equal(fetch.requests[index + 2].init.method, "POST")
    }
  } finally {
    fetch.restore()
  }
})

test("unsafe account and channel IDs are rejected before fetch", async () => {
  const fetch = installFetch({})
  try {
    await assert.rejects(getChannelHistoryCopy("official", 501, operationID))
    await assert.rejects(getChannelHistoryCopy(accountID, "0", operationID))
    assert.equal(fetch.requests.length, 0)
  } finally {
    fetch.restore()
  }
})

test("queue dashboard APIs use bounded owner-scoped collection and detail paths", async () => {
  const fetch = installFetch([])
  try {
    await listCopyJobs({
      page: 2,
      per_page: 50,
      status: "running",
      q: "source",
    })
    await getCopyQueueSummary()
    await getCopyJob(operationID)
    await listCopyJobItems(operationID, "errors", { page: 1, per_page: 20 })
    await controlCopyJob("pause", operationID)
    await controlCopyJob("retry", operationID)
    await controlCopyJob("archive", operationID)
    assert.match(fetch.requests[0].url, /\/api\/v1\/copy-jobs\?/)
    assert.match(fetch.requests[0].url, /page=2/)
    assert.match(fetch.requests[0].url, /per_page=50/)
    assert.match(fetch.requests[1].url, /\/api\/v1\/copy-jobs\/summary$/)
    assert.equal(
      fetch.requests[2].url,
      `https://panel.test/api/v1/copy-jobs/${operationID}`
    )
    assert.match(
      fetch.requests[3].url,
      /\/api\/v1\/copy-jobs\/copy_123\/errors\?/
    )
    assert.equal(
      fetch.requests[4].url,
      `https://panel.test/api/v1/copy-jobs/${operationID}/pause`
    )
    assert.equal(
      fetch.requests[5].url,
      `https://panel.test/api/v1/copy-jobs/${operationID}/retry`
    )
    assert.equal(
      fetch.requests[6].url,
      `https://panel.test/api/v1/copy-jobs/${operationID}/archive`
    )
  } finally {
    fetch.restore()
  }
})

test("copy item diagnostic history uses the bounded item-scoped endpoint", async () => {
  const fetch = installFetch([])
  try {
    await getCopyItemDiagnostics(operationID, 3427, { token: "token" })
    assert.equal(
      fetch.requests[0].url,
      `https://panel.test/api/v1/copy-jobs/${operationID}/messages/3427/diagnostics?limit=20`
    )
    assert.equal(fetch.requests[0].init.method, "GET")
    assert.equal(
      new Headers(fetch.requests[0].init.headers).get("Authorization"),
      "Bearer token"
    )
  } finally {
    fetch.restore()
  }
})
