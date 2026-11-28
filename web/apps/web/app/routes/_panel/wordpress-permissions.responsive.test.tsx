import assert from "node:assert/strict"
import { test } from "node:test"

import { renderToStaticMarkup } from "react-dom/server"

import { SitesTable, WordPressAddButton } from "./wordpress"
import type { Category, WordPressSite } from "@/lib/types"

const site: WordPressSite = {
  id: 3,
  url: "https://example.com",
  domain: "example.com",
  title: "سایت نمونه",
  site_icon_url: null,
  username: "editor",
  category_ids: [],
  created_at: "2026-01-01T00:00:00Z",
  updated_at: "2026-01-01T00:00:00Z",
}

const categories: Category[] = []
const html = (node: React.ReactNode) => renderToStaticMarkup(node)

test("WordPress Add control is absent without wordpress.create", () => {
  assert.equal(
    html(<WordPressAddButton canManage={false} onClick={() => {}} />),
    ""
  )
})

test("WordPress Add control is available to a manager", () => {
  const out = html(<WordPressAddButton canManage onClick={() => {}} />)
  assert.match(out, /افزودن سایت/)
})

test("read-only WordPress site tables have no write menu or action column", () => {
  const out = html(
    <SitesTable
      sites={[site]}
      categories={categories}
      canManage={false}
      pending={false}
      onEdit={() => {}}
      onDelete={() => {}}
    />
  )

  assert.doesNotMatch(out, /عملیات سایت/)
  assert.doesNotMatch(out, /ویرایش|حذف/)
})

test("WordPress managers retain the per-site actions menu", () => {
  const out = html(
    <SitesTable
      sites={[site]}
      categories={categories}
      canManage
      pending={false}
      onEdit={() => {}}
      onDelete={() => {}}
    />
  )

  assert.match(out, /aria-label="عملیات سایت سایت نمونه"/)
})
