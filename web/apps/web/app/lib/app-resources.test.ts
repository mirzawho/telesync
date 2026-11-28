import assert from "node:assert/strict"
import { test } from "node:test"

import {
  ensureAppResource,
  invalidateAppResource,
  refreshAppResource,
  resetAuthenticatedAppState,
} from "@/lib/app-resources"

test("shared API requests deduplicate and canonicalize query keys", async () => {
  const scope = globalThis as typeof globalThis & {
    window?: { location: { origin: string } }
  }
  const oldWindow = scope.window
  const oldFetch = globalThis.fetch
  let calls = 0
  scope.window = { location: { origin: "https://panel.test" } }
  globalThis.fetch = async () => {
    calls++
    await Promise.resolve()
    return new Response(
      JSON.stringify({ data: { sites: [{ id: calls }] }, meta: {} }),
      { status: 200, headers: { "Content-Type": "application/json" } }
    )
  }

  resetAuthenticatedAppState()
  try {
    const [first, concurrent] = await Promise.all([
      ensureAppResource<{ sites: Array<{ id: number }> }>(
        "session-a",
        "/local/wordpress",
        { q: "news", page: 1 }
      ),
      ensureAppResource<{ sites: Array<{ id: number }> }>(
        "session-a",
        "/local/wordpress",
        { page: 1, q: "news" }
      ),
    ])
    assert.equal(calls, 1)
    assert.deepEqual(first, concurrent)
    await ensureAppResource("session-a", "/local/wordpress", {
      page: 1,
      q: "news",
    })
    assert.equal(calls, 1)

    await refreshAppResource("session-a", "/local/wordpress", {
      page: 1,
      q: "news",
    })
    assert.equal(calls, 2)
    invalidateAppResource("session-a", "/local/wordpress", {
      q: "news",
      page: 1,
    })
    await ensureAppResource("session-a", "/local/wordpress", {
      page: 1,
      q: "news",
    })
    assert.equal(calls, 3)
  } finally {
    resetAuthenticatedAppState()
    globalThis.fetch = oldFetch
    if (oldWindow === undefined) delete scope.window
    else scope.window = oldWindow
  }
})

test("changing the authenticated token does not reuse the previous user's cache", async () => {
  const scope = globalThis as typeof globalThis & {
    window?: { location: { origin: string } }
  }
  const oldWindow = scope.window
  const oldFetch = globalThis.fetch
  const tokens: string[] = []
  scope.window = { location: { origin: "https://panel.test" } }
  globalThis.fetch = async (_input, init) => {
    tokens.push(new Headers(init?.headers).get("Authorization") ?? "")
    return new Response(
      JSON.stringify({ data: { users: [tokens.length] }, meta: {} }),
      { status: 200, headers: { "Content-Type": "application/json" } }
    )
  }

  resetAuthenticatedAppState()
  try {
    await ensureAppResource("session-a", "/local/users", { page: 1 })
    await ensureAppResource("session-b", "/local/users", { page: 1 })
    assert.deepEqual(tokens, ["Bearer session-a", "Bearer session-b"])
  } finally {
    resetAuthenticatedAppState()
    globalThis.fetch = oldFetch
    if (oldWindow === undefined) delete scope.window
    else scope.window = oldWindow
  }
})
