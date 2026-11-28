import {
  InfoIcon,
  Link2Icon,
  LogOutIcon,
  MoreVerticalIcon,
  PlugZapIcon,
  RadioTowerIcon,
  SendIcon,
  TagsIcon,
  UnplugIcon,
} from "lucide-react"
import * as React from "react"

import {
  accountActionsFor,
  accountStatusText,
  accountStatusTone,
  accountTitle,
  serverLabel,
  type AccountAction,
  type AccountTone,
} from "@/lib/telegram-account"
import { DataTable, type DataTableColumn } from "@/components/data-table"
import type { TelegramAccount, TelegramServer } from "@/lib/types"
import { Badge } from "@workspace/ui/components/badge"
import { Avatar, AvatarFallback } from "@workspace/ui/components/avatar"
import { Button } from "@workspace/ui/components/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@workspace/ui/components/dialog"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@workspace/ui/components/dropdown-menu"
import { cn } from "@workspace/ui/lib/utils"

// What is never shown is as important as what is: no session bytes, credential,
// full phone number, or invented profile image. The phone shown in details is
// only the masked value supplied by the API.

const TONE_VARIANT: Record<
  AccountTone,
  "success" | "warning" | "muted" | "secondary" | "destructive"
> = {
  ok: "success",
  busy: "secondary",
  warn: "warning",
  off: "muted",
  bad: "destructive",
}

// AccountIcon is the network the account is on. It names the network, not the
// brand of a session: a custom backend is drawn as a server, not as Telegram.
export function AccountIcon({
  account,
  className,
}: {
  account: TelegramAccount
  className?: string
}) {
  const Icon = account.network_type === "custom" ? RadioTowerIcon : SendIcon
  return (
    <div
      aria-hidden="true"
      className={cn(
        "flex size-10 shrink-0 items-center justify-center rounded-full bg-muted text-muted-foreground",
        className
      )}
    >
      <Icon className="size-5" />
    </div>
  )
}

export function AccountStatusBadge({
  account,
  className,
}: {
  account: TelegramAccount
  className?: string
}) {
  return (
    <Badge
      variant={TONE_VARIANT[accountStatusTone(account)]}
      className={className}
    >
      {accountStatusText(account)}
    </Badge>
  )
}

export function AccountAvatar({
  account,
  className,
}: {
  account: TelegramAccount
  className?: string
}) {
  const name = accountTitle(account)
  const initial = [...name.trim()][0] || "?"
  return (
    <Avatar aria-hidden="true" className={cn("size-10", className)}>
      <AvatarFallback className="bg-primary/10 font-semibold text-primary">
        {initial}
      </AvatarFallback>
    </Avatar>
  )
}

export type AccountActionHandler = (
  account: TelegramAccount,
  action: AccountAction
) => void

