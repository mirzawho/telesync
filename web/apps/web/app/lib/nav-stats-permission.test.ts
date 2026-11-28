import assert from "node:assert/strict"
import { test } from "node:test"

import { overflowNavItems, visibleNavItems } from "@/lib/nav"

test("Statistics navigation is available without optional statistics permissions", () => {
  const ordinaryUser = visibleNavItems({
    channels: false,
    categories: false,
    users: false,
    automation: false,
    servers: false,
  } as never)
  assert.ok(ordinaryUser.some((item) => item.to === "/stats"))
  assert.ok(
    overflowNavItems({
      channels: false,
      categories: false,
      users: false,
      automation: false,
      servers: false,
    } as never).some((item) => item.to === "/stats")
  )
})
