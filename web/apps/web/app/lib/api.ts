// The panel's one client for the telesync API.
//
// The panel and API share an origin but not a path prefix. API_BASE is always
// root-relative, regardless of the panel's Vite/router base.

// Every path a caller passes is relative to this API prefix, for example
// "/local/users".
export const API_BASE = "/api/v1"

// apiURL is shared by the JSON client and browser fetches that need to send
// their own headers (for example media and login). The configured endpoint is
// a host/base URL; route paths remain rooted under the API prefix.
export function apiURL(
  path: string,
  fallbackOrigin = typeof window === "undefined"
    ? "http://localhost"
    : window.location.origin
): URL {
  const configuredEndpoint =
    typeof window === "undefined"
      ? ""
      : (window.localStorage?.getItem("endpoint") ?? "").trim()
  let origin = fallbackOrigin
  if (configuredEndpoint) {
    const endpoint = new URL(configuredEndpoint)
    if (endpoint.protocol !== "http:" && endpoint.protocol !== "https:") {
      throw new TypeError("localStorage.endpoint must use HTTP or HTTPS")
    }
    origin = endpoint.origin
  }
  return new URL(API_BASE + path, origin)
}

export class ApiError extends Error {
  constructor(
    readonly status: number,
    readonly code: string,
    message: string,
    readonly requestId?: string,
    readonly unknownReplay = false
  ) {
    super(message)
    this.name = "ApiError"
  }

  // isAuthLost: the token is missing, expired, or no longer valid.
  get isAuthLost() {
    return this.status === 401
  }

  get isForbidden() {
    return this.status === 403
  }
}

export type ApiConnectionFailureHandler = (
  message: string,
  code: string
) => void

let apiConnectionFailureHandler: ApiConnectionFailureHandler | undefined
const recentConnectionFailureMessages = new Map<string, number>()

export function setApiConnectionFailureHandler(
  handler: ApiConnectionFailureHandler | undefined
) {
  apiConnectionFailureHandler = handler
}

export function isConnectionError(error: unknown): boolean {
  return (
    error instanceof ApiError &&
    (error.status === 0 ||
      error.status === 408 ||
      error.status === 504 ||
      error.status >= 500 ||
      error.code === "invalid_response")
  )
}

export function isConnectionFailureMessage(message: string): boolean {
  const now = Date.now()
  for (const [value, expiresAt] of recentConnectionFailureMessages) {
    if (expiresAt <= now) recentConnectionFailureMessages.delete(value)
    else if (message.includes(value)) return true
  }
  return false
}

function connectionFailureNotice(error: ApiError) {
  if (error.code === "invalid_response") return "پاسخ سرویس معتبر نبود."
  if (error.status === 0) return "ارتباط با سرویس برقرار نشد."
  return "سرویس موقتاً در دسترس نیست."
}

function notifyConnectionFailure(error: ApiError) {
  if (!isConnectionError(error) || error.code === "aborted") return
  recentConnectionFailureMessages.set(error.message, Date.now() + 15_000)
  apiConnectionFailureHandler?.(connectionFailureNotice(error), error.code)
}

export interface PageMeta {
  request_id?: string
  generated_at?: string
  page?: number
  per_page?: number
  total?: number
  total_pages?: number
  has_more?: boolean
  next_page?: number
}

export interface ApiRequestOptions {
  token?: string | null
  query?: Record<string, string | number | undefined>
  body?: unknown
  // headers carries request headers the client does not set on its own, such
  // as Idempotency-Key on a publishing call.
  headers?: Record<string, string>
  // signal cancels the call; a caller that supersedes a request aborts the old
  // one so a stale answer never lands.
  signal?: AbortSignal
  // Synchronous media publishing can legitimately exceed the ordinary budget.
  // Caller cancellation still applies; this does not make the operation durable.
  noTimeout?: boolean
}

const timeoutMs = 15_000

type AuthLostHandler = (token: string | null | undefined) => void

let authLostHandler: AuthLostHandler | undefined

// The session module installs the browser's session invalidator. Keeping the
// callback here avoids importing session state back into this API client.
export function setAuthLostHandler(handler: AuthLostHandler | undefined) {
  authLostHandler = handler
}

// apiRequest throws ApiError on every failure (a network failure included as
// status 0), so callers tell "the API said no" from "the API is unreachable".
export async function apiRequest<T>(
  method: "GET" | "POST" | "PUT" | "PATCH" | "DELETE",
  path: string,
  options: ApiRequestOptions = {}
): Promise<{ data: T; meta: PageMeta }> {
  const url = apiURL(path)
  for (const [key, value] of Object.entries(options.query ?? {})) {
    if (value !== undefined && value !== "") {
      url.searchParams.set(key, String(value))
    }
  }

  const headers: Record<string, string> = {
    Accept: "application/json",
    ...(options.headers ?? {}),
  }
  if (options.token) {
    headers.Authorization = `Bearer ${options.token}`
  }
  const isFormData =
    typeof FormData !== "undefined" && options.body instanceof FormData
  if (options.body !== undefined && !isFormData) {
    headers["Content-Type"] = "application/json"
  }

  let response: Response
  try {
    response = await fetch(url, {
      method,
      headers,
      body:
        options.body === undefined
          ? undefined
          : isFormData
            ? (options.body as FormData)
            : JSON.stringify(options.body),
      // A caller's signal ends only the request it owns; a superseded search
      // aborts its own and the timeout of a call still running stays intact.
      signal: options.noTimeout
        ? options.signal
        : options.signal
          ? AbortSignal.any([options.signal, AbortSignal.timeout(timeoutMs)])
          : AbortSignal.timeout(timeoutMs),
    })
  } catch (error) {
    if (options.signal?.aborted) {
      throw new ApiError(0, "aborted", "درخواست لغو شد.")
    }
    const apiError = new ApiError(
      0,
      "network_error",
      "ارتباط با سرویس برقرار نشد."
    )
    notifyConnectionFailure(apiError)
    throw apiError
  }

  const text = await response.text()
  let payload: unknown = null
  if (text) {
    try {
      payload = JSON.parse(text)
    } catch {
      const apiError = new ApiError(
        response.status,
        "invalid_response",
        "پاسخ سرویس خوانا نبود."
      )
      notifyConnectionFailure(apiError)
      throw apiError
    }
  }

  if (!response.ok) {
    if (response.status === 401) {
      authLostHandler?.(options.token)
    }
    const error = (
      payload as {
        error?: { code?: string; message?: string; request_id?: string }
      }
    )?.error
    const apiError = new ApiError(
      response.status,
      error?.code ?? "unknown",
      error?.message ?? `سرویس با کد ${response.status} پاسخ داد.`,
      error?.request_id,
      response.headers.get("Idempotent-Outcome") === "unknown"
    )
    notifyConnectionFailure(apiError)
    throw apiError
  }

  const envelope = payload as { data?: unknown; meta?: PageMeta } | null
  return { data: envelope?.data as T, meta: envelope?.meta ?? {} }
}

// errorMessage is the one sentence a page shows for a failed call.
export function errorMessage(
  error: unknown,
  fallback = "بارگذاری ناموفق بود."
): string {
  return error instanceof Error && error.message ? error.message : fallback
}
