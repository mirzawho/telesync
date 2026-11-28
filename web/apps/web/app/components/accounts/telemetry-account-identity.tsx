import type { TelemetryConnection } from "@/lib/types"
import { Avatar, AvatarFallback } from "@workspace/ui/components/avatar"

export function telemetryAccountName(connection: TelemetryConnection): string {
  const name = connection.display_name?.trim()
  if (name) return name
  const username = connection.username?.trim().replace(/^@/, "")
  if (username) return `@${username}`
  if (connection.telegram_user_id) return `Telegram ID ${connection.telegram_user_id}`
  const id = connection.connection_id.trim()
  return `Connection ${id.slice(-8)}`
}

/** Shared account identity presentation for Statistics Overview and Telegram. */
export function TelemetryAccountIdentity({
  connection,
  compact = false,
}: {
  connection: TelemetryConnection
  compact?: boolean
}) {
  const name = telemetryAccountName(connection)
  const username = connection.username?.trim().replace(/^@/, "")
  const secondary =
    username && name !== `@${username}`
      ? `@${username}`
      : connection.phone_masked?.trim() || undefined
  return (
    <div className="flex min-w-0 items-center gap-2" data-account-identity={connection.connection_id}>
      <Avatar className={compact ? "size-8" : "size-10"}>
        <AvatarFallback>{name.slice(0, 1)}</AvatarFallback>
      </Avatar>
      <span className="flex min-w-0 flex-col">
        <strong className="truncate text-sm font-medium">{name}</strong>
        {secondary && (
          <span className="truncate text-xs text-muted-foreground" dir="auto">
            {secondary}
          </span>
        )}
      </span>
    </div>
  )
}
