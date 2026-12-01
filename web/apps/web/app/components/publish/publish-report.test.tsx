// The report is the only place a reader learns what a run actually did. A
// destination that published is ticked, and the caveats a tick would hide — the
// content may already be on the channel, the key can never be retried — are
// spelled out beside it in Persian.
//
// Drawn with renderToStaticMarkup and read as markup, the way the rest of the
// publishing components are tested here.
import assert from "node:assert/strict"
import { test } from "node:test"

import { renderToStaticMarkup } from "react-dom/server"

import { PublishReport } from "@/components/publish/publish-report"

test("an ordinary success is a tick and nothing more", () => {
  const markup = renderToStaticMarkup(
    <PublishReport
      status="success"
      results={[{ label: "کانال", ok: true }]}
      error={null}
    />
  )
  assert.match(markup, /✓/)
  assert.doesNotMatch(markup, /role="note"/)
})

test("a take-over is spelled out beside its tick", () => {
  const markup = renderToStaticMarkup(
    <PublishReport
      status="success"
      results={[
        {
          label: "کانال",
          ok: true,
          notes: [
            "این ارسال جایگزین تلاشی شد؛ ممکن است همین محتوا پیش‌تر منتشر شده باشد.",
          ],
        },
      ]}
      error={null}
    />
  )
  assert.match(markup, /✓/)
  assert.match(markup, /role="note"/)
  assert.match(markup, /پیش‌تر منتشر شده/)
})

test("an unrecorded outcome is spelled out and keeps the partial footnote", () => {
  const markup = renderToStaticMarkup(
    <PublishReport
      status="partial"
      results={[
        {
          label: "کانال",
          ok: true,
          notes: [
            "محتوا ارسال شد اما نتیجهٔ آن ثبت نشد؛ تلاش دوباره با همین کلید پذیرفته نمی‌شود.",
          ],
        },
      ]}
      error={null}
    />
  )
  assert.match(markup, /نتیجهٔ آن ثبت نشد/)
  assert.match(markup, /موارد موفق دوباره ارسال نمی‌شوند/)
})

test("a failed destination still reports its failure", () => {
  const markup = renderToStaticMarkup(
    <PublishReport
      status="failure"
      results={[{ label: "کانال", ok: false, detail: "انتشار ناموفق بود." }]}
      error={null}
    />
  )
  assert.match(markup, /✕/)
  assert.match(markup, /انتشار ناموفق بود/)
  assert.doesNotMatch(markup, /role="note"/)
})
