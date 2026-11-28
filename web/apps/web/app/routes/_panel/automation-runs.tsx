import {
  Link,
  redirect,
  useNavigation,
  useRevalidator,
  useSearchParams,
} from "react-router"
import { ArrowRightIcon, InboxIcon, WorkflowIcon } from "lucide-react"
import * as React from "react"

import {
  AIStatusBadge,
  PublicationStatusBadge,
  RunStatusBadge,
  SwitchState,
} from "@/components/automation/status"
import { faDateTime, faDigits } from "@/components/persian-digits"
import { DataPagination } from "@/components/data-pagination"
import { DataTable, type DataTableColumn } from "@/components/data-table"
import {
  EmptyState,
  EmptyStateSurface,
  ErrorState,
  LoadingState,
} from "@/components/states"
import { Badge } from "@workspace/ui/components/badge"
import { Button } from "@workspace/ui/components/button"

import {
  automationApi,
  automationRoute,
  destinationTypeLabels,
  readRun,
  readWorkflowRecord,
  runRows,
  runDurationMs,
  type RunItem,
  type RunPublication,
  type RunStatus,
  type WorkflowItem,
} from "@/lib/automation"
import {
  automationAccessDenied,
  isAuthLost,
  isForbidden,
  loginRedirect,
} from "@/lib/automation-access"
import { apiRequest, errorMessage } from "@/lib/api"
import { PageError, pageMeta, section } from "@/lib/page"
import { PageHeader } from "@/components/page-header"
import {
  DEFAULT_PAGE_SIZE,
  PAGE_SIZE_OPTIONS,
  pageCorrectionHref,
  pageParams,
  readPageSize,
} from "@/lib/pagination"
import { requireSession } from "@/lib/session"
import { requestURL, strip } from "@/path"

import type { Route } from "./+types/automation-runs"

const PAGE_SIZE = DEFAULT_PAGE_SIZE

export const meta = () => pageMeta("تاریخچه اجراها")

export const handle = section("اتوماسیون")

const ACTIONS_HEAD = "w-12 text-end"
const ACTIONS_CELL = "text-end"

const statusFilters: (RunStatus | "all")[] = [
  "all",
  "queued",
  "processing",
  "published",
  "published_with_fallback",
  "partially_published",
  "failed",
  "cancelled",
]

const statusLabels: Record<RunStatus | "all", string> = {
  all: "همه",
  queued: "در صف",
  processing: "در حال پردازش",
  published: "منتشر شد",
  published_with_fallback: "منتشر شد با محتوای اصلی",
  partially_published: "بخشی منتشر شد",
  failed: "ناموفق",
  cancelled: "لغو شد",
}

type LoaderData =
  | {
      status: "ok"
      workflow: WorkflowItem
      workflowLabel: string
      runs: RunItem[]
      currentPage: number
      pageSize: number
      total: number | null
      totalPages: number | null
      hasMore: boolean
      filter: RunStatus | "all"
    }
  | { status: "missing" }
  | { status: "forbidden"; message: string }
  | { status: "error"; message: string }

function positiveInt(raw: string | null): number {
  const value = Number(raw)
  return Number.isInteger(value) && value > 0 ? value : 1
}

function validID(raw: string | undefined): number | null {
  return raw !== undefined && /^[0-9]+$/.test(raw) ? Number(raw) : null
}

export async function clientLoader({
  params,
  request,
}: Route.LoaderArgs): Promise<LoaderData | Response> {
  const { token, me } = await requireSession(request)
  // A restricted administrator is told so from the session itself: this page
  // must never fall back to a silently empty history because the calls
  // returned nothing.
  const denied = automationAccessDenied(me)
  if (denied) return { status: "forbidden", message: denied }
  const url = requestURL(request)
  const id = validID(params.workflowId)
  if (id === null) return { status: "missing" }

  const rawFilter = url.searchParams.get("status") ?? "all"
  const filter = (
    statusFilters.includes(rawFilter as RunStatus | "all") ? rawFilter : "all"
  ) as RunStatus | "all"
  const currentPage = positiveInt(url.searchParams.get("page"))
  const pageSize = readPageSize(url.searchParams.get("per_page"))

  try {
    const [workflow, page] = await Promise.all([
      apiRequest<unknown>("GET", automationApi.workflow(id), { token }),
      apiRequest<unknown>("GET", automationApi.runs(id), {
        token,
        query: {
          page: currentPage,
          per_page: pageSize,
          status: filter === "all" ? undefined : filter,
        },
      }),
    ])
    const item = readWorkflowRecord(workflow.data)
    const runs = runRows(page.data).map(readRun)
    const total = page.meta.total ?? null
    const totalPages = page.meta.total_pages ?? null
    const correction = pageCorrectionHref(
      url,
      currentPage,
      pageSize,
      total,
      totalPages
    )
    if (correction) return redirect(strip(correction))
    return {
      status: "ok",
      workflow: item,
      workflowLabel: item.channel?.title ?? `کانال ${item.managedChannelID}`,
      runs,
      currentPage,
      pageSize,
      total,
      totalPages,
      hasMore: page.meta.has_more ?? false,
      filter,
    }
  } catch (error) {
    if (isAuthLost(error)) throw loginRedirect(request)
    if (
      error instanceof Error &&
      "status" in error &&
      (error as { status: number }).status === 404
    ) {
      return { status: "missing" }
    }
    if (isForbidden(error)) {
      return {
        status: "forbidden",
        message: "شما مجوز مشاهده تاریخچه اجراها را ندارید.",
      }
    }
    return { status: "error", message: errorMessage(error) }
  }
}

