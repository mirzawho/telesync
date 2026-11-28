import assert from "node:assert/strict"
import { test } from "node:test"

import {
  draftEquals,
  buildReport,
  globalPermissionLabels,
  normalizeDraft,
  serializeDraft,
  toggleGlobal,
} from "@/lib/admin-permissions"

test("permission drafts contain global system permissions only", () => {
  const draft = normalizeDraft({ global: ["wordpress.create", "not.permission"] })
  assert.deepEqual(draft.globals, ["wordpress.create", "wordpress.view"])
  assert.deepEqual(Object.keys(serializeDraft(draft)), ["global_permissions"])
})

test("a managing permission requires view, and removing view removes manage", () => {
  const draft = normalizeDraft({ global: ["categories.create"] })
  assert.deepEqual(draft.globals, ["categories.create", "categories.view"])
  const next = toggleGlobal(draft, "categories.view")
  assert.deepEqual(next.globals, [])
})

test("manage-all categories is selectable, reported, and depends on category view", () => {
  const draft = normalizeDraft({
    global: ["categories.view", "categories.manage_all"],
  })
  assert.ok(draft.globals.includes("categories.manage_all" as never))
  assert.equal(
    Reflect.get(globalPermissionLabels, "categories.manage_all"),
    "مدیریت همه دسته‌بندی‌ها"
  )
  assert.ok(
    normalizeDraft({ global: ["categories.manage_all"] }).globals.includes(
      "categories.view"
    )
  )
  const categories = buildReport(draft).groups.find(
    (group) => group.key === "categories"
  )
  assert.ok(
    categories?.lines.some(
      (line) =>
        line.key === "categories.manage_all" && line.state === "allowed"
    )
  )
})

test("unchanged global permission drafts compare equal", () => {
  assert.ok(draftEquals(normalizeDraft({ global: ["users.view"] }), { globals: ["users.view"] }))
})
