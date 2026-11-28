import assert from "node:assert/strict"
import { test } from "node:test"

import { renderToStaticMarkup } from "react-dom/server"

import {
  clientLoader,
  refreshTelemetry,
  StatsContent,
  TELEMETRY_RANGES,
  WordPressSummary,
} from "./stats"
import { setToken } from "@/lib/session"
import type {
  TelemetryDashboard,
  TelemetryRange,
  WordPressStatistics,
} from "@/lib/types"

type Call = { path: string; query: string }

const payload = (data: unknown, status = 200) =>
  new Response(
    JSON.stringify(status >= 400 ? { error: data } : { data, meta: {} }),
    {
      status,
      headers: { "Content-Type": "application/json" },
    }
  )

function stubApi(answer: (call: Call) => Response, access = true): Call[] {
  const calls: Call[] = []
  const stored = new Map<string, string>([["telesync.panel.token", "tok"]])
  ;(globalThis as Record<string, unknown>).window = {
    location: { origin: "http://panel.test" },
    sessionStorage: {
      getItem: (key: string) => stored.get(key) ?? null,
      setItem: (key: string, value: string) => void stored.set(key, value),
      removeItem: (key: string) => void stored.delete(key),
    },
  }
  setToken(null)
  setToken("tok")
  ;(globalThis as Record<string, unknown>).fetch = async (input: unknown) => {
    const url = new URL(String(input), "http://panel.test")
    const call = { path: url.pathname, query: url.search }
    calls.push(call)
    if (call.path === "/api/v1/auth/me") {
      return payload({
        id: 1,
        fullname: "مدیر",
        username: "admin",
        is_active: true,
        created_at: "",
        updated_at: "",
        access: {
          channels: true,
          categories: true,
          users: true,
          servers: false,
          stats: access,
          automation: false,
        },
      })
    }
    return answer(call)
  }
  return calls
}

const emptyDashboard = (range: TelemetryRange): TelemetryDashboard => ({
  range,
  overall_status: "no_connections",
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
  connections: [],
})

const sampleDashboard: TelemetryDashboard = {
  range: "1h",
  overall_status: "healthy",
  summary: {
    uptime_percent: 98.5,
    mean_latency_ms: 43,
    p95_latency_ms: 81,
    incident_count: 1,
    error_count: 2,
  },
  series: [
    { at: "2026-11-26T11:00:00Z", uptime_percent: 100, mean_latency_ms: 42 },
    { at: "2026-11-26T11:15:00Z", uptime_percent: null, mean_latency_ms: null },
    { at: "2026-11-26T11:30:00Z", uptime_percent: 95, mean_latency_ms: 44 },
  ],
  incidents: [
    {
      at: "2026-11-26T11:15:00Z",
      count: 1,
      resolved_count: 1,
      unresolved_count: 0,
      duration_seconds: 30,
    },
  ],
  errors: [{ code: "health_timeout", count: 2 }],
  connections: [
    {
      connection_id: "safe-connection",
      label: "اتصال آزمایشی",
      live_status: "connected",
      monitoring_status: "fresh",
      history_status: "available",
      quality_status: "good",
      latency_ms: 43,
      last_sample_at: "2026-11-26T11:59:30Z",
      outage_count: 0,
      total_downtime_seconds: 0,
      last_outage: null,
      series: [
        {
          at: "2026-11-26T11:00:00Z",
          uptime_percent: 100,
          mean_latency_ms: 42,
        },
      ],
      incidents: [],
      errors: [],
      activity: [
        {
          type: "error",
          at: "2026-11-26T11:59:00Z",
          error_code: "health_timeout",
        },
      ],
    },
  ],
}

test("WordPress Statistics renders independent health checks and publish outcomes", () => {
  const statistics: WordPressStatistics = {
    range: "24h",
    from: "2026-11-27T12:00:00Z",
    to: "2026-11-28T12:00:00Z",
    healthy: 1,
    unstable: 0,
    unavailable: 0,
    unknown: 0,
    publish_succeeded: 2,
    publish_failed: 1,
    publish_pending: 0,
    publish_unknown: 0,
    publish_errors: 1,
    sites: [{
      site_id: 7,
      title: "فروشگاه آزمایشی",
      overall_status: "healthy",
      website_status: "healthy",
      public_rest_status: "healthy",
      authentication_status: "healthy",
      permission_status: "unknown",
      network_probe_status: "unsupported",
      sampled_at: "2026-11-28T11:59:00Z",
      publish_succeeded: 2,
      publish_failed: 1,
      publish_pending: 0,
      publish_unknown: 0,
      publish_errors: 1,
      history: [
        { at: "2026-11-28T11:00:00Z", status: "healthy" },
        { at: "2026-11-28T11:59:00Z", status: "healthy" },
      ],
    }],
  }
  const html = renderToStaticMarkup(
    <WordPressSummary statistics={statistics} range="24h" />
  )
  for (const expected of [
    "پایش وردپرس",
    "فروشگاه آزمایشی",
    "REST API",
    "احراز هویت",
    "مجوزها",
    "بررسی شبکه",
    "نتیجهٔ انتشار در بازهٔ انتخاب‌شده",
    "تاریخچهٔ وضعیت سلامت",
  ]) {
    assert.ok(html.includes(expected), `WordPress tab is missing ${expected}`)
  }
})

