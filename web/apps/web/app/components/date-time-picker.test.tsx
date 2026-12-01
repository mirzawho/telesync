import assert from "node:assert/strict"
import test from "node:test"
import { readFileSync } from "node:fs"
import { resolve } from "node:path"

const source = readFileSync(
  resolve("app/components/date-time-picker.tsx"),
  "utf8"
)
const timePickerSource = readFileSync(
  resolve("app/components/time-picker.tsx"),
  "utf8"
)

test("RTL month controls use unmirrored chevrons in RTL button order", () => {
  assert.match(source, /<Popover\.Popup\s+dir="rtl"/)
  assert.ok(source.includes('aria-label="ماه قبل"'))
  assert.ok(source.includes('aria-label="ماه بعد"'))
  assert.ok(
    !source.includes("rtl:rotate-180"),
    "native RTL layout must not double-flip the Lucide chevrons"
  )
})

test("calendar navigation delegates one-month movement to a calendar helper", () => {
  assert.ok(
    source.includes("navigateJalaliMonth"),
    "navigation should use the shared Jalali month arithmetic helper"
  )
  assert.ok(
    !source.includes("cursor.setDate(15)"),
    "Gregorian day-of-month must not be used as a Jalali month anchor"
  )
})

test("time selection uses shared shadcn controls instead of a native time input", () => {
  assert.ok(timePickerSource.includes("SelectTrigger"))
  assert.ok(timePickerSource.includes("SelectContent"))
  assert.ok(timePickerSource.includes("SelectItem"))
  assert.ok(timePickerSource.includes("options(24)"))
  assert.ok(timePickerSource.includes("options(60)"))
  assert.ok(
    !source.includes('type="time"'),
    "the browser-native time picker has inconsistent platform presentation"
  )
  assert.ok(!timePickerSource.includes('type="time"'))
})

test("date and time changes stay temporary until the confirmation action", () => {
  const chooseDay = source.slice(
    source.indexOf("const chooseDay"),
    source.indexOf("const changeTime")
  )
  const changeTime = source.slice(
    source.indexOf("const changeTime"),
    source.indexOf("const parts =")
  )
  assert.ok(
    !chooseDay.includes("onChange(") && !changeTime.includes("onChange("),
    "calendar edits must not update the confirmed value before تایید"
  )
  assert.ok(source.includes("onChange(next)"))
  assert.ok(
    source.includes("aria-label"),
    "navigation and time controls retain accessible names"
  )
})
