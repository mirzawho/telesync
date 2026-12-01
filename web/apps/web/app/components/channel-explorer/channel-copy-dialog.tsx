import * as React from "react"

import { ApiError, errorMessage, isConnectionFailureMessage } from "@/lib/api"
import {
  listAccountChannels,
  listMyAccounts,
  type AccountTelegramChannel,
} from "@/lib/account-api"
import {
  createChannelHistoryCopy,
  type ChannelCopyRequest,
} from "@/lib/channel-copy-api"
import type { TelegramAccount } from "@/lib/types"
import { TelegramAccountSelector } from "@/components/accounts/telegram-account-selector"
import { DateTimePicker } from "@/components/date-time-picker"
import {
  buildChannelCopyRange,
  normalizeCopyDigits,
} from "@/lib/channel-copy-range"
import { Button } from "@workspace/ui/components/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@workspace/ui/components/dialog"
import {
  Field,
  FieldDescription,
  FieldError,
  FieldLabel,
} from "@workspace/ui/components/field"
import { Input } from "@workspace/ui/components/input"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@workspace/ui/components/select"
import {
  Tabs,
  TabsContent,
  TabsList,
  TabsTrigger,
} from "@workspace/ui/components/tabs"
import { useToast } from "@workspace/ui/components/toast"

const CHANNEL_ID = /^[1-9]\d*$/

