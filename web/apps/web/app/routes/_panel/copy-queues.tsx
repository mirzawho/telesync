import * as React from "react"
import {
  Link,
  redirect,
  useNavigation,
  useRevalidator,
  useSearchParams,
} from "react-router"
import { ClipboardListIcon, RefreshCwIcon } from "lucide-react"

import { Badge } from "@workspace/ui/components/badge"
import { Button } from "@workspace/ui/components/button"
import { DataPagination } from "@/components/data-pagination"
import { DataTable, type DataTableColumn } from "@/components/data-table"
import { DataToolbar } from "@/components/data-toolbar"
import { ErrorState, EmptyState } from "@/components/states"
import { PageShell, pageMeta } from "@/lib/page"
import { ApiError } from "@/lib/api"
import { faDigits } from "@/components/persian-digits"
import { requireSession, LOGIN_REDIRECT_TO } from "@/lib/session"
import { requestURL, strip } from "@/path"
import {
  listCopyJobs,
  getCopyQueueSummary,
  type ChannelCopyOperation,
  type CopyQueueSummary,
} from "@/lib/channel-copy-api"
import type { Route } from "./+types/copy-queues"

interface LoaderData {
  status: "ok" | "forbidden" | "error"
  jobs: ChannelCopyOperation[]
  summary: CopyQueueSummary | null
  page: number
  perPage: number
  total: number
  totalPages: number
  query: string
  state: string
  message?: string
}

const pageSizeOptions = [10, 20, 50, 100]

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
  }
  return labels[status] ?? status
}

export async function clientLoader({
  request,
}: Route.LoaderArgs): Promise<LoaderData | Response> {
  const { token } = await requireSession(request)
  const url = requestURL(request)
  const page = positiveInt(url.searchParams.get("page"), 1)
  const perPage = positiveInt(url.searchParams.get("per_page"), 20)
  const query = (url.searchParams.get("q") ?? "").trim()
  const state = url.searchParams.get("status") ?? ""
  try {
    const [{ jobs, meta }, summary] = await Promise.all([
      listCopyJobs(
        {
          page,
          per_page: perPage,
          q: query || undefined,
          status: state || undefined,
        },
        { token, signal: request.signal }
      ),
      getCopyQueueSummary({ token, signal: request.signal }),
    ])
    return {
      status: "ok",
      jobs,
      summary,
      page,
      perPage,
      total: meta.total ?? 0,
      totalPages: meta.total_pages ?? 0,
      query,
      state,
    }
  } catch (error) {
    if (error instanceof ApiError && error.status === 401) {
      throw redirect(
        `${LOGIN_REDIRECT_TO}?expired=1&next=${encodeURIComponent(strip(`${url.pathname}${url.search}`))}`
      )
    }
    if (error instanceof ApiError && error.isForbidden) {
      return {
        status: "forbidden",
        jobs: [],
        summary: null,
        page,
        perPage,
        total: 0,
        totalPages: 0,
        query,
        state,
        message: error.message,
      }
    }
    return {
      status: "error",
      jobs: [],
      summary: null,
      page,
      perPage,
      total: 0,
      totalPages: 0,
      query,
      state,
      message:
        error instanceof Error
          ? error.message
          : "بارگذاری صف‌های کپی ناموفق بود.",
    }
  }
}

export function meta() {
  return pageMeta("صف‌های کپی")
}

function Summary({ summary }: { summary: CopyQueueSummary }) {
  const tiles = [
    ["کل عملیات", summary.total],
    ["در حال اجرا", summary.active],
    ["در صف", summary.pending],
    ["متوقف", summary.paused],
    ["کامل‌شده", summary.completed],
    ["کامل با خطا", summary.completed_with_errors],
  ] as const
  return (
    <section
      aria-label="خلاصه صف‌های کپی"
      className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3"
    >
      {tiles.map(([label, value]) => (
        <div key={label} className="rounded-lg border bg-card p-4">
          <div className="text-admin-caption text-muted-foreground">
            {label}
          </div>
          <div className="mt-1 text-admin-title font-admin-title">
            {faDigits(value)}
          </div>
        </div>
      ))}
    </section>
  )
}

