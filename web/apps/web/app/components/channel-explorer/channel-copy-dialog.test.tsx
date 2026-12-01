import assert from "node:assert/strict"
import test from "node:test"
import { readFileSync } from "node:fs"
import { resolve } from "node:path"

import { createLocalDateTime, serializeDateTime } from "@/lib/channel-copy-date"
import {
  buildChannelCopyRange,
  normalizeCopyDigits,
} from "@/lib/channel-copy-range"

const source = readFileSync(
  resolve("app/components/channel-explorer/channel-copy-dialog.tsx"),
  "utf8"
)
const submission = source.slice(
  source.indexOf("const submit ="),
  source.indexOf("const canSubmit =")
)

test("channel history copy describes the source without exposing its account id", () => {
  assert.ok(
    source.includes(
      "پیام‌های کانال «{sourceTitle}» را به کانال دیگری کپی کنید"
    ),
    "description should use the channel's readable name"
  )
  assert.ok(
    !source.includes("از حساب مبدأ {sourceAccountID}"),
    "description must not expose the internal account id"
  )
})

test("channel-copy local date/time serialization preserves the selected instant", () => {
  const selected = new Date(2026, 0, 1, 12, 34, 0, 0)
  const serialized = serializeDateTime(selected)

  assert.equal(Date.parse(serialized), selected.getTime())
  assert.match(serialized, /^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d(?:\.\d{3})?Z$/)
})

test("local date/time creation rejects invalid calendar values", () => {
  assert.equal(
    createLocalDateTime({
      year: 2026,
      monthIndex: 1,
      day: 30,
      hour: 12,
      minute: 0,
    }),
    null
  )
  assert.equal(
    createLocalDateTime({
      year: 2026,
      monthIndex: 0,
      day: 1,
      hour: 24,
      minute: 0,
    }),
    null
  )
})

test("local date/time creation rejects daylight-saving gaps and overlaps", (t) => {
  if (Intl.DateTimeFormat().resolvedOptions().timeZone !== "America/New_York") {
    t.skip("requires the America/New_York timezone fixture")
    return
  }
  assert.equal(
    createLocalDateTime({
      year: 2026,
      monthIndex: 2,
      day: 8,
      hour: 2,
      minute: 30,
    }),
    null
  )
  assert.equal(
    createLocalDateTime({
      year: 2026,
      monthIndex: 10,
      day: 1,
      hour: 1,
      minute: 30,
    }),
    null
  )
})

test("message-ID ranges preserve inclusive endpoints and omit an empty end", () => {
  assert.deepEqual(
    buildChannelCopyRange({
      kind: "message_ids",
      startID: "100",
      endID: "",
      startAt: null,
      endAt: new Date(Number.NaN),
    }),
    {
      range: { kind: "message_ids", start_id: 100 },
      error: null,
    }
  )
  assert.deepEqual(
    buildChannelCopyRange({
      kind: "message_ids",
      startID: "100",
      endID: "100",
      startAt: null,
      endAt: null,
    }).range,
    { kind: "message_ids", start_id: 100, end_id: 100 }
  )
})

test("message-ID ranges reject zero, decimals, negatives, unsafe IDs and reversed ends", () => {
  for (const invalidID of ["0", "1.5", "-1", "9007199254740992", "abc"]) {
    assert.equal(
      buildChannelCopyRange({
        kind: "message_ids",
        startID: invalidID,
        endID: "",
        startAt: null,
        endAt: null,
      }).error?.field,
      "startID"
    )
  }
  assert.equal(
    buildChannelCopyRange({
      kind: "message_ids",
      startID: "101",
      endID: "100",
      startAt: null,
      endAt: null,
    }).error?.field,
    "endID"
  )
  assert.equal(normalizeCopyDigits("۱۲۳ ٤٥٦"), "123 456")
})

