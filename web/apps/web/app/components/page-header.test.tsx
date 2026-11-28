import assert from "node:assert/strict"
import { readFileSync } from "node:fs"
import { test } from "node:test"

const panelLayout = readFileSync("app/routes/_panel/layout.tsx", "utf8")

test("panel layout does not render the global top header", () => {
  assert.doesNotMatch(panelLayout, /<AppHeader\s*\/>/)
  assert.doesNotMatch(panelLayout, /function AppHeader\s*\(/)
})
