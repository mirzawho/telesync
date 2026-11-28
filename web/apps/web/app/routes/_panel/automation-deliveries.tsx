import {
  Link,
  redirect,
  useNavigation,
  useRevalidator,
  useSearchParams,
} from "react-router"
import { ArrowRightIcon, InboxIcon, RotateCcwIcon } from "lucide-react"
import * as React from "react"

import { DeliveryStatusBadge } from "@/components/automation/status"
import { faDateTime, faDigits } from "@/components/persian-digits"
import { DataPagination } from "@/components/data-pagination"
import { DataTable, type DataTableColumn } from "@/components/data-table"
import {
  EmptyState,
  EmptyStateSurface,
  ErrorState,
  LoadingState,
} from "@/components/states"
import { Button } from "@workspace/ui/components/button"

import {
  automationApi,
  automationRoute,
  deliveryStatusLabels,
  deliveryRows,
  readDelivery,
  readWebhookRecord,
  type DeliveryItem,
  type DeliveryStatus,
  type WebhookItem,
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

import type { Route } from "./+types/automation-deliveries"

const PAGE_SIZE = DEFAULT_PAGE_SIZE

export const meta = () => pageMeta("تاریخچه تحویل‌ها")

export const handle = section("اتوماسیون")

const ACTIONS_HEAD = "w-12 text-end"
const ACTIONS_CELL = "text-end"

const statusFilters: (DeliveryStatus | "all")[] = [
  "all",
  "succeeded",
  "failed",
  "pending",
  "delivering",
  "cancelled",
]

type LoaderData =
  | {
      status: "ok"
      webhook: WebhookItem
      deliveries: DeliveryItem[]
      currentPage: number
      pageSize: number
      total: number | null
      totalPages: number | null
      hasMore: boolean
      filter: DeliveryStatus | "all"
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

// How long one delivery took, from the moment its event arrived to the moment
// the delivery finished. It is computed from the two timestamps the store keeps
// and nothing else: a list row carries no per-attempt timings, so an HTTP
// duration is not one of the numbers this page may claim. A delivery still going
// has no duration yet, and a clock that runs backwards is reported as unknown
// rather than as a negative number.
export function deliveryDurationMs(
  delivery: Pick<DeliveryItem, "createdAt" | "completedAt">
): number | null {
  if (!delivery.completedAt) return null
  const end = new Date(delivery.completedAt).getTime()
  const start = new Date(delivery.createdAt).getTime()
  if (!Number.isFinite(end) || !Number.isFinite(start) || end < start)
    return null
  return end - start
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
  const id = validID(params.webhookId)
  if (id === null) return { status: "missing" }

  const rawFilter = url.searchParams.get("status") ?? "all"
  const filter = (
    statusFilters.includes(rawFilter as DeliveryStatus | "all")
      ? rawFilter
      : "all"
  ) as DeliveryStatus | "all"
  const currentPage = positiveInt(url.searchParams.get("page"))
  const pageSize = readPageSize(url.searchParams.get("per_page"))

  try {
    const [webhook, page] = await Promise.all([
      apiRequest<unknown>("GET", automationApi.webhook(id), { token }),
      apiRequest<unknown>("GET", automationApi.deliveries(id), {
        token,
        query: {
          page: currentPage,
          per_page: pageSize,
          status: filter === "all" ? undefined : filter,
        },
      }),
    ])
    const deliveries = deliveryRows(page.data).map(readDelivery)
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
      webhook: readWebhookRecord(webhook.data),
      deliveries,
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
        message: "شما مجوز مشاهده تاریخچه تحویل‌ها را ندارید.",
      }
    }
    return { status: "error", message: errorMessage(error) }
  }
}

export function ErrorBoundary({ error }: Route.ErrorBoundaryProps) {
  return (
    <>
      <PageHeader title="تاریخچه تحویل‌ها" />
      <PageError error={error} title="تحویل‌های وب‌هوک" />
    </>
  )
}