export function ErrorBoundary({ error }: Route.ErrorBoundaryProps) {
  return (
    <>
      <PageHeader title="تاریخچه اجراها" />
      <PageError error={error} title="اجراهای اتوماسیون" />
    </>
  )
}

// remoteIDOf is the id the destination confirmed, in the numbering of that
// destination: a Telegram message id for a Telegram publication, a WordPress
// post id for a WordPress one. The two are never interchangeable, so the type
// decides which is read and a destination that confirmed nothing shows none.
function remoteIDOf(publication: RunPublication): number {
  return publication.type === "telegram"
    ? publication.remoteMessageID
    : publication.remotePostID
}

export function RunsTable({
  runs,
  workflowID,
}: {
  runs: RunItem[]
  workflowID: number
}) {
  const columns: DataTableColumn<RunItem>[] = [
    {
      id: "source-message",
      header: "پیام مبدأ",
      cell: (run) => (
        <Link
          to={automationRoute.run(workflowID, run.id)}
          dir="ltr"
          className="text-start text-xs underline-offset-4 hover:underline"
        >
          {run.sourceMessageID || "—"}
        </Link>
      ),
    },
    {
      id: "received-at",
      header: "زمان دریافت",
      cell: (run) => faDateTime(run.createdAt),
      className: "text-muted-foreground",
    },
    {
      id: "status",
      header: "وضعیت",
      cell: (run) => (
        <span className="flex flex-col gap-1">
          <RunStatusBadge status={run.status} />
          <span className="text-xs text-muted-foreground">
            تلاش {faDigits(run.attemptCount)}
          </span>
          {(run.lastErrorCode || run.lastErrorMessage) && (
            <span
              role="alert"
              className="max-w-56 text-xs font-medium text-destructive"
            >
              <span dir="ltr">{run.lastErrorCode}</span>
              {run.lastErrorMessage ? ` — ${run.lastErrorMessage}` : ""}
            </span>
          )}
        </span>
      ),
    },
    {
      id: "ai-result",
      header: "نتیجه هوش مصنوعی",
      cell: (run) => <AIStatusBadge status={run.aiStatus} />,
    },
    {
      id: "ai-fallback",
      header: "بازگشت به محتوای اصلی",
      cell: (run) => (
        <SwitchState
          on={run.aiFallbackUsed}
          onLabel="استفاده شد"
          offLabel="استفاده نشد"
        />
      ),
    },
    {
      id: "destinations",
      header: "نتیجه مقاصد",
      cell: (run) =>
        run.publications.length === 0 ? (
          <span className="text-xs text-muted-foreground">—</span>
        ) : (
          <ul className="flex flex-col gap-1">
            {run.publications.map((publication, index) => (
              <li
                key={publication.id || index}
                className="flex flex-wrap items-center gap-1.5"
              >
                <Badge variant="outline">
                  {destinationTypeLabels[publication.type]}
                </Badge>
                <PublicationStatusBadge status={publication.status} />
                {remoteIDOf(publication) > 0 && (
                  <span dir="ltr" className="text-xs text-muted-foreground">
                    #{remoteIDOf(publication)}
                  </span>
                )}
              </li>
            ))}
          </ul>
        ),
    },
    {
      id: "duration",
      header: "مدت",
      cell: (run) => {
        const duration = runDurationMs(run)
        return duration === null ? (
          "—"
        ) : (
          <span dir="ltr" className="text-xs">
            {faDigits(duration)} ms
          </span>
        )
      },
      className: "text-muted-foreground",
    },
  ]
  return (
    <DataTable<RunItem>
      rows={runs}
      columns={columns}
      getRowKey={(run) => run.id}
      actionsHeader={<span className="sr-only">عملیات</span>}
      actionsHeaderClassName={ACTIONS_HEAD}
      actionsCellClassName={ACTIONS_CELL}
      actions={(run) => (
        <Button
          variant="ghost"
          size="icon-sm"
          render={
            <Link
              to={automationRoute.run(workflowID, run.id)}
              aria-label={`جزئیات اجرای ${run.id}`}
            />
          }
        >
          <ArrowRightIcon />
        </Button>
      )}
    />
  )
}

