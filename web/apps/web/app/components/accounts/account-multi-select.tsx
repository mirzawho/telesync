import { UsersIcon } from "lucide-react"

import { accountOptionLabel } from "@/components/accounts/account-option"
import {
  TelegramAccountSelector,
  type TelegramAccountMultipleSelectorProps,
} from "@/components/accounts/telegram-account-selector"
import type { TelegramAccount } from "@/lib/types"
import { Badge } from "@workspace/ui/components/badge"
import { cn } from "@workspace/ui/lib/utils"

export type AccountMultiSelectProps = Omit<
  TelegramAccountMultipleSelectorProps,
  "mode" | "className"
>

/** Compatibility facade; new consumers should use TelegramAccountSelector. */
export function AccountMultiSelect(props: AccountMultiSelectProps) {
  return <TelegramAccountSelector mode="multiple" {...props} />
}

// AccountOriginLabel is the badge a channel row carries when the same remote
// channel could be reached through more than one of the reader's accounts. It
// names the account, never the server: one server can hold several accounts and
// a server key would not tell two rows apart.
export function AccountOriginLabel({
  account,
  className,
}: {
  account: TelegramAccount | undefined
  className?: string
}) {
  return (
    <Badge
      variant="secondary"
      data-slot="account-origin"
      className={cn(className, 'text-[10px] font-normal')}
      title="حسابی که این کانال از طریق آن در دسترس است"
    >
      <UsersIcon
        aria-hidden="true"
      />
      {account ? accountOptionLabel(account) : "حساب نامشخص"}
    </Badge>
  )
}
