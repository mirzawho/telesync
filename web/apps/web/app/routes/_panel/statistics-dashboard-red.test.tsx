import assert from "node:assert/strict"
import { test } from "node:test"
import { renderToStaticMarkup } from "react-dom/server"

import { StatsContent, clientLoader } from "./stats"
import { setToken } from "@/lib/session"
import type { TelemetryDashboard } from "@/lib/types"

const emptyTelemetry = {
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
  connections: [],
} as unknown as TelemetryDashboard

test("statistics page exposes overview and resource tabs while hiding unauthorized hardware", () => {
  const html = renderToStaticMarkup(
    <StatsContent
      status="ok"
      range="24h"
      telemetry={emptyTelemetry}
      onRefresh={() => undefined}
    />
  )

  for (const label of [
    "آمار",
    "کلی",
    "حساب‌های تلگرامی",
    "سایت‌های وردپرسی",
  ]) {
    assert.ok(html.includes(label), `statistics dashboard is missing ${label}`)
  }
  assert.match(html, /aria-selected="true"[^>]*>کلی<\/button>/)
  assert.doesNotMatch(html, /<button[^>]*>سخت‌افزار<\/button>/)
  assert.doesNotMatch(html, /وضعیت اتصال تلگرام/)
})

test("hardware tab is rendered only when the caller has its independent permission", () => {
  const html = renderToStaticMarkup(
    <StatsContent
      status="ok"
      range="24h"
      tab="hardware"
      allowHardware
      allowAllResources={false}
      telemetry={emptyTelemetry}
      onRefresh={() => undefined}
    />
  )
  assert.match(html, /سخت‌افزار/)
  assert.match(html, /منابع سخت‌افزاری/)
  assert.match(html, /پایش به‌صورت خودکار انجام می‌شود/)
  assert.doesNotMatch(html, /پیکربندی نشده/)
})

test("an authenticated user can open Statistics without either optional permission", async () => {
  const calls: string[] = []
  const storage = new Map<string, string>([
    ["telesync.panel.token", "ordinary-user-token"],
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
  setToken("ordinary-user-token")
  ;(globalThis as Record<string, unknown>).fetch = async (input: unknown) => {
    const url = new URL(String(input), "http://panel.test")
    calls.push(url.pathname)
    if (url.pathname === "/api/v1/auth/me") {
      return new Response(
        JSON.stringify({
          data: {
            id: 9,
            fullname: "کاربر",
            username: "reader",
            is_active: true,
            created_at: "",
            updated_at: "",
            access: { stats: false },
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
    request: new Request("http://panel.test/stats"),
  } as never)

  assert.notEqual(result.status, "forbidden")
  assert.ok(!calls.includes("/api/v1/local/stats/hardware"))
})

test("hardware-only access requests hardware history without widening account access", async () => {
  const storage = new Map<string, string>([
    ["telesync.panel.token", "hardware-only-token"],
  ])
  const calls: string[] = []
  ;(globalThis as Record<string, unknown>).window = {
    location: { origin: "http://panel.test" },
    sessionStorage: {
      getItem: (key: string) => storage.get(key) ?? null,
      setItem: (key: string, value: string) => void storage.set(key, value),
      removeItem: (key: string) => void storage.delete(key),
    },
  }
  setToken(null)
  setToken("hardware-only-token")
  ;(globalThis as Record<string, unknown>).fetch = async (input: unknown) => {
    const url = new URL(String(input), "http://panel.test")
    calls.push(url.pathname)
    if (url.pathname === "/api/v1/auth/me") {
      return new Response(
        JSON.stringify({
          data: {
            id: 10,
            fullname: "کاربر",
            username: "hardware-reader",
            is_active: true,
            created_at: "",
            updated_at: "",
            access: { stats_hardware: true, stats_all_resources: false },
          },
        }),
        { headers: { "Content-Type": "application/json" } }
      )
    }
    if (url.pathname === "/api/v1/local/stats/hardware") {
      return new Response(
        JSON.stringify({
          data: {
            hardware: {
              range: "24h",
              sampled_at: null,
              current: null,
              series: [],
            },
          },
          meta: {},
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
    request: new Request("http://panel.test/stats?tab=hardware"),
  } as never)

  assert.equal(result.status, "ok")
  assert.ok(calls.includes("/api/v1/local/stats/hardware"))
  assert.equal(result.allowAllResources, false)
  assert.equal(result.allowHardware, true)
})
