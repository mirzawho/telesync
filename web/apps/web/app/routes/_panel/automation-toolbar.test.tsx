import assert from "node:assert/strict"
import { test } from "node:test"

import { renderToStaticMarkup } from "react-dom/server"

import { AutomationToolbar, TAB_WEBHOOKS } from "@/routes/_panel/automation"
import { Tabs } from "@workspace/ui/components/tabs"

test("automation tabs and search share the available toolbar row", () => {
  const markup = renderToStaticMarkup(
    <Tabs value={TAB_WEBHOOKS} onValueChange={() => {}}>
      <AutomationToolbar
        tab={TAB_WEBHOOKS}
        search=""
        onSearchChange={() => {}}
      />
    </Tabs>
  )
  const filters =
    /<div[^>]*data-slot="data-toolbar-filters"[^>]*>/.exec(markup)?.[0] ?? ""

  assert.ok(filters, "the tabs have a toolbar filters wrapper")
  assert.doesNotMatch(
    filters,
    /\bw-full\b/,
    "the tabs wrapper must not consume the row before the search field"
  )
  assert.ok(
    markup.indexOf(filters) <
      markup.indexOf('placeholder="جستجو در وب‌هوک‌ها..."')
  )
})
