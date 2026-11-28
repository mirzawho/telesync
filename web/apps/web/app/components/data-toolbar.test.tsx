import assert from "node:assert/strict"
import { test } from "node:test"

import { renderToStaticMarkup } from "react-dom/server"

import { DataToolbar } from "@/components/data-toolbar"

test("DataToolbar composes shared search, filters, and actions in a wrapping layout", () => {
  const out = renderToStaticMarkup(
    <DataToolbar
      search={{
        value: "متن",
        onChange: () => undefined,
        placeholder: "جستجو",
        className: "w-full lg:max-w-sm",
      }}
      filters={<button type="button">فیلتر وضعیت</button>}
      actions={<button type="button">افزودن</button>}
    />
  )

  assert.match(out, /data-slot="data-toolbar"/)
  assert.match(out, /type="search"/)
  assert.match(out, /placeholder="جستجو"/)
  assert.match(out, /w-full lg:max-w-sm/)
  assert.match(out, /فیلتر وضعیت/)
  assert.match(out, /افزودن/)
  assert.match(out, /flex-wrap/)
  assert.match(out, /data-slot="data-toolbar-filters"/)
  assert.match(out, /data-slot="data-toolbar-actions"/)
  assert.doesNotMatch(out, /w-\[\d+px\]/)
})

test("DataToolbar renders only the slots supplied by its caller", () => {
  const out = renderToStaticMarkup(<DataToolbar filters={<span>وضعیت</span>} />)

  assert.match(out, /وضعیت/)
  assert.doesNotMatch(out, /type="search"/)
  assert.doesNotMatch(out, /data-toolbar-actions/)
})

test("DataToolbar can preserve a route's filter-before-search order", () => {
  const out = renderToStaticMarkup(
    <DataToolbar
      search={{
        value: "",
        onChange: () => undefined,
        placeholder: "جستجو",
      }}
      searchPosition="after-filters"
      filters={<span>تب‌ها</span>}
    />
  )
  assert.ok(out.indexOf("data-toolbar-filters") < out.indexOf('type="search"'))
})
