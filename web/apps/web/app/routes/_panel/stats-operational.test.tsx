import assert from "node:assert/strict"
import { test } from "node:test"
import { renderToStaticMarkup } from "react-dom/server"

import { StatsContent, clientLoader } from "./stats"
import { setToken } from "@/lib/session"
import type { TelemetryDashboard } from "@/lib/types"

const emptyTelemetry = {
  range: "1h",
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
}

test("the stats loader is available without stats.view", async () => {
  const calls: string[] = []
  const storage = new Map<string, string>([
    ["telesync.panel.token", "stats-token"],
  ])
  ;(globalThis as Record<string, unknown>).window = {
    location: { origin: "http://panel.test" },
    sessionStorage: {
      getItem: (key: string) => storage.get(key) ?? null,
      setItem: (key: string, value: string) => void storage.set(key, value),
      removeItem: (key: string) => void storage.delete(key),
    },
  }
  setToken(null)
  setToken("stats-token")
  ;(globalThis as Record<string, unknown>).fetch = async (input: unknown) => {
    const url = new URL(String(input), "http://panel.test")
    calls.push(url.pathname)
    if (url.pathname === "/api/v1/auth/me") {
      return new Response(
        JSON.stringify({
          data: {
            id: 1,
            fullname: "مدیر",
            username: "stats-reader",
            is_active: true,
            created_at: "",
            updated_at: "",
            access: {
              channels: false,
              categories: false,
              users: false,
              servers: false,
              stats: false,
            },
          },
        }),
        { headers: { "Content-Type": "application/json" } }
      )
    }
    return new Response(
      JSON.stringify({ data: { telemetry: emptyTelemetry }, meta: {} }),
      { headers: { "Content-Type": "application/json" } }
    )
  }

  const result = await clientLoader({
    request: new Request("http://panel.test/stats?range=1h"),
  } as never)

  assert.equal(result.status, "ok")
  assert.ok(calls.includes("/api/v1/local/stats/telemetry"))
})