export default function AutomationRuns({ loaderData }: Route.ComponentProps) {
  const navigation = useNavigation()
  const revalidator = useRevalidator()
  const [searchParams, setSearchParams] = useSearchParams()
  const loading = navigation.state === "loading"

  if (loaderData.status === "missing") {
    return (
      <div className="flex flex-col gap-6">
        <PageHeader title="تاریخچه اجراها" />
        <EmptyState
          icon={InboxIcon}
          title="ورک‌فلو پیدا نشد"
          description="شناسه در نشانی معتبر نیست، یا این ورک‌فلو حذف شده است."
          action={
            <Button
              variant="outline"
              render={<Link to={automationRoute.workflows} />}
            >
              <ArrowRightIcon />
              بازگشت به ورک‌فلوها
            </Button>
          }
        />
      </div>
    )
  }

  if (loaderData.status !== "ok") {
    return (
      <div className="flex flex-col gap-6">
        <PageHeader title="تاریخچه اجراها" />
        {loaderData.status === "forbidden" ? (
          <ErrorState title="دسترسی مجاز نیست" message={loaderData.message} />
        ) : (
          <ErrorState
            title="بارگذاری تاریخچه اجراها ناموفق بود"
            message={loaderData.message}
            onRetry={() => revalidator.revalidate()}
          />
        )}
      </div>
    )
  }

  const {
    workflow,
    workflowLabel,
    runs,
    currentPage,
    total,
    totalPages,
    hasMore,
    filter,
  } = loaderData
  const setFilter = (next: RunStatus | "all") => {
    const params = new URLSearchParams(searchParams)
    if (next === "all") params.delete("status")
    else params.set("status", next)
    params.delete("page")
    setSearchParams(params)
  }
  const changePage = (page: number) => {
    const params = pageParams(searchParams, page, loaderData.pageSize)
    setSearchParams(params, { preventScrollReset: true })
  }
  const changePageSize = (pageSize: number) => {
    setSearchParams(pageParams(searchParams, 1, pageSize), {
      preventScrollReset: true,
    })
  }

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title={`تاریخچه اجراهای «${workflowLabel}»`}
        description="هر پیام تازه یک اجرا می‌سازد. اجراها خودکارند و نیازی به تأیید ندارند."
        actions={
          <>
            <Button
              variant="outline"
              render={<Link to={automationRoute.workflows} />}
            >
              <ArrowRightIcon data-icon="inline-start" />
              ورک‌فلوها
            </Button>
            <Button
              variant="outline"
              render={<Link to={automationRoute.workflow(workflow.id)} />}
            >
              ویرایش ورک‌فلو
            </Button>
          </>
        }
      />

      <div
        className="flex flex-wrap items-center gap-2"
        role="group"
        aria-label="فیلتر وضعیت"
      >
        {statusFilters.map((value) => (
          <Button
            key={value}
            type="button"
            size="sm"
            variant={filter === value ? "default" : "outline"}
            aria-pressed={filter === value}
            onClick={() => setFilter(value)}
          >
            {statusLabels[value]}
          </Button>
        ))}
      </div>

      <EmptyStateSurface empty={!loading && runs.length === 0}>
        {loading ? (
          <LoadingState label="در حال بارگذاری اجراها…" />
        ) : runs.length === 0 ? (
          <EmptyState
            icon={WorkflowIcon}
            title={
              filter === "all"
                ? "هنوز اجرایی ثبت نشده است"
                : "نتیجه‌ای با این فیلتر نیست"
            }
            description={
              filter === "all"
                ? "با رسیدن پیام تازه در کانال مبدأ، اجراها این‌جا ثبت می‌شوند."
                : "فیلتر را تغییر دهید."
            }
          />
        ) : (
          <RunsTable runs={runs} workflowID={workflow.id} />
        )}
      </EmptyStateSurface>

      <DataPagination
        pagination={{
          ...(total === null
            ? {
                kind: "unknown-total" as const,
                previousPage: currentPage > 1 ? currentPage - 1 : undefined,
                nextPage: hasMore ? currentPage + 1 : undefined,
              }
            : {
                kind: "known-total" as const,
                total,
                totalPages: totalPages ?? undefined,
              }),
          page: currentPage,
          pageSize: loaderData.pageSize,
          allowedPageSizes: [...PAGE_SIZE_OPTIONS],
          pageItemCount: runs.length,
          disabled: loading,
          onPageChange: changePage,
          onPageSizeChange: changePageSize,
        }}
      />
    </div>
  )
}
