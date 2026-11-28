import assert from "node:assert/strict"
import { test } from "node:test"
import { createElement } from "react"
import { renderToStaticMarkup } from "react-dom/server"

import { ApiError, apiRequest, setApiConnectionFailureHandler } from "@/lib/api"
import { EmptyState } from "@/components/states"
import { ErrorState } from "@/components/states"
import { PageError } from "@/lib/page"

test("ErrorState renders safe inline recovery for an already-notified connection failure", async () => {
  const originalFetch = globalThis.fetch
  const originalWindow = globalThis.window
  globalThis.window = { location: { origin: "http://localhost" } } as Window &
    typeof globalThis
  const notices: string[] = []
  setApiConnectionFailureHandler((message) => notices.push(message))
  globalThis.fetch = async () => {
    throw new TypeError("private host and backend detail")
  }

  try {
    let connectionError: ApiError | undefined
    await assert.rejects(apiRequest("GET", "/test"), (error: unknown) => {
      assert.ok(error instanceof ApiError)
      connectionError = error
      return true
    })
    assert.ok(connectionError)

    const html = renderToStaticMarkup(
      createElement(ErrorState, {
        message: connectionError.message,
        onRetry: () => {},
      })
    )

    assert.match(html, /ارتباط با سرویس برقرار نشد/)
    assert.match(html, /اتصال شبکه را بررسی کنید/)
    assert.match(html, /تلاش دوباره/)
    assert.doesNotMatch(html, /private host and backend detail/)
    assert.deepEqual(notices, ["ارتباط با سرویس برقرار نشد."])
  } finally {
    globalThis.fetch = originalFetch
    globalThis.window = originalWindow
    setApiConnectionFailureHandler(undefined)
  }
})

test("page connection failures show actionable inline recovery without repeating server details", () => {
  const html = renderToStaticMarkup(
    createElement(PageError, {
      error: new ApiError(
        0,
        "network_error",
        "fetch failed: private network detail"
      ),
    })
  )

  assert.match(html, /ارتباط با سرویس برقرار نشد/)
  assert.match(html, /تلاش دوباره/)
  assert.doesNotMatch(html, /private network detail/)
  assert.doesNotMatch(html, /بارگذاری ناموفق بود/)
})

test("non-connection page failures remain errors rather than empty states", () => {
  const html = renderToStaticMarkup(
    createElement(PageError, {
      error: new ApiError(403, "forbidden", "دسترسی مجاز نیست."),
    })
  )

  assert.match(html, /بارگذاری ناموفق بود/)
  assert.match(html, /دسترسی مجاز نیست/)
  assert.doesNotMatch(html, /data-slot="empty"/)
  assert.doesNotMatch(html, /ارتباط با سرویس برقرار نشد/)
})

test("the app EmptyState remains the canonical empty presentation", () => {
  const props = {
    title: "موردی پیدا نشد",
    description: "فیلترها را تغییر دهید.",
    action: createElement("button", { type: "button" }, "افزودن"),
  }
  const defaultHtml = renderToStaticMarkup(createElement(EmptyState, props))
  const standardHtml = renderToStaticMarkup(
    createElement(EmptyState, {
      ...props,
      variant: "standard",
    })
  )
  const compactHtml = renderToStaticMarkup(
    createElement(EmptyState, {
      ...props,
      variant: "compact",
    })
  )

  assert.equal(defaultHtml, standardHtml)
  assert.match(standardHtml, /data-slot="empty"/)
  assert.match(standardHtml, /px-6 py-12/)
  assert.match(standardHtml, /size-10/)
  assert.match(compactHtml, /data-slot="empty"/)
  assert.match(compactHtml, /px-4 py-6/)
  assert.match(compactHtml, /size-8/)
  for (const html of [standardHtml, compactHtml]) {
    assert.match(html, /موردی پیدا نشد/)
    assert.match(html, /فیلترها را تغییر دهید/)
    assert.match(html, /افزودن/)
  }
})
