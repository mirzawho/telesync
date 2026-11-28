import assert from "node:assert/strict"
import { test } from "node:test"
import { renderToStaticMarkup } from "react-dom/server"

import { StatsContent } from "./stats"
import type { TelemetryDashboard } from "@/lib/types"

const telemetry = {
  range: "24h",
  summary: {
    uptime_percent: null,
    mean_latency_ms: null,
    p95_latency_ms: null,
    incident_count: 0,
    error_count: 0,
  },
  series: [],
  incidents: [],
  errors: [],
  connections: [
    {
      connection_id: "connection-pseudonym",
      label: "حساب پشتیبان",
      display_name: "نام نمایشی واقعی",
      username: "real_handle",
      server_name: "سرور عملیاتی",
      server_key: "configured-key",
      live_status: "connected",
      monitoring_status: "fresh",
      history_status: "available",
      quality_status: "good",
      latency_ms: 27,
      last_sample_at: "2026-11-28T11:59:00Z",
      availability_percent: 98.635630240692,
      outage_count: 0,
      total_downtime_seconds: 0,
      series: [
        {
          at: "2026-11-28T11:30:00Z",
          uptime_percent: null,
          mean_latency_ms: null,
        },
        {
          at: "2026-11-28T11:45:00Z",
          uptime_percent: 100,
          mean_latency_ms: null,
        },
      ],
      incidents: [],
      errors: [],
      activity: [],
      sends: {
        sent: 7,
        failed: 1,
        unknown: 0,
        pending: 0,
        channel_count: 3,
      },
      message_activity_series: [],
      error_history: [],
    },
  ],
} as unknown as TelemetryDashboard

test("Telegram overview keeps five useful metrics and omits response-time KPI", () => {
  const html = renderToStaticMarkup(
    <StatsContent
      status="ok"
      range="24h"
      tab="telegram"
      telemetry={telemetry}
      onRefresh={() => undefined}
    />
  )

  for (const label of [
    "تعداد حساب‌ها",
    "حساب‌های متصل",
    "حساب‌های دارای مشکل",
    "پیام‌های ارسال‌شده",
    "خطاهای ثبت‌شده",
  ]) {
    assert.ok(html.includes(label), `missing KPI: ${label}`)
  }
  assert.doesNotMatch(html, /میانگین زمان پاسخ‌گویی/)
})

test("collapsed Telegram card identifies its account and server without duplicate metrics", () => {
  const html = renderToStaticMarkup(
    <StatsContent
      status="ok"
      range="24h"
      tab="telegram"
      telemetry={telemetry}
      onRefresh={() => undefined}
    />
  )

  assert.ok(html.includes("نام نمایشی واقعی"))
  assert.ok(html.includes("@real_handle"))
  assert.ok(html.includes("سرور عملیاتی"))
  assert.match(html, /قدیمی ← جدید/)
  assert.doesNotMatch(html, /حساب تلگرام/)
  assert.doesNotMatch(html, /آمار بازهٔ/)
  assert.doesNotMatch(html, /زمان پاسخ‌گویی/)
  assert.doesNotMatch(html, /98[.,]635630240692/)
})
