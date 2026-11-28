import { redirect } from "react-router"

import { requestURL, strip } from "@/path"
import { ApiError, apiRequest, setAuthLostHandler, type PageMeta } from "./api"
import { ensureAppResource, resetAuthenticatedAppState } from "./app-resources"

// The browser's session: the access token the login issued, and the account it
// names. The token is kept in sessionStorage, which is per tab and gone when
// the tab is; a new tab starts from the login page.
//
// The API is the authority on the token. Current-user data is cached for this
// tab's authenticated session and refreshed when that identity is replaced,
// invalidated after a profile change, or rejected with 401.

const tokenKey = "telesync.panel.token"

interface CurrentUserCache {
  token: string
  generation: number
  request: Promise<Me>
}

let currentUserCache: CurrentUserCache | undefined
let sessionGeneration = 0

export function getToken(): string | null {
  try {
    return window.sessionStorage.getItem(tokenKey)
  } catch {
    return null
  }
}

export function setToken(token: string | null) {
  const previousToken = getToken()
  try {
    if (token) {
      window.sessionStorage.setItem(tokenKey, token)
    } else {
      window.sessionStorage.removeItem(tokenKey)
    }
  } catch {
    // A browser that refuses storage runs the session for this page only.
  }
  if (previousToken !== token) resetAuthenticatedAppState()
  invalidateCurrentUser()
}

export interface Me {
  id: number
  fullname: string
  username: string
  is_active: boolean
  created_at: string
  updated_at: string
  permissions?: { global: string[] }
  access?: {
    channels: boolean
    channels_create?: boolean
    categories: boolean
    users: boolean
    servers: boolean
    stats?: boolean
    stats_all_resources?: boolean
    stats_hardware?: boolean
    // automation is the "automation.view" global permission: the automation
    // area and its histories. A summary that omits the flag grants nothing.
    automation: boolean
  }
}

export interface PanelSession {
  token: string
  me: Me
}

export const LOGIN_REDIRECT_TO = "/login"

// Current-user data belongs to the authenticated session, not to a route or
// selected channel. Call this after a successful operation that changes the
// signed-in user's profile or permissions.
export function invalidateCurrentUser(token?: string) {
  if (token && token !== getToken()) return
  currentUserCache = undefined
  sessionGeneration++
}

setAuthLostHandler((token) => {
  if (token && token === getToken()) setToken(null)
})

function currentUser(token: string): Promise<Me> {
  const generation = sessionGeneration
  if (
    currentUserCache?.token === token &&
    currentUserCache.generation === generation
  ) {
    return currentUserCache.request
  }

  const request = apiRequest<Me>("GET", "/auth/me", { token }).then(
    ({ data }) => data
  )
  const entry = { token, generation, request }
  currentUserCache = entry
  void request.catch(() => {
    if (currentUserCache === entry) currentUserCache = undefined
  })
  return request
}

// requireSession is the guard every page that needs an account calls first,
// in its loader. No token sends the browser straight to the login page. The
// current-user response is cached for the lifetime of this session identity;
// any API 401 clears that identity, while a network failure does not.
//
// The path is the router's own, without the basename (/login, /dashboard):
// react-router adds the basename when it navigates, so a path that already
// carried it would arrive at /admin/admin/....
export async function requireSession(request: Request): Promise<PanelSession> {
  const url = requestURL(request)
  const redirectTo = strip(`${url.pathname}${url.search}`)
  const token = getToken()
  if (!token) {
    throw redirect(
      `${LOGIN_REDIRECT_TO}?next=${encodeURIComponent(redirectTo)}`
    )
  }

  let me: Me
  try {
    me = await currentUser(token)
  } catch (error) {
    if (error instanceof ApiError && error.isAuthLost) {
      const currentToken = getToken()
      if (currentToken && token !== currentToken) {
        return requireSession(request)
      }
      if (token === currentToken) setToken(null)
      throw redirect(
        `${LOGIN_REDIRECT_TO}?expired=1&next=${encodeURIComponent(redirectTo)}`
      )
    }
    throw error
  }
  // Do not let a response for an old session win a race with logout/login or
  // an explicit current-user refresh.
  if (
    token !== getToken() ||
    currentUserCache?.generation !== sessionGeneration
  ) {
    return requireSession(request)
  }
  return { token, me }
}

// listAll follows the API's pagination to one limit, for a view that needs a
// total (the dashboard's counts) rather than one page.
export async function listAll<T>(
  token: string,
  path: string,
  pick: (data: unknown) => T[],
  query: Record<string, string | number | undefined> = {},
  limit = 5
): Promise<{ rows: T[]; meta: PageMeta }> {
  const rows: T[] = []
  let meta: PageMeta = {}
  for (let page = 1; page <= limit; page++) {
    const result = await ensureAppResource<unknown>(token, path, {
      ...query,
      page,
      per_page: 100,
    })
    rows.push(...pick(result.data))
    meta = result.meta
    if (!meta.has_more) {
      break
    }
  }
  return { rows, meta }
}
