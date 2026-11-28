import {
  ChevronLeftIcon,
  ChevronRightIcon,
  ChevronsLeftIcon,
  ChevronsRightIcon,
} from "lucide-react"

import { Button } from "@workspace/ui/components/button"
import {
  Pagination,
  PaginationContent,
  PaginationItem,
} from "@workspace/ui/components/pagination"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@workspace/ui/components/select"

import { faDigits } from "@/components/persian-digits"

interface PaginationBase {
  page: number
  pageSize: number
  pageItemCount?: number
  disabled?: boolean
  allowedPageSizes?: number[]
  onPageChange: (page: number) => void
  onPageSizeChange?: (pageSize: number) => void
}

export interface KnownTotalPagination extends PaginationBase {
  kind: "known-total"
  total: number
  totalPages?: number
}

export interface UnknownTotalPagination extends PaginationBase {
  kind: "unknown-total"
  previousPage?: number
  nextPage?: number
}

export type DataPaginationState = KnownTotalPagination | UnknownTotalPagination

export function DataPagination({
  pagination,
}: {
  pagination: DataPaginationState
}) {
  const page = Number.isFinite(pagination.page)
    ? Math.max(1, Math.trunc(pagination.page))
    : 1
  const pageSize = Number.isFinite(pagination.pageSize)
    ? Math.max(1, Math.trunc(pagination.pageSize))
    : 1
  const itemCount =
    pagination.pageItemCount !== undefined &&
    Number.isFinite(pagination.pageItemCount)
      ? Math.max(0, Math.trunc(pagination.pageItemCount))
      : 0
  const disabled = pagination.disabled ?? false

  if (pagination.kind === "known-total" && pagination.total <= 0) {
    return null
  }

  const pageCount =
    pagination.kind === "known-total" &&
    pagination.totalPages !== undefined &&
    Number.isInteger(pagination.totalPages) &&
    pagination.totalPages > 0
      ? pagination.totalPages
      : undefined
  const rangeStart = (page - 1) * pageSize + 1
  const rangeEnd =
    itemCount > 0 &&
    (pagination.kind === "unknown-total" || rangeStart <= pagination.total)
      ? Math.min(
          rangeStart + itemCount - 1,
          pagination.kind === "known-total"
            ? pagination.total
            : Number.POSITIVE_INFINITY
        )
      : undefined

  const previousPage =
    pagination.kind === "known-total"
      ? page > 1
        ? page - 1
        : undefined
      : pagination.previousPage
  const nextPage =
    pagination.kind === "known-total"
      ? pageCount !== undefined
        ? page < pageCount
          ? page + 1
          : undefined
        : page * pageSize < pagination.total
          ? page + 1
          : undefined
      : pagination.nextPage

  if (
    pagination.kind === "unknown-total" &&
    itemCount === 0 &&
    previousPage === undefined &&
    nextPage === undefined
  ) {
    return null
  }

  const allowedPageSizes = [
    ...new Set(
      (pagination.allowedPageSizes ?? []).filter(
        (size) => Number.isInteger(size) && size > 0
      )
    ),
  ]
  if (
    pagination.onPageSizeChange &&
    allowedPageSizes.length > 1 &&
    !allowedPageSizes.includes(pageSize)
  ) {
    allowedPageSizes.push(pageSize)
    allowedPageSizes.sort((a, b) => a - b)
  }

  return (
    <div
      className="grid grid-cols-1 items-center gap-x-4 gap-y-2 text-sm sm:grid-cols-[1fr_auto]"
      data-slot="data-pagination"
      dir="rtl"
    >
      <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-muted-foreground">
        {rangeEnd !== undefined ? (
          <span aria-live="polite">
            موارد {faDigits(rangeStart)}–{faDigits(rangeEnd)}
            {pagination.kind === "known-total" && (
              <> از {faDigits(pagination.total)}</>
            )}
          </span>
        ) : null}
        <span>
          صفحه {faDigits(page)}
          {pageCount !== undefined && <> از {faDigits(pageCount)}</>}
        </span>
      </div>

      <div className="flex flex-wrap items-center gap-2 sm:justify-self-end">
        {allowedPageSizes.length > 1 && pagination.onPageSizeChange ? (
          <div className="flex items-center gap-2 text-muted-foreground">
            <label
              className="whitespace-nowrap"
              id="data-pagination-page-size-label"
            >
              تعداد ردیف
            </label>
            <Select
              value={String(pageSize)}
              onValueChange={(value) => {
                if (typeof value !== "string") return
                const size = Number(value)
                if (allowedPageSizes.includes(size)) {
                  pagination.onPageSizeChange?.(size)
                }
              }}
              disabled={disabled}
            >
              <SelectTrigger
                aria-label="تعداد موارد در هر صفحه"
                aria-labelledby="data-pagination-page-size-label"
                className="min-w-16"
                dir="rtl"
                title="تعداد موارد در هر صفحه"
              >
                <SelectValue>{faDigits(pageSize)}</SelectValue>
              </SelectTrigger>
              <SelectContent dir="rtl">
                {allowedPageSizes.map((size) => (
                  <SelectItem key={size} value={String(size)}>
                    {faDigits(size)}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
        ) : null}

        <Pagination aria-label="صفحه‌بندی" className="w-auto">
          <PaginationContent className="gap-1">
            {pagination.kind === "known-total" && (
              <PaginationItem>
                <Button
                  aria-label="صفحه اول"
                  title="صفحه اول"
                  disabled={disabled || page <= 1}
                  className="min-h-9 min-w-9"
                  onClick={() => pagination.onPageChange(1)}
                  size="icon-lg"
                  type="button"
                  variant="outline"
                >
                  <ChevronsRightIcon aria-hidden="true" />
                </Button>
              </PaginationItem>
            )}
            <PaginationItem>
              <Button
                aria-label="صفحه قبل"
                title="صفحه قبل"
                disabled={disabled || previousPage === undefined}
                className="min-h-9 min-w-9"
                onClick={() => {
                  if (previousPage !== undefined)
                    pagination.onPageChange(previousPage)
                }}
                size="icon-lg"
                type="button"
                variant="outline"
              >
                <ChevronRightIcon aria-hidden="true" />
              </Button>
            </PaginationItem>
            <PaginationItem>
              <Button
                aria-label="صفحه بعد"
                title="صفحه بعد"
                disabled={disabled || nextPage === undefined}
                className="min-h-9 min-w-9"
                onClick={() => {
                  if (nextPage !== undefined) pagination.onPageChange(nextPage)
                }}
                size="icon-lg"
                type="button"
                variant="outline"
              >
                <ChevronLeftIcon aria-hidden="true" />
              </Button>
            </PaginationItem>
            {pagination.kind === "known-total" && pageCount !== undefined && (
              <PaginationItem>
                <Button
                  aria-label="صفحه آخر"
                  title="صفحه آخر"
                  disabled={
                    disabled || pageCount === undefined || page >= pageCount
                  }
                  className="min-h-9 min-w-9"
                  onClick={() => {
                    if (pageCount !== undefined) {
                      pagination.onPageChange(pageCount)
                    }
                  }}
                  size="icon-lg"
                  type="button"
                  variant="outline"
                >
                  <ChevronsLeftIcon aria-hidden="true" />
                </Button>
              </PaginationItem>
            )}
          </PaginationContent>
        </Pagination>
      </div>
    </div>
  )
}
