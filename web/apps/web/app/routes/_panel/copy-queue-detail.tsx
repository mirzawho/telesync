import * as React from "react"
import {
  Link,
  redirect,
  useFetcher,
  useNavigate,
  useRevalidator,
  useSearchParams,
} from "react-router"
import { ArrowRightIcon, RefreshCwIcon } from "lucide-react"

import { Badge } from "@workspace/ui/components/badge"
import { Button } from "@workspace/ui/components/button"
import { DataPagination } from "@/components/data-pagination"
import { DataTable, type DataTableColumn } from "@/components/data-table"
import { ConfirmDialog } from "@/components/confirm-dialog"
import { ErrorState, EmptyState } from "@/components/states"
import { PageShell, pageMeta } from "@/lib/page"
import { ApiError } from "@/lib/api"
import { faDigits } from "@/components/persian-digits"
import { requireSession, LOGIN_REDIRECT_TO } from "@/lib/session"
import { requestURL, strip } from "@/path"
import {
  controlCopyJob,
  getCopyItemDiagnostics,
  getCopyJob,
  listCopyJobItems,
  type ChannelCopyItem,
  type ChannelCopyOperation,
} from "@/lib/channel-copy-api"
import type { Route } from "./+types/copy-queue-detail"

interface LoaderData {
  status: "ok" | "forbidden" | "error" | "not-found"
  operation: ChannelCopyOperation | null
  items: ChannelCopyItem[]
  page: number
  perPage: number
  total: number
  totalPages: number
  kind: "messages" | "errors"
  message?: string
}

function positiveInt(value: string | null, fallback: number) {
  const parsed = Number(value)
  return Number.isInteger(parsed) && parsed > 0 ? parsed : fallback
}

function statusLabel(status: string) {
  const labels: Record<string, string> = {
    queued: "در صف",
    running: "در حال اجرا",
    retrying: "در انتظار تلاش دوباره",
    paused: "متوقف",
    completed: "کامل‌شده",
    partial_failure: "کامل با خطا",
    failed: "ناموفق",
    unknown: "نتیجه نامشخص",
    canceled: "لغوشده",
    pending: "در انتظار",
    sending: "در حال ارسال",
    sent: "ارسال‌شده",
  }
  return labels[status] ?? status
}

export async function clientLoader({
  request,
  params,
}: Route.LoaderArgs): Promise<LoaderData | Response> {
  const { token } = await requireSession(request)
  const url = requestURL(request)
  const page = positiveInt(url.searchParams.get("page"), 1)
  const perPage = Math.min(
    100,
    positiveInt(url.searchParams.get("per_page"), 50)
  )
  const kind = url.searchParams.get("view") === "errors" ? "errors" : "messages"
  try {
    const operation = await getCopyJob(params.operationId ?? "", {
      token,
      signal: request.signal,
    })
    const { items, meta } = await listCopyJobItems(
      operation.operation_id,
      kind,
      { page, per_page: perPage },
      { token, signal: request.signal }
    )
    return {
      status: "ok",
      operation,
      items,
      page,
      perPage,
      total: meta.total ?? 0,
      totalPages: meta.total_pages ?? 0,
      kind,
    }
  } catch (error) {
    if (error instanceof ApiError && error.status === 401) {
      throw redirect(
        `${LOGIN_REDIRECT_TO}?expired=1&next=${encodeURIComponent(strip(`${url.pathname}${url.search}`))}`
      )
    }
    if (error instanceof ApiError && error.status === 404) {
      return {
        status: "not-found",
        operation: null,
        items: [],
        page,
        perPage,
        total: 0,
        totalPages: 0,
        kind,
      }
    }
    if (error instanceof ApiError && error.isForbidden) {
      return {
        status: "forbidden",
        operation: null,
        items: [],
        page,
        perPage,
        total: 0,
        totalPages: 0,
        kind,
        message: error.message,
      }
    }
    return {
      status: "error",
      operation: null,
      items: [],
      page,
      perPage,
      total: 0,
      totalPages: 0,
      kind,
      message:
        error instanceof Error
          ? error.message
          : "بارگذاری عملیات کپی ناموفق بود.",
    }
  }
}

