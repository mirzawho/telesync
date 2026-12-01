export interface LocalDateTimeParts {
  year: number
  monthIndex: number
  day: number
  hour: number
  minute: number
}

function sameLocalMinute(date: Date, parts: LocalDateTimeParts): boolean {
  return (
    date.getFullYear() === parts.year &&
    date.getMonth() === parts.monthIndex &&
    date.getDate() === parts.day &&
    date.getHours() === parts.hour &&
    date.getMinutes() === parts.minute
  )
}

/**
 * Creates the local wall time selected by the reader. Nonexistent DST times
 * normalize to a different clock reading in Date, so reject those rather than
 * silently shifting the value. Ambiguous fall-back times are also rejected
 * because the UI has no way to ask which occurrence the reader intended.
 */
export function createLocalDateTime(parts: LocalDateTimeParts): Date | null {
  const { year, monthIndex, day, hour, minute } = parts
  if (
    !Number.isInteger(year) ||
    !Number.isInteger(monthIndex) ||
    !Number.isInteger(day) ||
    !Number.isInteger(hour) ||
    !Number.isInteger(minute) ||
    monthIndex < 0 ||
    monthIndex > 11 ||
    day < 1 ||
    day > 31 ||
    hour < 0 ||
    hour > 23 ||
    minute < 0 ||
    minute > 59
  ) {
    return null
  }

  const date = new Date(year, monthIndex, day, hour, minute, 0, 0)
  if (!sameLocalMinute(date, parts)) return null

  // Detect repeated wall-clock minutes during a fall-back transition. The
  // window covers current and historical timezone changes up to three hours.
  for (let offset = 1; offset <= 180; offset += 1) {
    if (
      sameLocalMinute(new Date(date.getTime() - offset * 60_000), parts) ||
      sameLocalMinute(new Date(date.getTime() + offset * 60_000), parts)
    ) {
      return null
    }
  }
  return date
}

/** Serialize a local selection as the UTC instant it represents. */
export function serializeDateTime(value: Date): string {
  if (Number.isNaN(value.getTime())) {
    throw new RangeError("تاریخ و ساعت معتبر نیست.")
  }
  return value.toISOString()
}

export function browserTimeZone(): string {
  const formatter = new Intl.DateTimeFormat("fa-IR", {
    timeZoneName: "long",
  })
  const name = formatter
    .formatToParts(new Date())
    .find((part) => part.type === "timeZoneName")?.value
  return (
    name ||
    Intl.DateTimeFormat().resolvedOptions().timeZone ||
    "زمان محلی دستگاه"
  )
}

export function formatJalaliDateTime(value: Date): string {
  return new Intl.DateTimeFormat("fa-IR-u-ca-persian", {
    dateStyle: "medium",
    timeStyle: "short",
  }).format(value)
}

export function formatJalaliDate(value: Date): {
  year: number
  month: number
  day: number
  monthName: string
  yearLabel: string
  dayLabel: string
} {
  const numeric = new Intl.DateTimeFormat("en-u-ca-persian", {
    year: "numeric",
    month: "numeric",
    day: "numeric",
  }).formatToParts(value)
  const get = (type: string) =>
    Number(numeric.find((part) => part.type === type)?.value)
  const monthName = new Intl.DateTimeFormat("fa-IR-u-ca-persian", {
    month: "long",
  }).format(value)
  const yearLabel = new Intl.DateTimeFormat("fa-IR-u-ca-persian", {
    year: "numeric",
  }).format(value)
  const dayLabel = new Intl.DateTimeFormat("fa-IR-u-ca-persian", {
    day: "numeric",
  }).format(value)
  return {
    year: get("year"),
    month: get("month"),
    day: get("day"),
    monthName,
    yearLabel,
    dayLabel,
  }
}

export function localDateAtNoon(value: Date): Date {
  return new Date(value.getFullYear(), value.getMonth(), value.getDate(), 12)
}
