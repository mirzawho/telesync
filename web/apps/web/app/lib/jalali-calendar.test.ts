import assert from "node:assert/strict"
import test from "node:test"

import { formatJalaliDate } from "@/lib/channel-copy-date"
import { navigateJalaliMonth } from "@/lib/jalali-calendar"

function monthLabel(value: Date): string {
  const { monthName, year } = formatJalaliDate(value)
  return `${monthName} ${year}`
}

test("regression: three previous clicks from Azar do not skip Aban or Mehr", () => {
  let month = new Date(2026, 10, 22, 12) // 1 Azar 1405
  assert.equal(monthLabel(month), "آذر 1405")

  for (const expected of ["آبان 1405", "مهر 1405", "شهریور 1405"]) {
    month = navigateJalaliMonth(month, -1)
    assert.equal(monthLabel(month), expected)
  }
})

test("each of twelve previous and next clicks advances one Jalali month", () => {
  const previous = [
    "آبان 1405",
    "مهر 1405",
    "شهریور 1405",
    "مرداد 1405",
    "تیر 1405",
    "خرداد 1405",
    "اردیبهشت 1405",
    "فروردین 1405",
    "اسفند 1404",
    "بهمن 1404",
    "دی 1404",
    "آذر 1404",
  ]
  let month = new Date(2026, 10, 22, 12)
  for (const expected of previous) {
    month = navigateJalaliMonth(month, -1)
    assert.equal(monthLabel(month), expected)
  }

  const next = [
    "دی 1405",
    "بهمن 1405",
    "اسفند 1405",
    "فروردین 1406",
    "اردیبهشت 1406",
    "خرداد 1406",
    "تیر 1406",
    "مرداد 1406",
    "شهریور 1406",
    "مهر 1406",
    "آبان 1406",
    "آذر 1406",
  ]
  month = new Date(2026, 10, 22, 12)
  for (const expected of next) {
    month = navigateJalaliMonth(month, 1)
    assert.equal(monthLabel(month), expected)
  }
})

test("month navigation crosses Esfand/Farvardin and a leap Esfand", () => {
  const leapEsfand = new Date(2025, 2, 20, 12) // 30 Esfand 1403
  assert.equal(monthLabel(leapEsfand), "اسفند 1403")
  assert.equal(monthLabel(navigateJalaliMonth(leapEsfand, 1)), "فروردین 1404")

  const farvardin = new Date(2026, 2, 21, 12) // 1 Farvardin 1405
  assert.equal(monthLabel(navigateJalaliMonth(farvardin, -1)), "اسفند 1404")
})

test("rapid navigation is sequential and does not mutate the selected instant", () => {
  const displayedMonth = new Date(2026, 10, 22, 12)
  const selectedDateTime = new Date(2026, 10, 30, 17, 45)
  const originalSelectedTime = selectedDateTime.getTime()
  let month = displayedMonth

  month = navigateJalaliMonth(month, -1)
  month = navigateJalaliMonth(month, -1)
  month = navigateJalaliMonth(month, -1)

  assert.equal(monthLabel(month), "شهریور 1405")
  assert.equal(selectedDateTime.getTime(), originalSelectedTime)
  assert.equal(monthLabel(displayedMonth), "آذر 1405")
})
