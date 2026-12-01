import * as React from "react"

import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@workspace/ui/components/select"

const PERSIAN_DIGITS = "۰۱۲۳۴۵۶۷۸۹"

function faDigits(value: string): string {
  return value.replace(/[0-9]/g, (digit) => PERSIAN_DIGITS[Number(digit)])
}

function options(count: number): string[] {
  return Array.from({ length: count }, (_, value) =>
    String(value).padStart(2, "0")
  )
}

export function TimePicker({
  value,
  onChange,
  label,
  invalid = false,
  disabled = false,
}: {
  value: string
  onChange: (value: string) => void
  label: string
  invalid?: boolean
  disabled?: boolean
}) {
  const [hour = "", minute = ""] = value.split(":")

  const changePart = (part: "hour" | "minute", next: string | null) => {
    if (!next) return
    onChange(part === "hour" ? `${next}:${minute}` : `${hour}:${next}`)
  }

  return (
    <div className="flex min-w-0 flex-1 items-center gap-1" dir="ltr">
      <Select
        value={hour}
        disabled={disabled}
        onValueChange={(next) =>
          typeof next === "string" && changePart("hour", next)
        }
      >
        <SelectTrigger
          aria-label={`${label}، ساعت`}
          aria-invalid={invalid || undefined}
          disabled={disabled}
          className="min-w-0 flex-1 px-2"
        >
          <SelectValue>{hour ? faDigits(hour) : "––"}</SelectValue>
        </SelectTrigger>
        <SelectContent dir="rtl">
          {options(24).map((option) => (
            <SelectItem value={option} key={option}>
              {faDigits(option)}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
      <span aria-hidden="true" className="text-sm font-medium">
        :
      </span>
      <Select
        value={minute}
        disabled={disabled}
        onValueChange={(next) =>
          typeof next === "string" && changePart("minute", next)
        }
      >
        <SelectTrigger
          aria-label={`${label}، دقیقه`}
          aria-invalid={invalid || undefined}
          disabled={disabled}
          className="min-w-0 flex-1 px-2"
        >
          <SelectValue>{minute ? faDigits(minute) : "––"}</SelectValue>
        </SelectTrigger>
        <SelectContent dir="rtl">
          {options(60).map((option) => (
            <SelectItem value={option} key={option}>
              {faDigits(option)}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
    </div>
  )
}