export function AccountList({
  accounts,
  servers = [],
  onAction,
  now: _now = Date.now(),
  className,
}: {
  accounts: TelegramAccount[]
  servers?: readonly TelegramServer[]
  onAction: AccountActionHandler
  now?: number
  className?: string
}) {
  const serverNames = new Map(
    servers.map((server) => [server.key, server.name])
  )
  const columns: DataTableColumn<TelegramAccount>[] = [
    {
      id: "account",
      header: "حساب",
      headerClassName: "min-w-[240px]",
      className: "min-w-[240px]",
      cell: (account) => {
        const username = account.remote_username
        return (
          <div className="flex min-w-0 items-center gap-4">
            <AccountAvatar account={account} className="size-8" />
            <div className="flex flex-col min-w-0">
              <span className="max-w-[150px] truncate text-sm font-medium">
                {accountTitle(account)}
              </span>
              {username && accountTitle(account) !== `@${username}` ? (
                <span
                  dir="ltr"
                  className="shrink-0 text-xs text-muted-foreground"
                >
                  @{username}
                </span>
              ) : null}
            </div>
          </div>
        )
      },
    },
    {
      id: "server",
      header: "سرور",
      headerClassName: "min-w-[150px]",
      cell: (account) =>
        serverLabel(
          account.server_key,
          account.network_type,
          serverNames.get(account.server_key)
        ),
    },
    {
      id: "status",
      header: "وضعیت",
      cell: (account) => <AccountStatusBadge account={account} />,
    },
    {
      id: "last-connected",
      header: "آخرین اتصال",
      headerClassName: "min-w-[170px]",
      cell: (account) => formatAccountDate(account.last_connected_at),
      className: "text-start",
      dir: "ltr",
    },
  ]

  return (
    <div dir="rtl" className="rounded-xl border bg-card">
      <DataTable<TelegramAccount>
        rows={accounts}
        columns={columns}
        getRowKey={(account) => account.id}
        getRowProps={(account) => ({ "data-account-id": account.id })}
        scrollLabel="جدول حساب‌های من"
        className={className}
        actionsHeader="عملیات"
        actionsHeaderClassName="w-12 text-end"
        actionsCellClassName="w-12 text-end"
        actions={(account) => {
          const actions = accountActionsFor(account)
          return actions.length > 0 ? (
            <AccountMenu
              account={account}
              actions={actions}
              onAction={onAction}
            />
          ) : null
        }}
      />
    </div>
  )
}

export function formatAccountDate(value: string | null | undefined): string {
  if (!value) return "—"
  const date = new Date(value)
  if (!Number.isFinite(date.getTime())) return "—"
  return new Intl.DateTimeFormat("fa-IR", {
    dateStyle: "medium",
    timeStyle: "short",
  }).format(date)
}

function AccountMenu({
  account,
  actions,
  onAction,
}: {
  account: TelegramAccount
  actions: AccountAction[]
  onAction: AccountActionHandler
}) {
  const has = (action: AccountAction) => actions.includes(action)
  return (
    <DropdownMenu>
      <DropdownMenuTrigger
        render={
          <Button
            variant="ghost"
            size="icon-sm"
            aria-label={`عملیات حساب ${accountTitle(account)}`}
          />
        }
      >
        <MoreVerticalIcon />
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end">
        {has("connect") && (
          <DropdownMenuItem onClick={() => onAction(account, "connect")}>
            <PlugZapIcon />
            {account.last_connected_at ? "اتصال دوباره" : "اتصال"}
          </DropdownMenuItem>
        )}
        {has("disconnect") && (
          <DropdownMenuItem onClick={() => onAction(account, "disconnect")}>
            <UnplugIcon />
            قطع اتصال
          </DropdownMenuItem>
        )}
        {has("channels") && (
          <DropdownMenuItem onClick={() => onAction(account, "channels")}>
            <TagsIcon />
            کانال‌های این حساب
          </DropdownMenuItem>
        )}
        {has("details") && (
          <DropdownMenuItem onClick={() => onAction(account, "details")}>
            <InfoIcon />
            جزئیات حساب
          </DropdownMenuItem>
        )}
        {has("logout") && (
          <>
            <DropdownMenuSeparator />
            <DropdownMenuItem onClick={() => onAction(account, "logout")}>
              <LogOutIcon />
              خروج از حساب کاربری
            </DropdownMenuItem>
          </>
        )}
      </DropdownMenuContent>
    </DropdownMenu>
  )
}

function DetailRow({
  label,
  children,
}: {
  label: string
  children: React.ReactNode
}) {
  return (
    <div className="flex min-w-0 items-center justify-between gap-4 border-b py-2.5 last:border-b-0">
      <span className="shrink-0 text-sm text-muted-foreground">{label}</span>
      <span className="min-w-0 text-end text-sm">{children}</span>
    </div>
  )
}

