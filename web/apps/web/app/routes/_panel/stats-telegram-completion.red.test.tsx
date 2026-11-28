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
      connection_id: "stable-test-account",
      label: "شناسهٔ حساب پشتیبان",
      display_name: "نام واقعی حساب",
      username: "test_account",
      live_status: "connected",
      monitoring_status: "unavailable",
      history_status: "insufficient_history",
      quality_status: "unavailable",
      latency_ms: null,
      last_sample_at: null,
      outage_count: 0,
      total_downtime_seconds: 0,
      series: [],
      incidents: [],
      errors: [],
      activity: [],
    },
  ],
} as unknown as TelemetryDashboard

test("Telegram summary uses a responsive three-column layout and complete shared metric labels", () => {
  const html = renderToStaticMarkup(
    <StatsContent
      status="ok"
      range="24h"
      tab="telegram"
      telemetry={telemetry}
      onRefresh={() => undefined}
    />
  )

  assert.match(html, /grid-cols-1[^"]*sm:grid-cols-2[^"]*lg:grid-cols-3/)
  assert.doesNotMatch(html, /xl:grid-cols-6/)
  assert.doesNotMatch(html, /truncate[^"]*پیام‌های ارسال‌شده/)
})

test("collapsed Telegram account summary identifies the account and omits empty chart messaging", () => {
  const html = renderToStaticMarkup(
    <StatsContent
      status="ok"
      range="24h"
      tab="telegram"
      telemetry={telemetry}
      onRefresh={() => undefined}
    />
  )

  assert.ok(html.includes("نام واقعی حساب"))
  assert.ok(html.includes("@test_account"))
  assert.ok(html.includes("شناسهٔ حساب پشتیبان"))
  assert.ok(html.includes("آخرین بررسی"))
  assert.ok(html.includes("نمایش جزئیات"))
  assert.doesNotMatch(html, /هنوز اندازه‌گیری پاسخ‌گویی ثبت نشده است/)
})
