import assert from "node:assert/strict"
import { test } from "node:test"

import {
  globalPermissionLabels,
  normalizeDraft,
  serializeDraft,
  toggleGlobal,
} from "@/lib/admin-permissions"

test("the two independent Statistics permissions are editable and legacy access is retired", () => {
  assert.equal(
    Reflect.get(globalPermissionLabels, "stats.view_all_resources"),
    "نمایش همه حساب‌های تلگرامی و سایت‌های وردپرسی"
  )
  assert.equal(
    Reflect.get(globalPermissionLabels, "stats.view_hardware"),
    "نمایش وضعیت منابع سخت‌افزاری"
  )

  const loaded = normalizeDraft({
    global: ["stats.view", "stats.view_all_resources"],
  })
  assert.deepEqual(loaded.globals, ["stats.view_all_resources"])
  assert.deepEqual(
    JSON.parse(serializeDraft(loaded).global_permissions ?? "[]"),
    ["stats.view_all_resources"]
  )

  const granted = toggleGlobal(loaded, "stats.view_hardware")
  assert.deepEqual(
    JSON.parse(serializeDraft(granted).global_permissions ?? "[]"),
    ["stats.view_all_resources", "stats.view_hardware"]
  )
})
