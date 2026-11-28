import assert from "node:assert/strict"
import { test } from "node:test"

import { apiRequest } from "@/lib/api"

test("API requests use the configured localStorage endpoint as the API host", async () => {
  const originalFetch = globalThis.fetch
  const originalWindow = globalThis.window
  let requestedURL = ""
  globalThis.window = {
    location: { origin: "http://panel.example" },
    localStorage: {
      getItem: (key: string) =>
        key === "endpoint" ? "https://api.example.test" : null,
    },
  } as unknown as Window & typeof globalThis
  globalThis.fetch = async (input) => {
    requestedURL = String(input)
    return new Response(JSON.stringify({ data: { ok: true }, meta: {} }), {
      status: 200,
      headers: { "Content-Type": "application/json" },
    })
  }

  try {
    await apiRequest("GET", "/test")
    assert.equal(requestedURL, "https://api.example.test/api/v1/test")
  } finally {
    globalThis.fetch = originalFetch
    globalThis.window = originalWindow
  }
})

test("API requests keep using the panel origin when the endpoint is absent", async () => {
  const originalFetch = globalThis.fetch
  const originalWindow = globalThis.window
  let requestedURL = ""
  globalThis.window = {
    location: { origin: "http://panel.example" },
    localStorage: { getItem: () => null },
  } as unknown as Window & typeof globalThis
  globalThis.fetch = async (input) => {
    requestedURL = String(input)
    return new Response(JSON.stringify({ data: { ok: true }, meta: {} }), {
      status: 200,
      headers: { "Content-Type": "application/json" },
    })
  }

  try {
    await apiRequest("GET", "/test")
    assert.equal(requestedURL, "http://panel.example/api/v1/test")
  } finally {
    globalThis.fetch = originalFetch
    globalThis.window = originalWindow
  }
})

test("API requests keep using the panel origin when the endpoint is empty", async () => {
  const originalFetch = globalThis.fetch
  const originalWindow = globalThis.window
  let requestedURL = ""
  globalThis.window = {
    location: { origin: "http://panel.example" },
    localStorage: { getItem: () => "  " },
  } as unknown as Window & typeof globalThis
  globalThis.fetch = async (input) => {
    requestedURL = String(input)
    return new Response(JSON.stringify({ data: { ok: true }, meta: {} }), {
      status: 200,
      headers: { "Content-Type": "application/json" },
    })
  }

  try {
    await apiRequest("GET", "/test")
    assert.equal(requestedURL, "http://panel.example/api/v1/test")
  } finally {
    globalThis.fetch = originalFetch
    globalThis.window = originalWindow
  }
})

test("API requests reject a non-absolute endpoint instead of silently falling back", async () => {
  const originalFetch = globalThis.fetch
  const originalWindow = globalThis.window
  globalThis.window = {
    location: { origin: "http://panel.example" },
    localStorage: { getItem: () => "/api" },
  } as unknown as Window & typeof globalThis
  globalThis.fetch = async () => {
    throw new Error("fetch must not run for an invalid endpoint")
  }

  try {
    await assert.rejects(apiRequest("GET", "/test"), TypeError)
  } finally {
    globalThis.fetch = originalFetch
    globalThis.window = originalWindow
  }
})
