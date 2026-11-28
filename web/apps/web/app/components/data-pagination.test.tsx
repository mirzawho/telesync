import assert from "node:assert/strict"
import { test } from "node:test"

import { renderToStaticMarkup } from "react-dom/server"

import { DataPagination } from "@/components/data-pagination"

const html = (node: React.ReactNode) => renderToStaticMarkup(node)
const noop = () => undefined

function control(markup: string, label: string): string {
  const tag = [...markup.matchAll(/<button\b[^>]*>/g)]
    .map(([value]) => value)
    .find((value) => value.includes(`aria-label="${label}"`))
  assert.ok(tag, `missing pagination control: ${label}`)
  return tag
}

test("known-total pagination shows honest range and page count", () => {
  const out = html(
    <DataPagination
      pagination={{
        kind: "known-total",
        page: 2,
        pageSize: 20,
        pageItemCount: 20,
        total: 250,
        totalPages: 13,
        allowedPageSizes: [10, 20, 40],
        onPageChange: noop,
        onPageSizeChange: noop,
      }}
    />
  )

  assert.match(out, /۲۱\s*[–-]\s*۴۰/)
  assert.match(out, /۲۵۰/)
  assert.match(out, /صفحه\s*۲\s*از\s*۱۳/)
  assert.match(out, /صفحه اول/)
  assert.match(out, /صفحه آخر/)
})

test("pagination uses the shared shadcn pagination and Select primitives", () => {
  const out = html(
    <DataPagination
      pagination={{
        kind: "known-total",
        page: 2,
        pageSize: 20,
        pageItemCount: 20,
        total: 250,
        allowedPageSizes: [10, 20, 40],
        onPageChange: noop,
        onPageSizeChange: noop,
      }}
    />
  )

  assert.match(out, /data-slot="pagination"/)
  assert.match(out, /data-slot="pagination-content"/)
  assert.match(out, /data-slot="select-trigger"/)
  assert.doesNotMatch(out, /<select\b/)
})

test("known-total pagination honors an explicit API page count", () => {
  const out = html(
    <DataPagination
      pagination={{
        kind: "known-total",
        page: 1,
        pageSize: 20,
        pageItemCount: 2,
        total: 7,
        totalPages: 4,
        onPageChange: noop,
      }}
    />
  )

  assert.match(out, /صفحه\s*۱\s*از\s*۴/)
})

test("missing total_pages is not fabricated and hides the last-page control", () => {
  const out = html(
    <DataPagination
      pagination={{
        kind: "known-total",
        page: 2,
        pageSize: 20,
        pageItemCount: 20,
        total: 250,
        onPageChange: noop,
      }}
    />
  )

  assert.match(out, /صفحه\s*۲(?!\s*از)/)
  assert.match(out, /صفحه بعد/)
  assert.doesNotMatch(out, /صفحه آخر/)
  assert.doesNotMatch(out, /از\s*۱۳/)
})

test("unknown-total pagination exposes only supported adjacent pages", () => {
  const out = html(
    <DataPagination
      pagination={{
        kind: "unknown-total",
        page: 2,
        pageSize: 20,
        pageItemCount: 8,
        previousPage: 1,
        nextPage: 5,
        allowedPageSizes: [20],
        onPageChange: noop,
        onPageSizeChange: noop,
      }}
    />
  )

  assert.match(out, /۲۱\s*[–-]\s*۲۸/)
  assert.match(out, /صفحه\s*۲(?!\s*از)/)
  assert.match(out, /صفحه قبل/)
  assert.match(out, /صفحه بعد/)
  assert.doesNotMatch(out, /صفحه اول/)
  assert.doesNotMatch(out, /صفحه آخر/)
  assert.doesNotMatch(out, /از\s*۱۳/)
  assert.doesNotMatch(out, /۲۵۰/)
})

test("an empty known-total collection does not render pagination", () => {
  const out = html(
    <DataPagination
      pagination={{
        kind: "known-total",
        page: 1,
        pageSize: 20,
        pageItemCount: 0,
        total: 0,
        allowedPageSizes: [20],
        onPageChange: noop,
      }}
    />
  )

  assert.equal(out, "")
})

test("an empty unknown-total first page without adjacent pages has no pager", () => {
  const out = html(
    <DataPagination
      pagination={{
        kind: "unknown-total",
        page: 1,
        pageSize: 20,
        pageItemCount: 0,
        onPageChange: noop,
      }}
    />
  )

  assert.equal(out, "")
})

test("an empty unknown-total page hides pagination regardless of its index", () => {
  const out = html(
    <DataPagination
      pagination={{
        kind: "unknown-total",
        page: 2,
        pageSize: 20,
        pageItemCount: 0,
        onPageChange: noop,
      }}
    />
  )

  assert.equal(out, "")
})

test("an empty unknown-total page keeps only its explicitly supported recovery navigation", () => {
  const out = html(
    <DataPagination
      pagination={{
        kind: "unknown-total",
        page: 4,
        pageSize: 20,
        pageItemCount: 0,
        previousPage: 3,
        onPageChange: noop,
      }}
    />
  )

  assert.match(out, /صفحه قبل/)
  assert.match(control(out, "صفحه بعد"), /\sdisabled(?:=""|(?=\s|>))/)
  assert.doesNotMatch(out, /موارد/)
  assert.doesNotMatch(out, /از\s*[۰-۹\d]+/)
})

test("known-total navigation disables controls at collection boundaries", () => {
  const firstPage = html(
    <DataPagination
      pagination={{
        kind: "known-total",
        page: 1,
        pageSize: 20,
        pageItemCount: 20,
        total: 250,
        allowedPageSizes: [20],
        onPageChange: noop,
      }}
    />
  )
  const lastPage = html(
    <DataPagination
      pagination={{
        kind: "known-total",
        page: 13,
        pageSize: 20,
        pageItemCount: 10,
        total: 250,
        totalPages: 13,
        allowedPageSizes: [20],
        onPageChange: noop,
      }}
    />
  )

  assert.match(control(firstPage, "صفحه اول"), /\sdisabled(?:=""|(?=\s|>))/)
  assert.match(control(firstPage, "صفحه قبل"), /\sdisabled(?:=""|(?=\s|>))/)
  assert.match(control(lastPage, "صفحه بعد"), /\sdisabled(?:=""|(?=\s|>))/)
  assert.match(control(lastPage, "صفحه آخر"), /\sdisabled(?:=""|(?=\s|>))/)
})

test("pending pagination disables supported navigation controls", () => {
  const out = html(
    <DataPagination
      pagination={{
        kind: "unknown-total",
        page: 2,
        pageSize: 20,
        pageItemCount: 8,
        previousPage: 1,
        nextPage: 3,
        disabled: true,
        onPageChange: noop,
      }}
    />
  )

  assert.match(control(out, "صفحه قبل"), /\sdisabled(?:=""|(?=\s|>))/)
  assert.match(control(out, "صفحه بعد"), /\sdisabled(?:=""|(?=\s|>))/)
})
