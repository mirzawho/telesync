// The one place Telegram account and login-attempt routes are named.

import { apiRequest, type PageMeta } from "@/lib/api"
import { ensureAppResource, invalidateAppResource } from "@/lib/app-resources"
import { normalizeLoginAttempt } from "@/lib/login-flow"
import type {
  LoginAttempt,
  LoginMethod,
  TelegramAccount,
  TelegramLoginAttempt,
} from "@/lib/types"

const ROOT = "/telegram/accounts"
const LOGIN_ATTEMPTS = "/telegram/login-attempts"

export const accountApi = {
  list: () => `${ROOT}`,
  get: (accountID: string) => `${ROOT}/${encodeURIComponent(accountID)}`,
  stats: (accountID: string) =>
    `${ROOT}/${encodeURIComponent(accountID)}/stats`,
  loginCreate: () => `${LOGIN_ATTEMPTS}`,
  loginStatus: (attemptID: string) =>
    `${LOGIN_ATTEMPTS}/${encodeURIComponent(attemptID)}`,
  loginCode: (attemptID: string) =>
    `${LOGIN_ATTEMPTS}/${encodeURIComponent(attemptID)}/code`,
  loginPassword: (attemptID: string) =>
    `${LOGIN_ATTEMPTS}/${encodeURIComponent(attemptID)}/password`,
  loginCancel: (attemptID: string) =>
    `${LOGIN_ATTEMPTS}/${encodeURIComponent(attemptID)}`,
  disconnect: (accountID: string) =>
    `${ROOT}/${encodeURIComponent(accountID)}/disconnect`,
  logout: (accountID: string) =>
    `${ROOT}/${encodeURIComponent(accountID)}/logout`,
  remove: (accountID: string) => `${ROOT}/${encodeURIComponent(accountID)}`,
  channelDetail: (accountID: string, channelID: string) =>
    `/telegram/accounts/${encodeURIComponent(accountID)}/channels/${encodeURIComponent(channelID)}`,
  channelList: (accountID: string) =>
    `/telegram/accounts/${encodeURIComponent(accountID)}/channels`,
  channelFind: (accountID: string) =>
    `/telegram/accounts/${encodeURIComponent(accountID)}/channels/find`,
  channelJoin: (accountID: string, channelID: string) =>
    `/telegram/accounts/${encodeURIComponent(accountID)}/channels/${encodeURIComponent(channelID)}/join`,
  messageCopy: (accountID: string) =>
    `/telegram/accounts/${encodeURIComponent(accountID)}/messages/copy`,
} as const

// Manual media copies use the synchronous upload deadline policy. Retain the
// caller's operation key and cancellation without aborting at the generic API
// timeout; a lost connection can still leave the publication unresolved.
export function copyAccountMessage(
  accountID: string,
  body: unknown,
  idempotencyKey: string,
  options: { token?: string | null; signal?: AbortSignal } = {}
) {
  return apiRequest("POST", accountApi.messageCopy(accountID), {
    ...options,
    body,
    headers: { "Idempotency-Key": idempotencyKey },
    noTimeout: true,
  })
}

export interface AccountTelegramChannel {
  // Telegram IDs are decimal strings so JavaScript cannot truncate int64 IDs.
  id: string
  title: string
  username?: string
  has_avatar?: boolean
  permissions: {
    new: boolean
    edit: boolean
    delete: boolean
    read: boolean
  }
}

// Load every page because the destination picker searches the account's full
// dialog list locally. A later-page failure remains an error; callers must not
// mistake a partial list for a complete result.
export async function listAccountChannels(
  token: string,
  accountID: string,
  signal?: AbortSignal
): Promise<AccountTelegramChannel[]> {
  const channels: AccountTelegramChannel[] = []
  let page = 1
  for (;;) {
    const { data, meta } = await apiRequest<{
      channels?: AccountTelegramChannel[]
    }>("GET", accountApi.channelList(accountID), {
      token,
      query: { page, per_page: 100, capability: "send" },
      signal,
    })
    if (Array.isArray(data?.channels)) channels.push(...data.channels)
    const nextPage = meta.next_page ?? (meta.has_more ? page + 1 : undefined)
    if (!nextPage || nextPage <= page) return channels
    page = nextPage
  }
}

// StartLoginRequest is what begins one login attempt. `server_key` names the
// server definition; the backend reserves and returns the account identity on
// the attempt, so the client never supplies an account_id. `phone_number` is
// typed by the reader and is used for this attempt only.
export interface StartLoginRequest {
  server_key: string
  method: LoginMethod
  phone_number?: string
}

interface TelegramAccountResponseShape {
  id: string
  server_key: string
  network_type: "telegram" | "custom" | (string & {})
  remote_user_id?: number
  remote_username?: string
  remote_display_name?: string
  phone_masked?: string
  status: TelegramAccount["status"]
  created_at?: string | null
  authorized_at: string | null
  last_connected_at: string | null
  last_error_code?: string
  channels?: number
}

