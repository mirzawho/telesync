import { formatJalaliDate, localDateAtNoon } from "@/lib/channel-copy-date"

function monthKey(date: Date): string {
  const { year, month } = formatJalaliDate(date)
  return `${year}-${month}`
}

function firstDayOfJalaliMonth(value: Date): Date {
  const day = localDateAtNoon(value)
  while (formatJalaliDate(day).day !== 1) day.setDate(day.getDate() - 1)
  return day
}

/** Returns the first local day of the adjacent Jalali month without mutating value. */
export function navigateJalaliMonth(value: Date, direction: -1 | 1): Date {
  const currentMonth = firstDayOfJalaliMonth(value)
  const currentKey = monthKey(currentMonth)
  const cursor = localDateAtNoon(currentMonth)
  cursor.setDate(cursor.getDate() + direction)

  for (let count = 0; count < 32; count += 1) {
    if (monthKey(cursor) !== currentKey) return firstDayOfJalaliMonth(cursor)
    cursor.setDate(cursor.getDate() + direction)
  }

  // Every supported Persian-calendar month is at most 31 days.
  return currentMonth
}
