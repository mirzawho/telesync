import {
  AlertTriangleIcon,
  InboxIcon,
  LoaderCircleIcon,
  RefreshCwIcon,
} from "lucide-react"
import type * as React from "react"

import { Button } from "@workspace/ui/components/button"
import { Card, CardContent } from "@workspace/ui/components/card"
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyMedia,
} from "@workspace/ui/components/empty"
import { Skeleton } from "@workspace/ui/components/skeleton"
import { cn } from "@workspace/ui/lib/utils"
import { isConnectionFailureMessage } from "@/lib/api"

export function EmptyState({
  icon: Icon = InboxIcon,
  title,
  description,
  action,
  variant = "standard",
  className,
}: {
  icon?: React.ComponentType<{ className?: string }>
  title: string
  description?: string
  action?: React.ReactNode
  variant?: "compact" | "standard"
  className?: string
}) {
  const compact = variant === "compact"

  return (
    <Empty
      className={cn(
        "min-h-0 gap-2 px-6 py-12",
        compact && "gap-1.5 px-4 py-6",
        className
      )}
    >
      <EmptyMedia className={compact ? "size-8" : "size-10"}>
        <Icon className={compact ? "size-4" : "size-5"} />
      </EmptyMedia>
      <br />
      <p className="text-sm font-bold">{title}</p>
      {description && (
        <EmptyDescription className="max-w-sm text-center">
          {description}
        </EmptyDescription>
      )}
      <br />
      {action && <EmptyContent className="pt-2">{action}</EmptyContent>}
    </Empty>
  )
}

export function EmptyStateSurface({
  empty,
  children,
}: {
  empty: boolean
  children: React.ReactNode
}) {
  return (
    <div
      data-slot="empty-state-surface"
      className={cn("rounded-xl bg-card", !empty && "border")}
    >
      {children}
    </div>
  )
}

export function ErrorState({
  title = "بارگذاری ناموفق بود",
  message,
  onRetry,
}: {
  title?: string
  message: string
  onRetry?: () => void
}) {
  const connectionFailure = isConnectionFailureMessage(message)

  return (
    <Card className="border-destructive/30">
      <CardContent className="flex flex-col items-center gap-3 py-8 text-center">
        <div className="flex size-10 items-center justify-center rounded-full bg-destructive/10 text-destructive">
          <AlertTriangleIcon className="size-5" />
        </div>
        <div className="flex flex-col gap-1">
          <p className="text-sm font-medium">
            {connectionFailure ? "ارتباط با سرویس برقرار نشد" : title}
          </p>
          <p className="max-w-md text-sm text-muted-foreground">
            {connectionFailure
              ? "اتصال شبکه را بررسی کنید و دوباره تلاش کنید."
              : message}
          </p>
        </div>
        {onRetry && (
          <Button variant="outline" size="sm" onClick={onRetry}>
            <RefreshCwIcon />
            تلاش دوباره
          </Button>
        )}
      </CardContent>
    </Card>
  )
}

export function LoadingState({
  label = "در حال بارگذاری…",
}: {
  label?: string
}) {
  return (
    <div className="flex items-center justify-center gap-2 py-12 text-sm text-muted-foreground">
      <LoaderCircleIcon className="size-4 animate-spin" aria-hidden="true" />
      <span role="status">{label}</span>
    </div>
  )
}

export function StatCardSkeleton() {
  return (
    <Card className="py-4">
      <CardContent className="flex flex-col gap-3">
        <Skeleton className="h-4 w-24" />
        <Skeleton className="h-7 w-16" />
        <Skeleton className="h-3 w-32" />
      </CardContent>
    </Card>
  )
}