test("insufficient history keeps the account and current status visible without inventing measurements", () => {
  const telemetry = {
    ...emptyTelemetry,
    connections: [
      {
        connection_id: "opaque-connection-1",
        label: "اتصال اصلی",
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

  const html = renderToStaticMarkup(
    <StatsContent
      status="ok"
      range="1h"
      tab="telegram"
      telemetry={telemetry}
      onRefresh={() => undefined}
    />
  )

  assert.ok(
    html.includes("اتصال اصلی"),
    "the connection is missing from the empty state"
  )
  assert.ok(html.includes("متصل"), "the live connected state is not visible")
  assert.ok(
    html.includes("هنوز اندازه‌گیری پاسخ‌گویی ثبت نشده است"),
    "the card does not explain that response measurements are unavailable"
  )
  assert.doesNotMatch(html, /کیفیت اتصال|P95|نمونه‌برداری/)
  assert.doesNotMatch(
    html,
    /owner_user_id|server_key|phone_number|last_error|RPC|P95|نمونه‌برداری|Telemetry/
  )
})

test("healthy account card shows its current status without global health copy", () => {
  const telemetry = {
    ...emptyTelemetry,
    connections: [
      {
        connection_id: "opaque-primary",
        label: "اتصال اصلی",
        live_status: "connected",
        monitoring_status: "fresh",
        history_status: "available",
        quality_status: "good",
        latency_ms: 82,
        last_sample_at: "2026-11-26T11:59:52Z",
        outage_count: 0,
        total_downtime_seconds: 0,
        last_outage: null,
        series: [],
        incidents: [],
        errors: [],
        activity: [],
      },
    ],
  } as unknown as TelemetryDashboard

  const html = renderToStaticMarkup(
    <StatsContent
      status="ok"
      range="1h"
      tab="telegram"
      telemetry={telemetry}
      onRefresh={() => undefined}
    />
  )

  for (const text of [
    "اتصال اصلی",
    "متصل",
    "آخرین بررسی",
    "زمان پاسخ‌گویی",
    "پایداری اتصال",
  ]) {
    assert.ok(html.includes(text), `healthy view is missing ${text}`)
  }
  assert.doesNotMatch(html, /همه‌چیز درست کار می‌کند|مشکلات اخیر|جزئیات فنی/)
  assert.doesNotMatch(
    html,
    /RPC|P95|میانگین تأخیر|نمونه‌برداری|health_timeout|worker_unavailable/
  )
})

test("account cards identify connected and disconnected accounts independently", () => {
  const telemetry = {
    ...emptyTelemetry,
    connections: [
      {
        connection_id: "opaque-primary",
        label: "official",
        live_status: "connected",
        monitoring_status: "fresh",
        history_status: "available",
        quality_status: "good",
        latency_ms: 82,
        last_sample_at: "2026-11-26T11:59:52Z",
        outage_count: 0,
        total_downtime_seconds: 0,
        last_outage: null,
        series: [],
        incidents: [],
        errors: [],
        activity: [],
      },
      {
        connection_id: "opaque-backup",
        label: "backup",
        live_status: "disconnected",
        monitoring_status: "fresh",
        history_status: "available",
        quality_status: "unstable",
        latency_ms: null,
        last_sample_at: "2026-11-26T11:59:52Z",
        disconnected_since: "2026-11-26T11:53:00Z",
        outage_count: 2,
        total_downtime_seconds: 480,
        last_outage: {
          started_at: "2026-11-26T11:53:00Z",
          recovered_at: null,
          duration_seconds: 300,
        },
        series: [],
        incidents: [
          {
            started_at: "2026-11-26T11:48:00Z",
            recovered_at: "2026-11-26T11:51:00Z",
            duration_seconds: 180,
          },
          {
            started_at: "2026-11-26T11:53:00Z",
            recovered_at: null,
            duration_seconds: 300,
          },
        ],
        errors: [{ code: "health_timeout", count: 1 }],
        activity: [
          {
            type: "state_transition",
            at: "2026-11-26T11:53:00Z",
            from_state: "connected",
            to_state: "disconnected",
          },
        ],
      },
    ],
  } as unknown as TelemetryDashboard

  const html = renderToStaticMarkup(
    <StatsContent
      status="ok"
      range="24h"
      tab="telegram"
      telemetry={telemetry}
      onRefresh={() => undefined}
    />
  )

  for (const text of ["backup", "official", "قطع شده", "متصل"]) {
    assert.ok(html.includes(text), `account cards are missing ${text}`)
  }
  assert.doesNotMatch(html, /اتصال تلگرام مشکل دارد|مشکلات اخیر|جزئیات فنی/)
  assert.doesNotMatch(html, /health_timeout|worker_unavailable|RPC|P95/)
})

test("multiple disconnected accounts do not produce an unsupported global outage claim", () => {
  const telemetry = {
    ...emptyTelemetry,
    connections: ["official", "backup"].map((label) => ({
      connection_id: `opaque-${label}`,
      label,
      live_status: "disconnected",
      monitoring_status: "fresh",
      history_status: "available",
      quality_status: "unavailable",
      latency_ms: null,
      last_sample_at: "2026-11-26T11:59:52Z",
      disconnected_since: "2026-11-26T11:53:00Z",
      outage_count: 1,
      total_downtime_seconds: 300,
      last_outage: {
        started_at: "2026-11-26T11:53:00Z",
        recovered_at: null,
        duration_seconds: 300,
      },
      series: [],
      incidents: [],
      errors: [],
      activity: [],
    })),
  } as unknown as TelemetryDashboard

  const html = renderToStaticMarkup(
    <StatsContent
      status="ok"
      range="1h"
      tab="telegram"
      telemetry={telemetry}
      onRefresh={() => undefined}
    />
  )

  assert.doesNotMatch(html, /اتصال تلگرام قطع است/)
  assert.ok(html.includes("official"))
  assert.ok(html.includes("backup"))
  assert.ok(html.includes("قطع شده"))
})

test("unavailable monitoring is not presented as a Telegram outage", () => {
  const telemetry = {
    ...emptyTelemetry,
    connections: [
      {
        connection_id: "opaque-unavailable",
        label: "اتصال پشتیبان",
        live_status: "worker_unavailable",
        monitoring_status: "unavailable",
        history_status: "insufficient_history",
        quality_status: "unavailable",
        latency_ms: null,
        last_sample_at: null,
        outage_count: 0,
        total_downtime_seconds: 0,
        last_outage: null,
        series: [],
        incidents: [],
        errors: [],
        activity: [],
      },
    ],
  } as unknown as TelemetryDashboard

  const html = renderToStaticMarkup(
    <StatsContent
      status="ok"
      range="1h"
      tab="telegram"
      telemetry={telemetry}
      onRefresh={() => undefined}
    />
  )

  assert.ok(
    html.includes("پاسخ‌گوی اتصال در دسترس نیست"),
    "the unavailable account's current state is not visible"
  )
  assert.ok(html.includes("اتصال پشتیبان"))
  assert.ok(!html.includes("اتصال تلگرام قطع است"))
  assert.doesNotMatch(html, /worker_unavailable|server_key|phone_number/)
})

test("authentication-required status asks for sign-in instead of claiming a Telegram outage", () => {
  const telemetry = {
    ...emptyTelemetry,
    overall_status: "authentication_required",
    connections: [
      {
        connection_id: "opaque-auth",
        label: "اتصال اصلی",
        live_status: "authentication_required",
        monitoring_status: "unavailable",
        history_status: "insufficient_history",
        quality_status: "unavailable",
        latency_ms: null,
        last_sample_at: null,
        outage_count: 0,
        total_downtime_seconds: 0,
        last_outage: null,
        series: [],
        incidents: [],
        errors: [],
        activity: [],
      },
    ],
  } as unknown as TelemetryDashboard

  const html = renderToStaticMarkup(
    <StatsContent
      status="ok"
      range="1h"
      tab="telegram"
      telemetry={telemetry}
      onRefresh={() => undefined}
    />
  )

  assert.ok(html.includes("نیازمند ورود دوباره"))
  assert.doesNotMatch(html, /اتصال تلگرام قطع است|همه‌چیز درست کار می‌کند/)
})
