import { apiRequest } from "@/lib/api"

export type ChannelCopyRange =
  | { kind: "message_ids"; start_id: number; end_id?: number }
  | { kind: "dates"; start_at: string; end_at?: string }

export interface ChannelCopyRequest {
  destination: { account_id: string; channel_id: string }
  range: ChannelCopyRange
}

export type ChannelCopyStatus =
  | "queued"
  | "running"
  | "retrying"
  | "paused"
  | "completed"
  | "partial_failure"
  | "failed"
  | "unknown"
  | "canceled"
  | (string & {})

export interface ChannelCopyAccepted {
  operation_id: string
  status: ChannelCopyStatus
  status_url: string
  snapshot_max_message_id: number
}

export interface ChannelCopyItem {
  source_message_id: number
  destination_message_id?: number
  status: string
  error_code?: string
}

export interface ChannelCopyOperation {
  operation_id: string
  status: ChannelCopyStatus
  range: ChannelCopyRange
  snapshot_max_message_id: number
  total_items: number
  completed_items: number
  failed_items: number
  unknown_items: number
  last_error_code?: string
  next_attempt_at?: string
  items?: ChannelCopyItem[]
}

function basePath(
  sourceAccountID: string,
  sourceChannelID: string | number
): string {
  const remoteID = String(sourceChannelID)
  if (
    !/^acc_[0-9a-hjkmnp-tv-z]{26}$/.test(sourceAccountID) ||
    !/^[1-9]\d*$/.test(remoteID)
  ) {
    throw new Error("شناسهٔ حساب یا کانال تلگرام معتبر نیست.")
  }
  return `/telegram/accounts/${encodeURIComponent(sourceAccountID)}/channels/${remoteID}/messages/copy`
}

function operationPath(
  sourceAccountID: string,
  sourceChannelID: string | number,
  operationID: string
): string {
  if (!operationID.trim() || operationID.includes("/"))
    throw new Error("شناسهٔ عملیات معتبر نیست.")
  return `${basePath(sourceAccountID, sourceChannelID)}/${encodeURIComponent(operationID)}`
}

export async function createChannelHistoryCopy(
  sourceAccountID: string,
  sourceChannelID: string | number,
  request: ChannelCopyRequest,
  idempotencyKey: string,
  options: { token?: string | null; signal?: AbortSignal } = {}
): Promise<ChannelCopyAccepted> {
  const { data } = await apiRequest<ChannelCopyAccepted>(
    "POST",
    basePath(sourceAccountID, sourceChannelID),
    {
      token: options.token,
      signal: options.signal,
      headers: { "Idempotency-Key": idempotencyKey },
      body: request,
    }
  )
  return data
}

export async function getChannelHistoryCopy(
  sourceAccountID: string,
  sourceChannelID: string | number,
  operationID: string,
  options: { token?: string | null; signal?: AbortSignal } = {}
): Promise<ChannelCopyOperation> {
  const { data } = await apiRequest<ChannelCopyOperation>(
    "GET",
    operationPath(sourceAccountID, sourceChannelID, operationID),
    options
  )
  return data
}

async function controlChannelHistoryCopy(
  action: "pause" | "resume" | "cancel",
  sourceAccountID: string,
  sourceChannelID: string | number,
  operationID: string,
  options: { token?: string | null; signal?: AbortSignal } = {}
): Promise<ChannelCopyOperation> {
  const { data } = await apiRequest<ChannelCopyOperation>(
    "POST",
    `${operationPath(sourceAccountID, sourceChannelID, operationID)}/${action}`,
    options
  )
  return data
}

export const pauseChannelHistoryCopy = (
  sourceAccountID: string,
  sourceChannelID: string | number,
  operationID: string,
  options?: { token?: string | null; signal?: AbortSignal }
) =>
  controlChannelHistoryCopy(
    "pause",
    sourceAccountID,
    sourceChannelID,
    operationID,
    options
  )

export const resumeChannelHistoryCopy = (
  sourceAccountID: string,
  sourceChannelID: string | number,
  operationID: string,
  options?: { token?: string | null; signal?: AbortSignal }
) =>
  controlChannelHistoryCopy(
    "resume",
    sourceAccountID,
    sourceChannelID,
    operationID,
    options
  )

export const cancelChannelHistoryCopy = (
  sourceAccountID: string,
  sourceChannelID: string | number,
  operationID: string,
  options?: { token?: string | null; signal?: AbortSignal }
) =>
  controlChannelHistoryCopy(
    "cancel",
    sourceAccountID,
    sourceChannelID,
    operationID,
    options
  )
