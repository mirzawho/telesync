import assert from "node:assert/strict"
import { test } from "node:test"

import { pageCorrectionHref, pageParams, readPageSize } from "@/lib/pagination"

test("page size reads only values within the API maximum", () => {
  assert.equal(readPageSize("50"), 50)
  assert.equal(readPageSize("101"), 20)
  assert.equal(readPageSize("0"), 20)
  assert.equal(readPageSize("2.5"), 20)
})

test("page changes and page-size changes preserve other query state", () => {
  const current = new URLSearchParams(
    "tab=workflows&status=failed&q=hello&page=4&per_page=20"
  )

  assert.equal(
    pageParams(current, 3, 20).toString(),
    "tab=workflows&status=failed&q=hello&page=3"
  )
  assert.equal(
    pageParams(current, 1, 50).toString(),
    "tab=workflows&status=failed&q=hello&per_page=50"
  )
})

test("page correction returns to the last populated page and preserves filters", () => {
  const url = new URL(
    "http://panel.test/categories?q=technology&status=active&page=5"
  )

  assert.equal(
    pageCorrectionHref(url, 5, 20, 41, 3),
    "/categories?q=technology&status=active&page=3"
  )
})

test("an empty collection removes a stale page parameter", () => {
  const url = new URL("http://panel.test/categories?q=technology&page=4")

  assert.equal(pageCorrectionHref(url, 4, 20, 0, 0), "/categories?q=technology")
})

test("page correction leaves valid and unknown-total pages unchanged", () => {
  const valid = new URL("http://panel.test/categories?page=2")
  const unknown = new URL("http://panel.test/categories?page=7")

  assert.equal(pageCorrectionHref(valid, 2, 20, 21, 2), null)
  assert.equal(pageCorrectionHref(unknown, 7, 20, null, null), null)
})

test("an absent page count falls back to the known record total", () => {
  const url = new URL("http://panel.test/categories?page=4")

  assert.equal(pageCorrectionHref(url, 4, 20, 21, null), "/categories?page=2")
})