function accountFromResponse(
  account: TelegramAccountResponseShape
): TelegramAccount {
  return {
    id: account.id,
    server_key: account.server_key,
    network_type: account.network_type,
    status: account.status,
    ...(account.created_at !== undefined
      ? { created_at: account.created_at ?? undefined }
      : {}),
    ...(account.remote_user_id !== undefined
      ? { remote_user_id: account.remote_user_id }
      : {}),
    ...(account.remote_username !== undefined
      ? { remote_username: account.remote_username }
      : {}),
    ...(account.remote_display_name !== undefined
      ? { remote_display_name: account.remote_display_name }
      : {}),
    ...(account.phone_masked !== undefined
      ? { phone_number_masked: account.phone_masked }
      : {}),
    ...(account.authorized_at !== undefined
      ? { authorized_at: account.authorized_at }
      : {}),
    ...(account.last_connected_at !== undefined
      ? { last_connected_at: account.last_connected_at }
      : {}),
    ...(account.last_error_code !== undefined
      ? { last_error_code: account.last_error_code }
      : {}),
    ...(account.channels !== undefined ? { channels: account.channels } : {}),
  }
}

export interface AccountListResult {
  accounts: TelegramAccount[]
  meta: PageMeta
}

export interface TelegramAccountStatistics {
  range: "24h" | "7d" | "30d"
  from: string
  to: string
  sends: {
    sent: number
    failed: number
    unknown: number
    pending: number
  }
  connection: {
    samples: number
    connected_samples: number
    collection_from: string | null
  }
}

export async function getAccountStatistics(
  token: string,
  accountID: string,
  range: TelegramAccountStatistics["range"],
  signal?: AbortSignal
): Promise<TelegramAccountStatistics> {
  const { data } = await apiRequest<TelegramAccountStatistics>(
    "GET",
    accountApi.stats(accountID),
    { token, query: { range }, signal }
  )
  return data
}

export async function listMyAccounts(
  token: string,
  signal?: AbortSignal
): Promise<AccountListResult> {
  const response = signal
    ? await apiRequest<{ accounts?: TelegramAccountResponseShape[] }>(
        "GET",
        accountApi.list(),
        { token, signal }
      )
    : await ensureAppResource<{
        accounts?: TelegramAccountResponseShape[]
      }>(token, accountApi.list())
  const { data, meta } = response
  return { accounts: (data?.accounts ?? []).map(accountFromResponse), meta }
}

export async function getMyAccount(
  token: string,
  accountID: string,
  signal?: AbortSignal
): Promise<TelegramAccount> {
  const { data } = await apiRequest<{ account?: TelegramAccountResponseShape }>(
    "GET",
    accountApi.get(accountID),
    { token, signal }
  )
  return accountFromResponse(data.account as TelegramAccountResponseShape)
}

export async function startLogin(
  token: string,
  request: StartLoginRequest,
  signal?: AbortSignal
): Promise<LoginAttempt> {
  const { data } = await apiRequest<{ attempt?: TelegramLoginAttempt }>(
    "POST",
    accountApi.loginCreate(),
    { token, body: request, signal }
  )
  const attempt = normalizeLoginAttempt(data.attempt as TelegramLoginAttempt)
  if (attempt.state === "authorized") {
    invalidateAppResource(token, accountApi.list())
  }
  return attempt
}

export async function loginStatus(
  token: string,
  attemptID: string,
  signal?: AbortSignal
): Promise<LoginAttempt> {
  const { data } = await apiRequest<{ attempt?: TelegramLoginAttempt }>(
    "GET",
    accountApi.loginStatus(attemptID),
    { token, signal }
  )
  const attempt = normalizeLoginAttempt(data.attempt as TelegramLoginAttempt)
  if (attempt.state === "authorized") {
    invalidateAppResource(token, accountApi.list())
  }
  return attempt
}

// submitCode sends the code the reader typed. The code is transient: it is in
// this request and nowhere else.
export async function submitLoginCode(
  token: string,
  attemptID: string,
  code: string,
  signal?: AbortSignal
): Promise<LoginAttempt> {
  const { data } = await apiRequest<{
    attempt?: TelegramLoginAttempt
  }>("POST", accountApi.loginCode(attemptID), {
    token,
    body: { code },
    signal,
  })
  const attempt = normalizeLoginAttempt(data.attempt as TelegramLoginAttempt)
  if (attempt.state === "authorized") {
    invalidateAppResource(token, accountApi.list())
  }
  return attempt
}

// submitPassword sends a 2FA password. The caller clears its own field in the
// same act (see `reduceLogin`'s `submit_password`); this function keeps no copy
// and the body is not logged, not cached and not retried.
export async function submitLoginPassword(
  token: string,
  attemptID: string,
  password: string,
  signal?: AbortSignal
): Promise<LoginAttempt> {
  const { data } = await apiRequest<{
    attempt?: TelegramLoginAttempt
  }>("POST", accountApi.loginPassword(attemptID), {
    token,
    body: { password },
    signal,
  })
  const attempt = normalizeLoginAttempt(data.attempt as TelegramLoginAttempt)
  if (attempt.state === "authorized") {
    invalidateAppResource(token, accountApi.list())
  }
  return attempt
}

export async function cancelLogin(
  token: string,
  attemptID: string,
  signal?: AbortSignal
): Promise<void> {
  await apiRequest("DELETE", accountApi.loginCancel(attemptID), {
    token,
    signal,
  })
}

export async function disconnectAccount(
  token: string,
  accountID: string
): Promise<void> {
  await apiRequest("POST", accountApi.disconnect(accountID), { token })
  invalidateAppResource(token, accountApi.list())
}

export async function logoutAccount(
  token: string,
  accountID: string
): Promise<void> {
  await apiRequest("POST", accountApi.logout(accountID), { token })
  invalidateAppResource(token, accountApi.list())
}

export async function removeAccount(
  token: string,
  accountID: string
): Promise<void> {
  await apiRequest("DELETE", accountApi.remove(accountID), { token })
  invalidateAppResource(token, accountApi.list())
}
