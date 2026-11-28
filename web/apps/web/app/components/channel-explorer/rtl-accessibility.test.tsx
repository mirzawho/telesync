import assert from "node:assert/strict"
import { test } from "node:test"
import { renderToStaticMarkup } from "react-dom/server"

import { MessageText } from "@/components/channel-explorer/message-text"
import { MultiPicker } from "@/components/multi-picker"

const html = (node: React.ReactNode) => renderToStaticMarkup(node)

test("MultiPicker gives its combobox input an accessible name", () => {
  const renderPicker = (title?: string) =>
    html(
      <MultiPicker
        id="categories"
        title={title}
        placeholder="Choose categories"
        emptyText="No categories"
        items={[{ id: 1, name: "News" }]}
        value={[]}
        onValueChange={() => undefined}
        labelOf={(item) => item.name}
      />
    )
  const titledInput =
    renderPicker("Categories").match(
      /<input\b[^>]*data-slot="combobox-chips-input"[^>]*>/
    )?.[0] ?? ""
  const fallbackInput =
    renderPicker().match(
      /<input\b[^>]*data-slot="combobox-chips-input"[^>]*>/
    )?.[0] ?? ""

  assert.ok(titledInput, "the combobox input is rendered")
  assert.match(titledInput, /aria-label="Categories"/)
  assert.ok(fallbackInput, "the combobox input is rendered without a title")
  assert.match(fallbackInput, /aria-label="Choose categories"/)
})

test("Telegram message text opts into automatic direction", () => {
  const out = html(<MessageText text="Update: خبر جدید" />)

  assert.match(out, /<div dir="auto"/)
})
