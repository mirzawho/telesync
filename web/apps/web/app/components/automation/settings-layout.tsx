import * as React from "react"

import { cn } from "@workspace/ui/lib/utils"

/**
 * A responsive RTL settings section: its title/context sits in the right
 * column, with the controls aligned in the left column on wide screens and
 * stacked above them on narrow screens.
 */
export function SettingsSection({
  id,
  title,
  description,
  children,
  className,
}: {
  id: string
  title: string
  description?: React.ReactNode
  children: React.ReactNode
  className?: string
}) {
  return (
    <section
      aria-labelledby={id}
      className={cn(
        "grid gap-x-8 gap-y-4 md:grid-cols-[minmax(12rem,0.8fr)_minmax(0,1.2fr)]",
        className
      )}
    >
      <div className="flex flex-col gap-1">
        <h2 id={id} className="text-sm font-semibold">
          {title}
        </h2>
        {description && (
          <p className="text-xs leading-5 text-muted-foreground">
            {description}
          </p>
        )}
      </div>
      <div className="flex min-w-0 flex-col gap-4">{children}</div>
    </section>
  )
}

/** Label/context and control pair for consistent settings rows. */
export function SettingsField({
  label,
  description,
  children,
  className,
}: {
  label: React.ReactNode
  description?: React.ReactNode
  children: React.ReactNode
  className?: string
}) {
  return (
    <div
      className={cn(
        "grid min-w-0 gap-x-6 gap-y-2 md:grid-cols-[minmax(0,1fr)_minmax(12rem,1fr)] md:items-center",
        className
      )}
    >
      <div className="flex flex-col gap-1">
        {label}
        {description && (
          <p className="text-xs leading-5 text-muted-foreground">
            {description}
          </p>
        )}
      </div>
      <div className="min-w-0">{children}</div>
    </div>
  )
}