const request = (url: string) => new Request(`http://panel.test${url}`)

test("the loader requests the selected range for an authenticated user", async () => {
  const calls = stubApi(() => payload({ telemetry: emptyDashboard("7d") }))
  const result = await clientLoader({
    request: request("/stats?range=7d"),
  } as never)

  assert.equal(result.status, "ok")
  assert.equal(result.range, "7d")
  assert.deepEqual(
    calls.filter((call) => call.path === "/api/v1/local/stats/telemetry"),
    [{ path: "/api/v1/local/stats/telemetry", query: "?range=7d" }]
  )
})

test("overview summarizes current service health and links to detail tabs preserving range", () => {
  const telemetry = {
    ...emptyDashboard("24h"),
    overall_status: "unhealthy",
    summary: {
      uptime_percent: 75,
      mean_latency_ms: null,
      p95_latency_ms: null,
      incident_count: 1,
      error_count: 2,
    },
    connections: [
      {
        connection_id: "safe-account",
        label: "حساب نمونه",
        display_name: "کاربر نمونه",
        live_status: "disconnected",
        monitoring_status: "fresh",
        history_status: "available",
        quality_status: "poor",
        availability_percent: 75,
        last_sample_at: "2026-11-28T10:00:00Z",
        outage_count: 1,
        total_downtime_seconds: 60,
        errors: [],
        sends: { sent: 8, failed: 1, unknown: 0, pending: 0 },
        message_activity_series: [],
      },
    ],
  } as unknown as TelemetryDashboard
  const html = renderToStaticMarkup(
    <StatsContent
      status="ok"
      range="24h"
      telemetry={telemetry}
      dashboard={{ wordpress_sites: 2 } as never}
      onRefresh={() => undefined}
    />
  )

  for (const expected of [
    "وضعیت کلی سیستم",
    "اختلال جدی",
    "کاربر نمونه",
    "۸",
    "۱",
    "/admin/stats?tab=telegram&amp;range=24h",
    "/admin/stats?tab=wordpress&amp;range=24h",
  ]) {
    assert.ok(html.includes(expected), `overview is missing ${expected}`)
  }
  assert.doesNotMatch(html, /server-a/)
})

test("overview treats missing hardware as unknown rather than a service failure", () => {
  const html = renderToStaticMarkup(
    <StatsContent
      status="ok"
      range="24h"
      allowHardware
      telemetry={emptyDashboard("24h")}
      hardware={
        {
          range: "24h",
          sampled_at: null,
          current: null,
          series: [],
        } as never
      }
      dashboard={{ wordpress_sites: 0 } as never}
      onRefresh={() => undefined}
    />
  )

  assert.match(html, /وضعیت نامشخص/)
  assert.match(html, /اطلاعات مصرف منابع سخت‌افزاری در دسترس نیست/)
})

test("overview renders only available hardware measurements and comparable send activity", () => {
  const telemetry = {
    ...emptyDashboard("7d"),
    connections: [
      {
        connection_id: "account-one",
        label: "حساب اصلی",
        live_status: "connected",
        monitoring_status: "fresh",
        history_status: "available",
        quality_status: "good",
        last_sample_at: "2026-11-28T10:00:00Z",
        availability_percent: 97.6,
        errors: [],
        sends: { sent: 3, failed: 1, pending: 1, unknown: 0 },
        message_activity_series: [
          { at: "2026-11-28T09:00:00Z", sent: 1, failed: 0 },
          { at: "2026-11-28T10:00:00Z", sent: 2, failed: 1 },
        ],
      },
    ],
  } as unknown as TelemetryDashboard
  const html = renderToStaticMarkup(
    <StatsContent
      status="ok"
      range="7d"
      allowHardware
      telemetry={telemetry}
      hardware={
        {
          range: "7d",
          sampled_at: "2026-11-28T10:00:00Z",
          current: {
            at: "2026-11-28T10:00:00Z",
            cpu_percent: 24,
            memory_used_bytes: 62,
            memory_total_bytes: 100,
            disk_used_bytes: null,
            disk_total_bytes: null,
            network_rx_bytes_per_second: null,
            network_tx_bytes_per_second: null,
          },
          series: [],
        } as never
      }
      dashboard={{ wordpress_sites: 1 } as never}
      onRefresh={() => undefined}
    />
  )

  assert.match(html, /role="progressbar" aria-label="مصرف CPU"/)
  assert.match(html, /۲۴٪/)
  assert.match(html, /۶۲ بایت از ۱۰۰ بایت/)
  assert.match(html, /این شاخص در نمونه موجود نیست/)
  assert.match(html, /وضعیت ارسال پیام تلگرام/)
  assert.match(html, /روند ارسال پیام تلگرام/)
  assert.doesNotMatch(html, /اختلال جدی/)
})

