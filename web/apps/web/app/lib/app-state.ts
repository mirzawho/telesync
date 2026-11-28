import * as React from "react"

export interface ResourceSnapshot<T> {
  data: T | undefined
  loading: boolean
  loaded: boolean
  error: unknown | null
  loadedAt: number | null
  stale: boolean
}

interface Entry<T> {
  snapshot: ResourceSnapshot<T>
  inFlight?: Promise<T>
  requestVersion: number
}

export interface ResourceStore<T> {
  ensure(key: string): Promise<T>
  refresh(key: string): Promise<T>
  invalidate(key: string): void
  invalidateWhere(predicate: (key: string) => boolean): void
  get(key: string): ResourceSnapshot<T>
  subscribe(key: string, listener: () => void): () => void
  reset(): void
}

const EMPTY: ResourceSnapshot<never> = Object.freeze({
  data: undefined,
  loading: false,
  loaded: false,
  error: null,
  loadedAt: null,
  stale: true,
})

/**
 * A keyed in-memory resource cache. Callers own stable keys; `ensure` reuses
 * fresh values and deduplicates in-flight work, while `refresh` bypasses
 * freshness. Reset makes late completions inert.
 */
export function createResourceStore<T>(
  load: (key: string) => Promise<T>,
  ttlMs: number | ((key: string) => number),
  now: () => number = Date.now
): ResourceStore<T> {
  const entries = new Map<string, Entry<T>>()
  const listeners = new Map<string, Set<() => void>>()
  let generation = 0

  const ttl = (key: string) =>
    typeof ttlMs === "function" ? ttlMs(key) : ttlMs
  const emit = (key: string) => {
    listeners.get(key)?.forEach((listener) => listener())
  }
  const snapshot = (key: string) => entries.get(key)?.snapshot

  const request = (key: string, force: boolean): Promise<T> => {
    let entry = entries.get(key)
    if (!entry) {
      entry = {
        requestVersion: 0,
        snapshot: {
          data: undefined,
          loading: false,
          loaded: false,
          error: null,
          loadedAt: null,
          stale: true,
        },
      }
      entries.set(key, entry)
    }
    if (entry.inFlight) return entry.inFlight
    const current = entry.snapshot
    const isFresh =
      current.loaded &&
      current.loadedAt !== null &&
      now() - current.loadedAt < ttl(key)
    if (!force && isFresh && !current.stale)
      return Promise.resolve(current.data as T)

    const requestGeneration = generation
    const requestVersion = entry.requestVersion
    entry.snapshot = { ...current, loading: true, error: null }
    emit(key)
    const promise = load(key)
    entry.inFlight = promise
    void promise.then(
      (data) => {
        if (
          generation !== requestGeneration ||
          entries.get(key) !== entry ||
          entry!.requestVersion !== requestVersion
        )
          return
        entry!.snapshot = {
          data,
          loading: false,
          loaded: true,
          error: null,
          loadedAt: now(),
          stale: false,
        }
        entry!.inFlight = undefined
        emit(key)
      },
      (error: unknown) => {
        if (
          generation !== requestGeneration ||
          entries.get(key) !== entry ||
          entry!.requestVersion !== requestVersion
        )
          return
        entry!.snapshot = {
          ...entry!.snapshot,
          loading: false,
          error,
          stale: true,
        }
        entry!.inFlight = undefined
        emit(key)
      }
    )
    return promise
  }

  return {
    ensure: (key) => request(key, false),
    refresh: (key) => request(key, true),
    invalidate(key) {
      const entry = entries.get(key)
      if (!entry) return
      entry.requestVersion++
      entry.inFlight = undefined
      entry.snapshot = { ...entry.snapshot, loading: false, stale: true }
      emit(key)
    },
    invalidateWhere(predicate) {
      for (const key of entries.keys()) {
        if (predicate(key)) this.invalidate(key)
      }
    },
    get(key) {
      return snapshot(key) ?? (EMPTY as ResourceSnapshot<T>)
    },
    subscribe(key, listener) {
      let group = listeners.get(key)
      if (!group) listeners.set(key, (group = new Set()))
      group.add(listener)
      return () => {
        group!.delete(listener)
        if (group!.size === 0) listeners.delete(key)
      }
    },
    reset() {
      generation++
      entries.clear()
      for (const group of listeners.values()) {
        group.forEach((listener) => listener())
      }
    },
  }
}

const AppStateContext = React.createContext<ResourceStore<unknown> | null>(null)

/** Root-level bridge: route navigation keeps this provider mounted. */
export function AppStateProvider({
  store,
  children,
}: {
  store: ResourceStore<unknown>
  children: React.ReactNode
}) {
  return React.createElement(
    AppStateContext.Provider,
    { value: store },
    children
  )
}

export function useAppStateStore(): ResourceStore<unknown> {
  const store = React.useContext(AppStateContext)
  if (!store)
    throw new Error("useAppStateStore must be used within AppStateProvider")
  return store
}

export function useResourceSnapshot<T>(
  store: ResourceStore<T>,
  key: string
): ResourceSnapshot<T> {
  const subscribe = React.useCallback(
    (listener: () => void) => store.subscribe(key, listener),
    [store, key]
  )
  const getSnapshot = React.useCallback(() => store.get(key), [store, key])
  return React.useSyncExternalStore(subscribe, getSnapshot, getSnapshot)
}
