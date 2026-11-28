import assert from "node:assert/strict"
import { beforeEach, test } from "node:test"
import { renderToStaticMarkup } from "react-dom/server"

import { ChannelMessagesPane } from "@/components/channel-explorer/channel-messages-pane"
import type { ChannelDetail } from "@/lib/types"
import { invalidateCurrentUser, requireSession, setToken } from "@/lib/session"
import { clientLoader } from "./channel-messages"

beforeEach(() => {
  invalidateCurrentUser()
})

test("local detail maps local channel 2 to cat/remote 98 and enables granted message controls", async () => {
  const calls: string[] = []
  const storage = new Map([["telesync.panel.token", "test-token"]])
  ;(globalThis as Record<string, unknown>).window = {
    location: { origin: "http://panel.test" },
    sessionStorage: {
      getItem: (key: string) => storage.get(key) ?? null,
      setItem: (key: string, value: string) => void storage.set(key, value),
      removeItem: (key: string) => void storage.delete(key),
    },
  }
  ;(globalThis as Record<string, unknown>).fetch = async (input: unknown) => {
    const path = new URL(String(input), "http://panel.test").pathname
    calls.push(path)
    if (path === "/api/v1/auth/me") {
      return new Response(
        JSON.stringify({
          data: {
            id: 1,
            fullname: "admin",
            username: "admin",
            is_active: true,
          },
        }),
        { status: 200 }
      )
    }
    if (path === "/api/v1/local/channels/2") {
      return new Response(
        JSON.stringify({
          data: {
            client_key: "cat",
            account_id: "acc_test",
            channel: {
              id: "98",
              type: "channel",
              title: "لینکدونی",
              avatar_available: false,
              is_member: true,
              is_managed: true,
              membership_status: "member",
              permissions: { new: true, edit: true, delete: true, read: true },
              verified: false,
              scam: false,
              fake: false,
              participants_count: 2,
            },
          },
        }),
        { status: 200 }
      )
    }
    throw new Error(`unexpected API request ${path}`)
  }

  const loaded = await clientLoader({
    request: new Request("http://panel.test/admin/channels/2/messages"),
    params: { id: "2" },
  } as never)
  const lookup = (
    loaded as {
      lookup: { state: string; channel: ChannelDetail; clientKey: string } & {
        accountId: string
      }
    }
  ).lookup
  assert.equal(lookup.state, "ok")
  assert.equal(lookup.clientKey, "cat")
  assert.equal(lookup.accountId, "acc_test")
  assert.equal(lookup.channel.id, "98")
  assert.notEqual(
    lookup.channel.id,
    "2",
    "the route's local id is not the Telegram channel id"
  )
  assert.deepEqual(lookup.channel.permissions, {
    new: true,
    edit: true,
    delete: true,
    read: true,
  })
  assert.deepEqual(calls, ["/api/v1/auth/me", "/api/v1/local/channels/2"])

  const markup = renderToStaticMarkup(
    <ChannelMessagesPane
      channel={lookup.channel as ChannelDetail}
      channelId={2}
      client={lookup.clientKey}
      accountId={lookup.accountId}
    />
  )
  assert.match(
    markup,
    /پیام خود را بنویسید/,
    "Send composer should be available"
  )
  assert.doesNotMatch(markup, /مقصد یا مجوز کانال در دسترس نیست/)
  assert.doesNotMatch(markup, /امکان ارسال پیام برای این کانال فعال نیست/)
})

test("a successful HTTP response without the row account identity is not a valid destination", async () => {
  const storage = new Map([["telesync.panel.token", "test-token"]])
  ;(globalThis as Record<string, unknown>).window = {
    location: { origin: "http://panel.test" },
    sessionStorage: {
      getItem: (key: string) => storage.get(key) ?? null,
      setItem: (key: string, value: string) => void storage.set(key, value),
      removeItem: (key: string) => void storage.delete(key),
    },
  }
  ;(globalThis as Record<string, unknown>).fetch = async (input: unknown) => {
    const path = new URL(String(input), "http://panel.test").pathname
    if (path === "/api/v1/auth/me") {
      return new Response(
        JSON.stringify({ data: { id: 1, username: "admin" } }),
        { status: 200 }
      )
    }
    if (path === "/api/v1/local/channels/10") {
      return new Response(
        JSON.stringify({
          data: {
            client_key: "cat",
            channel: {
              id: "98",
              type: "channel",
              title: "لینکدونی",
              avatar_available: false,
              is_member: true,
              is_managed: true,
              membership_status: "member",
              permissions: { new: true, edit: true, delete: true, read: true },
              verified: false,
              scam: false,
              fake: false,
              participants_count: 2,
            },
          },
        }),
        { status: 200 }
      )
    }
    throw new Error(`unexpected API request ${path}`)
  }

  const loaded = (await clientLoader({
    request: new Request("http://panel.test/admin/channels/10/messages"),
    params: { id: "10" },
  } as never)) as { lookup: { state: string; code?: string } }
  assert.equal(loaded.lookup.state, "unavailable")
  assert.equal(loaded.lookup.code, "invalid_response")
})