test("the loader defaults to 24h without requiring stats.view", async () => {
  const calls = stubApi(
    () => payload({ telemetry: emptyDashboard("24h") }),
    false
  )
  const result = await clientLoader({ request: request("/stats") } as never)

  assert.equal(result.status, "ok")
  assert.equal(result.range, "24h")
  assert.equal(
    calls.some((call) => call.path === "/api/v1/local/stats/telemetry"),
    true
  )
})

test("manual refresh bypasses the cached response for the selected range", async () => {
  let telemetryRequests = 0
  stubApi((call) => {
    if (call.path === "/api/v1/local/stats/telemetry") telemetryRequests++
    const telemetry = emptyDashboard("1h")
    telemetry.summary.uptime_percent = telemetryRequests === 1 ? 10 : 75
    return payload({ telemetry })
  })
  await clientLoader({ request: request("/stats?range=1h") } as never)
  const refreshed = await refreshTelemetry("tok", "1h")

  assert.equal(telemetryRequests, 2)
  assert.equal(refreshed.summary.uptime_percent, 75)
})

test("loading, empty, error, and unknown states are explicit", () => {
  const loading = renderToStaticMarkup(
    <StatsContent
      status="loading"
      range="24h"
      tab="telegram"
      onRefresh={() => undefined}
    />
  )
  assert.match(loading, /در حال دریافت/)

  const empty = renderToStaticMarkup(
    <StatsContent
      status="ok"
      range="24h"
      tab="telegram"
      telemetry={emptyDashboard("24h")}
      onRefresh={() => undefined}
    />
  )
  assert.match(empty, /حسابی برای نمایش ثبت نشده است/)

  const failed = renderToStaticMarkup(
    <StatsContent
      status="error"
      range="24h"
      tab="telegram"
      message="سرویس در دسترس نیست"
      onRefresh={() => undefined}
    />
  )
  assert.match(failed, /آمار حساب‌های تلگرامی/)
  assert.match(failed, /سرویس در دسترس نیست/)
  assert.match(failed, /تلاش دوباره/)
  assert.match(failed, /data-slot="select-trigger"/)
  assert.doesNotMatch(failed, /<select\b/)

  const unknown = renderToStaticMarkup(
    <StatsContent
      status="ok"
      range="24h"
      tab="telegram"
      telemetry={{
        ...emptyDashboard("24h"),
        series: [
          {
            at: "2026-11-26T12:00:00Z",
            uptime_percent: null,
            mean_latency_ms: null,
          },
        ],
      }}
      onRefresh={() => undefined}
    />
  )
  assert.match(unknown, /حسابی برای نمایش ثبت نشده است/)
})

test("success state shows account KPIs and current status without global diagnostics", () => {
  const html = renderToStaticMarkup(
    <StatsContent
      status="ok"
      range="1h"
      tab="telegram"
      telemetry={sampleDashboard}
      onRefresh={() => undefined}
    />
  )
  for (const text of [
    "حساب‌های تلگرامی",
    "تعداد حساب‌ها",
    "حساب‌های متصل",
    "حساب‌های دارای مشکل",
    "پیام‌های ارسال‌شده",
    "خطاهای ثبت‌شده",
    "اتصال آزمایشی",
    "متصل",
    "نمایش جزئیات",
  ]) {
    assert.ok(html.includes(text), `success view is missing ${text}`)
  }
  assert.doesNotMatch(html, /میانگین زمان پاسخ‌گویی|زمان پاسخ‌گویی/)
  assert.match(html, /aria-label="بازهٔ زمانی"/)
  assert.match(html, /data-slot="select-trigger"/)
  assert.doesNotMatch(html, /<select\b/)
  assert.deepEqual(TELEMETRY_RANGES, ["1h", "6h", "24h", "7d", "30d"])
  assert.match(html, /۱ ساعت/)
  assert.match(html, /قدیمی ← جدید/)
  assert.doesNotMatch(html, /همه‌چیز درست کار می‌کند|مشکلات اخیر|جزئیات فنی/)
  assert.doesNotMatch(html, /P95|میانگین تأخیر|RPC سلامت|نمونه‌برداری/)
  assert.doesNotMatch(html, /account_id|owner_user_id|server_key|last_error/)
})

