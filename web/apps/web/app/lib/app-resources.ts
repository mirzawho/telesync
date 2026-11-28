import * as React from "react"
import { apiRequest, type PageMeta } from "@/lib/api"
import {
  createResourceStore,
  type ResourceSnapshot,
  type ResourceStore,
  useAppStateStore,
} from "@/lib/app-state"

interface CachedResponse {
  data: unknown
  meta: PageMeta
}

interface ResourceDescriptor {
  token: string
  path: string
  query: Record<string, string | number | undefined>
}

const ttlByPath: Record<string, number> = {
  "/telegram": 5 * 60_000,
  "/telegram/accounts": 60_000,
  "/local/channels": 60_000,
  "/local/categories": 2 * 60_000,
  "/local/wordpress": 5 * 60_000,
  "/local/users": 2 * 60_000,
  "/local/automation": 60_000,
}

function canonicalQuery(
  query: Record<string, string | number | undefined> = {}
): Record<string, string | number | undefined> {
  return Object.fromEntries(
    Object.entries(query)
      .filter(([, value]) => value !== undefined && value !== "")
      .sort(([a], [b]) => a.localeCompare(b))
  )
}

function descriptorFor(key: string): ResourceDescriptor {
  const descriptor = descriptors.get(key)
  if (!descriptor) throw new Error("Resource request was invalidated.")
  return descriptor
}

const descriptors = new Map<string, ResourceDescriptor>()
let activeToken: string | null = null
let sessionGeneration = 0

function ttlForKey(key: string): number {
  const { path } = descriptorFor(key)
  return ttlByPath[path] ?? 60_000
}

async function loadResource(key: string): Promise<CachedResponse> {
  const { token, path, query } = descriptorFor(key)
  return apiRequest<unknown>("GET", path, { token, query })
}

// One browser-session store shared by route loaders and React consumers. Keys
// include an opaque generation plus the complete path/query; bearer tokens are
// kept only in request descriptors and never appear in keys or snapshots.
export const appResourceStore = createResourceStore<CachedResponse>(
  loadResource,
  ttlForKey
)

function keyFor(
  path: string,
  query: Record<string, string | number | undefined> = {}
): string {
  return `${sessionGeneration}:${JSON.stringify({ path, query: canonicalQuery(query) })}`
}

function activateSession(token: string) {
  if (activeToken === token) return
  activeToken = token
  sessionGeneration++
  descriptors.clear()
  appResourceStore.reset()
}

export function resetAuthenticatedAppState() {
  activeToken = null
  sessionGeneration++
  descriptors.clear()
  appResourceStore.reset()
}

export async function ensureAppResource<T>(
  token: string,
  path: string,
  query: Record<string, string | number | undefined> = {}
): Promise<{ data: T; meta: PageMeta }> {
  activateSession(token)
  const key = keyFor(path, query)
  descriptors.set(key, { token, path, query: canonicalQuery(query) })
  try {
    return (await appResourceStore.ensure(key)) as {
      data: T
      meta: PageMeta
    }
  } catch (error) {
    const snapshot = appResourceStore.get(key)
    if (snapshot.loaded && snapshot.data) {
      return snapshot.data as { data: T; meta: PageMeta }
    }
    throw error
  }
}

export async function refreshAppResource<T>(
  token: string,
  path: string,
  query: Record<string, string | number | undefined> = {}
): Promise<{ data: T; meta: PageMeta }> {
  activateSession(token)
  const key = keyFor(path, query)
  descriptors.set(key, { token, path, query: canonicalQuery(query) })
  return (await appResourceStore.refresh(key)) as { data: T; meta: PageMeta }
}

export function invalidateAppResource(
  token: string,
  path: string,
  query?: Record<string, string | number | undefined>
) {
  if (activeToken !== token) return
  const exact = query === undefined ? undefined : keyFor(path, query)
  appResourceStore.invalidateWhere((key) => {
    if (!key.startsWith(`${sessionGeneration}:`)) return false
    if (exact) return key === exact
    return descriptorFor(key).path === path
  })
}

