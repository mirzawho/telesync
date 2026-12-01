import { Popover } from "@base-ui/react/popover"
import {
  CalendarDaysIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
} from "lucide-react"
import * as React from "react"

import { Button } from "@workspace/ui/components/button"
import { cn } from "@workspace/ui/lib/utils"
import { TimePicker } from "@/components/time-picker"
import {
  browserTimeZone,
  createLocalDateTime,
  formatJalaliDate,
  formatJalaliDateTime,
  localDateAtNoon,
} from "@/lib/channel-copy-date"
import { navigateJalaliMonth } from "@/lib/jalali-calendar"

const PERSIAN_DIGITS = "۰۱۲۳۴۵۶۷۸۹"
const WEEKDAYS = new Intl.DateTimeFormat("fa-IR-u-ca-persian", {
  weekday: "short",
})

function faDigits(value: number): string {
  return String(value).replace(
    /[0-9]/g,
    (digit) => PERSIAN_DIGITS[Number(digit)]
  )
}

function monthKey(date: Date): string {
  const parts = formatJalaliDate(date)
  return `${parts.year}-${parts.month}`
}

function firstDayOfJalaliMonth(value: Date): Date {
  const day = localDateAtNoon(value)
  while (formatJalaliDate(day).day !== 1) day.setDate(day.getDate() - 1)
  return day
}

function calendarDays(value: Date): Date[] {
  const first = firstDayOfJalaliMonth(value)
  const saturdayOffset = (first.getDay() + 1) % 7
  const start = localDateAtNoon(first)
  start.setDate(start.getDate() - saturdayOffset)
  return Array.from({ length: 42 }, (_, index) => {
    const day = localDateAtNoon(start)
    day.setDate(start.getDate() + index)
    return day
  })
}

function sameDay(left: Date | null, right: Date): boolean {
  return Boolean(
    left &&
    left.getFullYear() === right.getFullYear() &&
    left.getMonth() === right.getMonth() &&
    left.getDate() === right.getDate()
  )
}

function weekdayLabels(): string[] {
  const today = localDateAtNoon(new Date())
  today.setDate(today.getDate() - ((today.getDay() + 1) % 7))
  return Array.from({ length: 7 }, (_, index) => {
    const date = localDateAtNoon(today)
    date.setDate(today.getDate() + index)
    return WEEKDAYS.format(date)
  })
}