test("hardware tab renders separate live and historical resource dashboards", () => {
  const html = renderToStaticMarkup(
    <StatsContent
      status="ok"
      range="24h"
      tab="hardware"
      allowHardware
      allowAllResources={false}
      telemetry={emptyDashboard("24h")}
      hardware={{
        range: "24h",
        sampled_at: "2026-11-27T11:59:00Z",
        current: {
          at: "2026-11-27T11:59:00Z",
          cpu_percent: 12,
          memory_used_bytes: 1_200_000_000,
          memory_total_bytes: 4_000_000_000,
          disk_used_bytes: 20_000_000_000,
          disk_total_bytes: 50_000_000_000,
          network_rx_bytes_per_second: 1_200_000,
          network_tx_bytes_per_second: 300_000,
          total_rx_bytes: 5_368_709_120,
          total_tx_bytes: 2_147_483_648,
          total_traffic_bytes: 7_516_192_768,
          tracking_started_at: "2026-11-27T10:00:00Z",
          updated_at: "2026-11-27T11:59:00Z",
        },
        series: [
          {
            at: "2026-11-27T11:59:00Z",
            cpu_percent: 12,
            memory_used_bytes: 1_200_000_000,
            memory_total_bytes: 4_000_000_000,
            disk_used_bytes: 20_000_000_000,
            disk_total_bytes: 50_000_000_000,
            network_rx_bytes_per_second: 1_200_000,
            network_tx_bytes_per_second: 300_000,
          },
        ],
      }}
      onRefresh={() => undefined}
    />
  )

  for (const label of [
    "منابع در لحظه",
    "منابع در بازه زمانی",
    "وضعیت فعلی منابع",
    "خلاصه آماری",
    "CPU",
    "RAM",
    "Disk",
    "Network",
    "ترافیک شبکه",
  ]) {
    assert.ok(html.includes(label), `hardware dashboard is missing ${label}`)
  }
  assert.equal(
    (html.match(/aria-label="بازهٔ تاریخی منابع"/g) ?? []).length,
    1,
    "hardware should have one historical range control"
  )
  assert.equal(
    (html.match(/ترافیک شبکه/g) ?? []).length,
    2,
    "both live and historical network charts should render"
  )
  assert.doesNotMatch(html, /aria-label="بازهٔ زمانی"/)
  assert.doesNotMatch(html, /تاریخچه نمونه‌ها|جدول تاریخچه نمونه‌های سخت‌افزار/)
  assert.doesNotMatch(html, /حافظهٔ در دسترس/)
  assert.doesNotMatch(html, /نمونه‌های ثبت‌شده در/)
})

test("hardware live dashboard shows lifetime network totals independent of history", () => {
  const html = renderToStaticMarkup(
    <StatsContent
      status="ok"
      range="24h"
      tab="hardware"
      allowHardware
      allowAllResources={false}
      telemetry={emptyDashboard("24h")}
      hardware={{
        range: "24h",
        sampled_at: "2026-11-27T11:59:00Z",
        current: {
          at: "2026-11-27T11:59:00Z",
          cpu_percent: 12,
          memory_used_bytes: 1_200_000_000,
          memory_total_bytes: 4_000_000_000,
          disk_used_bytes: 20_000_000_000,
          disk_total_bytes: 50_000_000_000,
          network_rx_bytes_per_second: 1_200_000,
          network_tx_bytes_per_second: 300_000,
          total_rx_bytes: 5_368_709_120,
          total_tx_bytes: 2_147_483_648,
          total_traffic_bytes: 7_516_192_768,
          tracking_started_at: "2026-11-27T10:00:00Z",
          updated_at: "2026-11-27T11:59:00Z",
        },
        series: [],
      }}
      onRefresh={() => undefined}
    />
  )

  for (const text of [
    "مصرف کل ترافیک شبکه",
    "کل دانلود (RX)",
    "کل آپلود (TX)",
    "کل ترافیک",
    "شروع ثبت",
    "۵ گیگابایت",
    "۲ گیگابایت",
    "۷ گیگابایت",
  ]) {
    assert.ok(
      html.includes(text),
      `lifetime traffic section is missing ${text}`
    )
  }
  assert.match(html, /grid-cols-1[^"]*sm:grid-cols-3/)
  assert.match(html, /۲۰۲۶/)
})

test("hardware history loader errors do not suppress the live resource section", () => {
  const html = renderToStaticMarkup(
    <StatsContent
      status="ok"
      range="24h"
      tab="hardware"
      allowHardware
      allowAllResources={false}
      telemetry={emptyDashboard("24h")}
      hardwareError="history unavailable"
      onRefresh={() => undefined}
    />
  )
  assert.match(html, /منابع در لحظه/)
  assert.match(html, /منابع در بازه زمانی/)
  assert.match(html, /history unavailable/)
  assert.doesNotMatch(html, /aria-label="بازهٔ زمانی"/)
})