export async function clientAction({ request, params }: Route.ActionArgs) {
  const { token } = await requireSession(request)
  const form = await request.formData()
  const action = String(form.get("intent") ?? "")
  if (action === "diagnostics") {
    const sourceMessageID = Number(form.get("source_message_id"))
    if (!Number.isInteger(sourceMessageID) || sourceMessageID <= 0)
      return { ok: false, message: "شناسهٔ پیام معتبر نیست." }
    try {
      const diagnostics = await getCopyItemDiagnostics(
        params.operationId ?? "",
        sourceMessageID,
        { token, signal: request.signal }
      )
      return { ok: true, intent: "diagnostics", sourceMessageID, diagnostics }
    } catch (error) {
      return {
        ok: false,
        message: error instanceof Error ? error.message : "خواندن سابقهٔ عیب‌یابی ناموفق بود.",
      }
    }
  }
  if (
    action !== "pause" &&
    action !== "resume" &&
    action !== "cancel" &&
    action !== "retry" &&
    action !== "archive"
  ) {
    return { ok: false, message: "درخواست نامعتبر است." }
  }
  try {
    await controlCopyJob(action, params.operationId ?? "", {
      token,
      signal: request.signal,
    })
    return { ok: true, intent: action }
  } catch (error) {
    if (error instanceof ApiError && error.status === 401) {
      const url = requestURL(request)
      throw redirect(
        `${LOGIN_REDIRECT_TO}?expired=1&next=${encodeURIComponent(strip(`${url.pathname}${url.search}`))}`
      )
    }
    return {
      ok: false,
      message:
        error instanceof Error
          ? error.message
          : "تغییر وضعیت عملیات ناموفق بود.",
    }
  }
}

export function meta() {
  return pageMeta("جزئیات صف کپی")
}