export function DateTimePicker({
  value,
  onChange,
  placeholder = "انتخاب تاریخ و ساعت",
  label,
  clearable = false,
  invalid = false,
  describedBy,
  id,
}: {
  value: Date | null
  onChange: (value: Date | null) => void
  placeholder?: string
  label: string
  clearable?: boolean
  invalid?: boolean
  describedBy?: string
  id: string
}) {
  const [open, setOpen] = React.useState(false)
  const [visibleMonth, setVisibleMonth] = React.useState(() =>
    firstDayOfJalaliMonth(value ?? new Date())
  )
  const [draftDate, setDraftDate] = React.useState<Date | null>(() =>
    value ? localDateAtNoon(value) : null
  )
  const [timeText, setTimeText] = React.useState(() =>
    value
      ? `${String(value.getHours()).padStart(2, "0")}:${String(value.getMinutes()).padStart(2, "0")}`
      : "12:00"
  )
  const [localError, setLocalError] = React.useState<string | null>(null)
  const [focusedDay, setFocusedDay] = React.useState(() =>
    localDateAtNoon(value ?? new Date())
  )
  const dayRefs = React.useRef<Array<HTMLButtonElement | null>>([])
  const daysId = React.useId()

  React.useEffect(() => {
    if (!value) return
    setVisibleMonth(firstDayOfJalaliMonth(value))
    setFocusedDay(localDateAtNoon(value))
    setTimeText(
      `${String(value.getHours()).padStart(2, "0")}:${String(value.getMinutes()).padStart(2, "0")}`
    )
    setDraftDate(localDateAtNoon(value))
  }, [value])

  const applyTime = (date: Date, nextTime: string): Date | null => {
    const [hour, minute] = nextTime.split(":").map(Number)
    if (!Number.isInteger(hour) || !Number.isInteger(minute)) return null
    return createLocalDateTime({
      year: date.getFullYear(),
      monthIndex: date.getMonth(),
      day: date.getDate(),
      hour,
      minute,
    })
  }

  const chooseDay = (day: Date) => {
    setDraftDate(localDateAtNoon(day))
    setLocalError(null)
  }

  const changeTime = (nextTime: string) => {
    setTimeText(nextTime)
    setLocalError(null)
  }

  const parts = formatJalaliDate(visibleMonth)
  const days = calendarDays(visibleMonth)
  const focusedIndex = days.findIndex((day) => sameDay(focusedDay, day))
  const selectedDateLabel = value ? formatJalaliDateTime(value) : placeholder
  const displayedError = localError
  const confirm = () => {
    if (!draftDate) {
      if (value) onChange(null)
      setOpen(false)
      return
    }
    const next = applyTime(draftDate, timeText)
    if (!next) {
      setLocalError(
        "این زمان در منطقهٔ زمانی دستگاه قابل انتخاب نیست؛ زمان دیگری را انتخاب کنید."
      )
      return
    }
    setLocalError(null)
    onChange(next)
    setOpen(false)
  }

  return (
    <Popover.Root
      open={open}
      onOpenChange={(nextOpen) => {
        setOpen(nextOpen)
        if (nextOpen) {
          const initialDate = value
            ? localDateAtNoon(value)
            : localDateAtNoon(new Date())
          setVisibleMonth(firstDayOfJalaliMonth(initialDate))
          setFocusedDay(initialDate)
          setDraftDate(value ? localDateAtNoon(value) : null)
          setTimeText(
            value
              ? `${String(value.getHours()).padStart(2, "0")}:${String(value.getMinutes()).padStart(2, "0")}`
              : "12:00"
          )
          setLocalError(null)
        }
      }}
    >
      <Popover.Trigger
        render={
          <Button
            id={id}
            type="button"
            variant="outline"
            aria-label={`${label}: ${selectedDateLabel}`}
            aria-invalid={invalid || Boolean(displayedError) || undefined}
            aria-describedby={describedBy}
            className="h-9 w-full min-w-0 justify-between gap-2 font-normal"
          />
        }
      >
        <span
          className={cn("min-w-0 truncate", !value && "text-muted-foreground")}
        >
          {selectedDateLabel}
        </span>
        <CalendarDaysIcon
          aria-hidden="true"
          className="size-4 shrink-0 text-muted-foreground"
        />
      </Popover.Trigger>
      <Popover.Portal>
        <Popover.Positioner
          side="bottom"
          align="start"
          sideOffset={4}
          className="z-[60] max-w-[calc(100vw-1rem)] outline-none"
        >
          <Popover.Popup
            dir="rtl"
            className="w-[min(22rem,calc(100vw-1rem))] rounded-lg border bg-popover p-3 text-popover-foreground shadow-md"
          >
            <div className="flex items-center justify-between gap-2">
              <Button
                type="button"
                size="icon-sm"
                variant="ghost"
                aria-label="ماه قبل"
                onClick={() => {
                  const previous = navigateJalaliMonth(visibleMonth, -1)
                  setVisibleMonth(previous)
                  setFocusedDay(previous)
                }}
              >
                <ChevronRightIcon aria-hidden="true" />
              </Button>
              <div className="text-sm font-medium" aria-live="polite">
                {parts.monthName} {faDigits(parts.year)}
              </div>
              <Button
                type="button"
                size="icon-sm"
                variant="ghost"
                aria-label="ماه بعد"
                onClick={() => {
                  const next = navigateJalaliMonth(visibleMonth, 1)
                  setVisibleMonth(next)
                  setFocusedDay(next)
                }}
              >
                <ChevronLeftIcon aria-hidden="true" />
              </Button>
            </div>
            <div
              id={daysId}
              role="grid"
              aria-label={`${parts.monthName} ${faDigits(parts.year)}`}
              className="mt-2 grid grid-cols-7 gap-1 text-center"
            >
              <div role="row" className="col-span-7 grid grid-cols-7 gap-1">
                {weekdayLabels().map((weekday, index) => (
                  <span
                    key={`${weekday}-${index}`}
                    role="columnheader"
                    className="py-1 text-xs text-muted-foreground"
                  >
                    {weekday}
                  </span>
                ))}
              </div>
              {Array.from({ length: 6 }, (_, week) => (
                <div
                  key={`week-${week}`}
                  role="row"
                  className="col-span-7 grid grid-cols-7 gap-1"
                >
                  {days.slice(week * 7, week * 7 + 7).map((day, dayOfWeek) => {
                    const index = week * 7 + dayOfWeek
                    const dayParts = formatJalaliDate(day)
                    const inMonth = monthKey(day) === monthKey(visibleMonth)
                    const selected = sameDay(draftDate, day)
                    return (
                      <button
                        key={`${day.getFullYear()}-${day.getMonth()}-${day.getDate()}`}
                        ref={(node) => {
                          dayRefs.current[index] = node
                        }}
                        type="button"
                        role="gridcell"
                        aria-selected={selected}
                        aria-label={new Intl.DateTimeFormat(
                          "fa-IR-u-ca-persian",
                          {
                            dateStyle: "full",
                          }
                        ).format(day)}
                        tabIndex={index === focusedIndex ? 0 : -1}
                        onFocus={() => setFocusedDay(localDateAtNoon(day))}
                        onKeyDown={(event) => {
                          const delta =
                            event.key === "ArrowLeft"
                              ? 1
                              : event.key === "ArrowRight"
                                ? -1
                                : event.key === "ArrowDown"
                                  ? 7
                                  : event.key === "ArrowUp"
                                    ? -7
                                    : 0
                          if (!delta) return
                          const targetIndex = index + delta
                          if (targetIndex < 0 || targetIndex >= days.length)
                            return
                          event.preventDefault()
                          setFocusedDay(localDateAtNoon(days[targetIndex]))
                          dayRefs.current[targetIndex]?.focus()
                        }}
                        onClick={() => chooseDay(day)}
                        className={cn(
                          "size-9 justify-self-center rounded-md text-sm outline-none hover:bg-accent focus-visible:ring-3 focus-visible:ring-ring/50",
                          !inMonth && "text-muted-foreground/50",
                          selected &&
                            "bg-primary text-primary-foreground hover:bg-primary"
                        )}
                      >
                        {dayParts.dayLabel}
                      </button>
                    )
                  })}
                </div>
              ))}
            </div>
            <div className="mt-3 flex items-center gap-3 border-t pt-3">
              <span className="shrink-0 text-sm font-medium">ساعت</span>
              <TimePicker
                value={timeText}
                label={label}
                invalid={Boolean(displayedError)}
                onChange={changeTime}
              />
            </div>
            <p className="mt-2 text-xs text-muted-foreground">
              منطقهٔ زمانی: {browserTimeZone()}
            </p>
            {displayedError && (
              <p role="alert" className="mt-2 text-xs text-destructive">
                {displayedError}
              </p>
            )}
            <div className="mt-2 flex justify-between gap-2">
              {clearable ? (
                <Button
                  type="button"
                  variant="ghost"
                  size="sm"
                  onClick={() => {
                    onChange(null)
                    setDraftDate(null)
                    setTimeText("")
                    setLocalError(null)
                    setOpen(false)
                  }}
                >
                  پاک کردن
                </Button>
              ) : (
                <span />
              )}
              <Button type="button" size="sm" onClick={confirm}>
                تأیید
              </Button>
            </div>
          </Popover.Popup>
        </Popover.Positioner>
      </Popover.Portal>
    </Popover.Root>
  )
}
