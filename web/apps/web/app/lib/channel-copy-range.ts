import type { ChannelCopyRange } from "@/lib/channel-copy-api"
import { serializeDateTime } from "@/lib/channel-copy-date"

export type ChannelCopyRangeKind = "message_ids" | "dates"

export type ChannelCopyRangeField = "startID" | "endID" | "startAt" | "endAt"

export type ChannelCopyRangeResult =
  | { range: ChannelCopyRange; error: null }
  | { range: null; error: { field: ChannelCopyRangeField; message: string } }

export function normalizeCopyDigits(value: string): string {
  return value.replace(/[۰-۹٠-٩]/g, (digit) => {
    const code = digit.charCodeAt(0)
    return String(
      code >= 0x06f0 && code <= 0x06f9 ? code - 0x06f0 : code - 0x0660
    )
  })
}

function validMessageID(value: string): boolean {
  return /^[1-9]\d*$/.test(value) && Number.isSafeInteger(Number(value))
}

function invalid(
  field: ChannelCopyRangeField,
  message: string
): ChannelCopyRangeResult {
  return { range: null, error: { field, message } }
}

export function buildChannelCopyRange({
  kind,
  startID,
  endID,
  startAt,
  endAt,
}: {
  kind: ChannelCopyRangeKind
  startID: string
  endID: string
  startAt: Date | null
  endAt: Date | null
}): ChannelCopyRangeResult {
  if (kind === "message_ids") {
    if (!validMessageID(startID)) {
      return invalid("startID", "شناسهٔ پیام آغاز باید یک عدد صحیح مثبت باشد.")
    }
    if (endID && !validMessageID(endID)) {
      return invalid("endID", "شناسهٔ پایان باید یک عدد صحیح مثبت باشد.")
    }
    if (endID && Number(endID) < Number(startID)) {
      return invalid(
        "endID",
        "شناسهٔ پایان باید بزرگ‌تر یا برابر با شناسهٔ آغاز باشد."
      )
    }
    return {
      range: {
        kind: "message_ids",
        start_id: Number(startID),
        ...(endID ? { end_id: Number(endID) } : {}),
      },
      error: null,
    }
  }

  if (!startAt || Number.isNaN(startAt.getTime())) {
    return invalid("startAt", "تاریخ و ساعت آغاز را انتخاب کنید.")
  }
  if (endAt && Number.isNaN(endAt.getTime())) {
    return invalid("endAt", "تاریخ و ساعت پایان معتبر نیست.")
  }
  if (endAt && endAt.getTime() < startAt.getTime()) {
    return invalid(
      "endAt",
      "تاریخ و ساعت پایان باید برابر یا بعد از زمان آغاز باشد."
    )
  }
  return {
    range: {
      kind: "dates",
      start_at: serializeDateTime(startAt),
      ...(endAt ? { end_at: serializeDateTime(endAt) } : {}),
    },
    error: null,
  }
}
