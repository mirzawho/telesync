import * as React from "react"

import { ApiError, errorMessage, isConnectionFailureMessage } from "@/lib/api"
import {
  listAccountChannels,
  listMyAccounts,
  type AccountTelegramChannel,
} from "@/lib/account-api"
import {
  cancelChannelHistoryCopy,
  createChannelHistoryCopy,
  getChannelHistoryCopy,
  pauseChannelHistoryCopy,
  resumeChannelHistoryCopy,
  type ChannelCopyOperation,
  type ChannelCopyRange,
  type ChannelCopyRequest,
} from "@/lib/channel-copy-api"
import type { TelegramAccount } from "@/lib/types"
import { TelegramAccountSelector } from "@/components/accounts/telegram-account-selector"
import { Button } from "@workspace/ui/components/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@workspace/ui/components/dialog"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@workspace/ui/components/select"

const TERMINAL = new Set([
  "completed",
  "partial_failure",
  "failed",
  "unknown",
  "canceled",
])
const CHANNEL_ID = /^[1-9]\d*$/
const RFC3339_OFFSET =
  /^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d(?:\.\d+)?(?:Z|[+-]\d\d:\d\d)$/i

function terminal(status: string): boolean {
  return TERMINAL.has(status)
}

function newIntentKey(): string {
  return typeof crypto !== "undefined" && "randomUUID" in crypto
    ? crypto.randomUUID()
    : `${Date.now()}-${Math.random().toString(36).slice(2)}`
}

function wait(signal: AbortSignal, ms: number): Promise<void> {
  return new Promise((resolve, reject) => {
    if (signal.aborted) {
      reject(new Error("aborted"))
      return
    }
    const timer = window.setTimeout(() => {
      signal.removeEventListener("abort", abort)
      resolve()
    }, ms)
    const abort = () => {
      window.clearTimeout(timer)
      reject(new Error("aborted"))
    }
    signal.addEventListener("abort", abort, { once: true })
  })
}

function copyStatus(status: string): string {
  const labels: Record<string, string> = {
    queued: "در صف",
    running: "در حال کپی",
    retrying: "در انتظار تلاش دوباره",
    paused: "متوقف‌شده",
    completed: "کامل شد",
    partial_failure: "با خطاهای جزئی کامل شد",
    failed: "ناموفق",
    unknown: "نتیجهٔ نامشخص",
    canceled: "لغوشده",
  }
  return labels[status] ?? status
}

function isOffsetDate(value: string): boolean {
  return RFC3339_OFFSET.test(value) && !Number.isNaN(Date.parse(value))
}

function errorText(error: unknown, fallback: string): string {
  return error instanceof ApiError
    ? error.message
    : errorMessage(error, fallback)
}

