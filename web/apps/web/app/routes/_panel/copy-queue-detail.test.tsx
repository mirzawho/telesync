import assert from "node:assert/strict"
import { test } from "node:test"
import * as React from "react"
import { renderToStaticMarkup } from "react-dom/server"
import { createMemoryRouter, RouterProvider } from "react-router"

import CopyQueueDetailRoute from "./copy-queue-detail"
import type {
  ChannelCopyItem,
  ChannelCopyOperation,
} from "@/lib/channel-copy-api"

const TestableCopyQueueDetailRoute = CopyQueueDetailRoute as unknown as
  React.ComponentType<{ loaderData: unknown }>

function renderUnknownOperation(
  operation: ChannelCopyOperation,
  items: ChannelCopyItem[] = []
) {
  const loaderData = {
    status: "ok" as const,
    operation,
    items,
    page: 1,
    perPage: 20,
    total: 0,
    totalPages: 0,
    kind: "messages" as const,
  }
  const router = createMemoryRouter(
    [
      {
        path: "/copy-queues/:operationId",
        element: (
          <TestableCopyQueueDetailRoute loaderData={loaderData} />
        ),
      },
    ],
    { initialEntries: ["/copy-queues/copy-123"] }
  )
  return renderToStaticMarkup(<RouterProvider router={router} />)
}

function unknownOperation(
  counts: Pick<
    ChannelCopyOperation,
    "total_items" | "completed_items" | "failed_items" | "unknown_items"
  >
): ChannelCopyOperation {
  return {
    operation_id: "copy-123",
    status: "unknown",
    range: { kind: "message_ids", start_id: 1 },
    snapshot_max_message_id: 19,
    discovery_complete: true,
    ...counts,
  }
}

test("unknown copy with pending items offers explicit pending-only continuation", () => {
  const markup = renderUnknownOperation(
    unknownOperation({
      total_items: 19,
      completed_items: 3,
      failed_items: 0,
      unknown_items: 1,
    })
  )

  assert.match(markup, /ادامه پیام‌های در انتظار/)
})

test("unknown copy with no pending items does not offer continuation", () => {
  const markup = renderUnknownOperation(
    unknownOperation({
      total_items: 19,
      completed_items: 18,
      failed_items: 0,
      unknown_items: 1,
    })
  )

  assert.doesNotMatch(markup, /ادامه پیام‌های در انتظار/)
})

test("unknown item shows persisted diagnostics and warns it will not be resent", () => {
  const markup = renderUnknownOperation(
    unknownOperation({
      total_items: 1,
      completed_items: 0,
      failed_items: 0,
      unknown_items: 1,
    }),
    [
      {
        source_message_id: 3427,
        message_type: "document",
        status: "unknown",
        error_code: "publish_outcome_unknown",
        error_message: "نتیجه نامشخص",
        diagnostics: {
          trace_id: "0123456789abcdef0123456789abcdef",
          attempt: 1,
          delivery_outcome: "unknown",
          failed_stage: null,
          last_observed_stage: "destination_rpc_request",
          error_origin: "destination_worker_rpc",
          underlying_error_code: "worker_timeout",
          underlying_error_type: "context.deadlineExceededError",
          underlying_error_message: "The worker request timed out.",
          started_at: "2026-12-02T12:00:00Z",
          completed_at: null,
          duration_ms: null,
          stages: [],
          media: {
            type: "document",
            declared_size_bytes: null,
            downloaded_bytes: null,
            uploaded_bytes: null,
          },
          delivery: {
            publish_invocation_started: true,
            publish_request_transmitted: null,
            telegram_response_received: null,
            telegram_acknowledged: null,
            destination_message_id: null,
          },
        },
      },
    ]
  )

  assert.match(markup, /جزئیات عیب‌یابی/)
  assert.match(markup, /worker_timeout/)
  assert.match(markup, /0123456789abcdef0123456789abcdef/)
  assert.match(markup, /این پیام خودکار دوباره ارسال نمی‌شود/)
})

test("historical failed item accurately reports unavailable diagnostics", () => {
  const markup = renderUnknownOperation(
    unknownOperation({
      total_items: 1,
      completed_items: 0,
      failed_items: 1,
      unknown_items: 0,
    }),
    [{ source_message_id: 7, status: "failed", error_code: "publish_failed" }]
  )

  assert.match(markup, /جزئیات عیب‌یابی برای این تلاش تاریخی در دسترس نیست/)
})
