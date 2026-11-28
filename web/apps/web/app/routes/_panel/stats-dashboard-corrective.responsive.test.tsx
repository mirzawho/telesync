import assert from "node:assert/strict"
import { test } from "node:test"
import { renderToStaticMarkup } from "react-dom/server"

import { StatsContent } from "./stats"
import type { TelemetryDashboard } from "@/lib/types"

const telemetry = {
  range: "24h",
  summary: {
    uptime_percent: 98.4,
    mean_latency_ms: 82,
    p95_latency_ms: null,
    incident_count: 1,
    error_count: 2,
  },
  series: [
    {
      at: "2026-11-27T10:00:00Z",
      uptime_percent: 100,
      mean_latency_ms: 82,
    },
  ],
  incidents: [],
  errors: [],
  connections: [
    {
      connection_id: "stable-pseudonym",
      label: "حساب آزمایشی",
      live_status: "connected",
      monitoring_status: "fresh",
      history_status: "available",
      quality_status: "good",
      latency_ms: 82,
      last_sample_at: "2026-11-27T10:00:00Z",
      outage_count: 1,
      total_downtime_seconds: 30,
      series: [
        {
          at: "2026-11-27T10:00:00Z",
          uptime_percent: 100,
          mean_latency_ms: 82,
        },
      ],
      incidents: [],
      errors: [{ code: "health_timeout", count: 2 }],
      activity: [],
    },
  ],
} as unknown as TelemetryDashboard

function telegramMarkup() {
  return renderToStaticMarkup(
    <StatsContent
      status="ok"
      range="24h"
      tab="telegram"
      telemetry={telemetry}
      onRefresh={() => undefined}
    />
  )
}

test("Telegram statistics omit global health, recent-problem, and technical sections", () => {
  const html = telegramMarkup()

  assert.doesNotMatch(html, /همه‌چیز درست کار می‌کند/)
  assert.doesNotMatch(html, /مشکلات اخیر/)
  assert.doesNotMatch(html, /جزئیات فنی/)
})

test("Telegram account rows expose compact metrics and an expandable report", () => {
  const html = telegramMarkup()

  for (const label of [
    "تعداد حساب‌ها",
    "حساب‌های متصل",
    "حساب‌های دارای مشکل",
    "پیام‌های ارسال‌شده",
    "خطاهای ثبت‌شده",
    "میانگین زمان پاسخ‌گویی",
    "حساب آزمایشی",
    "نمایش جزئیات",
    "زمان پاسخ‌گویی",
    "پایداری اتصال",
  ]) {
    assert.ok(html.includes(label), `Telegram dashboard is missing ${label}`)
  }
})
