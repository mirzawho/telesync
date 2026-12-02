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
  source_date?: string
  message_type?: string
  status: string
  attempt_count?: number
  last_attempt_at?: string
  copied_at?: string
  error_code?: string
  error_message?: string
  diagnostics?: PublishingAttemptDiagnostics
}

export interface PublishingAttemptDiagnostics {
  trace_id: string
  attempt: number
  delivery_outcome: "not_attempted" | "not_sent" | "sent" | "unknown" | string
  failed_stage: string | null
  last_observed_stage: string
  error_origin: string | null
  underlying_error_code: string | null
  underlying_error_type: string | null
  underlying_error_message: string | null
  started_at: string
  completed_at: string | null
  duration_ms: number | null
  stages: Array<{
    name: string
    started_at: string
    completed_at: string | null
    duration_ms: number | null
    outcome: string
  }>
  media: {
    type: string
    mime_type?: string
    declared_size_bytes: number | null
    downloaded_bytes: number | null
    uploaded_bytes: number | null
  }
  delivery: {
    publish_invocation_started: boolean | null
    publish_request_transmitted: boolean | null
    telegram_response_received: boolean | null
    telegram_acknowledged: boolean | null
    destination_message_id: number | null
  }
}
export interface ChannelCopyOperation {
  operation_id: string
  status: ChannelCopyStatus
  range: ChannelCopyRange
  source_account_id?: string
  source_local_channel_id?: number
  source_channel_id?: number
  source_channel_title?: string
  destination_account_id?: string
  destination_local_channel_id?: number
  destination_channel_id?: number
  destination_channel_title?: string
  snapshot_max_message_id: number
  discovery_complete?: boolean
  total_items: number
  completed_items: number
  failed_items: number
  unknown_items: number
  created_at?: string
  updated_at?: string
  completed_at?: string
  archived_at?: string
  last_error_code?: string
  next_attempt_at?: string
  items?: ChannelCopyItem[]
}

export async function getCopyItemDiagnostics(
  operationID: string,
  sourceMessageID: number,
  options: { token?: string | null; signal?: AbortSignal } = {}
): Promise<PublishingAttemptDiagnostics[]> {
  const { data } = await apiRequest<PublishingAttemptDiagnostics[]>(
    "GET",
    `${copyJobPath(operationID)}/messages/${sourceMessageID}/diagnostics`,
    { ...options, query: { limit: 20 } }
  )
  return data
}

export interface CopyQueueSummary {
  total: number
  pending: number
  active: number
  paused: number
  completed: number
  completed_with_errors: number
  failed: number
  cancelled: number
}

export interface CopyQueuePage {
  jobs: ChannelCopyOperation[]
  page: number
  perPage: number
  total: number
  totalPages: number
}

export interface CopyQueueItemsPage {
  items: ChannelCopyItem[]
  page: number
  perPage: number
  total: number
  totalPages: number
}

export async function listCopyJobs(
  query: { page?: number; per_page?: number; status?: string; q?: string } = {},
  options: { token?: string | null; signal?: AbortSignal } = {}
): Promise<{
  jobs: ChannelCopyOperation[]
  meta: {
    page?: number
    per_page?: number
    total?: number
    total_pages?: number
  }
}> {
  const { data, meta } = await apiRequest<ChannelCopyOperation[]>(
    "GET",
    "/copy-jobs",
    { ...options, query }
  )
  return { jobs: data, meta }
}

export async function getCopyQueueSummary(
  options: { token?: string | null; signal?: AbortSignal } = {}
): Promise<CopyQueueSummary> {
  const { data } = await apiRequest<CopyQueueSummary>(
    "GET",
    "/copy-jobs/summary",
    options
  )
  return data
}

function copyJobPath(operationID: string): string {
  if (!operationID.trim() || operationID.includes("/"))
    throw new Error("شناسهٔ عملیات معتبر نیست.")
  return `/copy-jobs/${encodeURIComponent(operationID)}`
}

export async function getCopyJob(
  operationID: string,
  options: { token?: string | null; signal?: AbortSignal } = {}
): Promise<ChannelCopyOperation> {
  const { data } = await apiRequest<ChannelCopyOperation>(
    "GET",
    copyJobPath(operationID),
    options
  )
  return data
}

export async function listCopyJobItems(
  operationID: string,
  kind: "messages" | "errors" = "messages",
  query: { page?: number; per_page?: number; status?: string } = {},
  options: { token?: string | null; signal?: AbortSignal } = {}
): Promise<{
  items: ChannelCopyItem[]
  meta: {
    page?: number
    per_page?: number
    total?: number
    total_pages?: number
  }
}> {
  const { data, meta } = await apiRequest<ChannelCopyItem[]>(
    "GET",
    `${copyJobPath(operationID)}/${kind}`,
    { ...options, query }
  )
  return { items: data, meta }
}

export async function controlCopyJob(
  action: "pause" | "resume" | "cancel" | "retry" | "archive",
  operationID: string,
  options: { token?: string | null; signal?: AbortSignal } = {}
): Promise<ChannelCopyOperation> {
  const { data } = await apiRequest<ChannelCopyOperation>(
    "POST",
    `${copyJobPath(operationID)}/${action}`,
    options
  )
  return data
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