export function invalidateAppResourcePrefix(token: string, pathPrefix: string) {
  if (activeToken !== token) return
  appResourceStore.invalidateWhere((key) => {
    if (!key.startsWith(`${sessionGeneration}:`)) return false
    return descriptorFor(key).path.startsWith(pathPrefix)
  })
}

export function appResourceKey(
  path: string,
  query: Record<string, string | number | undefined> = {}
): string {
  return keyFor(path, query)
}

export function appResourceSnapshot<T>(
  path: string,
  query: Record<string, string | number | undefined> = {}
): ResourceSnapshot<T> {
  return appResourceStore.get(
    appResourceKey(path, query)
  ) as ResourceSnapshot<T>
}

export function subscribeAppResource(
  path: string,
  query: Record<string, string | number | undefined>,
  listener: () => void
) {
  return appResourceStore.subscribe(appResourceKey(path, query), listener)
}

export function useAppResource<T>(
  path: string,
  query: Record<string, string | number | undefined> = {}
): ResourceSnapshot<{ data: T; meta: PageMeta }> {
  const store = useAppStateStore() as ResourceStore<CachedResponse>
  const key = appResourceKey(path, query)
  const subscribe = React.useCallback(
    (listener: () => void) => store.subscribe(key, listener),
    [key, store]
  )
  const getSnapshot = React.useCallback(
    () =>
      store.get(key) as ResourceSnapshot<{
        data: T
        meta: PageMeta
      }>,
    [key, store]
  )
  return React.useSyncExternalStore(subscribe, getSnapshot, getSnapshot)
}

function useDomainResource<T>(
  token: string,
  path: string,
  query: Record<string, string | number | undefined> = {}
) {
  const normalizedQuery = canonicalQuery(query)
  const queryKey = JSON.stringify(normalizedQuery)
  const stableQuery = React.useMemo(() => normalizedQuery, [queryKey])
  const snapshot = useAppResource<T>(path, stableQuery)
  const ensure = React.useCallback(
    () => ensureAppResource<T>(token, path, stableQuery),
    [token, path, stableQuery]
  )
  const refresh = React.useCallback(
    () => refreshAppResource<T>(token, path, stableQuery),
    [token, path, stableQuery]
  )
  const invalidate = React.useCallback(
    () => invalidateAppResource(token, path, stableQuery),
    [token, path, stableQuery]
  )
  return { ...snapshot, ensure, refresh, invalidate }
}

export const useAccounts = (token: string) =>
  useDomainResource<{ accounts?: unknown[] }>(token, "/telegram/accounts")

export const useTelegramServers = (token: string) =>
  useDomainResource<{ servers?: unknown[] }>(token, "/telegram")

export const useChannels = (
  token: string,
  accountID: string,
  query: Record<string, string | number | undefined> = {}
) =>
  useDomainResource<{ channels?: unknown[] }>(
    token,
    `/telegram/accounts/${encodeURIComponent(accountID)}/channels`,
    query
  )

export const useManagedChannels = (
  token: string,
  query: Record<string, string | number | undefined> = {}
) =>
  useDomainResource<{ channels?: unknown[] }>(token, "/local/channels", query)

export const useWordPressSites = (
  token: string,
  query: Record<string, string | number | undefined> = {}
) => useDomainResource<{ sites?: unknown[] }>(token, "/local/wordpress", query)

export const useAdmins = (
  token: string,
  query: Record<string, string | number | undefined> = {}
) => useDomainResource<{ users?: unknown[] }>(token, "/local/users", query)

export const useCategories = (
  token: string,
  query: Record<string, string | number | undefined> = {}
) =>
  useDomainResource<{ categories?: unknown[] }>(
    token,
    "/local/categories",
    query
  )
