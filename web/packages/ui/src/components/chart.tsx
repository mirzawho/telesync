import * as React from "react"
import {
  Legend,
  ResponsiveContainer,
  Tooltip,
  type LegendProps,
} from "recharts"
import { cn } from "cn"

export type ChartConfig = Record<
  string,
  {
    label: React.ReactNode
    color?: string
    theme?: { light: string; dark: string }
  }
>

type ChartContainerProps = {
  config: ChartConfig
  className?: string
  children: React.ReactElement
  accessibilityLayer?: boolean
}

function ChartContainer({
  config,
  className,
  children,
  accessibilityLayer = true,
}: ChartContainerProps) {
  const colors = Object.fromEntries(
    Object.entries(config)
      .filter(([, item]) => item.color)
      .map(([key, item]) => [`--color-${key}`, item.color!])
  ) as React.CSSProperties
  return (
    <div
      data-chart="true"
      className={cn(
        "h-[220px] min-h-[180px] w-full text-xs [&_.recharts-cartesian-axis-tick_text]:fill-muted-foreground [&_.recharts-cartesian-grid_line]:stroke-border/60 [&_.recharts-tooltip-cursor]:stroke-border",
        className
      )}
      style={colors}
    >
      <ResponsiveContainer width="100%" height="100%">
        {React.cloneElement(children, { accessibilityLayer } as object)}
      </ResponsiveContainer>
    </div>
  )
}

type TooltipPayloadItem = {
  name?: string
  dataKey?: string
  value?: string | number
  color?: string
  payload?: Record<string, unknown>
}

type ChartTooltipContentProps = {
  active?: boolean
  payload?: TooltipPayloadItem[]
  label?: React.ReactNode
  labelFormatter?: (label: React.ReactNode) => React.ReactNode
  formatter?: (value: string | number, name: string) => React.ReactNode
}

function ChartTooltipContent({
  active,
  payload,
  label,
  labelFormatter,
  formatter,
}: ChartTooltipContentProps) {
  if (!active || !payload?.length) return null
  return (
    <div className="grid min-w-32 gap-1.5 rounded-lg border bg-popover px-3 py-2 text-popover-foreground shadow-md">
      <p className="font-medium">
        {labelFormatter ? labelFormatter(label) : label}
      </p>
      {payload.map((item, index) => {
        const key = String(item.dataKey ?? item.name ?? index)
        const name = item.name ?? key
        return (
          <div
            className="flex items-center justify-between gap-4"
            key={`${key}-${index}`}
          >
            <span className="flex items-center gap-2 text-muted-foreground">
              <span
                aria-hidden="true"
                className="size-2 rounded-full"
                style={{ backgroundColor: item.color }}
              />
              {name}
            </span>
            <span className="font-mono tabular-nums">
              {formatter
                ? formatter(item.value ?? "—", name)
                : (item.value ?? "—")}
            </span>
          </div>
        )
      })}
    </div>
  )
}

function ChartLegendContent({ payload }: LegendProps) {
  if (!payload?.length) return null
  return (
    <div className="flex flex-wrap items-center justify-center gap-x-4 gap-y-2 pt-2">
      {payload.map((item, index) => (
        <span
          className="flex items-center gap-2 text-xs text-muted-foreground"
          key={`${item.value}-${index}`}
        >
          <span
            aria-hidden="true"
            className="size-2 rounded-full"
            style={{ backgroundColor: item.color }}
          />
          {item.value}
        </span>
      ))}
    </div>
  )
}

const ChartTooltip = Tooltip
const ChartLegend = Legend

export {
  ChartContainer,
  ChartLegend,
  ChartLegendContent,
  ChartTooltip,
  ChartTooltipContent,
}
