import assert from "node:assert/strict"
import { test } from "node:test"
import { renderToStaticMarkup } from "react-dom/server"

import { EmptyState, EmptyStateSurface } from "@/components/states"
import { Button } from "@workspace/ui/components/button"

const classes = (html: string, slot: string) => {
  const tag = html.match(new RegExp(`<div[^>]*data-slot="${slot}"[^>]*>`))?.[0]
  assert.ok(tag, `missing ${slot}: ${html}`)
  return (/class="([^"]*)"/.exec(tag)?.[1] ?? "").split(/\s+/)
}

test("empty surface removes its border but preserves EmptyState content", () => {
  const html = renderToStaticMarkup(
    <EmptyStateSurface empty>
      <EmptyState
        title="نتیجه‌ای پیدا نشد"
        description="فیلتر را تغییر دهید."
        action={<Button variant="outline">پاک کردن فیلتر</Button>}
      />
    </EmptyStateSurface>
  )

  const surface = classes(html, "empty-state-surface")
  assert.ok(!surface.includes("border"), surface.join(" "))
  assert.ok(html.includes("نتیجه‌ای پیدا نشد"))
  assert.ok(html.includes("فیلتر را تغییر دهید."))
  assert.ok(html.includes("پاک کردن فیلتر"))
  const button = html.match(/<button[^>]*>/)?.[0]
  assert.ok(button, html)
  const buttonClasses = /class="([^"]*)"/.exec(button)?.[1] ?? ""
  assert.match(buttonClasses, /(?:^|\s)border(?:\s|$)/)
})

test("populated surface retains the existing bordered card", () => {
  const html = renderToStaticMarkup(
    <EmptyStateSurface empty={false}>
      <table data-testid="results">
        <tbody>
          <tr className="border-b">
            <td>محتوا</td>
          </tr>
        </tbody>
      </table>
    </EmptyStateSurface>
  )

  const surface = classes(html, "empty-state-surface")
  assert.ok(surface.includes("rounded-xl"), surface.join(" "))
  assert.ok(surface.includes("border"), surface.join(" "))
  assert.ok(surface.includes("bg-card"), surface.join(" "))
  assert.ok(html.includes('class="border-b"'))
  assert.ok(html.includes("محتوا"))
})
