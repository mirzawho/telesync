import assert from "node:assert/strict"
import { test } from "node:test"
import * as React from "react"
import { renderToStaticMarkup } from "react-dom/server"
import { createMemoryRouter, RouterProvider } from "react-router"

import CopyQueueDetailRoute from "./copy-queue-detail"
import type { ChannelCopyOperation } from "@/lib/channel-copy-api"

const TestableCopyQueueDetailRoute = CopyQueueDetailRoute as unknown as
  React.ComponentType<{ loaderData: unknown }>

function renderUnknownOperation(operation: ChannelCopyOperation) {
  const loaderData = {
    status: "ok" as const,
    operation,
    items: [],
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
