export const DEFAULT_PAGE_SIZE = 20
export const MAX_PAGE_SIZE = 100
export const PAGE_SIZE_OPTIONS = [10, 20, 50, 100] as const

export function readPageSize(raw: string | null): number {
  const value = Number(raw)
  return Number.isInteger(value) && value >= 1 && value <= MAX_PAGE_SIZE
    ? value
    : DEFAULT_PAGE_SIZE
}

export function pageParams(
  current: URLSearchParams,
  page: number,
  pageSize: number
): URLSearchParams {
  const next = new URLSearchParams(current)
  if (page > 1) next.set("page", String(page))
  else next.delete("page")
  if (
    Number.isInteger(pageSize) &&
    pageSize >= 1 &&
    pageSize <= MAX_PAGE_SIZE &&
    pageSize !== DEFAULT_PAGE_SIZE
  ) {
    next.set("per_page", String(pageSize))
  } else {
    next.delete("per_page")
  }
  return next
}

export function pageCorrectionHref(
  url: URL,
  page: number,
  pageSize: number,
  total: number | null,
  totalPages: number | null
): string | null {
  const reportedPages =
    totalPages !== null && Number.isInteger(totalPages) && totalPages > 0
      ? totalPages
      : null
  const derivedPages =
    total !== null &&
    Number.isFinite(total) &&
    total >= 0 &&
    Number.isFinite(pageSize) &&
    pageSize > 0
      ? Math.ceil(total / pageSize)
      : null
  const pageCount = reportedPages ?? derivedPages

  if (pageCount === null) return null

  const lastPage = Math.max(1, pageCount)
  if (page <= lastPage) return null

  const params = new URLSearchParams(url.searchParams)
  if (lastPage === 1) params.delete("page")
  else params.set("page", String(lastPage))

  const query = params.toString()
  return query ? `${url.pathname}?${query}` : url.pathname
}
