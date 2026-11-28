import assert from "node:assert/strict"
import { test } from "node:test"

import { renderToStaticMarkup } from "react-dom/server"

import { DataTable } from "@/components/data-table"

type Account = {
  id: string
  name: string
  enabled: boolean
}

const columns = [
  {
    id: "name",
    header: "نام",
    cell: (account: Account) => account.name,
  },
  {
    id: "enabled",
    header: "وضعیت",
    cell: (account: Account) => (account.enabled ? "فعال" : "غیرفعال"),
  },
]

const accounts: Account[] = [
  { id: "one", name: "حساب اول", enabled: true },
  { id: "two", name: "حساب دوم", enabled: false },
]

const render = (node: React.ReactNode) => renderToStaticMarkup(node)

test("DataTable renders typed custom cells in a semantic shared table", () => {
  const out = render(
    <DataTable rows={accounts} columns={columns} getRowKey={(row) => row.id} />
  )

  assert.match(out, /<table/)
  assert.match(out, /<thead/)
  assert.match(out, /<tbody/)
  assert.match(out, /حساب اول/)
  assert.match(out, /غیرفعال/)
  assert.match(out, /data-slot="table-container"/)
  assert.match(out, /data-component="data-table"/)
  assert.match(out, /overflow-x-auto/)
  assert.match(out, /min-w-max/)
  assert.equal([...out.matchAll(/data-slot="table-container"/g)].length, 1)
  assert.equal([...out.matchAll(/overflow-x-auto/g)].length, 1)
  assert.match(out, /h-admin-table-row/)
  assert.match(out, /px-admin-table-cell-inline/)
  assert.match(out, /py-admin-table-cell-block/)
  assert.match(out, /<tr[^>]*>/)
  assert.doesNotMatch(out, /<div[^>]*role="table"/)
})

test("DataTable supports composed row actions without changing row identity", () => {
  const out = render(
    <DataTable
      rows={accounts}
      columns={columns}
      getRowKey={(row) => row.id}
      actions={(row) => <button type="button">ویرایش {row.name}</button>}
    />
  )

  assert.match(out, /data-slot="table-actions-head"/)
  assert.match(out, /data-slot="table-actions-cell"/)
  assert.match(out, /ویرایش حساب اول/)
})

test("DataTable preserves consumer row attributes alongside stable row keys", () => {
  const out = render(
    <DataTable
      rows={accounts}
      columns={columns}
      getRowKey={(row) => row.id}
      getRowProps={(row) => ({ "data-account-id": row.id })}
    />
  )

  assert.match(out, /<tr[^>]*data-account-id="one"/)
  assert.match(out, /<tr[^>]*data-account-id="two"/)
})

test("DataTable uses row-shaped shared skeletons for an initial loading state", () => {
  const props = { columns, getRowKey: (row: Account) => row.id }
  const loading = render(<DataTable {...props} rows={[]} loading />)

  assert.match(loading, /aria-busy="true"/)
  assert.equal([...loading.matchAll(/data-slot="table-row"/g)].length, 4)
  assert.equal([...loading.matchAll(/data-slot="table-cell"/g)].length, 6)
  assert.equal([...loading.matchAll(/data-slot="skeleton"/g)].length, 6)
  assert.match(loading, /<thead/)
  assert.match(loading, /<tbody/)
})

test("DataTable preserves existing rows while refreshing and marks the table busy", () => {
  const out = render(
    <DataTable
      rows={accounts}
      columns={columns}
      getRowKey={(row) => row.id}
      loading
    />
  )

  assert.match(out, /aria-busy="true"/)
  assert.match(out, /حساب اول/)
  assert.match(out, /حساب دوم/)
  assert.doesNotMatch(out, /data-slot="skeleton"/)
})

test("DataTable preserves existing rows and announces recoverable errors accessibly", () => {
  const out = render(
    <DataTable
      rows={accounts}
      columns={columns}
      getRowKey={(row) => row.id}
      errorState={<span>بازیابی اطلاعات ناموفق بود</span>}
    />
  )

  assert.match(out, /role="alert"/)
  assert.match(out, /بازیابی اطلاعات ناموفق بود/)
  assert.match(out, /حساب اول/)
  assert.match(out, /حساب دوم/)
})

test("DataTable distinguishes empty data from an error with no data", () => {
  const props = { columns, getRowKey: (row: Account) => row.id, rows: [] }
  const empty = render(<DataTable {...props} />)
  const error = render(
    <DataTable {...props} errorState={<span>خطا در دریافت</span>} />
  )

  assert.match(empty, /data-slot="empty"/)
  assert.match(empty, /py-6/)
  assert.doesNotMatch(empty, /py-12/)
  assert.doesNotMatch(empty, /role="alert"/)
  assert.match(error, /role="alert"/)
  assert.match(error, /خطا در دریافت/)
  assert.doesNotMatch(error, /موردی برای نمایش نیست/)
})

test("DataTable preserves an explicit contextual empty-state override", () => {
  const out = render(
    <DataTable
      rows={[]}
      columns={columns}
      getRowKey={(row) => row.id}
      emptyState={<div data-slot="custom-empty">افزودن حساب</div>}
    />
  )

  assert.match(out, /data-slot="custom-empty"/)
  assert.match(out, /افزودن حساب/)
  assert.doesNotMatch(out, /data-slot="empty"/)
})

test("DataTable reports an error without discarding existing data during refresh", () => {
  const props = {
    rows: accounts,
    columns,
    getRowKey: (row: Account) => row.id,
    loading: true,
    errorState: "خطا",
  }
  const out = render(<DataTable {...props} />)

  assert.match(out, /aria-busy="true"/)
  assert.match(out, /role="alert"/)
  assert.match(out, /خطا/)
  assert.match(out, /حساب اول/)
})