// AccountDetailsContent is what the details view shows about one account and
// nothing else. There is no field here for a session, a token or a full phone
// number, because there is no such field on the record. It is its own component
// so the dialog's portal cannot be the only place this content exists.
export function AccountDetailsContent({
  account,
  servers = [],
  now = Date.now(),
}: {
  account: TelegramAccount | null
  servers?: readonly TelegramServer[]
  now?: number
}) {
  if (!account) return null
  return (
    <div className="flex min-w-0 flex-col">
      <div className="mb-5 flex flex-col items-center gap-1.5 text-center">
        <AccountAvatar account={account} className="size-20 text-2xl" />
        <h3 className="max-w-full text-lg font-bold break-words">
          {accountTitle(account)}
        </h3>

        <div dir="ltr" className="flex flex-nowrap items-center gap-2 text-xs text-muted-foreground">
          <span>
            {account.remote_username ? (
              <span dir="ltr">@{account.remote_username}</span>
            ) : (
              "—"
            )}
          </span>

          <div className="size-1 bg-muted-foreground rounded-full"></div>

          <span>
            {account.phone_number_masked || "—"}
          </span>

          <div className="size-1 bg-muted-foreground rounded-full"></div>

          <span>
            {serverLabel(
              account.server_key,
              account.network_type,
              servers.find((server) => server.key === account.server_key)?.name
            )}
          </span>
        </div>
      </div>
    </div>
  )
}

export function AccountDetailsDialog({
  account,
  servers = [],
  open,
  onOpenChange,
  onLogout,
  now = Date.now(),
}: {
  account: TelegramAccount | null
  servers?: readonly TelegramServer[]
  open: boolean
  onOpenChange: (open: boolean) => void
  onLogout: (account: TelegramAccount) => void
  now?: number
}) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className={ACCOUNT_DETAILS_DIALOG_CLASS}>
        <DialogHeader>
          <DialogTitle className="sr-only">جزئیات حساب</DialogTitle>
          <DialogDescription className="sr-only">
            اطلاعات حساب تلگرامی شما
          </DialogDescription>
        </DialogHeader>
        <div className="flex flex-col gap-4">
          <AccountDetailsContent
            account={account}
            servers={servers}
            now={now}
          />
          {account ? (
            <Button
              type="button"
              variant="ghost"
              className="w-full text-destructive"
              onClick={() => {
                onOpenChange(false)
                onLogout(account)
              }}
            >
              <LogOutIcon data-icon="inline-start" />
              خروج از حساب کاربری
            </Button>
          ) : null}
        </div>
      </DialogContent>
    </Dialog>
  )
}

export const ACCOUNT_DETAILS_DIALOG_CLASS =
  "max-h-[min(90dvh,42rem)] min-w-0 gap-3 overflow-y-auto overflow-x-hidden p-5 sm:w-[min(100%-2rem,440px)]"

// NoAccountsState is what a reader with no account sees anywhere an account is
// needed. The words are the product's own: it says to add an account, and it
// never says "permission denied", which would send them to an administrator
// who cannot help them.
export function NoAccountsState({
  onAdd,
  icon: Icon = Link2Icon,
  compact = false,
}: {
  onAdd: () => void
  icon?: React.ComponentType<{ className?: string }>
  compact?: boolean
}) {
  return (
    <div
      className={cn(
        "flex flex-col items-center justify-center gap-3 px-6 py-12 text-center",
        compact && "gap-2 px-4 py-7"
      )}
    >
      <div className="flex size-12 items-center justify-center rounded-full bg-muted text-muted-foreground">
        <Icon className="size-6" />
      </div>
      <p data-slot="no-accounts-message" className="text-sm font-medium">
        هنوز هیچ حساب تلگرامی متصل نکرده‌اید.
      </p>
      <p className="max-w-sm text-sm text-muted-foreground">
        برای دیدن کانال‌ها و ارسال پیام، نخست یکی از حساب‌های تلگرامی خودتان را
        به پنل متصل کنید.
      </p>
      <Button
        onClick={onAdd}
        data-slot="add-account-action"
        size={compact ? "sm" : "default"}
      >
        <Link2Icon data-icon="inline-start" />
        افزودن حساب
      </Button>
    </div>
  )
}