function newIntentKey(): string {
  return typeof crypto !== "undefined" && "randomUUID" in crypto
    ? crypto.randomUUID()
    : `${Date.now()}-${Math.random().toString(36).slice(2)}`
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
  const { toast } = useToast()
  const destinationChannelLabelId = React.useId()
  const startIDFieldId = React.useId()
  const endIDFieldId = React.useId()
  const startAtFieldId = React.useId()
  const endAtFieldId = React.useId()
  const destinationAccountFieldId = React.useId()
  const destinationChannelFieldId = React.useId()
  const rangeKindLabelId = React.useId()
  const startIDDescriptionId = React.useId()
  const startIDErrorId = React.useId()
  const endIDDescriptionId = React.useId()
  const endIDErrorId = React.useId()
  const startAtDescriptionId = React.useId()
  const startAtErrorId = React.useId()
  const endAtDescriptionId = React.useId()
  const endAtErrorId = React.useId()
  const [accounts, setAccounts] = React.useState<TelegramAccount[]>([])
  const [channels, setChannels] = React.useState<AccountTelegramChannel[]>([])
  const [destinationAccountID, setDestinationAccountID] = React.useState("")
  const [destinationChannelID, setDestinationChannelID] = React.useState("")
  const [rangeKind, setRangeKind] = React.useState<"message_ids" | "dates">(
    "message_ids"
  )
  const [startID, setStartID] = React.useState("")
  const [endID, setEndID] = React.useState("")
  const [startAt, setStartAt] = React.useState<Date | null>(null)
  const [endAt, setEndAt] = React.useState<Date | null>(null)
  const [rangeErrors, setRangeErrors] = React.useState<
    Partial<Record<"startID" | "endID" | "startAt" | "endAt", string>>
  >({})
  const [pending, setPending] = React.useState(false)
  const [loadingAccounts, setLoadingAccounts] = React.useState(false)
  const [loadingChannels, setLoadingChannels] = React.useState(false)
  const [error, setError] = React.useState<string | null>(null)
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

  const buildRequest = (): ChannelCopyRequest | null => {
    const channelID = destinationChannelID.trim()
    if (!destinationAccountID || !CHANNEL_ID.test(channelID)) {
      setError("حساب و کانال مقصد را انتخاب کنید.")
      return null
    }
    setError(null)
    const result = buildChannelCopyRange({
      kind: rangeKind,
      startID,
      endID,
      startAt,
      endAt,
    })
    if (!result.range) {
      setRangeErrors({
        [result.error.field]: result.error.message,
      })
      return null
    }
    setRangeErrors({})
    return {
      destination: { account_id: destinationAccountID, channel_id: channelID },
      range: result.range,
    }
  }

  const resetForm = () => {
    setAccounts([])
    setChannels([])
    setDestinationAccountID("")
    setDestinationChannelID("")
    setRangeKind("message_ids")
    setStartID("")
    setEndID("")
    setStartAt(null)
    setEndAt(null)
    setRangeErrors({})
    setError(null)
    setLoadingAccounts(false)
    setLoadingChannels(false)
    requestIntent.current = null
  }

  const handleOpenChange = (nextOpen: boolean) => {
    if (!nextOpen && pending) return
    if (!nextOpen) resetForm()
    onOpenChange(nextOpen)
  }

  const submit = async (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    if (!token || pending) return
    setError(null)
    const request = buildRequest()
    if (!request) return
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
      if (!accepted.operation_id)
        throw new Error("پاسخ پذیرش عملیات معتبر نیست.")
      requestIntent.current = null
      toast({
        variant: "success",
        title: "عملیات کپی ثبت شد",
        description: "پیام‌ها در پس‌زمینه کپی می‌شوند.",
      })
      resetForm()
      onOpenChange(false)
    } catch (caught) {
      setError(
        errorText(
          caught,
          "ثبت عملیات تأیید نشد؛ می‌توانید با همان درخواست دوباره تلاش کنید."
        )
      )
    } finally {
      setPending(false)
    }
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

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      <DialogContent
        dir="rtl"
        className="flex max-h-[90dvh] w-[calc(100%-1rem)] max-w-[560px] flex-col overflow-hidden rounded-2xl p-0 sm:w-[calc(100%-2rem)]"
      >
        <DialogHeader className="shrink-0 px-5 pt-5 pb-0 text-right sm:px-6 sm:pt-6">
          <DialogTitle>کپی تاریخچه کانال</DialogTitle>
          <DialogDescription>
            پیام‌های کانال «{sourceTitle}» را به کانال دیگری کپی کنید.
          </DialogDescription>
        </DialogHeader>
        <div className="min-h-0 flex-1 space-y-4 overflow-y-auto px-5 py-4 sm:px-6">
          <form
            id="channel-copy-form"
            className="space-y-4"
            onSubmit={(event) => void submit(event)}
          >
            <Field>
              <FieldLabel htmlFor={destinationAccountFieldId}>
                حساب مقصد
              </FieldLabel>
              <TelegramAccountSelector
                mode="single"
                accounts={accounts}
                value={destinationAccountID || undefined}
                onChange={(accountID) => {
                  setDestinationAccountID(accountID ?? "")
                  setDestinationChannelID("")
                  setChannels([])
                  setError(null)
                }}
                loading={loadingAccounts}
                error={
                  accounts.length === 0 && !loadingAccounts
                    ? (error ?? undefined)
                    : undefined
                }
                disabled={loadingAccounts || accounts.length === 0}
                placeholder="انتخاب حساب"
                id={destinationAccountFieldId}
                aria-label="حساب مقصد"
              />
            </Field>
            <Field>
              <FieldLabel
                id={destinationChannelLabelId}
                htmlFor={destinationChannelFieldId}
              >
                کانال مقصد
              </FieldLabel>
              <Select
                value={destinationChannelID || undefined}
                onValueChange={(value) => {
                  if (typeof value === "string") setDestinationChannelID(value)
                }}
                disabled={loadingChannels || channels.length === 0}
              >
                <SelectTrigger
                  id={destinationChannelFieldId}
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
                      {channel.title}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
              <FieldDescription>
                فقط کانال‌هایی که مجوز ارسال پیام دارند قابل انتخاب هستند.
              </FieldDescription>
            </Field>
            <div className="space-y-2">
              <span
                id={rangeKindLabelId}
                className="text-sm leading-none font-medium"
              >
                نوع محدوده
              </span>
              <Tabs
                value={rangeKind}
                onValueChange={(value) => {
                  if (value === "message_ids" || value === "dates")
                    setRangeKind(value)
                }}
                dir="rtl"
                aria-labelledby={rangeKindLabelId}
              >
                <TabsList className="w-full">
                  <TabsTrigger value="message_ids" className="min-w-0 flex-1">
                    شناسه پیام
                  </TabsTrigger>
                  <TabsTrigger value="dates" className="min-w-0 flex-1">
                    تاریخ و ساعت
                  </TabsTrigger>
                </TabsList>
                <TabsContent value="message_ids">
                  {rangeKind === "message_ids" && (
                    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                      <Field>
                        <FieldLabel htmlFor={startIDFieldId} required>
                          شناسه پیام آغاز
                        </FieldLabel>
                        <Input
                          id={startIDFieldId}
                          type="text"
                          inputMode="numeric"
                          dir="ltr"
                          placeholder="مثلاً ۱۰۰"
                          value={startID}
                          aria-invalid={
                            Boolean(rangeErrors.startID) || undefined
                          }
                          aria-describedby={`${startIDDescriptionId}${rangeErrors.startID ? ` ${startIDErrorId}` : ""}`}
                          onChange={(event) => {
                            setStartID(normalizeCopyDigits(event.target.value))
                            setRangeErrors((current) => ({
                              ...current,
                              startID: undefined,
                              endID: undefined,
                            }))
                          }}
                        />
                        <FieldDescription id={startIDDescriptionId}>
                          پیام دارای این شناسه نیز کپی می‌شود.
                        </FieldDescription>
                        {rangeErrors.startID && (
                          <FieldError id={startIDErrorId} role="alert">
                            {rangeErrors.startID}
                          </FieldError>
                        )}
                      </Field>
                      <Field>
                        <FieldLabel htmlFor={endIDFieldId}>
                          شناسه پیام پایان
                        </FieldLabel>
                        <Input
                          id={endIDFieldId}
                          type="text"
                          inputMode="numeric"
                          dir="ltr"
                          placeholder="مثلاً ۵۰۰"
                          value={endID}
                          aria-invalid={Boolean(rangeErrors.endID) || undefined}
                          aria-describedby={`${endIDDescriptionId}${rangeErrors.endID ? ` ${endIDErrorId}` : ""}`}
                          onChange={(event) => {
                            setEndID(normalizeCopyDigits(event.target.value))
                            setRangeErrors((current) => ({
                              ...current,
                              endID: undefined,
                            }))
                          }}
                        />
                        <FieldDescription id={endIDDescriptionId}>
                          اختیاری است؛ پیام دارای این شناسه نیز کپی می‌شود.
                        </FieldDescription>
                        {rangeErrors.endID && (
                          <FieldError id={endIDErrorId} role="alert">
                            {rangeErrors.endID}
                          </FieldError>
                        )}
                      </Field>
                    </div>
                  )}
                </TabsContent>
                <TabsContent value="dates">
                  {rangeKind === "dates" && (
                    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                      <Field>
                        <FieldLabel htmlFor={startAtFieldId} required>
                          تاریخ و ساعت آغاز
                        </FieldLabel>
                        <DateTimePicker
                          id={startAtFieldId}
                          label="تاریخ و ساعت آغاز"
                          value={startAt}
                          onChange={(value) => {
                            setStartAt(value)
                            setRangeErrors((current) => ({
                              ...current,
                              startAt: undefined,
                            }))
                          }}
                          invalid={Boolean(rangeErrors.startAt)}
                          describedBy={`${startAtDescriptionId}${rangeErrors.startAt ? ` ${startAtErrorId}` : ""}`}
                        />
                        <FieldDescription id={startAtDescriptionId}>
                          پیام‌های این زمان و بعد از آن کپی می‌شوند.
                        </FieldDescription>
                        {rangeErrors.startAt && (
                          <FieldError id={startAtErrorId} role="alert">
                            {rangeErrors.startAt}
                          </FieldError>
                        )}
                      </Field>
                      <Field>
                        <FieldLabel htmlFor={endAtFieldId}>
                          تاریخ و ساعت پایان
                        </FieldLabel>
                        <DateTimePicker
                          id={endAtFieldId}
                          label="تاریخ و ساعت پایان"
                          value={endAt}
                          onChange={(value) => {
                            setEndAt(value)
                            setRangeErrors((current) => ({
                              ...current,
                              endAt: undefined,
                            }))
                          }}
                          clearable
                          invalid={Boolean(rangeErrors.endAt)}
                          describedBy={`${endAtDescriptionId}${rangeErrors.endAt ? ` ${endAtErrorId}` : ""}`}
                        />
                        <FieldDescription id={endAtDescriptionId}>
                          اختیاری است؛ پیام‌های این زمان نیز کپی می‌شوند.
                        </FieldDescription>
                        {rangeErrors.endAt && (
                          <FieldError id={endAtErrorId} role="alert">
                            {rangeErrors.endAt}
                          </FieldError>
                        )}
                      </Field>
                    </div>
                  )}
                </TabsContent>
              </Tabs>
            </div>
            <p className="text-xs text-muted-foreground">
              اگر پایان را مشخص نکنید، محدوده تا آخرین پیام موجود هنگام پذیرش
              عملیات خواهد بود.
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
          </form>
        </div>
        <DialogFooter className="shrink-0 flex-row-reverse px-5 pb-5 sm:px-6 sm:pb-6">
          <Button
            type="submit"
            form="channel-copy-form"
            disabled={!canSubmit || pending}
          >
            {pending ? "در حال ثبت…" : "شروع کپی"}
          </Button>
          <Button
            type="button"
            variant="outline"
            disabled={pending}
            onClick={() => handleOpenChange(false)}
          >
            بستن
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