export default function CopyQueuesRoute({ loaderData }: Route.ComponentProps) {
  const data = loaderData as LoaderData
  const [params, setParams] = useSearchParams()
  const [query, setQuery] = React.useState(data.query)
  const navigation = useNavigation()
  const revalidator = useRevalidator()
  const refreshing = revalidator.state !== "idle"

  React.useEffect(() => {
    setQuery(data.query)
  }, [data.query])

  React.useEffect(() => {
    if (
      !data.jobs.some((job) =>
        ["queued", "running", "retrying"].includes(job.status)
      )
    ) {
      return
    }
    const timer = window.setInterval(() => {
      if (
        document.visibilityState === "visible" &&
        revalidator.state === "idle"
      ) {
        revalidator.revalidate()
      }
    }, 5000)
    return () => window.clearInterval(timer)
  }, [data.jobs, revalidator.revalidate, revalidator.state])

  function updateParam(key: string, value: string) {
    const next = new URLSearchParams(params)
    if (value) next.set(key, value)
    else next.delete(key)
    if (key !== "page") next.delete("page")
    setParams(next)
  }

  const columns: DataTableColumn<ChannelCopyOperation>[] = [
    {
      id: "channel",
      header: "کانال‌ها",
      cell: (job) => (
        <div className="min-w-40">
          <div className="truncate font-admin-emphasis">
            {job.source_channel_title ||
              `کانال ${faDigits(job.source_channel_id ?? "")}`}
          </div>
          <div className="truncate text-admin-caption text-muted-foreground">
            به{" "}
            {job.destination_channel_title ||
              `کانال ${faDigits(job.destination_channel_id ?? "")}`}
          </div>
        </div>
      ),
    },
    {
      id: "progress",
      header: "پیشرفت",
      cell: (job) => {
        const total = job.total_items
        const completed = job.completed_items
        const percent =
          total > 0 ? Math.min(100, Math.round((completed / total) * 100)) : 0
        return (
          <div className="min-w-32">
            <div>
              {faDigits(completed)} / {faDigits(total)}
            </div>
            <div
              className="mt-1 h-1.5 overflow-hidden rounded-full bg-muted"
              role="progressbar"
              aria-label={
                job.discovery_complete ? "پیشرفت کپی" : "کشف پیام‌های قابل کپی"
              }
              aria-valuenow={job.discovery_complete ? percent : undefined}
              aria-valuemin={job.discovery_complete ? 0 : undefined}
              aria-valuemax={job.discovery_complete ? 100 : undefined}
            >
              <div
                className={`h-full bg-primary transition-[width] ${
                  job.discovery_complete ? "" : "w-1/3 animate-pulse"
                }`}
                style={
                  job.discovery_complete ? { width: `${percent}%` } : undefined
                }
              />
            </div>
          </div>
        )
      },
    },
    {
      id: "status",
      header: "وضعیت",
      cell: (job) => (
        <Badge
          variant={
            job.failed_items || job.unknown_items ? "destructive" : "secondary"
          }
        >
          {statusLabel(job.status)}
        </Badge>
      ),
    },
    {
      id: "errors",
      header: "خطاها",
      cell: (job) => (
        <span
          className={
            job.failed_items || job.unknown_items
              ? "text-destructive"
              : "text-muted-foreground"
          }
        >
          {faDigits(job.failed_items + job.unknown_items)}
        </span>
      ),
    },
    {
      id: "created",
      header: "ایجاد",
      cell: (job) =>
        job.created_at ? new Date(job.created_at).toLocaleString("fa-IR") : "—",
    },
  ]

  return (
    <PageShell
      title="صف‌های کپی"
      description="پیگیری و مدیریت عملیات پایدار کپی تاریخچه کانال‌ها."
      actions={
        <Button
          type="button"
          variant="outline"
          onClick={() => revalidator.revalidate()}
          disabled={refreshing}
          aria-label="به‌روزرسانی صف‌ها"
        >
          <RefreshCwIcon className={refreshing ? "animate-spin" : ""} />
          به‌روزرسانی
        </Button>
      }
    >
      {data.status === "forbidden" ? (
        <ErrorState
          title="دسترسی ندارید"
          message="مجوز مشاهده صف‌های کپی را ندارید."
        />
      ) : data.status === "error" ? (
        <ErrorState
          message={data.message ?? "بارگذاری صف‌های کپی ناموفق بود."}
          onRetry={() => revalidator.revalidate()}
        />
      ) : (
        <>
          {data.summary ? <Summary summary={data.summary} /> : null}
          <form
            role="search"
            onSubmit={(event) => {
              event.preventDefault()
              updateParam("q", query.trim())
            }}
          >
            <DataToolbar
              search={{
                value: query,
                onChange: setQuery,
                placeholder: "جستجوی شناسه یا نام کانال…",
              }}
              filters={
                <select
                  aria-label="فیلتر وضعیت"
                  className="h-admin-control rounded-md border bg-background px-3 text-admin-body"
                  value={data.state}
                  onChange={(event) =>
                    updateParam("status", event.currentTarget.value)
                  }
                >
                  <option value="">همه وضعیت‌ها</option>
                  {[
                    "queued",
                    "running",
                    "retrying",
                    "paused",
                    "completed",
                    "partial_failure",
                    "failed",
                    "unknown",
                    "canceled",
                  ].map((status) => (
                    <option key={status} value={status}>
                      {statusLabel(status)}
                    </option>
                  ))}
                </select>
              }
              actions={
                <Button type="submit" disabled={navigation.state !== "idle"}>
                  جستجو
                </Button>
              }
            />
          </form>
          <DataTable
            rows={data.jobs}
            columns={columns}
            getRowKey={(job) => job.operation_id}
            loading={navigation.state !== "idle" || refreshing}
            scrollLabel="جدول صف‌های کپی"
            emptyState={
              <EmptyState
                icon={ClipboardListIcon}
                title="صف کپی خالی است"
                description="با شروع کپی تاریخچه، عملیات در این صفحه نمایش داده می‌شود."
                variant="compact"
              />
            }
            actions={(job) => (
              <Link
                className="inline-flex h-admin-control-sm items-center rounded-md border px-3 text-admin-caption hover:bg-muted focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
                to={`/copy-queues/${encodeURIComponent(job.operation_id)}`}
              >
                جزئیات
              </Link>
            )}
          />
          <DataPagination
            pagination={{
              kind: "known-total",
              page: data.page,
              pageSize: data.perPage,
              pageItemCount: data.jobs.length,
              total: data.total,
              totalPages: data.totalPages || undefined,
              allowedPageSizes: pageSizeOptions,
              disabled: navigation.state !== "idle",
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
        </>
      )}
    </PageShell>
  )
}
