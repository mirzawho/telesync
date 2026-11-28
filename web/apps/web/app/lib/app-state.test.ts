import assert from "node:assert/strict"
import { test } from "node:test"

import { createResourceStore } from "@/lib/app-state"

test("ensure caches fresh values and concurrent callers share one request", async () => {
  let resolve!: (value: string[]) => void
  let calls = 0
  const store = createResourceStore<string[]>(() => {
    calls++
    return new Promise((done) => {
      resolve = done
    })
  }, 60_000)

  const first = store.ensure("accounts")
  const concurrent = store.ensure("accounts")
  assert.equal(calls, 1)
  resolve(["account"])
  assert.deepEqual(await first, ["account"])
  assert.deepEqual(await concurrent, ["account"])
  assert.deepEqual(await store.ensure("accounts"), ["account"])
  assert.equal(calls, 1)
})

test("refresh bypasses cache and invalidate makes the next ensure reload", async () => {
  let calls = 0
  const store = createResourceStore<string[]>(
    async () => [`value-${++calls}`],
    60_000
  )

  assert.deepEqual(await store.ensure("accounts"), ["value-1"])
  assert.deepEqual(await store.refresh("accounts"), ["value-2"])
  assert.deepEqual(await store.ensure("accounts"), ["value-2"])
  store.invalidate("accounts")
  assert.deepEqual(await store.ensure("accounts"), ["value-3"])
  assert.equal(calls, 3)
})

test("an expired entry is reloaded and only its matching key is invalidated", async () => {
  let now = 0
  let calls = 0
  const store = createResourceStore<string[]>(
    async (key) => [`${key}-${++calls}`],
    (key) => (key === "accounts" ? 100 : Number.POSITIVE_INFINITY),
    () => now
  )

  assert.deepEqual(await store.ensure("accounts"), ["accounts-1"])
  assert.deepEqual(await store.ensure("sites"), ["sites-2"])
  now = 101
  assert.deepEqual(await store.ensure("accounts"), ["accounts-3"])
  assert.deepEqual(await store.ensure("sites"), ["sites-2"])
  store.invalidate("accounts")
  assert.deepEqual(await store.ensure("accounts"), ["accounts-4"])
  assert.equal(calls, 4)
})

test("parameterized resource keys do not share data", async () => {
  const store = createResourceStore<string[]>(async (key) => [key], 60_000)

  assert.deepEqual(await store.ensure("channels:official"), [
    "channels:official",
  ])
  assert.deepEqual(await store.ensure("channels:custom"), ["channels:custom"])
  assert.deepEqual(await store.ensure("channels:official"), [
    "channels:official",
  ])
})

test("failed refresh retains the previous value and reports the error", async () => {
  let calls = 0
  const store = createResourceStore<string[]>(async () => {
    calls++
    if (calls === 1) return ["cached"]
    throw new Error("refresh failed")
  }, 60_000)

  assert.deepEqual(await store.ensure("sites"), ["cached"])
  await assert.rejects(store.refresh("sites"), /refresh failed/)
  assert.deepEqual(store.get("sites").data, ["cached"])
  assert.equal(store.get("sites").loaded, true)
  assert.match(String(store.get("sites").error), /refresh failed/)
})

test("reset prevents an old request from restoring cleared protected data", async () => {
  let resolve!: (value: string[]) => void
  const store = createResourceStore<string[]>(
    () =>
      new Promise((done) => {
        resolve = done
      }),
    60_000
  )

  const pending = store.ensure("admins")
  store.reset()
  resolve(["previous-user"])
  await pending
  assert.equal(store.get("admins").loaded, false)
  assert.deepEqual(store.get("admins").data, undefined)
})

test("an invalidated in-flight response cannot overwrite its replacement", async () => {
  const resolvers: Array<(value: string[]) => void> = []
  let calls = 0
  const store = createResourceStore<string[]>(() => {
    calls++
    return new Promise((done) => resolvers.push(done))
  }, 60_000)

  const first = store.ensure("sites")
  store.invalidate("sites")
  const second = store.ensure("sites")
  assert.equal(calls, 2)
  resolvers[1](["new"])
  assert.deepEqual(await second, ["new"])
  resolvers[0](["old"])
  await first
  assert.deepEqual(store.get("sites").data, ["new"])
})
