import assert from "node:assert/strict"
import { test } from "node:test"

import { apiRequest } from "@/lib/api"
import { copyAccountMessage } from "@/lib/account-api"

test("manual copy retains its key and caller cancellation without the ordinary timeout", async () => {
  const originalFetch = globalThis.fetch
  const originalWindow = globalThis.window
  const originalTimeout = AbortSignal.timeout
  globalThis.window = { location: { origin: "http://localhost" } } as Window &
    typeof globalThis
  let timeouts = 0
  AbortSignal.timeout = (ms) => {
    timeouts++
    return originalTimeout(ms)
  }
  const controller = new AbortController()
  const body = {
    source: { message_id: 2934 },
    media: { attachment_id: "1734187361:2934" },
  }
  let seen = 0
  globalThis.fetch = async (input, init) => {
    if (String(input).endsWith("/ordinary")) return new Response('{"data":{}}')
    seen++
    assert.match(
      String(input),
      /\/telegram\/accounts\/account-1\/messages\/copy$/
    )
    assert.equal(
      new Headers(init?.headers).get("Idempotency-Key"),
      "same-operation"
    )
    assert.deepEqual(JSON.parse(String(init?.body)), body)
    assert.equal(init?.signal, controller.signal)
    return new Response(JSON.stringify({ data: { message: { id: 4321 } } }))
  }
  try {
    await copyAccountMessage("account-1", body, "same-operation", {
      signal: controller.signal,
    })
    await copyAccountMessage("account-1", body, "same-operation", {
      signal: controller.signal,
    })
    assert.equal(seen, 2)
    assert.equal(timeouts, 0)
    await apiRequest("GET", "/ordinary")
    assert.equal(timeouts, 1)
  } finally {
    globalThis.fetch = originalFetch
    globalThis.window = originalWindow
    AbortSignal.timeout = originalTimeout
  }
})

test("manual copy still honors explicit caller cancellation", async () => {
  const originalFetch = globalThis.fetch
  const originalWindow = globalThis.window
  globalThis.window = { location: { origin: "http://localhost" } } as Window &
    typeof globalThis
  const controller = new AbortController()
  globalThis.fetch = async (_input, init) => {
    assert.equal(init?.signal, controller.signal)
    controller.abort()
    throw new DOMException("aborted", "AbortError")
  }
  try {
    await assert.rejects(
      copyAccountMessage("account-1", {}, "same-operation", {
        signal: controller.signal,
      }),
      { code: "aborted" }
    )
  } finally {
    globalThis.fetch = originalFetch
    globalThis.window = originalWindow
  }
})
