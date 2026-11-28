import assert from "node:assert/strict"
import { test } from "node:test"

import {
  apiRequest,
  isConnectionError,
  setApiConnectionFailureHandler,
} from "@/lib/api"

test("API network failures notify once with a safe localized message", async () => {
  const originalFetch = globalThis.fetch
  const originalWindow = globalThis.window
  globalThis.window = { location: { origin: "http://localhost" } } as Window &
    typeof globalThis
  const notices: Array<{ message: string; code: string }> = []
  setApiConnectionFailureHandler((message, code) => notices.push({ message, code }))
  globalThis.fetch = async () => {
    throw new TypeError("private host and backend detail")
  }

  try {
    await assert.rejects(apiRequest("GET", "/test"), {
      code: "network_error",
    })
    assert.deepEqual(notices, [
      { message: "ارتباط با سرویس برقرار نشد.", code: "network_error" },
    ])
    assert.equal(isConnectionError({ status: 503 }), false)
  } finally {
    globalThis.fetch = originalFetch
    globalThis.window = originalWindow
    setApiConnectionFailureHandler(undefined)
  }
})

test("gateway failures notify safely while auth and validation responses do not", async () => {
  const originalFetch = globalThis.fetch
  const originalWindow = globalThis.window
  globalThis.window = { location: { origin: "http://localhost" } } as Window &
    typeof globalThis
  const notices: string[] = []
  setApiConnectionFailureHandler((message) => notices.push(message))
  globalThis.fetch = async () =>
    new Response(JSON.stringify({ error: { code: "gateway_detail", message: "raw detail" } }), {
      status: 503,
      headers: { "Content-Type": "application/json" },
    })

  try {
    await assert.rejects(apiRequest("GET", "/test"))
    assert.deepEqual(notices, ["سرویس موقتاً در دسترس نیست."])
    globalThis.fetch = async () =>
      new Response(JSON.stringify({ error: { code: "invalid_input", message: "bad field" } }), {
        status: 400,
        headers: { "Content-Type": "application/json" },
      })
    await assert.rejects(apiRequest("POST", "/test"))
    assert.deepEqual(notices, ["سرویس موقتاً در دسترس نیست."])
  } finally {
    globalThis.fetch = originalFetch
    globalThis.window = originalWindow
    setApiConnectionFailureHandler(undefined)
  }
})

test("caller-aborted API requests do not emit connection notifications", async () => {
  const originalFetch = globalThis.fetch
  const originalWindow = globalThis.window
  globalThis.window = { location: { origin: "http://localhost" } } as Window &
    typeof globalThis
  const notices: string[] = []
  const controller = new AbortController()
  controller.abort()
  setApiConnectionFailureHandler((message) => notices.push(message))
  globalThis.fetch = async () => {
    throw new DOMException("aborted", "AbortError")
  }

  try {
    await assert.rejects(apiRequest("GET", "/test", { signal: controller.signal }), {
      code: "aborted",
    })
    assert.deepEqual(notices, [])
  } finally {
    globalThis.fetch = originalFetch
    globalThis.window = originalWindow
    setApiConnectionFailureHandler(undefined)
  }
})