test("date ranges require a start, allow equal endpoints, and omit an empty end", () => {
  const startAt = new Date(2026, 0, 1, 12, 30)
  assert.equal(
    buildChannelCopyRange({
      kind: "dates",
      startID: "not-used",
      endID: "not-used",
      startAt: null,
      endAt: null,
    }).error?.field,
    "startAt"
  )
  const openEnded = buildChannelCopyRange({
    kind: "dates",
    startID: "",
    endID: "",
    startAt,
    endAt: null,
  })
  assert.deepEqual(openEnded.range, {
    kind: "dates",
    start_at: startAt.toISOString(),
  })
  assert.deepEqual(
    buildChannelCopyRange({
      kind: "dates",
      startID: "",
      endID: "",
      startAt,
      endAt: new Date(startAt),
    }).range,
    {
      kind: "dates",
      start_at: startAt.toISOString(),
      end_at: startAt.toISOString(),
    }
  )
  assert.equal(
    buildChannelCopyRange({
      kind: "dates",
      startID: "",
      endID: "",
      startAt,
      endAt: new Date(startAt.getTime() - 1),
    }).error?.field,
    "endAt"
  )
})

test("channel history copy uses tabs and human-readable range fields", () => {
  assert.ok(source.includes("TabsList"), "range mode should use shadcn Tabs")
  assert.ok(source.includes("شناسه پیام"), "message-ID tab should be localized")
  assert.ok(source.includes("تاریخ و ساعت"), "date tab should be localized")
  assert.ok(
    source.includes("شناسه پیام آغاز"),
    "start ID should have a concise label"
  )
  assert.ok(
    source.includes("پیام دارای این شناسه نیز کپی می‌شود"),
    "inclusive boundary should be explained as field help"
  )
  assert.ok(!source.includes('type="radio"'), "radio mode controls are removed")
  assert.ok(
    !source.includes("RFC3339") && !source.includes("2026-01-01T"),
    "timestamp serialization details should not appear in user-facing source"
  )
})

test("accepted copy closes the dialog and shows the shared success toast", () => {
  assert.ok(
    source.includes('import { useToast } from "@workspace/ui/components/toast"')
  )
  assert.ok(
    submission.includes("const accepted = await createChannelHistoryCopy(")
  )
  assert.ok(submission.includes("toast({"))
  assert.equal([...submission.matchAll(/toast\(\{/g)].length, 1)
  assert.ok(submission.includes('title: "عملیات کپی ثبت شد"'))
  assert.ok(
    submission.includes('description: "پیام‌ها در پس‌زمینه کپی می‌شوند."')
  )
  assert.ok(
    submission.indexOf("toast({") < submission.indexOf("onOpenChange(false)"),
    "success should be announced only after API acceptance, then close the dialog"
  )
})

test("the configuration dialog has no operation monitoring or control state", () => {
  for (const removed of [
    "getChannelHistoryCopy",
    "pauseChannelHistoryCopy",
    "resumeChannelHistoryCopy",
    "cancelChannelHistoryCopy",
    "ChannelCopyOperation",
    "channel-copy-operation",
    "copyStatus(",
    "destination_message_id",
    "completed_items",
    "snapshot_max_message_id",
    "refreshVersion",
    "const control =",
    "operation ? (",
    "setInterval(",
    "در حال کپی",
  ]) {
    assert.ok(!source.includes(removed), `dialog should not contain ${removed}`)
  }
})

test("closing starts a fresh form session, while submission failures stay open", () => {
  assert.ok(source.includes("const resetForm ="))
  assert.ok(source.includes("resetForm()"))
  assert.ok(
    source.includes("onOpenChange={handleOpenChange}"),
    "all dialog close paths should use the reset lifecycle"
  )
  const failure = submission.slice(submission.indexOf("catch (caught)"))
  assert.ok(failure.includes("setError("))
  assert.ok(
    !failure.includes("onOpenChange(false)"),
    "a refused submission must preserve the open form and entered values"
  )
})

test("a refused create request keeps the form open and values available to retry", () => {
  const failure = submission.slice(submission.indexOf("catch (caught)"))
  assert.ok(failure.includes("setError("))
  assert.ok(!failure.includes("resetForm("))
  assert.ok(!failure.includes("onOpenChange(false)"))
  assert.ok(source.includes("if (!token || pending) return"))
  assert.ok(source.includes('pending ? "در حال ثبت…" : "شروع کپی"'))
})
