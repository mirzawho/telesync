import { cn } from "@workspace/ui/lib/utils"

import { accountStatusText, isAccountConnected } from "@/lib/telegram-account"
import { accountOptionLabel } from "@/components/accounts/account-option"
import {
  TelegramAccountSelector,
  type TelegramAccountSingleSelectorProps,
} from "@/components/accounts/telegram-account-selector"
import type { TelegramAccount } from "@/lib/types"

export type AccountComboboxProps = Omit<
  TelegramAccountSingleSelectorProps,
  "mode"
>

/** Compatibility facade; new consumers should use TelegramAccountSelector. */
export function AccountCombobox(props: AccountComboboxProps) {
  return <TelegramAccountSelector mode="single" {...props} />
}

// AccountPausedNotice is what a workflow or webhook shows when the account it
// is bound to is no longer connected.
//
// It is deliberately a state and not a repair. The panel must never reroute a
// workflow through another account: one user's session is not a fallback for
// another (or for their own disconnected one), and quietly publishing under a
// different identity would be the worst possible outcome of a dropped
// connection. The reader picks a different account or reconnects this one.
export function AccountPausedNotice({
  account,
  onReconnect,
  className,
}: {
  account: TelegramAccount | undefined
  onReconnect?: () => void
  className?: string
}) {
  if (!account) {
    return (
      <p
        data-slot="account-unbound"
        role="status"
        className={cn(
          "rounded-lg bg-amber-500/10 px-3 py-2 text-sm text-amber-800",
          className
        )}
      >
        این مورد هنوز به حسابی متصل نشده است و اجرا نمی‌شود. حسابی را انتخاب
        کنید تا فعال شود.
      </p>
    )
  }
  if (isAccountConnected(account)) return null
  return (
    <div
      data-slot="account-paused"
      role="status"
      className={cn(
        "flex flex-wrap items-center gap-2 rounded-lg bg-amber-500/10 px-3 py-2 text-sm text-amber-800",
        className
      )}
    >
      <span className="min-w-0 flex-1">
        حساب «{accountOptionLabel(account)}» متصل نیست (
        {accountStatusText(account)}). این مورد متوقف مانده است و از طریق حساب
        دیگری اجرا نمی‌شود.
      </span>
      {onReconnect && (
        <button
          type="button"
          className="underline underline-offset-4"
          onClick={onReconnect}
        >
          اتصال دوباره
        </button>
      )}
    </div>
  )
}
