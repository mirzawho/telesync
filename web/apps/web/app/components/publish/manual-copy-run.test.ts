import assert from "node:assert/strict"
import { test } from "node:test"
import { publish } from "@/components/publish-dialog"
import { confirmSeparateCopy } from "@/lib/manual-copy-identity"
import { initDraftState, type PublishSource } from "@/lib/publish-draft"

test("separate copy targets only the unresolved destination and retains its key", async () => {
  const savedFetch = globalThis.fetch
  const savedWindow = globalThis.window
  const rows = new Map<string, string>()
  const storage = {
    getItem: (key: string) => rows.get(key) ?? null,
    setItem: (key: string, value: string) => {
      rows.set(key, value)
    },
  }
  globalThis.window = {
    location: { origin: "http://localhost" },
    localStorage: storage,
    sessionStorage: storage,
  } as unknown as Window & typeof globalThis
  const source: PublishSource = {
    localChannelId: 1,
    accountID: "account",
    messageId: 3427,
    text: "fixture",
    entities: [],
    attachments: [],
  }
  const draft = initDraftState(source)
  draft.telegram.accountID = "account"
  draft.telegram.channelIds = ["135", "136"]
  const calls: Array<{ destination: string; key: string }> = []
  globalThis.fetch = async (_url, init) => {
    const body = JSON.parse(String(init?.body))
    const key = new Headers(init?.headers).get("Idempotency-Key")!
    calls.push({ destination: body.destination.channel_id, key })
    if (
      body.destination.channel_id === "135" &&
      !key.startsWith("pub-new-v1-")
    ) {
      return new Response(
        JSON.stringify({ error: { code: "publish_outcome_unknown" } }),
        {
          status: 409,
          headers: { "Idempotent-Outcome": "unknown" },
        }
      )
    }
    return new Response(JSON.stringify({ data: { message: { id: 4321 } } }))
  }
  try {
    const initial = await publish(draft, source, () => {})
    assert.equal(initial.status, "partial")
    const unknown = initial.results.find((item) => item.unknownReplay)!
    assert.ok(unknown.baseKey && unknown.operationKey)
    const before = calls.length // declining the confirmation is a no-op
    assert.equal(calls.length, before)
    const key = confirmSeparateCopy(
      storage,
      unknown.baseKey!,
      unknown.operationKey!,
      () => "one"
    )
    await publish(draft, source, () => {}, unknown.baseKey)
    await publish(draft, source, () => {}, unknown.baseKey)
    assert.deepEqual(calls.slice(2), [
      { destination: "135", key },
      { destination: "135", key },
    ])
    assert.equal(calls.filter((call) => call.destination === "136").length, 1)
  } finally {
    globalThis.fetch = savedFetch
    globalThis.window = savedWindow
  }
})
