import { cn } from "@workspace/ui/lib/utils"
import { Avatar, AvatarFallback } from "@workspace/ui/components/avatar"
import { Badge } from "@workspace/ui/components/badge"
import { ArrowLeftIcon, UserRoundIcon } from "lucide-react"

import {
  accountStatusTone,
  accountStatusText,
  serverLabel,
} from "@/lib/telegram-account"
import type { TelegramAccount } from "@/lib/types"

const STATUS_VARIANT = {
  ok: "success",
  busy: "secondary",
  warn: "warning",
  off: "muted",
  bad: "destructive",
} as const

/** A non-sensitive primary label: never a phone number or opaque account ID. */
export function accountOptionLabel(account: TelegramAccount): string {
  const displayName = account.remote_display_name?.trim()
  if (displayName) return displayName
  const username = account.remote_username?.trim()
  if (username) return `@${username}`
  return "حساب تلگرام"
}

/**
 * Shared personal-account identity/status rendering for selectors and lists.
 * Props are UI-only; callers supply the authenticated personal-account API's
 * account records.
 */
export function TelegramAccountIdentity({
  account,
  className,
  arrow = false,  
}: {
  account: TelegramAccount
  className?: string
  arrow?: boolean
}) {
  const label = accountOptionLabel(account)
  const username = account.remote_username?.trim()
  const showUsername = Boolean(username && label !== `@${username}`)
  const networkLabel = serverLabel(account.server_key, account.network_type)
  return (
    <div className={cn("flex w-full min-w-0 items-center gap-2", className)}>
      <div className="flex min-w-0 flex-1 flex-col gap-0.5">
        <strong className="min-w-0 truncate text-sm">{label}</strong>
        <div className="flex min-w-0 flex-nowrap items-center gap-1 overflow-hidden">
          <Badge
            variant={STATUS_VARIANT[accountStatusTone(account)]}
            className="shrink-0 px-1.5 py-0 text-[0.65rem] leading-4"
          >
            {accountStatusText(account)}
          </Badge>
          {showUsername && (
            <Badge
              variant="muted"
              className="max-w-[8rem] min-w-0 truncate px-1.5 py-0 text-[0.65rem] leading-4"
              dir="ltr"
              title={`@${username}`}
            >
              @{username}
            </Badge>
          )}
          <Badge
            variant="muted"
            className="max-w-[8rem] min-w-0 truncate px-1.5 py-0 text-[0.65rem] leading-4"
            title={networkLabel}
          >
            {networkLabel}
          </Badge>
        </div>
      </div>
      {arrow && <ArrowLeftIcon size={16} />}
    </div>
  )
}

/** Compatibility facade for existing account-option consumers. */
export function AccountOption(props: {
  account: TelegramAccount
  layout?: "stacked" | "inline"
  className?: string
}) {
  return <TelegramAccountIdentity {...props} />
}