export function DeliveriesTable({
  deliveries,
  webhookID,
}: {
  deliveries: DeliveryItem[]
  webhookID: number
}) {
  const columns: DataTableColumn<DeliveryItem>[] = [
    {
      id: "status",
      header: "وضعیت",
      cell: (delivery) => <DeliveryStatusBadge status={delivery.status} />,
    },
    {
      id: "delivery-id",
      header: "شناسه تحویل",
      cell: (delivery) => (
        <Link
          to={automationRoute.delivery(webhookID, delivery.id)}
          dir="ltr"
          className="text-start text-xs underline-offset-4 hover:underline"
        >
          {delivery.id}
        </Link>
      ),
    },
    {
      id: "event",
      header: "رویداد",
      cell: (delivery) => (
        <span dir="ltr" className="text-start text-xs">
          {delivery.eventID || "—"}
        </span>
      ),
    },
    {
      id: "http-status",
      header: "کد HTTP",
      cell: (delivery) => (
        <span dir="ltr" className="text-xs">
          {delivery.lastHttpStatus > 0 ? delivery.lastHttpStatus : "—"}
        </span>
      ),
    },
    {
      id: "created-at",
      header: "زمان",
      cell: (delivery) => faDateTime(delivery.createdAt),
      className: "text-muted-foreground",
    },
    {
      id: "duration",
      header: "مدت",
      cell: (delivery) => {
        const duration = deliveryDurationMs(delivery)
        return (
          <span className="text-xs">
            {duration === null ? "—" : `${faDigits(duration)} میلی‌ثانیه`}
          </span>
        )
      },
    },
    {
      id: "attempts",
      header: "تلاش‌ها",
      cell: (delivery) => (
        <span className="inline-flex items-center gap-1 text-xs">
          {delivery.attemptCount > 1 && (
            <RotateCcwIcon
              className="size-3.5 text-muted-foreground"
              aria-hidden="true"
            />
          )}
          {faDigits(delivery.attemptCount)}
        </span>
      ),
    },
    {
      id: "error",
      header: "خطا",
      cell: (delivery) => (
        <span
          dir="auto"
          className="block truncate text-start text-xs text-muted-foreground"
          title={delivery.lastError}
        >
          {delivery.lastError || "—"}
        </span>
      ),
      className: "max-w-44",
    },
  ]
  return (
    <DataTable<DeliveryItem>
      rows={deliveries}
      columns={columns}
      getRowKey={(delivery) => delivery.id}
      actionsHeader={<span className="sr-only">عملیات</span>}
      actionsHeaderClassName={ACTIONS_HEAD}
      actionsCellClassName={ACTIONS_CELL}
      actions={(delivery) => (
        <Button
          variant="ghost"
          size="icon-sm"
          render={
            <Link
              to={automationRoute.delivery(webhookID, delivery.id)}
              aria-label={`جزئیات تحویل ${delivery.id}`}
            />
          }
        >
          <ArrowRightIcon />
        </Button>
      )}
    />
  )
}

export default function AutomationDeliveries({
  loaderData,
}: Route.ComponentProps) {
  const navigation = useNavigation()
  const revalidator = useRevalidator()
  const [searchParams, setSearchParams] = useSearchParams()
  const loading = navigation.state === "loading"

  if (loaderData.status === "missing") {
    return (
      <div className="flex flex-col gap-6">
        <PageHeader title="تاریخچه تحویل‌ها" />
        <EmptyState
          icon={InboxIcon}
          title="وب‌هوک پیدا نشد"
          description="شناسه در نشانی معتبر نیست، یا این وب‌هوک حذف شده است."
          action={
            <Button
              variant="outline"
              render={<Link to={automationRoute.webhooks} />}
            >
              <ArrowRightIcon />
              بازگشت به وب‌هوک‌ها
            </Button>
          }
        />
      </div>
    )
  }

  if (loaderData.status !== "ok") {
    return (
      <div className="flex flex-col gap-6">
        <PageHeader title="تاریخچه تحویل‌ها" />
        {loaderData.status === "forbidden" ? (
          <ErrorState title="دسترسی مجاز نیست" message={loaderData.message} />
        ) : (
          <ErrorState
            title="بارگذاری تاریخچه تحویل‌ها ناموفق بود"
            message={loaderData.message}
            onRetry={() => revalidator.revalidate()}
          />
        )}
      </div>
    )
  }

  const {
    webhook,
    deliveries,
    currentPage,
    pageSize,
    total,
    totalPages,
    hasMore,
    filter,
  } = loaderData
  const setFilter = (next: DeliveryStatus | "all") => {
    const params = new URLSearchParams(searchParams)
    if (next === "all") params.delete("status")
    else params.set("status", next)
    params.delete("page")
    setSearchParams(params)
  }
  const changePage = (page: number) => {
    const params = pageParams(searchParams, page, pageSize)
    setSearchParams(params, { preventScrollReset: true })
  }
  const changePageSize = (nextPageSize: number) => {
    setSearchParams(pageParams(searchParams, 1, nextPageSize), {
      preventScrollReset: true,
    })
  }

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title={`تاریخچه تحویل‌های «${webhook.name}»`}
        description="هر رویداد یک بار تحویل می‌شود؛ تلاش دوباره همان تحویل را ادامه می‌دهد و رکورد تازه نمی‌سازد."
        actions={
          <Button
            variant="outline"
            render={<Link to={automationRoute.webhooks} />}
          >
            <ArrowRightIcon data-icon="inline-start" />
            وب‌هوک‌ها
          </Button>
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
            {value === "all" ? "همه" : deliveryStatusLabels[value]}
          </Button>
        ))}
      </div>

      <EmptyStateSurface empty={!loading && deliveries.length === 0}>
        {loading ? (
          <LoadingState label="در حال بارگذاری تحویل‌ها…" />
        ) : deliveries.length === 0 ? (
          <EmptyState
            icon={InboxIcon}
            title={
              filter === "all"
                ? "هنوز تحویلی ثبت نشده است"
                : "نتیجه‌ای با این فیلتر نیست"
            }
            description={
              filter === "all"
                ? "با رسیدن رویداد تازه، تحویل‌ها این‌جا ثبت می‌شوند."
                : "فیلتر را تغییر دهید."
            }
          />
        ) : (
          <DeliveriesTable deliveries={deliveries} webhookID={webhook.id} />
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
          pageSize,
          allowedPageSizes: [...PAGE_SIZE_OPTIONS],
          pageItemCount: deliveries.length,
          disabled: loading,
          onPageChange: changePage,
          onPageSizeChange: changePageSize,
        }}
      />
    </div>
  )
}
