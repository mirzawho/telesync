import type { ReactNode, ComponentType } from "react"

import {
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@workspace/ui/components/card"
import { cn } from "@workspace/ui/lib/utils"

type MetricIcon = ComponentType<{ className?: string; "aria-hidden"?: boolean }>

/**
 * Shared presentation for dashboard and operational-statistic metrics.
 * Callers own authorization and decide whether unavailable values are null or
 * explanatory text; this component never converts missing data to zero.
 */
export function StatMetricCard({
  label,
  value,
  icon: Icon,
  description,
  footer,
  className,
  contentClassName,
  labelClassName,
  valueClassName,
  iconClassName,
}: {
  label: string
  value: ReactNode
  icon?: MetricIcon
  description?: ReactNode
  footer?: ReactNode
  className?: string
  contentClassName?: string
  labelClassName?: string
  valueClassName?: string
  iconClassName?: string
}) {
  return (
    <Card className={cn("h-full min-w-0", className)}>
      <CardHeader className="min-w-0 gap-2">
        <CardDescription
          className={cn("flex min-w-0 items-center gap-2", labelClassName)}
        >
          {Icon && (
            <span
              className={cn(
                "flex size-7 shrink-0 items-center justify-center rounded-lg bg-muted text-foreground",
                iconClassName
              )}
            >
              <Icon className="size-4" aria-hidden />
            </span>
          )}
          <span className="min-w-0">{label}</span>
        </CardDescription>
        <CardTitle className={cn("min-w-0", valueClassName)}>{value}</CardTitle>
      </CardHeader>
      {(description || footer) && (
        <CardContent className={cn("min-w-0", contentClassName)}>
          {description}
          {footer && (
            <CardFooter className="mt-auto justify-end px-0 pb-0">
              {footer}
            </CardFooter>
          )}
        </CardContent>
      )}
    </Card>
  )
}
