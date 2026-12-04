import assert from "node:assert/strict"
import { test } from "node:test"
import { currentCopyKey, confirmSeparateCopy } from "@/lib/manual-copy-identity"

test("a confirmed separate copy survives retries and reloads without replacing the old key", () => {
  const rows = new Map<string, string>()
  const storage = {
    getItem: (key: string) => rows.get(key) ?? null,
    setItem: (key: string, value: string) => {
      rows.set(key, value)
    },
  }
  const old = "pub-account-source-destination"
  assert.equal(currentCopyKey(storage, old), old)
  // Merely opening or declining confirmation changes nothing.
  assert.equal(currentCopyKey(storage, old), old)
  const fresh = confirmSeparateCopy(storage, old, old, () => "uuid-one")
  assert.equal(fresh, "pub-new-v1-uuid-one")
  assert.equal(currentCopyKey(storage, old), fresh)
  assert.equal(currentCopyKey(storage, old), fresh) // reload/retry
  assert.equal(
    confirmSeparateCopy(storage, old, old, () => "uuid-two"),
    fresh
  )
  assert.equal(rows.size, 1)
  assert.throws(() =>
    currentCopyKey(
      {
        ...storage,
        getItem: () => {
          throw Error("blocked")
        },
      },
      old
    )
  )
})