export default function CopyQueueDetailRoute({
  loaderData,
}: Route.ComponentProps) {
  const data = loaderData as LoaderData
  const [params, setParams] = useSearchParams()
  const fetcher = useFetcher<typeof clientAction>()
  const diagnosticsFetcher = useFetcher<typeof clientAction>()
  const revalidator = useRevalidator()
  const navigate = useNavigate()
  const [confirmAction, setConfirmAction] = React.useState<
    "cancel" | "archive" | null
  >(null)
  const busy = fetcher.state !== "idle" || revalidator.state !== "idle"
  const operation = data.operation

  React.useEffect(() => {
    if (fetcher.state !== "idle" || !fetcher.data?.ok) return
    setConfirmAction(null)
    if (fetcher.data.intent === "archive") void navigate("/copy-queues")
  }, [fetcher.state, fetcher.data, navigate])

  React.useEffect(() => {
    if (
      !operation ||
      !["queued", "running", "retrying"].includes(operation.status)
    )
      return
    const timer = window.setInterval(() => {
      if (
        document.visibilityState === "visible" &&
        revalidator.state === "idle"
      )
        revalidator.revalidate()
    }, 5000)
    return () => window.clearInterval(timer)
  }, [operation?.status, revalidator.revalidate, revalidator.state])

  const columns: DataTableColumn<ChannelCopyItem>[] = [
    {
      id: "source",
      header: "پیام مبدأ",
      cell: (item) => <span dir="ltr">{faDigits(item.source_message_id)}</span>,
    },
    {
      id: "date",
      header: "زمان پیام",
      cell: (item) =>
        item.source_date
          ? new Date(item.source_date).toLocaleString("fa-IR")
          : "—",
    },
    { id: "type", header: "نوع", cell: (item) => item.message_type || "—" },
    {
      id: "status",
      header: "وضعیت",
      cell: (item) => (
        <Badge
          variant={
            item.status === "failed" || item.status === "unknown"
              ? "destructive"
              : "secondary"
          }
        >
          {statusLabel(item.status)}
        </Badge>
      ),
    },
    {
      id: "attempts",
      header: "تلاش",
      cell: (item) => faDigits(item.attempt_count ?? 0),
    },
    {
      id: "destination",
      header: "پیام مقصد",
      cell: (item) =>
        item.destination_message_id ? (
          <span dir="ltr">{faDigits(item.destination_message_id)}</span>
        ) : (
          "—"
        ),
    },
    {
      id: "error",
      header: "خطا",
      cell: (item) => (
        <div className="max-w-80 text-destructive">
          <span title={item.error_message}>
            {item.error_message || item.error_code || "—"}
          </span>
          {item.status === "failed" || item.status === "unknown" ? (
            <details className="mt-2 text-admin-caption text-foreground">
              <summary className="cursor-pointer">جزئیات عیب‌یابی</summary>
              {item.diagnostics ? (
                <div className="mt-2 space-y-2 rounded-md border p-3">
                  <p>وضعیت تحویل: {statusLabel(item.diagnostics.delivery_outcome)}</p>
                  <p>مرحلهٔ آخر: {item.diagnostics.last_observed_stage || "نامشخص"}</p>
                  <p>مرحلهٔ خطا: {item.diagnostics.failed_stage || "ثبت نشده"}</p>
                  <p>
                    خطای فنی: {item.diagnostics.underlying_error_code || "نامشخص"}
                    {item.diagnostics.underlying_error_message
                      ? ` · ${item.diagnostics.underlying_error_message}`
                      : ""}
                  </p>
                  <p>
                    مدت: {item.diagnostics.duration_ms == null
                      ? "نامشخص"
                      : `${faDigits(item.diagnostics.duration_ms)} ms`}
                  </p>
                  <p dir="ltr" className="break-all">
                    Trace ID: {item.diagnostics.trace_id}
                  </p>
                  <div className="flex gap-2">
                    <Button
                      type="button"
                      size="sm"
                      variant="outline"
                      onClick={() => void navigator.clipboard.writeText(item.diagnostics!.trace_id)}
                    >
                      کپی Trace ID
                    </Button>
                    <Button
                      type="button"
                      size="sm"
                      variant="outline"
                      onClick={() => void navigator.clipboard.writeText(JSON.stringify(item.diagnostics, null, 2))}
                    >
                      کپی جزئیات
                    </Button>
                    <Button
                      type="button"
                      size="sm"
                      variant="outline"
                      disabled={diagnosticsFetcher.state !== "idle"}
                      onClick={() =>
                        diagnosticsFetcher.submit(
                          {
                            intent: "diagnostics",
                            source_message_id: String(item.source_message_id),
                          },
                          { method: "post" }
                        )
                      }
                    >
                      سابقهٔ تلاش‌ها
                    </Button>
                  </div>
                  {diagnosticsFetcher.data?.ok &&
                  diagnosticsFetcher.data.intent === "diagnostics" &&
                  diagnosticsFetcher.data.sourceMessageID === item.source_message_id ? (
                    diagnosticsFetcher.data.diagnostics.length > 1 ? (
                      <ol className="list-inside list-decimal space-y-1">
                        {diagnosticsFetcher.data.diagnostics.map((attempt) => (
                          <li key={`${attempt.trace_id}-${attempt.attempt}`} dir="ltr">
                            {attempt.attempt}: {attempt.delivery_outcome} · {attempt.failed_stage || "مرحلهٔ خطا نامشخص"} · {attempt.trace_id}
                          </li>
                        ))}
                      </ol>
                    ) : (
                      <p>سابقهٔ تلاش دیگری برای این پیام ثبت نشده است.</p>
                    )
                  ) : null}
                  <ol className="list-inside list-decimal space-y-1">
                    {item.diagnostics.stages.map((stage, index) => (
                      <li key={`${stage.name}-${index}`}>
                        {stage.name} · {stage.outcome}
                        {stage.duration_ms == null
                          ? " · زمان نامشخص"
                          : ` · ${faDigits(stage.duration_ms)} ms`}
                      </li>
                    ))}
                  </ol>
                  {item.diagnostics.delivery_outcome === "unknown" ? (
                    <p role="status" className="text-destructive">
                      نتیجهٔ مقصد نامشخص است؛ این پیام خودکار دوباره ارسال نمی‌شود.
                    </p>
                  ) : null}
                </div>
              ) : (
                <p className="mt-2">جزئیات عیب‌یابی برای این تلاش تاریخی در دسترس نیست.</p>
              )}
            </details>
          ) : null}
        </div>
      ),
    },
  ]

  if (
    data.status === "forbidden" ||
    data.status === "not-found" ||
    data.status === "error" ||
    !operation
  ) {
    return (
      <PageShell title="جزئیات صف کپی">
        {data.status === "forbidden" ? (
          <ErrorState
            title="دسترسی ندارید"
            message="این عملیات برای شما قابل مشاهده نیست."
          />
        ) : data.status === "not-found" ? (
          <ErrorState
            title="عملیات پیدا نشد"
            message="این عملیات وجود ندارد یا برای شما قابل دسترس نیست."
          />
        ) : (
          <ErrorState
            message={data.message ?? "بارگذاری عملیات کپی ناموفق بود."}
            onRetry={() => revalidator.revalidate()}
          />
        )}
        <Link
          className="inline-flex h-admin-control items-center gap-2 rounded-md border px-4 text-admin-body hover:bg-muted focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
          to="/copy-queues"
        >
          <ArrowRightIcon />
          بازگشت به صف‌ها
        </Link>
      </PageShell>
    )
  }

  function submitControl(
    intent: "pause" | "resume" | "cancel" | "retry" | "archive"
  ) {
    fetcher.submit({ intent }, { method: "post" })
  }

  function switchView(view: "messages" | "errors") {
    const next = new URLSearchParams(params)
    if (view === "messages") next.delete("view")
    else next.set("view", view)
    next.delete("page")
    setParams(next)
  }

  const percent =
    operation.total_items > 0
      ? Math.min(
          100,
          Math.round((operation.completed_items / operation.total_items) * 100)
        )
      : 0
  const pendingItems = Math.max(
    0,
    operation.total_items -
      operation.completed_items -
      operation.failed_items -
      operation.unknown_items
  )

  return (
    <PageShell
      title={operation.source_channel_title || "جزئیات کپی کانال"}
      description={`کپی به ${operation.destination_channel_title || "کانال مقصد"} · شناسه عملیات ${operation.operation_id}`}
      actions={
        <div className="flex flex-wrap gap-2">
          <Link
            className="inline-flex h-admin-control items-center gap-2 rounded-md border px-4 text-admin-body hover:bg-muted focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
            to="/copy-queues"
          >
            <ArrowRightIcon />
            صف‌ها
          </Link>
          <Button
            type="button"
            variant="outline"
            onClick={() => revalidator.revalidate()}
            disabled={busy}
            aria-label="به‌روزرسانی جزئیات"
          >
            <RefreshCwIcon className={busy ? "animate-spin" : ""} />
            به‌روزرسانی
          </Button>
          {operation.status === "running" ||
          operation.status === "queued" ||
          operation.status === "retrying" ? (
            <Button
              type="button"
              variant="outline"
              onClick={() => submitControl("pause")}
              disabled={busy}
            >
              توقف موقت
            </Button>
          ) : null}
          {operation.status === "paused" ? (
            <Button
              type="button"
              onClick={() => submitControl("resume")}
              disabled={busy}
            >
              ادامه
            </Button>
          ) : null}
          {operation.status === "unknown" &&
          operation.discovery_complete &&
          pendingItems > 0 ? (
            <Button
              type="button"
              onClick={() => submitControl("resume")}
              disabled={busy}
            >
              ادامه پیام‌های در انتظار
            </Button>
          ) : null}
          {["queued", "running", "retrying", "paused"].includes(
            operation.status
          ) ? (
            <Button
              type="button"
              variant="destructive"
              onClick={() => setConfirmAction("cancel")}
              disabled={busy}
            >
              لغو عملیات
            </Button>
          ) : null}
          {operation.status === "partial_failure" &&
          operation.failed_items > 0 ? (
            <Button
              type="button"
              onClick={() => submitControl("retry")}
              disabled={busy}
            >
              تلاش دوبارهٔ پیام‌های ناموفق
            </Button>
          ) : null}
          {[
            "completed",
            "partial_failure",
            "failed",
            "unknown",
            "canceled",
          ].includes(operation.status) && !operation.archived_at ? (
            <Button
              type="button"
              variant="outline"
              onClick={() => setConfirmAction("archive")}
              disabled={busy}
            >
              بایگانی
            </Button>
          ) : null}
        </div>
      }
    >
      {fetcher.data?.ok === false ? (
        <p role="alert" className="text-sm text-destructive">
          {fetcher.data.message}
        </p>
      ) : null}
      {operation.status === "unknown" ? (
        <p role="status" className="text-sm text-destructive">
          برخی ارسال‌ها ممکن است در مقصد ثبت شده باشند؛ پیام‌های نامشخص دوباره
          ارسال نمی‌شوند. ادامه فقط پیام‌های در انتظار را پردازش می‌کند.
        </p>
      ) : null}
      <section className="rounded-lg border bg-card p-4">
        <div className="flex flex-wrap items-center justify-between gap-4">
          <div className="flex items-center gap-3">
            <Badge
              variant={
                operation.failed_items || operation.unknown_items
                  ? "destructive"
                  : "secondary"
              }
            >
              {statusLabel(operation.status)}
            </Badge>
            <span className="text-admin-body">
              {operation.discovery_complete
                ? `${faDigits(operation.completed_items)} از ${faDigits(operation.total_items)} پیام`
                : `در حال کشف پیام‌ها · حداقل ${faDigits(operation.total_items)} پیام شناخته‌شده`}
            </span>
          </div>
          <span className="text-admin-caption text-muted-foreground">
            {operation.discovery_complete
              ? `${faDigits(percent)}٪`
              : "در حال کشف"}
          </span>
        </div>
        <div
          className="mt-3 h-2 overflow-hidden rounded-full bg-muted"
          role="progressbar"
          aria-label={
            operation.discovery_complete
              ? "پیشرفت عملیات"
              : "کشف پیام‌های قابل کپی"
          }
          aria-valuenow={operation.discovery_complete ? percent : undefined}
          aria-valuemin={operation.discovery_complete ? 0 : undefined}
          aria-valuemax={operation.discovery_complete ? 100 : undefined}
        >
          <div
            className={`h-full bg-primary transition-[width] ${
              operation.discovery_complete ? "" : "w-1/3 animate-pulse"
            }`}
            style={
              operation.discovery_complete
                ? { width: `${percent}%` }
                : undefined
            }
          />
        </div>
        <div className="mt-3 flex flex-wrap gap-4 text-admin-caption text-muted-foreground">
          <span>ناموفق: {faDigits(operation.failed_items)}</span>
          <span>نامشخص: {faDigits(operation.unknown_items)}</span>
          {operation.last_error_code ? (
            <span>آخرین خطا: {operation.last_error_code}</span>
          ) : null}
          {operation.updated_at ? (
            <span>
              به‌روزرسانی:{" "}
              {new Date(operation.updated_at).toLocaleString("fa-IR")}
            </span>
          ) : null}
        </div>
      </section>
      <div
        className="flex gap-2"
        role="group"
        aria-label="فیلتر پیام‌های عملیات"
      >
        <Button
          variant={data.kind === "messages" ? "default" : "outline"}
          onClick={() => switchView("messages")}
        >
          همه پیام‌ها
        </Button>
        <Button
          variant={data.kind === "errors" ? "default" : "outline"}
          onClick={() => switchView("errors")}
        >
          خطاها
        </Button>
      </div>
      <DataTable
        rows={data.items}
        columns={columns}
        getRowKey={(item) => item.source_message_id}
        loading={busy}
        scrollLabel="جدول پیام‌های عملیات کپی"
        emptyState={
          <EmptyState
            title={
              data.kind === "errors" ? "خطایی ثبت نشده است" : "پیامی در صف نیست"
            }
            variant="compact"
          />
        }
      />
      <DataPagination
        pagination={{
          kind: "known-total",
          page: data.page,
          pageSize: data.perPage,
          pageItemCount: data.items.length,
          total: data.total,
          totalPages: data.totalPages || undefined,
          allowedPageSizes: [10, 20, 50, 100],
          disabled: busy,
          onPageChange: (page) => {
            const next = new URLSearchParams(params)
            next.set("page", String(page))
            setParams(next)
          },
          onPageSizeChange: (size) => {
            const next = new URLSearchParams(params)
            next.set("per_page", String(size))
            next.delete("page")
            setParams(next)
          },
        }}
      />
      <ConfirmDialog
        open={confirmAction !== null}
        onOpenChange={(open) => {
          if (!open) setConfirmAction(null)
        }}
        title={
          confirmAction === "archive" ? "بایگانی عملیات کپی" : "لغو عملیات کپی"
        }
        description={
          confirmAction === "archive"
            ? "این عملیات از فهرست صف‌ها پنهان می‌شود؛ سابقه و پیام‌های منتشرشده حذف نمی‌شوند."
            : "این عملیات لغو می‌شود. پیامی که ارسال آن از قبل آغاز شده باشد ممکن است همچنان به مقصد برسد."
        }
        confirmLabel={confirmAction === "archive" ? "بایگانی" : "لغو عملیات"}
        pending={fetcher.state !== "idle"}
        error={fetcher.data?.ok === false ? fetcher.data.message : null}
        onConfirm={() =>
          submitControl(confirmAction === "archive" ? "archive" : "cancel")
        }
      />
    </PageShell>
  )
}
