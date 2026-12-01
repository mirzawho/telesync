import * as React from "react"
import { useNavigation, useSearchParams } from "react-router"
import {
  ActivityIcon,
  AlertTriangleIcon,
  CheckCircle2Icon,
  ChevronDownIcon,
  CircleHelpIcon,
  CpuIcon,
  RefreshCwIcon,
  SendIcon,
  ServerIcon,
  XCircleIcon,
} from "lucide-react"
import {
  Area,
  AreaChart,
  Bar,
  BarChart,
  CartesianGrid,
  Cell,
  Line,
  LineChart,
  Pie,
  PieChart,
  ReferenceLine,
  XAxis,
  YAxis,
} from "recharts"

import { PageHeader } from "@/components/page-header"
import {
  TelemetryAccountIdentity,
  telemetryAccountName,
} from "@/components/accounts/telemetry-account-identity"
import { faDateTime, faDigits } from "@/components/persian-digits"
import { StatMetricCard } from "@/components/stat-metric-card"
import { ErrorState, LoadingState } from "@/components/states"
import { ApiError, errorMessage, isConnectionError } from "@/lib/api"
import { ensureAppResource, refreshAppResource } from "@/lib/app-resources"
import { getToken, requireSession } from "@/lib/session"
import { pageMeta, section } from "@/lib/page"
import type {
  DashboardStats,
  HardwareHistoryDashboard,
  HardwareMetricSummary,
  HardwareResourcePoint,
  HardwareStatisticsSummary,
  HardwareResourceDashboard,
  TelemetryConnection,
  TelemetryDashboard,
  TelemetryRange,
  WordPressStatistics,
} from "@/lib/types"
import { Button } from "@workspace/ui/components/button"
import {
  ChartContainer,
  ChartLegend,
  ChartLegendContent,
  ChartTooltip,
  ChartTooltipContent,
} from "@workspace/ui/components/chart"
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from "@workspace/ui/components/collapsible"
import { Badge } from "@workspace/ui/components/badge"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@workspace/ui/components/card"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@workspace/ui/components/select"
import {
  Tabs,
  TabsContent,
  TabsList,
  TabsTrigger,
} from "@workspace/ui/components/tabs"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@workspace/ui/components/table"
import { Skeleton } from "@workspace/ui/components/skeleton"

import type { Route } from "./+types/stats"

export const TELEMETRY_RANGES: readonly TelemetryRange[] = [
  "1h",
  "6h",
  "24h",
  "7d",
  "30d",
]

const RANGE_LABELS: Record<TelemetryRange, string> = {
  "1h": "۱ ساعت",
  "6h": "۶ ساعت",
  "24h": "۲۴ ساعت",
  "7d": "۷ روز",
  "30d": "۳۰ روز",
}

type StatsLoad =
  | {
      status: "ok"
      range: TelemetryRange
      telemetry: TelemetryDashboard
      dashboard?: DashboardStats
      hardware?: HardwareResourceDashboard
      hardwareError?: string
      wordpress?: WordPressStatistics
      wordpressError?: string
      allowAllResources: boolean
      allowHardware: boolean
    }
  | {
      status: "error"
      range: TelemetryRange
      message: string
      dashboard?: DashboardStats
      hardware?: HardwareResourceDashboard
      hardwareError?: string
      wordpress?: WordPressStatistics
      wordpressError?: string
      allowAllResources: boolean
      allowHardware: boolean
    }

export const STATISTICS_TABS = [
  "overview",
  "telegram",
  "wordpress",
  "hardware",
] as const
export type StatisticsTab = (typeof STATISTICS_TABS)[number]

function tabOf(raw: string | null, allowHardware: boolean): StatisticsTab {
  if (!STATISTICS_TABS.includes(raw as StatisticsTab)) return "overview"
  if (raw === "hardware" && !allowHardware) return "overview"
  return raw as StatisticsTab
}

function rangeOf(raw: string | null): TelemetryRange {
  return TELEMETRY_RANGES.includes(raw as TelemetryRange)
    ? (raw as TelemetryRange)
    : "24h"
}

export async function clientLoader({
  request,
}: Route.LoaderArgs): Promise<StatsLoad> {
  const { token, me } = await requireSession(request)
  const range = rangeOf(new URL(request.url).searchParams.get("range"))
  const allowAllResources = me.access?.stats_all_resources === true
  const allowHardware = me.access?.stats_hardware === true
  const [telemetryResult, dashboardResult, hardwareResult, wordpressResult] =
    await Promise.allSettled([
      ensureAppResource<{ telemetry: TelemetryDashboard }>(
        token,
        "/local/stats/telemetry",
        { range }
      ),
      ensureAppResource<{ stats: DashboardStats }>(
        token,
        "/local/stats/dashboard"
      ),
      allowHardware
        ? ensureAppResource<{ hardware: HardwareResourceDashboard }>(
            token,
            "/local/stats/hardware",
            { range }
          )
        : Promise.resolve(null),
      ensureAppResource<{ wordpress: WordPressStatistics }>(
        token,
        "/local/stats/wordpress",
        { range }
      ),
    ])
  for (const result of [telemetryResult, dashboardResult, hardwareResult, wordpressResult]) {
    if (
      result.status === "rejected" &&
      result.reason instanceof ApiError &&
      result.reason.status === 401
    ) {
      throw result.reason
    }
  }
  const dashboard =
    dashboardResult.status === "fulfilled"
      ? dashboardResult.value.data.stats
      : undefined
  const hardware =
    hardwareResult.status === "fulfilled" && hardwareResult.value
      ? hardwareResult.value.data.hardware
      : undefined
  const hardwareError =
    hardwareResult.status === "rejected"
      ? errorMessage(hardwareResult.reason)
      : undefined
  const wordpress =
    wordpressResult.status === "fulfilled"
      ? wordpressResult.value.data.wordpress
      : undefined
  const wordpressError =
    wordpressResult.status === "rejected"
      ? errorMessage(wordpressResult.reason)
      : undefined
  if (telemetryResult.status === "fulfilled") {
    return {
      status: "ok",
      range,
      telemetry: telemetryResult.value.data.telemetry,
      dashboard,
      hardware,
      hardwareError,
      wordpress,
      wordpressError,
      allowAllResources,
      allowHardware,
    }
  }
  return {
    status: "error",
    range,
    message: errorMessage(telemetryResult.reason),
    dashboard,
    hardware,
    hardwareError,
    wordpress,
    wordpressError,
    allowAllResources,
    allowHardware,
  }
}

export async function refreshTelemetry(
  token: string,
  range: TelemetryRange
): Promise<TelemetryDashboard> {
  const response = await refreshAppResource<{ telemetry: TelemetryDashboard }>(
    token,
    "/local/stats/telemetry",
    { range }
  )
  return response.data.telemetry
}

export const meta = () => pageMeta("آمار")
export const handle = section("آمار")

export function ErrorBoundary({ error }: Route.ErrorBoundaryProps) {
  return (
    <div className="flex flex-col gap-6">
      <PageHeader title="آمار" />
      <ErrorState
        title="دریافت وضعیت پایش ناموفق بود"
        message={`${errorMessage(error)} وضعیت تلگرام از این صفحه قابل تأیید نیست.`}
        onRetry={() => window.location.reload()}
      />
    </div>
  )
}

export default function StatsRoute({ loaderData }: Route.ComponentProps) {
  const [searchParams, setSearchParams] = useSearchParams()
  const navigation = useNavigation()
  const [local, setLocal] = React.useState<{
    range: TelemetryRange
    telemetry?: TelemetryDashboard
    hardware?: HardwareResourceDashboard
    message?: string
  }>()
  const [refreshing, setRefreshing] = React.useState(false)
  const range = loaderData.range
  const allowHardware = loaderData.allowHardware
  const tab = tabOf(searchParams.get("tab"), allowHardware)
  React.useEffect(() => setLocal(undefined), [range])

  const changeRange = (next: TelemetryRange) => {
    const params = new URLSearchParams(searchParams)
    params.set("range", next)
    setSearchParams(params)
  }
  const changeTab = (next: string) => {
    if (!STATISTICS_TABS.includes(next as StatisticsTab)) return
    const selected = tabOf(next, allowHardware)
    const params = new URLSearchParams(searchParams)
    params.set("tab", selected)
    setSearchParams(params)
  }

  const refresh = async () => {
    const token = getToken()
    if (!token) {
      setLocal({
        range,
        message: "نشست شما پایان یافته است. دوباره وارد شوید.",
      })
      return
    }
    setRefreshing(true)
    try {
      const telemetryPromise = refreshTelemetry(token, range)
      if (tab === "hardware" && allowHardware) {
        const [nextTelemetry, hardwareResult] = await Promise.all([
          telemetryPromise,
          refreshAppResource<{ hardware: HardwareResourceDashboard }>(
            token,
            "/local/stats/hardware",
            { range }
          ),
        ])
        setLocal({
          range,
          telemetry: nextTelemetry,
          hardware: hardwareResult.data.hardware,
        })
      } else {
        setLocal({ range, telemetry: await telemetryPromise })
      }
    } catch (error) {
      if (!isConnectionError(error)) {
        setLocal({ range, message: errorMessage(error) })
      }
    } finally {
      setRefreshing(false)
    }
  }

  const current = local?.range === range ? local : undefined
  const telemetry =
    current?.telemetry ??
    (loaderData.status === "ok" ? loaderData.telemetry : undefined)
  const dashboard = loaderData.dashboard
  const hardware = current?.hardware ?? loaderData.hardware
  const hardwareError = loaderData.hardwareError
  const message =
    current?.message ??
    (loaderData.status === "error" ? loaderData.message : undefined)
  const status =
    current?.telemetry !== undefined
      ? "ok"
      : navigation.state !== "idle"
        ? "loading"
        : current?.message
          ? loaderData.status === "ok"
            ? "ok"
            : "error"
          : loaderData.status

  return (
    <StatsContent
      status={status}
      range={range}
      tab={tab}
      allowHardware={allowHardware}
      allowAllResources={loaderData.allowAllResources}
      dashboard={dashboard}
      hardware={hardware}
      hardwareError={hardwareError}
      wordpress={loaderData.wordpress}
      wordpressError={loaderData.wordpressError}
      telemetry={telemetry}
      message={message}
      refreshing={refreshing}
      onRefresh={refresh}
      onRangeChange={changeRange}
      onTabChange={changeTab}
    />
  )
}