test("channel selection reuses the current-user result", async () => {
  const calls: string[] = []
  const storage = new Map([["telesync.panel.token", "test-token"]])
  ;(globalThis as Record<string, unknown>).window = {
    location: { origin: "http://panel.test" },
    sessionStorage: {
      getItem: (key: string) => storage.get(key) ?? null,
      setItem: (key: string, value: string) => void storage.set(key, value),
      removeItem: (key: string) => void storage.delete(key),
    },
  }
  ;(globalThis as Record<string, unknown>).fetch = async (input: unknown) => {
    const path = new URL(String(input), "http://panel.test").pathname
    calls.push(path)
    if (path === "/api/v1/auth/me") {
      return new Response(
        JSON.stringify({ data: { id: 1, username: "admin" } }),
        { status: 200 }
      )
    }
    if (/^\/api\/v1\/local\/channels\/\d+$/.test(path)) {
      return new Response(
        JSON.stringify({
          data: {
            client_key: "cat",
            account_id: "acc_test",
            channel: { id: "98", title: "کانال" },
          },
        }),
        { status: 200 }
      )
    }
    throw new Error(`unexpected API request ${path}`)
  }

  const channelIDs = Array.from({ length: 10 }, (_, index) => String(index + 2))
  for (const id of channelIDs) {
    const loaded = (await clientLoader({
      request: new Request(`http://panel.test/admin/channels/${id}/messages`),
      params: { id },
    } as never)) as { lookup: { state: string } }
    assert.equal(loaded.lookup.state, "ok")
  }

  assert.equal(
    calls.filter((path) => path === "/api/v1/auth/me").length,
    1,
    "changing channel IDs must reuse the current-user result for this session"
  )
  assert.deepEqual(
    calls.filter((path) => path.startsWith("/api/v1/local/channels/")),
    channelIDs.map((id) => `/api/v1/local/channels/${id}`),
    "each selected channel must still load its own detail"
  )
})

test("current-user data can be explicitly invalidated and reloaded", async () => {
  const calls: string[] = []
  const storage = new Map([["telesync.panel.token", "test-token"]])
  ;(globalThis as Record<string, unknown>).window = {
    location: { origin: "http://panel.test" },
    sessionStorage: {
      getItem: (key: string) => storage.get(key) ?? null,
      setItem: (key: string, value: string) => void storage.set(key, value),
      removeItem: (key: string) => void storage.delete(key),
    },
  }
  setToken("test-token")
  ;(globalThis as Record<string, unknown>).fetch = async (input: unknown) => {
    const path = new URL(String(input), "http://panel.test").pathname
    calls.push(path)
    if (path === "/api/v1/auth/me") {
      return new Response(
        JSON.stringify({ data: { id: 1, username: "admin" } }),
        { status: 200 }
      )
    }
    if (path === "/api/v1/local/channels/2") {
      return new Response(
        JSON.stringify({
          data: {
            client_key: "cat",
            account_id: "acc_test",
            channel: { id: "98", title: "کانال" },
          },
        }),
        { status: 200 }
      )
    }
    throw new Error(`unexpected API request ${path}`)
  }

  const load = () =>
    clientLoader({
      request: new Request("http://panel.test/admin/channels/2/messages"),
      params: { id: "2" },
    } as never)
  await load()
  invalidateCurrentUser("test-token")
  await load()

  assert.equal(
    calls.filter((path) => path === "/api/v1/auth/me").length,
    2,
    "an explicit current-user refresh must fetch updated profile or permissions"
  )
})

test("a new authentication token loads a new current-user identity", async () => {
  const tokens: string[] = []
  const storage = new Map<string, string>()
  ;(globalThis as Record<string, unknown>).window = {
    location: { origin: "http://panel.test" },
    sessionStorage: {
      getItem: (key: string) => storage.get(key) ?? null,
      setItem: (key: string, value: string) => void storage.set(key, value),
      removeItem: (key: string) => void storage.delete(key),
    },
  }
  ;(globalThis as Record<string, unknown>).fetch = async (
    _input: unknown,
    init?: RequestInit
  ) => {
    tokens.push(new Headers(init?.headers).get("Authorization") ?? "")
    return new Response(
      JSON.stringify({ data: { id: tokens.length, username: "admin" } }),
      { status: 200 }
    )
  }
  const request = new Request("http://panel.test/admin/channels")

  setToken("first-token")
  const first = await requireSession(request)
  setToken("second-token")
  const second = await requireSession(request)

  assert.equal(first.me.id, 1)
  assert.equal(second.me.id, 2)
  assert.deepEqual(tokens, ["Bearer first-token", "Bearer second-token"])
})

test("a channel endpoint 401 clears the session and redirects to login", async () => {
  const storage = new Map([["telesync.panel.token", "test-token"]])
  ;(globalThis as Record<string, unknown>).window = {
    location: { origin: "http://panel.test" },
    sessionStorage: {
      getItem: (key: string) => storage.get(key) ?? null,
      setItem: (key: string, value: string) => void storage.set(key, value),
      removeItem: (key: string) => void storage.delete(key),
    },
  }
  setToken("test-token")
  ;(globalThis as Record<string, unknown>).fetch = async (input: unknown) => {
    const path = new URL(String(input), "http://panel.test").pathname
    if (path === "/api/v1/auth/me") {
      return new Response(
        JSON.stringify({ data: { id: 1, username: "admin" } }),
        { status: 200 }
      )
    }
    if (path === "/api/v1/local/channels/2") {
      return new Response(JSON.stringify({ error: { code: "unauthorized" } }), {
        status: 401,
      })
    }
    throw new Error(`unexpected API request ${path}`)
  }

  await assert.rejects(
    clientLoader({
      request: new Request("http://panel.test/admin/channels/2/messages"),
      params: { id: "2" },
    } as never),
    (error: unknown) => error instanceof Response && error.status === 302
  )
  assert.equal(storage.has("telesync.panel.token"), false)
})
