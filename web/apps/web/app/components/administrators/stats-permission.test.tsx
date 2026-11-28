import assert from "node:assert/strict"
import { test } from "node:test"

import { renderToStaticMarkup } from "react-dom/server"

import { Dialog } from "@workspace/ui/components/dialog"
import {
  AdministratorPermissionsContent,
  permissionsTabs,
} from "./permissions-dialog"
import { normalizeDraft } from "@/lib/admin-permissions"
import type { User } from "@/lib/types"

const user: User = {
  id: 8,
  fullname: "مدیر آزمایشی",
  username: "stats-admin",
  is_active: true,
  created_at: "",
  updated_at: "",
}

test("the administrator editor exposes exactly the two Statistics controls", () => {
  assert.ok(permissionsTabs.some((item) => item.value === ("stats" as never)))
  const loaded = {
    global: ["stats.view_all_resources", "stats.view_hardware"],
  }
  const html = renderToStaticMarkup(
    <Dialog open>
      <AdministratorPermissionsContent
        user={user}
        draft={normalizeDraft(loaded)}
        loaded={loaded}
        tab={"stats" as never}
        pending={false}
        onClose={() => undefined}
        onDraftChange={() => undefined}
        onSave={() => undefined}
      />
    </Dialog>
  )

  assert.match(html, /نمایش همه حساب‌های تلگرامی و سایت‌های وردپرسی/)
  assert.match(html, /نمایش وضعیت منابع سخت‌افزاری/)
  assert.match(html, /permission-stats\.view_all_resources/)
  assert.match(html, /permission-stats\.view_hardware/)
  assert.doesNotMatch(html, /permission-stats\.view"/)
})