export function StatsContent({
  status,
  range,
  tab = "overview",
  allowHardware = false,
  allowAllResources = false,
  dashboard,
  hardware,
  hardwareError,
  wordpress,
  wordpressError,
  telemetry,
  message,
  refreshing = false,
  onRefresh,
  onRangeChange,
  onTabChange,
}: {
  status: "loading" | "ok" | "error"
  range: TelemetryRange
  tab?: StatisticsTab
  allowHardware?: boolean
  allowAllResources?: boolean
  dashboard?: DashboardStats
  hardware?: HardwareResourceDashboard
  hardwareError?: string
  wordpress?: WordPressStatistics
  wordpressError?: string
  telemetry?: TelemetryDashboard
  message?: string
  refreshing?: boolean
  onRefresh: () => void
  onRangeChange?: (range: TelemetryRange) => void
  onTabChange?: (tab: string) => void
}) {
  const connections = telemetry?.connections ?? []
  const [expandedAccounts, setExpandedAccounts] = React.useState<Set<string>>(
    () => new Set()
  )

  const toggleAccount = React.useCallback(
    (accountID: string, open: boolean) => {
      setExpandedAccounts((current) => {
        const next = new Set(current)
        if (open) next.add(accountID)
        else next.delete(accountID)
        return next
      })
    },
    []
  )

  return (
    <div className="flex min-w-0 flex-col gap-6" dir="rtl">
      <PageHeader
        title="آمار"
        description="نمای کلی حساب‌های تلگرامی، سایت‌های وردپرسی و منابع سرور."
        actions={
          <div className="flex flex-wrap items-center gap-2">
            {tab !== "hardware" && (
              <>
                <label className="flex items-center gap-2 text-sm">
                  <span>بازهٔ سابقه</span>
                  <Select
                    value={range}
                    onValueChange={(value) =>
                      typeof value === "string" &&
                      onRangeChange?.(rangeOf(value))
                    }
                  >
                    <SelectTrigger
                      aria-label="بازهٔ زمانی"
                      className="min-w-28"
                    >
                      <SelectValue>{RANGE_LABELS[range]}</SelectValue>
                    </SelectTrigger>
                    <SelectContent>
                      {TELEMETRY_RANGES.map((value) => (
                        <SelectItem value={value} key={value}>
                          {RANGE_LABELS[value]}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </label>
                <Button
                  variant="outline"
                  onClick={onRefresh}
                  disabled={refreshing || status === "loading"}
                >
                  <RefreshCwIcon
                    className={refreshing ? "animate-spin" : undefined}
                  />
                  {refreshing ? "در حال تازه‌سازی…" : "به‌روزرسانی"}
                </Button>
              </>
            )}
          </div>
        }
      />

      <Tabs value={tab} onValueChange={onTabChange} dir="rtl">
        <TabsList aria-label="بخش‌های آمار" className="max-w-full">
          <TabsTrigger value="overview">کلی</TabsTrigger>
          <TabsTrigger value="telegram">حساب‌های تلگرامی</TabsTrigger>
          <TabsTrigger value="wordpress">سایت‌های وردپرسی</TabsTrigger>
          {allowHardware && (
            <TabsTrigger value="hardware">سخت‌افزار</TabsTrigger>
          )}
        </TabsList>
        <TabsContent value="overview">
          <OverviewSummary
            dashboard={dashboard}
            telemetry={telemetry}
            hardware={hardware}
            wordpress={wordpress}
            wordpressError={wordpressError}
            allowAllResources={allowAllResources}
            allowHardware={allowHardware}
            range={range}
            telemetryError={status === "error" ? message : undefined}
            hardwareError={hardwareError}
          />
        </TabsContent>
        <TabsContent value="telegram">
          {status === "loading" ? (
            <LoadingState label="در حال دریافت وضعیت اتصال…" />
          ) : status === "error" && !telemetry ? (
            <ErrorState
              title="بارگذاری آمار حساب‌های تلگرامی ناموفق بود"
              message={message ?? "اطلاعات پایش در دسترس نیست."}
              onRetry={onRefresh}
            />
          ) : telemetry ? (
            <div className="flex min-w-0 flex-col gap-5">
              {message && (
                <ErrorState
                  title="به‌روزرسانی آمار حساب‌های تلگرامی ناموفق بود"
                  message={`${message} وضعیت تلگرام را نمی‌توان از این خطا نتیجه گرفت.`}
                  onRetry={onRefresh}
                />
              )}
              <TelegramSummary
                telemetry={telemetry}
                connections={connections}
                rangeLabel={RANGE_LABELS[range]}
              />
              {connections.length === 0 ? (
                <Card>
                  <CardContent className="flex flex-col gap-2 py-6">
                    <h2 className="font-semibold">
                      حسابی برای نمایش ثبت نشده است
                    </h2>
                    <p className="text-sm text-muted-foreground">
                      در حال حاضر حساب تلگرامی قابل‌مشاهده‌ای وجود ندارد.
                    </p>
                  </CardContent>
                </Card>
              ) : (
                <>
                  <section
                    aria-label="وضعیت اتصال‌ها"
                    className="grid min-w-0 gap-3"
                  >
                    {connections.map((connection) => (
                      <ConnectionCard
                        key={connection.connection_id}
                        connection={connection}
                        open={expandedAccounts.has(connection.connection_id)}
                        onOpenChange={(open) =>
                          toggleAccount(connection.connection_id, open)
                        }
                      />
                    ))}
                  </section>
                </>
              )}
            </div>
          ) : null}
        </TabsContent>
        <TabsContent value="wordpress">
          <WordPressSummary
            statistics={wordpress}
            error={wordpressError}
            range={range}
          />
        </TabsContent>
        {allowHardware && (
          <TabsContent value="hardware">
            <HardwareSummary
              dashboard={hardware}
              active={tab === "hardware"}
              initialHistoryError={hardwareError}
            />
          </TabsContent>
        )}
      </Tabs>
    </div>
  )
}

function TelegramSummary({
  telemetry,
  connections,
  rangeLabel,
}: {
  telemetry: TelemetryDashboard
  connections: TelemetryConnection[]
  rangeLabel: string
}) {
  const connected = connections.filter(
    (connection) => connection.live_status === "connected"
  ).length
  const attention = connections.filter(
    (connection) => !["connected", "disabled"].includes(connection.live_status)
  ).length
  const sent =
    connections.length > 0 &&
    connections.every((connection) => connection.sends?.sent != null)
      ? connections.reduce(
          (sum, connection) => sum + (connection.sends?.sent ?? 0),
          0
        )
      : null
  const hasSendHistory = connections.some(
    (connection) => connection.sends?.failed != null
  )
  const sendFailures = connections.reduce(
    (sum, connection) => sum + (connection.sends?.failed ?? 0),
    0
  )
  const telemetryErrorsAvailable =
    telemetry.series.length > 0 ||
    connections.some((connection) => connection.history_status === "available")
  const kpis = [
    { label: "تعداد حساب‌ها", value: connections.length, icon: ActivityIcon },
    { label: "حساب‌های متصل", value: connected, icon: CheckCircle2Icon },
    { label: "حساب‌های دارای مشکل", value: attention, icon: AlertTriangleIcon },
    { label: "پیام‌های ارسال‌شده", value: sent, icon: SendIcon },
    {
      label: "خطاهای ثبت‌شده",
      value:
        telemetryErrorsAvailable || hasSendHistory
          ? telemetry.summary.error_count + sendFailures
          : null,
      icon: XCircleIcon,
    },
  ]

  return (
    <section
      aria-label="خلاصهٔ حساب‌های تلگرامی"
      className="grid min-w-0 grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3"
    >
      {kpis.map(({ label, value, icon: Icon }) => (
        <StatMetricCard
          key={label}
          label={label}
          icon={Icon}
          className="gap-2 py-3"
          labelClassName="text-xs font-normal"
          valueClassName="text-xl font-semibold tabular-nums"
          value={value === null ? "—" : faDigits(value)}
        />
      ))}
      <p className="col-span-full text-xs text-muted-foreground">
        وضعیت اتصال و آخرین بررسی مربوط به اکنون است؛ ارسال‌ها و خطاها مربوط به
        بازهٔ {rangeLabel} هستند.
      </p>
    </section>
  )
}

function HardwareSummary({
  dashboard,
  active,
  initialHistoryError,
}: {
  dashboard?: HardwareResourceDashboard
  active: boolean
  initialHistoryError?: string
}) {
  const [live, setLive] = React.useState<HardwareResourcePoint | null>(null)
  const [liveSeries, setLiveSeries] = React.useState<HardwareResourcePoint[]>(
    []
  )
  const [lastSuccess, setLastSuccess] = React.useState<string | null>(null)
  const [liveError, setLiveError] = React.useState<string | null>(null)
  const [liveLoading, setLiveLoading] = React.useState(true)
  const [liveRefreshing, setLiveRefreshing] = React.useState(false)
  const [historyRange, setHistoryRange] = React.useState<string>("24h")
  const [customFrom, setCustomFrom] = React.useState("")
  const [customTo, setCustomTo] = React.useState("")
  const [appliedCustom, setAppliedCustom] = React.useState<{
    from: string
    to: string
  }>()
  const [history, setHistory] = React.useState<HardwareHistoryDashboard>()
  const [summary, setSummary] = React.useState<HardwareStatisticsSummary>()
  const [historyLoading, setHistoryLoading] = React.useState(true)
  const [historyError, setHistoryError] = React.useState<string | null>(
    initialHistoryError ?? null
  )
  const historyFetchSequence = React.useRef(0)

  const readCurrent = React.useCallback(async (manual = false) => {
    const token = getToken()
    if (!token) {
      setLiveError("نشست شما پایان یافته است. دوباره وارد شوید.")
      setLiveLoading(false)
      return
    }
    if (manual) setLiveRefreshing(true)
    try {
      const result = await refreshAppResource<{
        current: HardwareResourcePoint
      }>(token, "/local/stats/hardware/current")
      const point = result.data.current
      setLive(point)
      setLastSuccess(point.at)
      setLiveError(null)
      setLiveSeries((previous) =>
        [...previous, point]
          .filter((item) => Date.parse(item.at) >= Date.now() - 5 * 60_000)
          .slice(-61)
      )
    } catch (error) {
      setLiveError(errorMessage(error))
    } finally {
      setLiveLoading(false)
      if (manual) setLiveRefreshing(false)
    }
  }, [])

  React.useEffect(() => {
    if (!active) return
    void readCurrent()
    const timer = window.setInterval(() => void readCurrent(), 5_000)
    return () => window.clearInterval(timer)
  }, [active, readCurrent])

  const historyQuery = React.useMemo(
    () =>
      historyRange === "custom" && appliedCustom
        ? { from: appliedCustom.from, to: appliedCustom.to }
        : { range: historyRange },
    [appliedCustom, historyRange]
  )

  const loadHistory = React.useCallback(async () => {
    if (!active || (historyRange === "custom" && !appliedCustom)) return
    const token = getToken()
    if (!token) {
      setHistoryError("نشست شما پایان یافته است. دوباره وارد شوید.")
      setHistoryLoading(false)
      return
    }
    const sequence = ++historyFetchSequence.current
    setHistory(undefined)
    setSummary(undefined)
    setHistoryLoading(true)
    setHistoryError(null)
    const query = { ...historyQuery }
    const [historyResult, summaryResult] = await Promise.allSettled([
      refreshAppResource<{ history: HardwareHistoryDashboard }>(
        token,
        "/local/stats/hardware/history",
        query
      ),
      refreshAppResource<{ summary: HardwareStatisticsSummary }>(
        token,
        "/local/stats/hardware/summary",
        query
      ),
    ])
    if (sequence !== historyFetchSequence.current) return
    let failed = false
    if (historyResult.status === "fulfilled")
      setHistory(historyResult.value.data.history)
    else failed = true
    if (summaryResult.status === "fulfilled")
      setSummary(summaryResult.value.data.summary)
    else failed = true
    setHistoryError(
      failed ? "تاریخچه یا خلاصه منابع دریافت نشد؛ تلاش دوباره کنید." : null
    )
    setHistoryLoading(false)
  }, [active, appliedCustom, historyQuery, historyRange])

  React.useEffect(() => {
    void loadHistory()
    return () => {
      historyFetchSequence.current++
    }
  }, [loadHistory])

  const applyCustomRange = () => {
    const fromDate = new Date(customFrom)
    const toDate = new Date(customTo)
    if (
      !customFrom ||
      !customTo ||
      Number.isNaN(fromDate.getTime()) ||
      Number.isNaN(toDate.getTime()) ||
      fromDate >= toDate ||
      toDate.getTime() - fromDate.getTime() > 30 * 24 * 60 * 60_000
    ) {
      setHistoryError("بازه سفارشی باید معتبر و حداکثر ۳۰ روز باشد.")
      return
    }
    setAppliedCustom({ from: fromDate.toISOString(), to: toDate.toISOString() })
  }
  const data =
    history?.series ??
    (historyRange !== "custom" && dashboard?.range === historyRange
      ? dashboard.series
      : [])
  const current = live ?? dashboard?.current ?? null
  const usableHistory = data.length > 0
  const needsCustomRange = historyRange === "custom" && !appliedCustom
  const currentRows: {
    id: string
    label: string
    used: number | string | null | undefined
    total: number | null | undefined
    unit: "percent" | "bytes" | "rate"
    percent: number | null | undefined
  }[] = [
    {
      id: "cpu",
      label: "پردازنده (CPU)",
      used: current?.cpu_percent,
      total: 100,
      unit: "percent",
      percent: current?.cpu_percent,
    },
    {
      id: "memory",
      label: "حافظه (RAM)",
      used: current?.memory_used_bytes,
      total: current?.memory_total_bytes,
      unit: "bytes",
      percent:
        current?.memory_used_bytes != null &&
        (current.memory_total_bytes ?? 0) > 0
          ? (current.memory_used_bytes / current.memory_total_bytes!) * 100
          : null,
    },
    {
      id: "disk",
      label: "فضای ذخیره‌سازی (Disk)",
      used: current?.disk_used_bytes,
      total: current?.disk_total_bytes,
      unit: "bytes",
      percent:
        current?.disk_used_bytes != null && (current.disk_total_bytes ?? 0) > 0
          ? (current.disk_used_bytes / current.disk_total_bytes!) * 100
          : null,
    },
    {
      id: "network",
      label: "شبکه (Network)",
      used: `${formatBytesRate(current?.network_rx_bytes_per_second)} ↓ / ${formatBytesRate(current?.network_tx_bytes_per_second)} ↑`,
      total: null,
      unit: "rate",
      percent: null,
    },
  ]

  return (
    <div className="flex min-w-0 flex-col gap-4">
      <section
        aria-labelledby="hardware-live-title"
        className="flex flex-col gap-3"
      >
        <Card className="border-0 p-0">
          <CardHeader className="flex flex-row items-center justify-between gap-2 p-0">
            <div>
              <CardTitle id="hardware-live-title">منابع در لحظه</CardTitle>
              <p className="mt-1 text-xs text-muted-foreground">
                به‌روزرسانی خودکار هر ۵ ثانیه
                {lastSuccess
                  ? ` · آخرین دریافت موفق: ${faDateTime(lastSuccess)}`
                  : ""}
              </p>
              <p className="mt-1 text-xs text-muted-foreground">
                آمار شبکه مربوط به رابط‌های غیر loopback در محیط شبکهٔ Telesync
                است؛ در کانتینر، محیط شبکهٔ همان کانتینر.
              </p>
            </div>
            <Button
              variant="outline"
              onClick={() => void readCurrent(true)}
              disabled={liveRefreshing}
            >
              <RefreshCwIcon />
              به‌روزرسانی
            </Button>
          </CardHeader>
          <CardContent className="flex flex-col gap-4 p-0">
            <div
              role="status"
              aria-live="polite"
              className="text-xs text-muted-foreground"
            >
              {liveError
                ? `ارتباط زنده برقرار نیست${live ? "؛ آخرین مقدار معتبر قدیمی است." : "؛ هنوز مقداری دریافت نشده است."}`
                : lastSuccess
                  ? "اتصال زنده برقرار است"
                  : "در انتظار دریافت نخستین وضعیت زنده"}
            </div>
            {liveError && (
              <p role="alert" className="text-sm text-destructive">
                {liveError}
              </p>
            )}
            <section
              className="grid min-w-0 gap-3 lg:grid-cols-2 2xl:grid-cols-4"
              aria-label="نمودارهای زنده منابع"
            >
              <ResourceChartCard title="پردازنده" color={HARDWARE_COLORS.cpu}>
                {liveSeries.length > 0 ? (
                  <ChartContainer
                    config={HARDWARE_CHART_CONFIG}
                    className="h-[180px] min-h-[180px]"
                  >
                    <AreaChart data={liveSeries}>
                      <CartesianGrid vertical={false} />
                      <XAxis
                        dataKey="at"
                        tickFormatter={shortTime}
                        minTickGap={28}
                      />
                      <YAxis
                        domain={[0, 100]}
                        tickFormatter={(value) => `${faDigits(value)}٪`}
                      />
                      <ChartTooltip
                        content={
                          <ChartTooltipContent
                            labelFormatter={(value) =>
                              faDateTime(String(value))
                            }
                            formatter={(value) =>
                              `${faDigits(Number(value).toFixed(1))}٪`
                            }
                          />
                        }
                      />
                      <Area
                        dataKey="cpu_percent"
                        name="پردازنده"
                        stroke="var(--color-cpu)"
                        fill="var(--color-cpu)"
                        fillOpacity={0.16}
                        connectNulls={false}
                        isAnimationActive={false}
                      />
                    </AreaChart>
                  </ChartContainer>
                ) : (
                  <ChartEmpty loading={liveLoading} />
                )}
              </ResourceChartCard>
              <ResourceChartCard title="حافظه" color={HARDWARE_COLORS.memory}>
                {liveSeries.some((point) => point.memory_used_bytes != null) ? (
                  <ChartContainer
                    config={HARDWARE_CHART_CONFIG}
                    className="h-[180px] min-h-[180px]"
                  >
                    <LineChart data={liveSeries}>
                      <CartesianGrid vertical={false} />
                      <XAxis
                        dataKey="at"
                        tickFormatter={shortTime}
                        minTickGap={28}
                      />
                      <YAxis
                        tickFormatter={(value) => compactBytes(Number(value))}
                        width={58}
                      />
                      <ChartTooltip
                        content={
                          <ChartTooltipContent
                            labelFormatter={(value) =>
                              faDateTime(String(value))
                            }
                            formatter={(value) => formatBytes(Number(value))}
                          />
                        }
                      />
                      <Line
                        dataKey="memory_used_bytes"
                        name="حافظه مصرف‌شده"
                        stroke="var(--color-memory)"
                        dot={false}
                        connectNulls={false}
                        isAnimationActive={false}
                      />
                      {current?.memory_total_bytes != null && (
                        <ReferenceLine
                          y={current.memory_total_bytes}
                          stroke="var(--color-memory)"
                          strokeDasharray="4 4"
                        />
                      )}
                    </LineChart>
                  </ChartContainer>
                ) : (
                  <ChartEmpty loading={liveLoading} />
                )}
              </ResourceChartCard>
              <ResourceChartCard
                title="فضای ذخیره‌سازی"
                color={HARDWARE_COLORS.disk}
              >
                {current?.disk_used_bytes != null &&
                current.disk_total_bytes != null &&
                current.disk_total_bytes > 0 ? (
                  <div className="grid h-[180px] grid-cols-[minmax(0,1fr)_minmax(0,1fr)] items-center gap-2">
                    <ChartContainer
                      config={HARDWARE_CHART_CONFIG}
                      className="h-[170px] min-h-[170px]"
                    >
                      <PieChart>
                        <ChartTooltip
                          content={
                            <ChartTooltipContent
                              formatter={(value) => formatBytes(Number(value))}
                            />
                          }
                        />
                        <Pie
                          data={[
                            {
                              name: "مصرف‌شده",
                              value: current.disk_used_bytes,
                            },
                            {
                              name: "در دسترس",
                              value: Math.max(
                                0,
                                current.disk_total_bytes -
                                  current.disk_used_bytes
                              ),
                            },
                          ]}
                          dataKey="value"
                          nameKey="name"
                          innerRadius={48}
                          outerRadius={68}
                          paddingAngle={2}
                          isAnimationActive={false}
                        >
                          <Cell fill="var(--color-disk)" />
                          <Cell fill="var(--muted)" />
                        </Pie>
                      </PieChart>
                    </ChartContainer>
                    <div className="text-sm">
                      <p className="font-semibold">
                        {percentOf(
                          current.disk_used_bytes,
                          current.disk_total_bytes
                        )}
                      </p>
                      <p className="mt-1 text-xs text-muted-foreground">
                        {formatCapacity(
                          current.disk_used_bytes,
                          current.disk_total_bytes
                        )}
                      </p>
                    </div>
                  </div>
                ) : (
                  <ChartEmpty loading={liveLoading} />
                )}
              </ResourceChartCard>
              <ResourceChartCard
                title="ترافیک شبکه"
                color={HARDWARE_COLORS.network}
              >
                {liveSeries.some(
                  (point) =>
                    point.network_rx_bytes_per_second != null ||
                    point.network_tx_bytes_per_second != null
                ) ? (
                  <ChartContainer
                    config={HARDWARE_CHART_CONFIG}
                    className="h-[180px] min-h-[180px]"
                  >
                    <LineChart data={liveSeries}>
                      <CartesianGrid vertical={false} />
                      <XAxis
                        dataKey="at"
                        tickFormatter={shortTime}
                        minTickGap={28}
                      />
                      <YAxis
                        tickFormatter={(value) =>
                          compactBytes(Number(value)) + "/s"
                        }
                        width={68}
                      />
                      <ChartTooltip
                        content={
                          <ChartTooltipContent
                            labelFormatter={(value) =>
                              faDateTime(String(value))
                            }
                            formatter={(value) =>
                              formatBytesRate(Number(value))
                            }
                          />
                        }
                      />
                      <Line
                        dataKey="network_rx_bytes_per_second"
                        name="دریافت (RX)"
                        stroke="var(--color-networkRx)"
                        dot={false}
                        connectNulls={false}
                        isAnimationActive={false}
                      />
                      <Line
                        dataKey="network_tx_bytes_per_second"
                        name="ارسال (TX)"
                        stroke="var(--color-networkTx)"
                        dot={false}
                        strokeDasharray="5 4"
                        connectNulls={false}
                        isAnimationActive={false}
                      />
                      <ChartLegend content={<ChartLegendContent />} />
                    </LineChart>
                  </ChartContainer>
                ) : (
                  <ChartEmpty
                    loading={liveLoading}
                    emptyText="برای نرخ شبکه هنوز دو نمونه معتبر در دسترس نیست."
                  />
                )}
              </ResourceChartCard>
            </section>
            <div className="min-w-0">
              <div className="overflow-x-auto rounded-lg border">
                <Table aria-label="وضعیت فعلی منابع">
                  <TableHeader>
                    <TableRow>
                      <TableHead>منبع</TableHead>
                      <TableHead>مصرف فعلی</TableHead>
                      <TableHead>ظرفیت کل</TableHead>
                      <TableHead>درصد مصرف</TableHead>
                      <TableHead>وضعیت</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {currentRows.map((row) => (
                      <TableRow key={row.id}>
                        <TableCell>
                          <span
                            aria-hidden="true"
                            className="me-2 inline-block size-2 rounded-full align-middle"
                            style={{
                              backgroundColor:
                                HARDWARE_COLORS[
                                  row.id as keyof typeof HARDWARE_COLORS
                                ],
                            }}
                          />
                          {row.label}
                          {row.id === "cpu" && current?.logical_cpus != null ? (
                            <span className="ms-1 text-xs text-muted-foreground">
                              ({faDigits(current.logical_cpus)} هسته)
                            </span>
                          ) : null}
                        </TableCell>
                        <TableCell>
                          {row.used == null
                            ? "—"
                            : row.unit === "percent"
                              ? `${faDigits(Number(row.used).toFixed(1))}٪`
                              : row.unit === "rate"
                                ? row.used
                                : formatBytes(Number(row.used))}
                        </TableCell>
                        <TableCell>
                          {row.total == null
                            ? "—"
                            : row.unit === "percent"
                              ? "۱۰۰٪"
                              : formatBytes(Number(row.total))}
                        </TableCell>
                        <TableCell>
                          {row.percent == null
                            ? "—"
                            : `${faDigits(row.percent.toFixed(1))}٪`}
                        </TableCell>
                        <TableCell>
                          {row.id === "network" ? (
                            <span className="text-muted-foreground">—</span>
                          ) : (
                            <ResourceHealth percent={row.percent} />
                          )}
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              </div>
            </div>
          </CardContent>
        </Card>
      </section>

      <section
        aria-labelledby="hardware-history-title"
        className="flex flex-col gap-3"
      >
        <Card>
          <CardHeader className="flex flex-row flex-wrap items-center justify-between gap-3">
            <div>
              <CardTitle id="hardware-history-title">
                منابع در بازه زمانی
              </CardTitle>
              <p className="mt-1 text-xs text-muted-foreground">
                داده‌های تاریخی مستقل از دریافت زنده
              </p>
            </div>
            <label className="flex items-center gap-2 text-sm">
              <span>بازهٔ تاریخی</span>
              <Select
                value={historyRange}
                onValueChange={(value) => {
                  if (typeof value === "string") {
                    setHistoryRange(value)
                    setAppliedCustom(undefined)
                    setHistory(undefined)
                    setSummary(undefined)
                    setHistoryError(null)
                    if (value === "custom") setHistoryLoading(false)
                  }
                }}
              >
                <SelectTrigger
                  aria-label="بازهٔ تاریخی منابع"
                  className="min-w-32"
                >
                  <SelectValue>
                    {HARDWARE_RANGE_LABELS[historyRange] ?? "بازه سفارشی"}
                  </SelectValue>
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="1h">۱ ساعت اخیر</SelectItem>
                  <SelectItem value="6h">۶ ساعت اخیر</SelectItem>
                  <SelectItem value="12h">۱۲ ساعت اخیر</SelectItem>
                  <SelectItem value="24h">۲۴ ساعت اخیر</SelectItem>
                  <SelectItem value="7d">۷ روز اخیر</SelectItem>
                  <SelectItem value="30d">۳۰ روز اخیر</SelectItem>
                  <SelectItem value="custom">بازه سفارشی</SelectItem>
                </SelectContent>
              </Select>
            </label>
          </CardHeader>
          {historyRange === "custom" && (
            <CardContent className="flex flex-wrap items-end gap-3">
              <label className="grid gap-1 text-xs">
                <span>شروع</span>
                <input
                  type="datetime-local"
                  aria-label="شروع بازه سفارشی"
                  className="h-9 rounded-md border bg-background px-2 text-sm"
                  value={customFrom}
                  onChange={(event) => setCustomFrom(event.target.value)}
                />
              </label>
              <label className="grid gap-1 text-xs">
                <span>پایان</span>
                <input
                  type="datetime-local"
                  aria-label="پایان بازه سفارشی"
                  className="h-9 rounded-md border bg-background px-2 text-sm"
                  value={customTo}
                  onChange={(event) => setCustomTo(event.target.value)}
                />
              </label>
              <Button variant="outline" onClick={applyCustomRange}>
                اعمال بازه
              </Button>
            </CardContent>
          )}
        </Card>
        {historyError && (
          <p role="alert" className="text-sm text-destructive">
            {historyError}
          </p>
        )}
        {historyLoading && !history && !usableHistory && !needsCustomRange ? (
          <div className="grid gap-3 md:grid-cols-2 2xl:grid-cols-4">
            <Skeleton className="h-64" />
            <Skeleton className="h-64" />
            <Skeleton className="h-64" />
            <Skeleton className="h-64" />
          </div>
        ) : historyError && !history ? (
          <Card>
            <CardContent className="py-6 text-sm text-muted-foreground">
              داده‌های تاریخی بارگذاری نشدند؛ پس از بازیابی اتصال دوباره تلاش
              کنید.
            </CardContent>
          </Card>
        ) : usableHistory ? (
          <section
            className="grid min-w-0 gap-3 lg:grid-cols-2 2xl:grid-cols-4"
            aria-label="نمودارهای تاریخی منابع"
          >
            <ResourceChartCard
              title="مصرف پردازنده"
              color={HARDWARE_COLORS.cpu}
            >
              <HistoryLineChart
                points={data}
                dataKey="cpu_percent"
                name="پردازنده"
                unit="percent"
                color="var(--color-cpu)"
              />
            </ResourceChartCard>
            <ResourceChartCard
              title="مصرف حافظه"
              color={HARDWARE_COLORS.memory}
            >
              <HistoryLineChart
                points={data}
                dataKey="memory_used_bytes"
                name="حافظه مصرف‌شده"
                unit="bytes"
                color="var(--color-memory)"
                reference={current?.memory_total_bytes}
              />
            </ResourceChartCard>
            <ResourceChartCard
              title="مصرف فضای ذخیره‌سازی"
              color={HARDWARE_COLORS.disk}
            >
              <HistoryLineChart
                points={data}
                dataKey="disk_used_bytes"
                name="فضای مصرف‌شده"
                unit="bytes"
                color="var(--color-disk)"
              />
            </ResourceChartCard>
            <ResourceChartCard
              title="ترافیک شبکه"
              color={HARDWARE_COLORS.network}
            >
              {data.some(
                (point) =>
                  point.network_rx_bytes_per_second != null ||
                  point.network_tx_bytes_per_second != null
              ) ? (
                <NetworkHistoryChart points={data} />
              ) : (
                <ChartEmpty
                  loading={historyLoading}
                  emptyText="هنوز نمونه تاریخی معتبر شبکه برای این بازه ثبت نشده است."
                />
              )}
            </ResourceChartCard>
          </section>
        ) : (
          <Card>
            <CardContent className="py-6 text-sm text-muted-foreground">
              {needsCustomRange
                ? "برای مشاهدهٔ بازهٔ سفارشی، زمان شروع و پایان را وارد و اعمال کنید."
                : historyLoading
                  ? "در حال دریافت تاریخچه…"
                  : "برای این بازه نمونه تاریخی ثبت نشده است."}
            </CardContent>
          </Card>
        )}
        <Card>
          <CardHeader>
            <CardTitle>خلاصه آماری بازه</CardTitle>
          </CardHeader>
          <CardContent className="overflow-x-auto">
            <Table aria-label="خلاصه آماری مصرف منابع">
              <TableHeader>
                <TableRow>
                  <TableHead>منبع</TableHead>
                  <TableHead>حداقل مصرف</TableHead>
                  <TableHead>میانگین مصرف</TableHead>
                  <TableHead>حداکثر مصرف</TableHead>
                  <TableHead>آخرین مقدار</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                <SummaryRow
                  label="پردازنده"
                  value={summary?.cpu}
                  unit="percent"
                  color={HARDWARE_COLORS.cpu}
                />
                <SummaryRow
                  label="حافظه"
                  value={summary?.memory_used_bytes}
                  unit="bytes"
                  color={HARDWARE_COLORS.memory}
                />
                <SummaryRow
                  label="فضای ذخیره‌سازی"
                  value={summary?.disk_used_bytes}
                  unit="bytes"
                  color={HARDWARE_COLORS.disk}
                />
                <SummaryRow
                  label="دریافت شبکه (RX)"
                  value={summary?.network_rx_bytes_per_second}
                  unit="rate"
                  color={HARDWARE_COLORS.network}
                />
                <SummaryRow
                  label="ارسال شبکه (TX)"
                  value={summary?.network_tx_bytes_per_second}
                  unit="rate"
                  color="var(--chart-5)"
                />
              </TableBody>
            </Table>
          </CardContent>
        </Card>
      </section>
    </div>
  )
}

const HARDWARE_COLORS = {
  cpu: "var(--chart-1)",
  memory: "var(--chart-2)",
  disk: "var(--chart-3)",
  network: "var(--chart-4)",
}
const HARDWARE_CHART_CONFIG = {
  cpu: { label: "پردازنده", color: HARDWARE_COLORS.cpu },
  memory: { label: "حافظه", color: HARDWARE_COLORS.memory },
  disk: { label: "فضای ذخیره‌سازی", color: HARDWARE_COLORS.disk },
  networkRx: { label: "دریافت شبکه (RX)", color: HARDWARE_COLORS.network },
  networkTx: { label: "ارسال شبکه (TX)", color: "var(--chart-5)" },
} as const
const HARDWARE_RANGE_LABELS: Record<string, string> = {
  "1h": "۱ ساعت اخیر",
  "6h": "۶ ساعت اخیر",
  "12h": "۱۲ ساعت اخیر",
  "24h": "۲۴ ساعت اخیر",
  "7d": "۷ روز اخیر",
  "30d": "۳۰ روز اخیر",
  custom: "بازه سفارشی",
}

function ResourceChartCard({
  title,
  color,
  children,
}: {
  title: string
  color: string
  children: React.ReactNode
}) {
  return (
    <Card className="min-w-0 gap-2">
      <CardHeader className="pb-1">
        <CardTitle className="flex items-center gap-2 text-sm">
          <span
            className="size-2 rounded-full"
            style={{ backgroundColor: color }}
          />
          {title}
        </CardTitle>
      </CardHeader>
      <CardContent>{children}</CardContent>
    </Card>
  )
}

function ChartEmpty({
  loading,
  emptyText = "دادهٔ قابل‌نمایش موجود نیست",
}: {
  loading: boolean
  emptyText?: string
}) {
  return (
    <div className="grid h-[180px] place-items-center text-xs text-muted-foreground">
      {loading ? <Skeleton className="h-32 w-full" /> : emptyText}
    </div>
  )
}

function HistoryLineChart({
  points,
  dataKey,
  name,
  unit,
  color,
  reference,
}: {
  points: HardwareResourcePoint[]
  dataKey: "cpu_percent" | "memory_used_bytes" | "disk_used_bytes"
  name: string
  unit: "percent" | "bytes"
  color: string
  reference?: number | null
}) {
  return (
    <ChartContainer
      config={HARDWARE_CHART_CONFIG}
      className="h-[220px] min-h-[220px]"
    >
      <LineChart data={points}>
        <CartesianGrid vertical={false} />
        <XAxis dataKey="at" tickFormatter={shortTime} minTickGap={30} />
        <YAxis
          domain={unit === "percent" ? [0, 100] : ["auto", "auto"]}
          tickFormatter={(value) =>
            unit === "percent"
              ? `${faDigits(value)}٪`
              : compactBytes(Number(value))
          }
          width={unit === "percent" ? 42 : 58}
        />
        <ChartTooltip
          content={
            <ChartTooltipContent
              labelFormatter={(value) => faDateTime(String(value))}
              formatter={(value) =>
                unit === "percent"
                  ? `${faDigits(Number(value).toFixed(1))}٪`
                  : formatBytes(Number(value))
              }
            />
          }
        />
        {reference != null && (
          <ReferenceLine y={reference} stroke={color} strokeDasharray="4 4" />
        )}
        <Line
          dataKey={dataKey}
          name={name}
          stroke={color}
          dot={false}
          connectNulls={false}
          isAnimationActive={false}
        />
      </LineChart>
    </ChartContainer>
  )
}

function NetworkHistoryChart({ points }: { points: HardwareResourcePoint[] }) {
  return (
    <ChartContainer
      config={HARDWARE_CHART_CONFIG}
      className="h-[220px] min-h-[220px]"
    >
      <LineChart data={points}>
        <CartesianGrid vertical={false} />
        <XAxis dataKey="at" tickFormatter={shortTime} minTickGap={30} />
        <YAxis
          domain={[0, "auto"]}
          tickFormatter={(value) => formatBytesRate(Number(value))}
          width={68}
        />
        <ChartTooltip
          content={
            <ChartTooltipContent
              labelFormatter={(value) => faDateTime(String(value))}
              formatter={(value) => formatBytesRate(Number(value))}
            />
          }
        />
        <Line
          dataKey="network_rx_bytes_per_second"
          name="دریافت (RX)"
          stroke="var(--color-networkRx)"
          dot={false}
          connectNulls={false}
          isAnimationActive={false}
        />
        <Line
          dataKey="network_tx_bytes_per_second"
          name="ارسال (TX)"
          stroke="var(--color-networkTx)"
          dot={false}
          strokeDasharray="5 4"
          connectNulls={false}
          isAnimationActive={false}
        />
        <ChartLegend content={<ChartLegendContent />} />
      </LineChart>
    </ChartContainer>
  )
}

function SummaryRow({
  label,
  value,
  unit,
  color,
}: {
  label: string
  value?: HardwareMetricSummary
  unit: "percent" | "bytes" | "rate"
  color: string
}) {
  const render = (number?: number | null) =>
    number == null
      ? "—"
      : unit === "percent"
        ? `${faDigits(number.toFixed(1))}٪`
        : unit === "rate"
          ? formatBytesRate(number)
          : formatBytes(number)
  return (
    <TableRow>
      <TableCell>
        <span
          aria-hidden="true"
          className="me-2 inline-block size-2 rounded-full align-middle"
          style={{ backgroundColor: color }}
        />
        {label}
      </TableCell>
      <TableCell>{render(value?.minimum)}</TableCell>
      <TableCell>{render(value?.average)}</TableCell>
      <TableCell>{render(value?.maximum)}</TableCell>
      <TableCell>{render(value?.latest)}</TableCell>
    </TableRow>
  )
}

function ResourceHealth({ percent }: { percent?: number | null }) {
  if (percent == null) return <Badge variant="secondary">ناموجود</Badge>
  const state = percent >= 90 ? "بحرانی" : percent >= 70 ? "مصرف بالا" : "عادی"
  const variant =
    percent >= 90 ? "destructive" : percent >= 70 ? "secondary" : "outline"
  return <Badge variant={variant}>{state}</Badge>
}

function shortTime(value: string) {
  const date = new Date(value)
  return Number.isNaN(date.getTime())
    ? ""
    : faDigits(
        date.toLocaleTimeString("fa-IR", { hour: "2-digit", minute: "2-digit" })
      )
}

function compactBytes(value: number) {
  return formatBytes(value).replaceAll(" ", "")
}

function formatBytesRate(value: number | null | undefined): string {
  if (value == null || !Number.isFinite(value) || value < 0) return "—"
  const units = ["B/s", "KB/s", "MB/s", "GB/s"]
  let amount = value
  let unit = 0
  while (amount >= 1024 && unit < units.length - 1) {
    amount /= 1024
    unit++
  }
  const digits = amount >= 10 || unit === 0 ? 0 : 1
  return `${faDigits(amount.toFixed(digits))} ${units[unit]}`
}

function percentOf(used?: number | null, total?: number | null) {
  if (used == null || total == null || total <= 0) return "—"
  return `${faDigits(((used / total) * 100).toFixed(1))}٪`
}

function formatCapacity(
  used?: number | null,
  total?: number | null
): string | null {
  if (used == null || total == null || total <= 0) return null
  return `${formatBytes(used)} از ${formatBytes(total)}`
}

function formatBytes(value: number | null | undefined): string {
  if (value == null || !Number.isFinite(value)) return "—"
  const units = ["بایت", "کیلوبایت", "مگابایت", "گیگابایت", "ترابایت"]
  let amount = value
  let unit = 0
  while (amount >= 1024 && unit < units.length - 1) {
    amount /= 1024
    unit++
  }
  const digits = amount >= 10 || unit === 0 ? 0 : 1
  return `${faDigits(amount.toFixed(digits))} ${units[unit]}`
}

function OverviewSummary({
  dashboard,
  telemetry,
  hardware,
  wordpress,
  wordpressError,
  allowAllResources,
  allowHardware,
  range,
  telemetryError,
  hardwareError,
}: {
  dashboard?: DashboardStats
  telemetry?: TelemetryDashboard
  hardware?: HardwareResourceDashboard
  wordpress?: WordPressStatistics
  allowAllResources: boolean
  allowHardware: boolean
  range: TelemetryRange
  telemetryError?: string
  hardwareError?: string
  wordpressError?: string
}) {
  const connections = telemetry?.connections ?? []
  const wordpressIssues =
    wordpress?.sites.filter((site) =>
      ["unstable", "unavailable", "authentication_problem", "permission_problem", "rest_api_problem"].includes(site.overall_status)
    ) ?? []
  const connected = connections.filter(
    (connection) => connection.live_status === "connected"
  ).length
  const unhealthyConnections = connections.filter((connection) =>
    [
      "disconnected",
      "needs_auth",
      "authentication_required",
      "error",
      "worker_unavailable",
    ].includes(connection.live_status)
  )
  const unstableConnections = connections.filter(
    (connection) =>
      ["connecting", "reconnecting"].includes(connection.live_status) ||
      connection.quality_status === "unstable" ||
      connection.monitoring_status === "stale"
  )
  const unknownConnections = connections.filter(
    (connection) =>
      ![
        "connected",
        "disconnected",
        "needs_auth",
        "authentication_required",
        "error",
        "worker_unavailable",
        "connecting",
        "reconnecting",
        "disabled",
      ].includes(connection.live_status)
  )
  const overall = getOverviewHealth({
    telemetry,
    unhealthy: unhealthyConnections.length,
    unstable: unstableConnections.length,
    unknown: unknownConnections.length,
  })
  const sendCounts = aggregateSendCounts(connections)
  const sent = sendCounts?.sent
  const totalErrors =
    telemetry?.summary.error_count != null
      ? telemetry.summary.error_count
      : null
  const problemServices =
    telemetry == null
      ? null
      : unhealthyConnections.length + unstableConnections.length
  const sampledAt =
    hardware?.sampled_at ??
    hardware?.current?.at ??
    latestConnectionSample(connections)
  const hardwarePoint = hardware?.current
  const hardwareRows = [
    {
      key: "cpu",
      label: "CPU",
      percent: hardwarePoint?.cpu_percent,
      detail:
        hardwarePoint?.cpu_percent == null
          ? null
          : `${faDigits(Math.round(hardwarePoint.cpu_percent))}٪`,
      icon: CpuIcon,
    },
    {
      key: "memory",
      label: "حافظه",
      percent: capacityPercent(
        hardwarePoint?.memory_used_bytes,
        hardwarePoint?.memory_total_bytes
      ),
      detail: formatCapacity(
        hardwarePoint?.memory_used_bytes,
        hardwarePoint?.memory_total_bytes
      ),
      icon: ServerIcon,
    },
    {
      key: "disk",
      label: "Disk",
      percent: capacityPercent(
        hardwarePoint?.disk_used_bytes,
        hardwarePoint?.disk_total_bytes
      ),
      detail: formatCapacity(
        hardwarePoint?.disk_used_bytes,
        hardwarePoint?.disk_total_bytes
      ),
      icon: ActivityIcon,
    },
  ]
  const issues: {
    label: string
    detail: string
    href: string
    at?: string | null
    severity: "critical" | "warning"
  }[] = []
  for (const connection of unhealthyConnections) {
    issues.push({
      label: statusLabel(connection.live_status),
      detail:
        telemetryAccountName(connection),
      href: statsTabHref("telegram", range),
      at: connection.last_sample_at,
      severity: "critical",
    })
  }
  for (const connection of unstableConnections) {
    if (unhealthyConnections.includes(connection)) continue
    issues.push({
      label:
        connection.monitoring_status === "stale"
          ? "آخرین بررسی اتصال قدیمی است"
          : "اتصال ناپایدار است",
      detail:
        telemetryAccountName(connection),
      href: statsTabHref("telegram", range),
      at: connection.last_sample_at,
      severity: "warning",
    })
  }
  for (const row of hardwareRows) {
    if (row.percent == null || row.percent < 90) continue
    issues.push({
      label: `مصرف بالای ${row.label}`,
      detail: `${faDigits(Math.round(row.percent))}٪ از ظرفیت`,
      href: statsTabHref("hardware", range),
      at: sampledAt,
      severity: "warning",
    })
  }
  for (const site of wordpressIssues) {
    issues.push({
      label: "سایت وردپرسی نیازمند توجه",
      detail: site.title || `سایت ${faDigits(site.site_id)}`,
      href: statsTabHref("wordpress", range),
      at: site.sampled_at,
      severity: site.overall_status === "unavailable" ? "critical" : "warning",
    })
  }
  const summaryCards = [
    {
      label: "حساب‌های تلگرامی",
      value: telemetry ? connections.length : null,
      detail: telemetry
        ? `${faDigits(connected)} متصل · ${faDigits(unhealthyConnections.length)} دارای مشکل`
        : "اطلاعات در دسترس نیست",
      icon: ActivityIcon,
    },
    {
      label: "سایت‌های وردپرسی",
      value: dashboard?.wordpress_sites ?? null,
      detail:
        wordpressError || !wordpress
          ? "اطلاعات پایش در دسترس نیست"
          : `${faDigits(wordpress.healthy)} سالم · ${faDigits(wordpressIssues.length)} نیازمند توجه`,
      icon: ServerIcon,
    },
    {
      label: "پیام‌های ارسال‌شده",
      value: sent ?? null,
      detail: `در ${RANGE_LABELS[range]} گذشته`,
      icon: SendIcon,
    },
    {
      label: "خطاهای پایش تلگرام",
      value: totalErrors,
      detail: `در ${RANGE_LABELS[range]} گذشته`,
      icon: XCircleIcon,
    },
    {
      label: "سرویس‌های نیازمند توجه",
      value: problemServices,
      detail:
        problemServices == null
          ? "اطلاعات در دسترس نیست"
          : `${faDigits(unstableConnections.length)} ناپایدار`,
      icon: AlertTriangleIcon,
    },
  ]
  const showTrend = connections.some(
    (connection) => (connection.message_activity_series?.length ?? 0) > 0
  )
  const updatedLabel = sampledAt ? faDateTime(sampledAt) : null

  return (
    <div className="flex min-w-0 flex-col gap-4">
      <Card className="gap-3 py-4">
        <CardContent className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex min-w-0 items-center gap-3">
            <span
              className={`flex size-10 shrink-0 items-center justify-center rounded-full ${
                overall.tone === "good"
                  ? "bg-emerald-500/10 text-emerald-600 dark:text-emerald-400"
                  : overall.tone === "warning"
                    ? "bg-amber-500/10 text-amber-700 dark:text-amber-400"
                    : "bg-destructive/10 text-destructive"
              }`}
            >
              {overall.tone === "good" ? (
                <CheckCircle2Icon className="size-5" />
              ) : overall.tone === "unknown" ? (
                <CircleHelpIcon className="size-5" />
              ) : (
                <AlertTriangleIcon className="size-5" />
              )}
            </span>
            <div className="min-w-0">
              <h2 className="font-semibold">وضعیت کلی سیستم</h2>
              <p className="text-sm text-muted-foreground">{overall.label}</p>
              <p className="mt-1 text-xs text-muted-foreground">
                {overall.description}
              </p>
            </div>
          </div>
          <div className="text-xs text-muted-foreground">
            {updatedLabel
              ? `آخرین به‌روزرسانی داده: ${updatedLabel}`
              : "زمان آخرین نمونه در دسترس نیست"}
          </div>
        </CardContent>
      </Card>

      {telemetryError && (
        <p role="alert" className="text-sm text-destructive">
          دریافت وضعیت تلگرام ناموفق بود؛ بخش‌های دیگر همچنان نمایش داده
          می‌شوند.
        </p>
      )}
      {hardwareError && allowHardware && (
        <p role="status" className="text-xs text-muted-foreground">
          اطلاعات منابع سخت‌افزاری فعلاً در دسترس نیست.
        </p>
      )}

      <section
        aria-label="شاخص‌های کلیدی"
        className="grid min-w-0 gap-3 sm:grid-cols-2 xl:grid-cols-5"
      >
        {summaryCards.map(({ label, value, detail, icon: Icon }) => (
          <Card key={label} className="min-w-0 gap-2 py-3">
            <CardHeader className="flex flex-row items-center justify-between gap-2 px-4">
              <CardTitle className="text-xs font-normal text-muted-foreground">
                {label}
              </CardTitle>
              <Icon className="size-4 shrink-0 text-muted-foreground" />
            </CardHeader>
            <CardContent className="px-4">
              <p className="text-xl font-semibold tabular-nums">
                {value == null ? "—" : faDigits(value)}
              </p>
              <p className="mt-1 text-xs text-muted-foreground">{detail}</p>
            </CardContent>
          </Card>
        ))}
      </section>

      <section className="grid min-w-0 gap-4 lg:grid-cols-2">
        <Card className="min-w-0">
          <CardHeader className="flex flex-row items-center justify-between gap-2">
            <div>
              <CardTitle className="text-base">حساب‌های تلگرامی</CardTitle>
              <p className="mt-1 text-xs text-muted-foreground">
                وضعیت فعلی · آمار فعالیت در {RANGE_LABELS[range]}
              </p>
            </div>
            <a
              href={statsTabHref("telegram", range)}
              className="shrink-0 text-sm text-primary underline-offset-4 hover:underline"
            >
              مشاهده جزئیات
            </a>
          </CardHeader>
          <CardContent className="flex flex-col gap-3">
            <div className="flex flex-wrap gap-x-4 gap-y-1 text-xs text-muted-foreground">
              <span>{faDigits(connections.length)} کل</span>
              <span>{faDigits(connected)} متصل</span>
              <span>
                {faDigits(unhealthyConnections.length)} قطع/دارای مشکل
              </span>
              <span>{faDigits(unstableConnections.length)} ناپایدار</span>
              <span>{faDigits(unknownConnections.length)} نامشخص</span>
            </div>
            {connections.length === 0 ? (
              <p className="rounded-md bg-muted/50 p-3 text-sm text-muted-foreground">
                {telemetry
                  ? "حساب قابل‌نمایشی ثبت نشده است."
                  : "اطلاعات حساب‌های تلگرامی در دسترس نیست."}
              </p>
            ) : (
              <ul className="divide-y">
                {connections.slice(0, 4).map((connection) => {
                  return (
                    <li
                      key={connection.connection_id}
                      className="flex min-w-0 items-center gap-3 py-2.5"
                    >
                      <span className="min-w-0 flex-1">
                        <TelemetryAccountIdentity connection={connection} compact />
                      </span>
                      <span
                        className={`shrink-0 text-xs ${
                          connection.live_status === "connected"
                            ? "text-emerald-600 dark:text-emerald-400"
                            : unhealthyConnections.includes(connection)
                              ? "text-destructive"
                              : "text-muted-foreground"
                        }`}
                      >
                        {statusLabel(connection.live_status)}
                      </span>
                      {connection.availability_percent != null && (
                        <span className="shrink-0 text-xs text-muted-foreground tabular-nums">
                          {faDigits(
                            `${Math.round(connection.availability_percent)}٪`
                          )}
                        </span>
                      )}
                    </li>
                  )
                })}
              </ul>
            )}
            <p className="border-t pt-2 text-xs text-muted-foreground">
              پیام‌های ارسال‌شده: {sent == null ? "—" : faDigits(sent)} · ارسال
              ناموفق:{" "}
              {sendCounts?.failed == null ? "—" : faDigits(sendCounts.failed)}
              {" · "}خطاهای پایش:{" "}
              {totalErrors == null ? "—" : faDigits(totalErrors)}
            </p>
            {!allowAllResources && (
              <p className="text-[11px] text-muted-foreground">
                فقط حساب‌های قابل‌مشاهده برای شما محاسبه شده‌اند.
              </p>
            )}
          </CardContent>
        </Card>

        <Card className="min-w-0">
          <CardHeader className="flex flex-row items-center justify-between gap-2">
            <div>
              <CardTitle className="text-base">سایت‌های وردپرسی</CardTitle>
              <p className="mt-1 text-xs text-muted-foreground">
                تعداد سایت‌های قابل‌مشاهده
              </p>
            </div>
            <a
              href={statsTabHref("wordpress", range)}
              className="shrink-0 text-sm text-primary underline-offset-4 hover:underline"
            >
              مشاهده جزئیات
            </a>
          </CardHeader>
          <CardContent>
            <p className="text-2xl font-semibold tabular-nums">
              {dashboard?.wordpress_sites == null
                ? "—"
                : faDigits(dashboard.wordpress_sites)}
            </p>
            <p className="mt-1 text-xs text-muted-foreground">
              وضعیت ارتباط، انتشارها و خطاهای وردپرس در داده‌های آمار فعلی موجود
              نیست.
            </p>
            {!allowAllResources && (
              <p className="mt-2 text-[11px] text-muted-foreground">
                فقط سایت‌های قابل‌مشاهده برای شما شمرده شده‌اند.
              </p>
            )}
          </CardContent>
        </Card>
      </section>

      {sendCounts && (
        <section
          aria-label="وضعیت ارسال پیام‌ها"
          className="grid min-w-0 gap-4 lg:grid-cols-2"
        >
          <SendStatusChart counts={sendCounts} />
          {showTrend && <SendTrendChart connections={connections} />}
        </section>
      )}

      {allowHardware && (
        <Card>
          <CardHeader className="flex flex-row items-center justify-between gap-3">
            <div>
              <CardTitle className="text-base">
                منابع محیط اجرای Telesync
              </CardTitle>
              <p className="mt-1 text-xs text-muted-foreground">
                در کانتینر، مقادیر به محیط همان کانتینر محدود هستند.
              </p>
            </div>
            <a
              href={statsTabHref("hardware", range)}
              className="shrink-0 text-sm text-primary underline-offset-4 hover:underline"
            >
              مشاهده جزئیات
            </a>
          </CardHeader>
          <CardContent className="grid gap-4 sm:grid-cols-3">
            {hardwareRows.every((row) => row.percent == null) && (
              <p className="text-sm text-muted-foreground sm:col-span-3">
                اطلاعات مصرف منابع سخت‌افزاری در دسترس نیست.
              </p>
            )}
            {hardwareRows.map((row) => (
              <div key={row.key} className="min-w-0">
                <div className="mb-1 flex items-center justify-between gap-2 text-sm">
                  <span>{row.label}</span>
                  <span className="text-xs text-muted-foreground tabular-nums">
                    {row.percent == null
                      ? "ناموجود"
                      : `${faDigits(Math.round(row.percent))}٪`}
                  </span>
                </div>
                <div
                  role="progressbar"
                  aria-label={`مصرف ${row.label}`}
                  aria-valuemin={0}
                  aria-valuemax={100}
                  aria-valuenow={
                    row.percent == null
                      ? undefined
                      : Math.min(100, Math.max(0, Math.round(row.percent)))
                  }
                  className="h-2 overflow-hidden rounded-full bg-muted"
                >
                  {row.percent != null && (
                    <div
                      className={`h-full rounded-full ${
                        row.percent >= 90
                          ? "bg-destructive"
                          : row.percent >= 70
                            ? "bg-amber-500"
                            : "bg-primary"
                      }`}
                      style={{
                        width: `${Math.min(100, Math.max(0, row.percent))}%`,
                      }}
                    />
                  )}
                </div>
                <p className="mt-1 text-xs text-muted-foreground">
                  {row.detail ?? "این شاخص در نمونه موجود نیست"}
                </p>
              </div>
            ))}
            <p className="text-xs text-muted-foreground sm:col-span-3">
              {updatedLabel
                ? `آخرین نمونه: ${updatedLabel}`
                : "زمان نمونه‌برداری در دسترس نیست؛ شاخص‌های ناموجود صفر در نظر گرفته نشده‌اند."}
            </p>
          </CardContent>
        </Card>
      )}

      <Card>
        <CardHeader>
          <CardTitle className="text-base">موارد نیازمند توجه</CardTitle>
        </CardHeader>
        <CardContent>
          {issues.length === 0 ? (
            <p className="text-sm text-muted-foreground">
              {overall.tone === "good"
                ? "در سرویس‌های پایش‌شده مشکل فعالی ثبت نشده است."
                : "برای سرویس‌های قابل‌بررسی، مشکل فعالی ثبت نشده است."}
            </p>
          ) : (
            <ul className="space-y-2">
              {issues.slice(0, 5).map((issue, index) => (
                <li
                  key={`${issue.href}-${issue.detail}-${index}`}
                  className="flex flex-wrap items-center gap-x-3 gap-y-1 rounded-md border px-3 py-2 text-sm"
                >
                  {issue.severity === "critical" ? (
                    <XCircleIcon className="size-4 text-destructive" />
                  ) : (
                    <AlertTriangleIcon className="size-4 text-amber-600 dark:text-amber-400" />
                  )}
                  <span className="font-medium">{issue.label}</span>
                  <span className="text-muted-foreground">{issue.detail}</span>
                  {issue.at && (
                    <time className="text-xs text-muted-foreground">
                      {faDateTime(issue.at)}
                    </time>
                  )}
                  <a
                    href={issue.href}
                    className="ms-auto text-xs text-primary underline-offset-4 hover:underline"
                  >
                    بررسی
                  </a>
                </li>
              ))}
            </ul>
          )}
        </CardContent>
      </Card>
    </div>
  )
}

function getOverviewHealth({
  telemetry,
  unhealthy,
  unstable,
  unknown,
}: {
  telemetry?: TelemetryDashboard
  unhealthy: number
  unstable: number
  unknown: number
}): {
  label: string
  description: string
  tone: "good" | "warning" | "bad" | "unknown"
} {
  if (!telemetry || telemetry.connections.length === 0) {
    return {
      label: "وضعیت نامشخص",
      description: "دادهٔ کافی برای ارزیابی سرویس‌های تلگرامی موجود نیست.",
      tone: "unknown",
    }
  }
  if (unhealthy > 0 && unhealthy === telemetry.connections.length) {
    return {
      label: "اختلال جدی",
      description: `${faDigits(unhealthy)} حساب تلگرامی در دسترس نیست.`,
      tone: "bad",
    }
  }
  if (unhealthy > 0) {
    return {
      label: "اختلال در بخشی از سیستم",
      description: `${faDigits(unhealthy)} حساب تلگرامی قطع یا نیازمند بررسی است.`,
      tone: "bad",
    }
  }
  if (unstable > 0 || unknown > 0) {
    return {
      label: "عملکرد ناپایدار",
      description:
        unstable > 0
          ? `${faDigits(unstable)} حساب تلگرامی ناپایدار یا با پایش قدیمی است.`
          : "وضعیت برخی حساب‌های تلگرامی مشخص نیست.",
      tone: "warning",
    }
  }
  return {
    label: "عملکرد عادی",
    description:
      "حساب‌های تلگرامی پایش‌شده متصل هستند؛ وضعیت ارتباط سایت‌های وردپرسی پایش نمی‌شود.",
    tone: "good",
  }
}

function statsTabHref(tab: StatisticsTab, range: TelemetryRange) {
  return `/admin/stats?tab=${tab}&range=${range}`
}

function capacityPercent(used?: number | null, total?: number | null) {
  if (used == null || total == null || total <= 0) return null
  return (used / total) * 100
}

function latestConnectionSample(connections: TelemetryConnection[]) {
  const timestamps = connections
    .map((connection) => connection.last_sample_at)
    .filter((at): at is string => at != null && !Number.isNaN(Date.parse(at)))
  if (timestamps.length === 0) return null
  return timestamps.sort(
    (left, right) => Date.parse(right) - Date.parse(left)
  )[0]
}

function aggregateSendCounts(connections: TelemetryConnection[]) {
  const records = connections.map((connection) => connection.sends)
  if (
    records.length === 0 ||
    records.some(
      (send) =>
        send == null ||
        send.sent == null ||
        send.failed == null ||
        send.pending == null ||
        send.unknown == null
    )
  ) {
    return null
  }
  return records.reduce(
    (total, send) => ({
      sent: total.sent + send!.sent!,
      failed: total.failed + send!.failed!,
      pending: total.pending + send!.pending!,
      unknown: total.unknown + send!.unknown!,
    }),
    { sent: 0, failed: 0, pending: 0, unknown: 0 }
  )
}

function SendStatusChart({
  counts,
  emptyMessage,
}: {
  counts: { sent: number; failed: number; pending: number; unknown: number }
  emptyMessage?: string
}) {
  const data = [
    { name: "موفق", value: counts.sent, fill: "var(--chart-2)" },
    { name: "ناموفق", value: counts.failed, fill: "var(--destructive)" },
    { name: "در صف", value: counts.pending, fill: "var(--chart-4)" },
    { name: "نامشخص", value: counts.unknown, fill: "var(--chart-5)" },
  ].filter((entry) => entry.value > 0)
  const total = data.reduce((sum, item) => sum + item.value, 0)
  if (total === 0 && !emptyMessage) return null
  return (
    <Card className="min-w-0">
      <CardHeader>
        <CardTitle className="text-base">وضعیت ارسال پیام تلگرام</CardTitle>
        <p className="text-xs text-muted-foreground">
          تفکیک عملیات ارسال در بازهٔ انتخاب‌شده
        </p>
      </CardHeader>
      <CardContent>
        {total === 0 ? (
          <ChartEmptyState>{emptyMessage}</ChartEmptyState>
        ) : (
          <div className="flex flex-wrap items-center gap-4">
            <div className="relative size-36 shrink-0">
              <ChartContainer
                config={{
                  sent: { label: "موفق", color: "var(--chart-2)" },
                  failed: { label: "ناموفق", color: "var(--destructive)" },
                  pending: { label: "در صف", color: "var(--chart-4)" },
                  unknown: { label: "نامشخص", color: "var(--chart-5)" },
                }}
                className="size-full"
              >
                <PieChart>
                  <Pie
                    data={data}
                    dataKey="value"
                    nameKey="name"
                    innerRadius={42}
                    outerRadius={62}
                    paddingAngle={2}
                    isAnimationActive={false}
                  >
                    {data.map((item) => (
                      <Cell key={item.name} fill={item.fill} />
                    ))}
                  </Pie>
                  <ChartTooltip
                    content={
                      <ChartTooltipContent
                        formatter={(value) =>
                          `${faDigits(Number(value))} · ${faDigits(
                            Math.round((Number(value) / total) * 100)
                          )}٪`
                        }
                      />
                    }
                  />
                </PieChart>
              </ChartContainer>
              <span className="pointer-events-none absolute inset-0 flex flex-col items-center justify-center text-xs text-muted-foreground">
                مجموع
                <b className="text-base text-foreground">{faDigits(total)}</b>
              </span>
            </div>
            <ul className="grid min-w-32 flex-1 grid-cols-2 gap-x-4 gap-y-2 text-xs">
              {data.map((item) => (
                <li key={item.name} className="flex items-center gap-2">
                  <span
                    aria-hidden="true"
                    className="size-2 rounded-full"
                    style={{ backgroundColor: item.fill }}
                  />
                  <span>{item.name}</span>
                  <b className="ms-auto tabular-nums">
                    {faDigits(item.value)} ·{" "}
                    {faDigits(Math.round((item.value / total) * 100))}٪
                  </b>
                </li>
              ))}
            </ul>
          </div>
        )}
      </CardContent>
    </Card>
  )
}

function SendTrendChart({
  connections,
}: {
  connections: TelemetryConnection[]
}) {
  const byTime = new Map<string, { at: string; sent: number; failed: number }>()
  for (const connection of connections) {
    for (const point of connection.message_activity_series ?? []) {
      const item = byTime.get(point.at) ?? { at: point.at, sent: 0, failed: 0 }
      if (point.sent != null) item.sent += point.sent
      if (point.failed != null) item.failed += point.failed
      byTime.set(point.at, item)
    }
  }
  const data = [...byTime.values()].sort(
    (left, right) => Date.parse(left.at) - Date.parse(right.at)
  )
  if (data.length < 2) return null
  return (
    <Card className="min-w-0">
      <CardHeader>
        <CardTitle className="text-base">روند ارسال پیام تلگرام</CardTitle>
        <p className="text-xs text-muted-foreground">
          دادهٔ تاریخی موجود؛ عملیات ناموفق جدا از ارسال موفق
        </p>
      </CardHeader>
      <CardContent>
        <ChartContainer
          config={{
            sent: { label: "ارسال‌شده", color: "var(--chart-2)" },
            failed: { label: "ناموفق", color: "var(--destructive)" },
          }}
          className="h-48 w-full"
        >
          <BarChart data={data}>
            <CartesianGrid vertical={false} />
            <XAxis dataKey="at" tickFormatter={shortTime} minTickGap={24} />
            <ChartTooltip
              content={
                <ChartTooltipContent
                  labelFormatter={(value) => faDateTime(String(value))}
                />
              }
            />
            <Bar dataKey="sent" fill="var(--color-sent)" radius={3} />
            <Bar dataKey="failed" fill="var(--color-failed)" radius={3} />
          </BarChart>
        </ChartContainer>
      </CardContent>
    </Card>
  )
}

function ResourceSummary({
  title,
  count,
  unavailableText,
  limited = false,
}: {
  title: string
  count?: number | null
  unavailableText: string
  limited?: boolean
}) {
  const value = count === undefined || count === null ? null : faDigits(count)
  return (
    <Card>
      <CardHeader>
        <CardTitle className="text-base">{title}</CardTitle>
      </CardHeader>
      <CardContent>
        {value === null ? (
          <p className="text-sm text-muted-foreground">{unavailableText}</p>
        ) : (
          <p className="text-2xl font-semibold">{value}</p>
        )}
        {limited && (
          <p className="mt-2 text-xs text-muted-foreground">
            فقط منابع قابل‌مشاهده برای حساب شما در این آمار محاسبه شده‌اند.
          </p>
        )}
      </CardContent>
    </Card>
  )
}

export function WordPressSummary({
  statistics,
  error,
  range,
}: {
  statistics?: WordPressStatistics
  error?: string
  range: TelemetryRange
}) {
  if (error || !statistics) {
    return (
      <Card>
        <CardHeader>
          <CardTitle className="text-base">پایش وردپرس</CardTitle>
        </CardHeader>
        <CardContent>
          <p className="text-sm text-muted-foreground">
            {error
              ? `دریافت آمار وردپرس ناموفق بود: ${error}`
              : "دادهٔ پایش هنوز در دسترس نیست؛ بررسی‌ها در پس‌زمینه ذخیره می‌شوند."}
          </p>
        </CardContent>
      </Card>
    )
  }
  const count = (value: number) => faDigits(value)
  const statusText: Record<string, string> = {
    healthy: "سالم",
    unstable: "ناپایدار",
    unavailable: "در دسترس نیست",
    unknown: "نامشخص",
    authentication_problem: "مشکل احراز هویت",
    permission_problem: "محدودیت دسترسی",
    rest_api_problem: "مشکل REST API",
  }
  const label = (value: string) => statusText[value] ?? statusText.unknown
  return (
    <section className="flex min-w-0 flex-col gap-5">
      <h2 className="text-lg font-semibold">پایش وردپرس</h2>
      <p className="text-sm text-muted-foreground">
        وضعیت‌ها از آخرین نمونهٔ تازه‌اند؛ آمار انتشار مربوط به بازهٔ{" "}
        {RANGE_LABELS[range]} است. بررسی شبکه جایگزین سلامت HTTP یا REST API
        نیست.
      </p>
      <div className="grid min-w-0 gap-3 sm:grid-cols-2 xl:grid-cols-4">
        <StatMetricCard label="سایت سالم" value={count(statistics.healthy)} />
        <StatMetricCard label="ناپایدار" value={count(statistics.unstable)} />
        <StatMetricCard label="قطع یا نامشخص" value={count(statistics.unavailable + statistics.unknown)} />
        <StatMetricCard label="انتشار موفق" value={count(statistics.publish_succeeded)} />
        <StatMetricCard label="انتشار ناموفق" value={count(statistics.publish_failed)} />
        <StatMetricCard label="در حال انجام" value={count(statistics.publish_pending)} />
        <StatMetricCard label="نتیجه نامشخص" value={count(statistics.publish_unknown)} />
        <StatMetricCard label="دارای خطا" value={count(statistics.publish_errors)} />
      </div>
      <Card className="min-w-0">
        <CardHeader>
          <CardTitle className="text-base">نتیجهٔ انتشار در بازهٔ انتخاب‌شده</CardTitle>
        </CardHeader>
        <CardContent className="grid min-w-0 gap-4 md:grid-cols-[minmax(0,220px)_minmax(0,1fr)] md:items-center">
          {statistics.publish_succeeded + statistics.publish_failed +
            statistics.publish_pending + statistics.publish_unknown >
          0 ? (
            <>
              <ChartContainer
                config={{
                  موفق: { label: "موفق", color: "var(--color-chart-2)" },
                  ناموفق: { label: "ناموفق", color: "var(--color-destructive)" },
                  درحالانجام: { label: "در حال انجام", color: "var(--color-chart-3)" },
                  نامشخص: { label: "نامشخص", color: "var(--color-muted-foreground)" },
                }}
                className="mx-auto h-[190px] w-full max-w-[220px]"
              >
                <PieChart>
                  <ChartTooltip content={<ChartTooltipContent />} />
                  <Pie
                    data={[
                      { name: "موفق", value: statistics.publish_succeeded },
                      { name: "ناموفق", value: statistics.publish_failed },
                      { name: "در حال انجام", value: statistics.publish_pending },
                      { name: "نامشخص", value: statistics.publish_unknown },
                    ]}
                    dataKey="value"
                    nameKey="name"
                    innerRadius={46}
                    outerRadius={70}
                    paddingAngle={2}
                    isAnimationActive={false}
                  >
                    <Cell fill="var(--color-موفق)" />
                    <Cell fill="var(--color-ناموفق)" />
                    <Cell fill="var(--color-درحالانجام)" />
                    <Cell fill="var(--color-نامشخص)" />
                  </Pie>
                </PieChart>
              </ChartContainer>
              <p className="text-sm text-muted-foreground">
                هر شمارش بر اساس یک عملیات ذخیره‌شده و کلید idempotency است؛
                تکرار درخواست برای همان انتشار دوباره شمرده نمی‌شود.
              </p>
            </>
          ) : (
            <p className="text-sm text-muted-foreground">
              در این بازه هنوز عملیات انتشار ثبت نشده است.
            </p>
          )}
        </CardContent>
      </Card>
      {statistics.sites.length === 0 ? (
        <Card>
          <CardContent className="pt-6 text-sm text-muted-foreground">
            هیچ سایت قابل‌مشاهده‌ای برای این حساب ثبت نشده است.
          </CardContent>
        </Card>
      ) : (
        <div className="grid min-w-0 gap-3 lg:grid-cols-2">
          {statistics.sites.map((site) => (
            <Card key={site.site_id} className="min-w-0">
              <CardHeader>
                <CardTitle className="truncate text-base">
                  {site.title || `سایت ${count(site.site_id)}`}
                </CardTitle>
                <p className="text-sm text-muted-foreground">
                  وضعیت کلی: {label(site.overall_status)}
                  {site.sampled_at ? ` · آخرین بررسی ${faDateTime(site.sampled_at)}` : " · نمونهٔ تازه‌ای موجود نیست"}
                </p>
              </CardHeader>
              <CardContent className="grid grid-cols-2 gap-x-4 gap-y-2 text-sm">
                <span>وب‌سایت: {label(site.website_status)}</span>
                <span>REST API: {label(site.public_rest_status)}</span>
                <span>احراز هویت: {label(site.authentication_status)}</span>
                <span>مجوزها: {label(site.permission_status)}</span>
                <span>بررسی شبکه: {label(site.network_probe_status)}</span>
                <span>انتشار: {count(site.publish_succeeded)} موفق · {count(site.publish_failed)} ناموفق</span>
                <div className="col-span-2 min-w-0">
                  <p className="mb-2 text-xs text-muted-foreground">روند نمونه‌های ذخیره‌شده</p>
                  {site.history.length === 0 ? (
                    <p className="text-xs text-muted-foreground">تاریخچه‌ای در این بازه موجود نیست.</p>
                  ) : (
                    <div
                      className="flex min-w-0 gap-1 overflow-x-auto pb-1"
                      aria-label="تاریخچهٔ وضعیت سلامت"
                    >
                      {site.history.map((point, index) => (
                        <span
                          key={`${point.at}-${index}`}
                          title={`${faDateTime(point.at)} · ${label(point.status)}`}
                          className={`h-2 min-w-2 flex-1 rounded-full ${
                            point.status === "healthy"
                              ? "bg-emerald-500"
                              : point.status === "unavailable"
                                ? "bg-destructive"
                                : point.status === "unknown"
                                  ? "bg-muted-foreground/30"
                                  : "bg-amber-500"
                          }`}
                        />
                      ))}
                    </div>
                  )}
                </div>
              </CardContent>
            </Card>
          ))}
        </div>
      )}
    </section>
  )
}

function ConnectionCard({
  connection,
  open,
  onOpenChange,
}: {
  connection: TelemetryConnection
  open: boolean
  onOpenChange: (open: boolean) => void
}) {
  const liveLabel = statusLabel(connection.live_status)
  const monitorLabel =
    connection.monitoring_status === "fresh"
      ? "بررسی‌ها به‌روز است"
      : connection.monitoring_status === "stale"
        ? "بررسی‌های اخیر به‌روز نیست"
        : "بررسی سابقه در دسترس نیست"
  const lastChecked = connection.last_sample_at
    ? faDateTime(connection.last_sample_at)
    : null
  const displayName = telemetryAccountName(connection)
  const sent = connection.sends?.sent ?? null
  const telemetryErrors = connection.errors.reduce(
    (sum, error) => sum + error.count,
    0
  )
  const sendErrors = connection.sends?.failed
  const accountErrors =
    connection.history_status === "available" || sendErrors != null
      ? faDigits(telemetryErrors + (sendErrors ?? 0))
      : null
  const statusVariant =
    connection.live_status === "connected"
      ? "success"
      : [
            "disconnected",
            "needs_auth",
            "authentication_required",
            "error",
          ].includes(connection.live_status)
        ? "destructive"
        : "muted"
  return (
    <Collapsible open={open} onOpenChange={onOpenChange}>
      <Card className="min-w-0 gap-0 overflow-hidden py-0">
        <div className="w-full p-4 text-start">
          <span className="flex min-w-0 flex-wrap items-center gap-3">
            <span className="min-w-0 flex-1">
              <span className="flex flex-wrap items-center gap-2">
                <TelemetryAccountIdentity connection={connection} />
                <Badge variant={statusVariant}>{liveLabel}</Badge>
              </span>
              <span className="mt-0.5 block truncate text-xs text-muted-foreground">
                <ServerIcon aria-hidden="true" className="me-1 inline size-3" />
                {connection.server_name?.trim() || "سرور نامشخص"}
              </span>
            </span>
            <span className="grid min-w-full grid-cols-2 gap-x-4 gap-y-2 text-sm sm:min-w-0 sm:grid-cols-4">
              <InlineMetric
                label="آپ‌تایم"
                value={
                  connection.availability_percent == null
                    ? null
                    : `${faDigits(Math.round(connection.availability_percent))}٪`
                }
              />
              <InlineMetric
                label="پیام‌های ارسال‌شده"
                value={sent === null ? null : faDigits(sent)}
              />
              <InlineMetric label="خطاها" value={accountErrors} />
            </span>
            <span className="flex w-full justify-end sm:w-auto">
              <span className="text-xs text-muted-foreground">
                آخرین بررسی: {lastChecked ?? "نامشخص"}
              </span>
            </span>
          </span>
        </div>
        {connection.series.length > 0 && (
          <div className="px-4 pb-4 sm:px-6">
            <ConnectionTimeline connection={connection} />
          </div>
        )}
        <div className="flex justify-end border-t px-4 py-2">
          <CollapsibleTrigger
            render={
              <Button
                variant="ghost"
                size="sm"
                aria-label={`${open ? "بستن جزئیات" : "نمایش جزئیات"} ${displayName}`}
              />
            }
          >
            {open ? "بستن جزئیات" : "نمایش جزئیات"}
            <ChevronDownIcon
              aria-hidden="true"
              className={`size-4 transition-transform ${open ? "rotate-180" : ""}`}
            />
          </CollapsibleTrigger>
        </div>
        <CollapsibleContent>
          <AccountReport connection={connection} />
        </CollapsibleContent>
      </Card>
    </Collapsible>
  )
}

function InlineMetric({
  label,
  value,
}: {
  label: string
  value: string | null
}) {
  return (
    <span className="min-w-0">
      <span className="block truncate text-xs text-muted-foreground">
        {label}
      </span>
      <span className="block truncate font-semibold tabular-nums">
        {value ?? "—"}
      </span>
    </span>
  )
}

function AccountReport({ connection }: { connection: TelemetryConnection }) {
  const sent = connection.sends?.sent ?? null
  const failed = connection.sends?.failed ?? null
  const unknown = connection.sends?.unknown ?? null
  const pending = connection.sends?.pending ?? null
  const deliveries = sent !== null && failed !== null ? sent + failed : null
  const successRate =
    deliveries !== null && deliveries > 0 && sent !== null
      ? Math.round((sent / deliveries) * 100)
      : null
  const hasHistory = connection.history_status === "available"
  const stats = [
    {
      label: "تعداد کانال‌ها",
      value: connection.sends?.channel_count ?? null,
    },
    {
      label: "تعداد خطاها",
      value: hasHistory
        ? connection.errors.reduce((sum, error) => sum + error.count, 0)
        : null,
    },
    {
      label: "نرخ موفقیت ارسال",
      value: successRate === null ? null : `${faDigits(successRate)}٪`,
    },
    {
      label: "پایداری اتصال",
      value:
        connection.availability_percent == null
          ? null
          : `${faDigits(Math.round(connection.availability_percent))}٪`,
    },
    {
      label: "تعداد قطعی‌ها",
      value: hasHistory ? connection.outage_count : null,
    },
    {
      label: "مجموع زمان قطعی",
      value: hasHistory
        ? durationLabel(connection.total_downtime_seconds)
        : null,
    },
  ]
  const sendCountsAvailable =
    sent !== null && failed !== null && unknown !== null && pending !== null

  return (
    <div className="flex flex-col gap-5 border-t px-4 py-5 sm:px-6">
      <section aria-label="آمار تکمیلی حساب">
        <div className="grid grid-cols-2 gap-2 sm:grid-cols-3 lg:grid-cols-6">
          {stats.map(({ label, value }) => (
            <Card key={label} className="gap-1 py-3">
              <CardContent>
                <p className="text-xs text-muted-foreground">{label}</p>
                <p className="mt-1 text-lg font-semibold tabular-nums">
                  {value === null
                    ? "—"
                    : typeof value === "number"
                      ? faDigits(value)
                      : value}
                </p>
              </CardContent>
            </Card>
          ))}
        </div>
      </section>
      {sendCountsAvailable ? (
        <SendStatusChart
          counts={{
            sent: sent!,
            failed: failed!,
            unknown: unknown!,
            pending: pending!,
          }}
          emptyMessage="در بازهٔ انتخاب‌شده هنوز عملیات ارسالی ثبت نشده است."
        />
      ) : (
        <Card>
          <CardHeader>
            <CardTitle className="text-base">وضعیت ارسال پیام تلگرام</CardTitle>
          </CardHeader>
          <CardContent>
            <ChartEmptyState>
              آمار ارسال برای این حساب در دسترس نیست.
            </ChartEmptyState>
          </CardContent>
        </Card>
      )}
    </div>
  )
}

function ChartEmptyState({ children }: { children: React.ReactNode }) {
  return (
    <div className="flex min-h-24 items-center justify-center rounded-lg border border-dashed px-4 py-6 text-center text-sm text-muted-foreground">
      {children}
    </div>
  )
}

function ConnectionTimeline({
  connection,
}: {
  connection: TelemetryConnection
}) {
  return (
    <div className="flex flex-col gap-2">
      <p className="text-xs text-muted-foreground">
        روند وضعیت در بازهٔ انتخاب‌شده
      </p>
      <div
        className="flex h-3 w-full gap-0.5 overflow-hidden rounded-full"
        dir="ltr"
        role="img"
        aria-label={`روند وضعیت ${connection.display_name || connection.label}؛ از قدیمی به جدید`}
      >
        {connection.series.map((point, index) => {
          const color =
            point.uptime_percent === null
              ? "bg-muted"
              : point.uptime_percent >= 99
                ? "bg-emerald-500"
                : point.uptime_percent > 0
                  ? "bg-amber-500"
                  : "bg-destructive"
          return (
            <span
              key={`${point.at}-${index}`}
              className={`min-w-0 flex-1 ${color}`}
            />
          )
        })}
      </div>
      <div className="flex flex-wrap gap-x-4 gap-y-1 text-[11px] text-muted-foreground">
        <span>
          <i className="me-1 inline-block size-2 rounded-sm bg-emerald-500" />
          متصل
        </span>
        <span>
          <i className="me-1 inline-block size-2 rounded-sm bg-destructive" />
          قطع‌شده
        </span>
        <span>
          <i className="me-1 inline-block size-2 rounded-sm bg-amber-500" />
          ناپایدار
        </span>
        <span>
          <i className="me-1 inline-block size-2 rounded-sm bg-muted" />
          نامشخص
        </span>
        <span className="ms-auto">قدیمی ← جدید</span>
      </div>
    </div>
  )
}

function statusLabel(status: string) {
  switch (status) {
    case "connected":
      return "متصل"
    case "connecting":
      return "در حال اتصال"
    case "reconnecting":
      return "در حال اتصال مجدد"
    case "disconnected":
      return "قطع شده"
    case "authentication_required":
    case "needs_auth":
      return "نیازمند ورود دوباره"
    case "disabled":
      return "غیرفعال"
    case "worker_unavailable":
      return "پاسخ‌گوی اتصال در دسترس نیست"
    case "error":
      return "نیاز به بررسی"
    default:
      return "وضعیت نامشخص"
  }
}

function durationLabel(seconds: number) {
  if (seconds <= 0) return "۰ ثانیه"
  if (seconds < 60) return `${faDigits(Math.max(1, Math.round(seconds)))} ثانیه`
  const minutes = Math.floor(seconds / 60)
  if (minutes < 60) return `${faDigits(minutes)} دقیقه`
  const hours = Math.floor(minutes / 60)
  const remaining = minutes % 60
  return remaining
    ? `${faDigits(hours)} ساعت و ${faDigits(remaining)} دقیقه`
    : `${faDigits(hours)} ساعت`
}