export function ChannelCopyDialog({
  open,
  onOpenChange,
  token,
  sourceAccountID,
  sourceChannelID,
  sourceTitle,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  token: string | null
  sourceAccountID: string
  sourceChannelID: string
  sourceTitle: string
}) {
  const destinationChannelLabelId = React.useId()
  const [accounts, setAccounts] = React.useState<TelegramAccount[]>([])
  const [channels, setChannels] = React.useState<AccountTelegramChannel[]>([])
  const [destinationAccountID, setDestinationAccountID] = React.useState("")
  const [destinationChannelID, setDestinationChannelID] = React.useState("")
  const [rangeKind, setRangeKind] = React.useState<"message_ids" | "dates">(
    "message_ids"
  )
  const [startID, setStartID] = React.useState("")
  const [endID, setEndID] = React.useState("")
  const [startAt, setStartAt] = React.useState("")
  const [endAt, setEndAt] = React.useState("")
  const [operation, setOperation] = React.useState<ChannelCopyOperation | null>(
    null
  )
  const [pending, setPending] = React.useState(false)
  const [loadingAccounts, setLoadingAccounts] = React.useState(false)
  const [loadingChannels, setLoadingChannels] = React.useState(false)
  const [error, setError] = React.useState<string | null>(null)
  const [pollError, setPollError] = React.useState<string | null>(null)
  const [refreshVersion, setRefreshVersion] = React.useState(0)
  const requestIntent = React.useRef<{
    fingerprint: string
    key: string
  } | null>(null)

  React.useEffect(() => {
    if (!open || !token) return
    const controller = new AbortController()
    setLoadingAccounts(true)
    setError(null)
    void listMyAccounts(token, controller.signal)
      .then(({ accounts: values }) => {
        if (controller.signal.aborted) return
        const connected = values.filter(
          (account) => account.status === "connected"
        )
        setAccounts(connected)
        setDestinationAccountID((current) =>
          connected.some((account) => account.id === current)
            ? current
            : (connected[0]?.id ?? "")
        )
      })
      .catch((caught: unknown) => {
        if (!controller.signal.aborted)
          setError(errorText(caught, "فهرست حساب‌ها بارگذاری نشد."))
      })
      .finally(() => {
        if (!controller.signal.aborted) setLoadingAccounts(false)
      })
    return () => controller.abort()
  }, [open, token])

  React.useEffect(() => {
    if (!open || !token || !destinationAccountID) {
      setChannels([])
      setDestinationChannelID("")
      return
    }
    const controller = new AbortController()
    setLoadingChannels(true)
    setChannels([])
    setDestinationChannelID("")
    void listAccountChannels(token, destinationAccountID, controller.signal)
      .then((values) => {
        if (controller.signal.aborted) return
        setChannels(values)
        setDestinationChannelID(values[0] ? String(values[0].id) : "")
      })
      .catch((caught: unknown) => {
        if (!controller.signal.aborted)
          setError(errorText(caught, "کانال‌های مقصد بارگذاری نشدند."))
      })
      .finally(() => {
        if (!controller.signal.aborted) setLoadingChannels(false)
      })
    return () => controller.abort()
  }, [open, token, destinationAccountID])

  React.useEffect(() => {
    if (!open || !token || !operation || terminal(operation.status)) return
    const controller = new AbortController()
    let active = true
    const poll = async () => {
      try {
        let delay = 2_000
        while (active) {
          await wait(controller.signal, delay)
          const latest = await getChannelHistoryCopy(
            sourceAccountID,
            sourceChannelID,
            operation.operation_id,
            { token, signal: controller.signal }
          )
          if (!active) return
          setOperation(latest)
          setPollError(null)
          if (terminal(latest.status)) return
          delay = Math.min(10_000, Math.round(delay * 1.25))
        }
      } catch (caught) {
        if (active && !controller.signal.aborted) {
          setPollError(
            errorText(
              caught,
              "وضعیت عملیات خوانده نشد؛ ارسال دوباره انجام نمی‌شود."
            )
          )
        }
      }
    }
    void poll()
    return () => {
      active = false
      controller.abort()
    }
  }, [
    open,
    token,
    sourceAccountID,
    sourceChannelID,
    operation?.operation_id,
    operation?.status,
    refreshVersion,
  ])

  const buildRequest = (): ChannelCopyRequest => {
    const channelID = destinationChannelID.trim()
    if (!destinationAccountID || !CHANNEL_ID.test(channelID)) {
      throw new Error("حساب و کانال مقصد را انتخاب کنید.")
    }
    let range: ChannelCopyRange
    if (rangeKind === "message_ids") {
      if (
        !/^[1-9]\d*$/.test(startID) ||
        !Number.isSafeInteger(Number(startID))
      ) {
        throw new Error("شناسهٔ پیام آغاز باید یک عدد مثبت معتبر باشد.")
      }
      if (
        endID &&
        (!/^[1-9]\d*$/.test(endID) ||
          !Number.isSafeInteger(Number(endID)) ||
          Number(endID) < Number(startID))
      ) {
        throw new Error(
          "شناسهٔ پایان باید از شناسهٔ آغاز بزرگ‌تر یا مساوی باشد."
        )
      }
      range = {
        kind: "message_ids",
        start_id: Number(startID),
        ...(endID ? { end_id: Number(endID) } : {}),
      }
    } else {
      if (!isOffsetDate(startAt) || (endAt && !isOffsetDate(endAt))) {
        throw new Error(
          "تاریخ‌ها باید RFC3339 و همراه منطقهٔ زمانی باشند؛ مانند 2026-01-01T12:00:00+03:30."
        )
      }
      if (endAt && Date.parse(endAt) < Date.parse(startAt)) {
        throw new Error("تاریخ پایان باید بعد از تاریخ آغاز باشد.")
      }
      range = {
        kind: "dates",
        start_at: startAt,
        ...(endAt ? { end_at: endAt } : {}),
      }
    }
    return {
      destination: { account_id: destinationAccountID, channel_id: channelID },
      range,
    }
  }

  const submit = async (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    if (!token || pending) return
    setError(null)
    setPollError(null)
    let request: ChannelCopyRequest
    try {
      request = buildRequest()
    } catch (caught) {
      setError(errorText(caught, "محدودهٔ کپی معتبر نیست."))
      return
    }
    const fingerprint = JSON.stringify(request)
    const intent =
      requestIntent.current?.fingerprint === fingerprint
        ? requestIntent.current
        : { fingerprint, key: newIntentKey() }
    requestIntent.current = intent
    setPending(true)
    try {
      const accepted = await createChannelHistoryCopy(
        sourceAccountID,
        sourceChannelID,
        request,
        intent.key,
        { token }
      )
      requestIntent.current = null
      setOperation({
        operation_id: accepted.operation_id,
        status: accepted.status,
        range: request.range,
        snapshot_max_message_id: accepted.snapshot_max_message_id,
        total_items: 0,
        completed_items: 0,
        failed_items: 0,
        unknown_items: 0,
        items: [],
      })
    } catch (caught) {
      setError(
        errorText(
          caught,
          "پذیرش عملیات تأیید نشد. با همان درخواست می‌توانید وضعیت را بازیابی کنید."
        )
      )
    } finally {
      setPending(false)
    }
  }

  const control = async (action: "pause" | "resume" | "cancel") => {
    if (!token || !operation || pending) return
    setPending(true)
    setPollError(null)
    try {
      const options = { token }
      const next =
        action === "pause"
          ? await pauseChannelHistoryCopy(
              sourceAccountID,
              sourceChannelID,
              operation.operation_id,
              options
            )
          : action === "resume"
            ? await resumeChannelHistoryCopy(
                sourceAccountID,
                sourceChannelID,
                operation.operation_id,
                options
              )
            : await cancelChannelHistoryCopy(
                sourceAccountID,
                sourceChannelID,
                operation.operation_id,
                options
              )
      setOperation(next)
    } catch (caught) {
      setError(errorText(caught, "تغییر وضعیت عملیات انجام نشد."))
    } finally {
      setPending(false)
    }
  }

  const refresh = async () => {
    if (!token || !operation) return
    setPollError(null)
    try {
      setOperation(
        await getChannelHistoryCopy(
          sourceAccountID,
          sourceChannelID,
          operation.operation_id,
          { token }
        )
      )
      setRefreshVersion((version) => version + 1)
    } catch (caught) {
      setPollError(
        errorText(
          caught,
          "وضعیت عملیات خوانده نشد؛ ارسال دوباره انجام نمی‌شود."
        )
      )
    }
  }

  const reset = () => {
    setOperation(null)
    setError(null)
    setPollError(null)
    setStartID("")
    setEndID("")
    setStartAt("")
    setEndAt("")
    requestIntent.current = null
  }

  const canSubmit = Boolean(
    token &&
    sourceAccountID &&
    CHANNEL_ID.test(sourceChannelID) &&
    destinationAccountID &&
    destinationChannelID &&
    !loadingAccounts &&
    !loadingChannels
  )
  const canPause =
    operation && ["queued", "running", "retrying"].includes(operation.status)
  const canResume = operation?.status === "paused"
  const canCancel = operation && !terminal(operation.status)

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent
        dir="rtl"
        className="flex max-h-[90dvh] w-[calc(100%-1rem)] max-w-[560px] flex-col overflow-hidden rounded-2xl p-0 sm:w-[calc(100%-2rem)]"
      >
        <DialogHeader className="shrink-0 px-5 pt-5 pb-0 text-right sm:px-6 sm:pt-6">
          <DialogTitle>کپی تاریخچهٔ کانال</DialogTitle>
          <DialogDescription>
            پیام‌های «{sourceTitle}» از حساب مبدأ {sourceAccountID} به یک حساب و
            کانال مستقل کپی می‌شوند.
          </DialogDescription>
        </DialogHeader>
        <div className="min-h-0 space-y-4 overflow-y-auto px-5 py-4 sm:px-6">
          {operation ? (
            <section
              aria-label="وضعیت عملیات کپی"
              data-slot="channel-copy-operation"
              className="space-y-4"
            >
              <div className="flex flex-wrap items-center justify-between gap-2">
                <h3 className="font-semibold">
                  {copyStatus(operation.status)}
                </h3>
                <span className="text-xs text-muted-foreground" dir="ltr">
                  {operation.operation_id}
                </span>
              </div>
              <p
                role={operation.status === "unknown" ? "alert" : "status"}
                className="text-sm"
              >
                پیام‌های شناسایی‌شده: {operation.total_items} · کپی‌شده:{" "}
                {operation.completed_items} · ناموفق: {operation.failed_items} ·
                نامشخص: {operation.unknown_items}
              </p>
              <p className="text-xs text-muted-foreground">
                بیشترین شناسهٔ پیام هنگام پذیرش:{" "}
                <bdi dir="ltr">{operation.snapshot_max_message_id}</bdi>
              </p>
              {operation.status === "unknown" && (
                <p
                  role="alert"
                  className="rounded-md border border-amber-500/40 bg-amber-500/10 p-3 text-sm"
                >
                  نتیجهٔ ارسال نامشخص است. برای جلوگیری از پیام تکراری، این پیام
                  خودکار دوباره ارسال نمی‌شود.
                </p>
              )}
              {pollError && !isConnectionFailureMessage(pollError) && (
                <div
                  role="alert"
                  className="space-y-2 text-sm text-destructive"
                >
                  <p>{pollError}</p>
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    onClick={() => void refresh()}
                  >
                    خواندن دوبارهٔ وضعیت
                  </Button>
                </div>
              )}
              {operation.items && operation.items.length > 0 && (
                <ul className="max-h-48 space-y-1 overflow-y-auto rounded-md border p-3 text-xs">
                  {operation.items.slice(0, 100).map((item) => (
                    <li
                      key={item.source_message_id}
                      className="flex justify-between gap-3"
                    >
                      <span>
                        پیام مبدأ <bdi dir="ltr">{item.source_message_id}</bdi>
                      </span>
                      <span>
                        {item.destination_message_id
                          ? `پیام مقصد ${item.destination_message_id}`
                          : copyStatus(item.status)}
                      </span>
                    </li>
                  ))}
                  {operation.items.length > 100 && (
                    <li className="text-muted-foreground">
                      ۱۰۰ مورد نخست نمایش داده می‌شود.
                    </li>
                  )}
                </ul>
              )}
              <div className="flex flex-wrap gap-2">
                {canPause && (
                  <Button
                    type="button"
                    variant="outline"
                    disabled={pending}
                    onClick={() => void control("pause")}
                  >
                    مکث
                  </Button>
                )}
                {canResume && (
                  <Button
                    type="button"
                    disabled={pending}
                    onClick={() => void control("resume")}
                  >
                    ادامه
                  </Button>
                )}
                {canCancel && (
                  <Button
                    type="button"
                    variant="destructive"
                    disabled={pending}
                    onClick={() => void control("cancel")}
                  >
                    لغو
                  </Button>
                )}
                {terminal(operation.status) && (
                  <Button type="button" variant="outline" onClick={reset}>
                    کپی بازهٔ دیگری
                  </Button>
                )}
              </div>
            </section>
          ) : (
            <form
              className="space-y-4"
              onSubmit={(event) => void submit(event)}
            >
              <div className="space-y-1.5 text-sm">
                <span className="font-medium">حساب مقصد</span>
                <TelegramAccountSelector
                  mode="single"
                  accounts={accounts}
                  value={destinationAccountID || undefined}
                  onChange={(accountID) =>
                    setDestinationAccountID(accountID ?? "")
                  }
                  loading={loadingAccounts}
                  error={
                    accounts.length === 0 && !loadingAccounts
                      ? (error ?? undefined)
                      : undefined
                  }
                  disabled={loadingAccounts || accounts.length === 0}
                  placeholder="انتخاب حساب"
                  aria-label="حساب مقصد"
                />
              </div>
              <div className="space-y-1.5 text-sm">
                <span id={destinationChannelLabelId} className="font-medium">
                  کانال مقصد با مجوز ارسال
                </span>
                <Select
                  value={destinationChannelID || undefined}
                  onValueChange={(value) => {
                    if (typeof value === "string")
                      setDestinationChannelID(value)
                  }}
                  disabled={loadingChannels || channels.length === 0}
                >
                  <SelectTrigger
                    aria-label="کانال مقصد"
                    aria-labelledby={destinationChannelLabelId}
                    className="w-full"
                    dir="rtl"
                  >
                    <SelectValue
                      placeholder={
                        loadingChannels
                          ? "در حال بارگذاری کانال‌ها…"
                          : "انتخاب کانال"
                      }
                    />
                  </SelectTrigger>
                  <SelectContent dir="rtl">
                    {channels.map((channel) => (
                      <SelectItem key={channel.id} value={String(channel.id)}>
                        {channel.title} ({channel.id})
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
              <fieldset className="space-y-2">
                <legend className="text-sm font-medium">نوع محدوده</legend>
                <div className="flex flex-wrap gap-4 text-sm">
                  <label className="flex items-center gap-2">
                    <input
                      type="radio"
                      name="copy-range-kind"
                      value="message_ids"
                      checked={rangeKind === "message_ids"}
                      onChange={() => setRangeKind("message_ids")}
                    />
                    شناسهٔ پیام
                  </label>
                  <label className="flex items-center gap-2">
                    <input
                      type="radio"
                      name="copy-range-kind"
                      value="dates"
                      checked={rangeKind === "dates"}
                      onChange={() => setRangeKind("dates")}
                    />
                    تاریخ و ساعت
                  </label>
                </div>
              </fieldset>
              {rangeKind === "message_ids" ? (
                <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                  <label className="space-y-1.5 text-sm">
                    <span>شناسهٔ آغاز (شامل می‌شود)</span>
                    <input
                      inputMode="numeric"
                      className="h-10 w-full rounded-md border bg-background px-3"
                      value={startID}
                      onChange={(event) => setStartID(event.target.value)}
                      required
                    />
                  </label>
                  <label className="space-y-1.5 text-sm">
                    <span>شناسهٔ پایان (اختیاری و شامل می‌شود)</span>
                    <input
                      inputMode="numeric"
                      className="h-10 w-full rounded-md border bg-background px-3"
                      value={endID}
                      onChange={(event) => setEndID(event.target.value)}
                    />
                  </label>
                </div>
              ) : (
                <div className="space-y-3">
                  <label className="block space-y-1.5 text-sm">
                    <span>زمان آغاز (RFC3339 همراه منطقهٔ زمانی)</span>
                    <input
                      type="text"
                      dir="ltr"
                      placeholder="2026-01-01T12:00:00+03:30"
                      className="h-10 w-full rounded-md border bg-background px-3"
                      value={startAt}
                      onChange={(event) => setStartAt(event.target.value)}
                      required
                    />
                  </label>
                  <label className="block space-y-1.5 text-sm">
                    <span>زمان پایان (اختیاری و شامل می‌شود)</span>
                    <input
                      type="text"
                      dir="ltr"
                      placeholder="2026-01-02T12:00:00Z"
                      className="h-10 w-full rounded-md border bg-background px-3"
                      value={endAt}
                      onChange={(event) => setEndAt(event.target.value)}
                    />
                  </label>
                </div>
              )}
              <p className="text-xs text-muted-foreground">
                اگر پایان محدوده را وارد نکنید، بیشترین شناسهٔ پیام هنگام پذیرش
                عملیات حدّ بالای کپی خواهد بود.
              </p>
              {error && !isConnectionFailureMessage(error) && (
                <p role="alert" className="text-sm text-destructive">
                  {error}
                </p>
              )}
              {accounts.length === 0 && !loadingAccounts && !error && (
                <p role="status" className="text-sm text-muted-foreground">
                  حساب متصل و آماده‌ای برای انتخاب مقصد وجود ندارد.
                </p>
              )}
              <div className="flex flex-row-reverse gap-2">
                <Button type="submit" disabled={!canSubmit || pending}>
                  {pending ? "در حال ثبت…" : "شروع کپی"}
                </Button>
                <Button
                  type="button"
                  variant="outline"
                  disabled={pending}
                  onClick={() => onOpenChange(false)}
                >
                  بستن
                </Button>
              </div>
            </form>
          )}
          {error && operation && !isConnectionFailureMessage(error) && (
            <p role="alert" className="text-sm text-destructive">
              {error}
            </p>
          )}
        </div>
      </DialogContent>
    </Dialog>
  )
}
