import { ChevronDownIcon, LoaderCircleIcon } from "lucide-react"
import * as React from "react"
import { Popover } from "@base-ui/react/popover"

import {
  Combobox,
  ComboboxChips,
  ComboboxChipsInput,
  ComboboxContent,
  ComboboxEmpty,
  ComboboxItem,
  ComboboxList,
  useComboboxAnchor,
} from "@workspace/ui/components/combobox"
import { Button } from "@workspace/ui/components/button"
import { Checkbox } from "@workspace/ui/components/checkbox"
import { Input } from "@workspace/ui/components/input"
import { cn } from "@workspace/ui/lib/utils"

import { EmptyState, LoadingState } from "@/components/states"
import {
  TelegramAccountIdentity,
  accountOptionLabel,
} from "@/components/accounts/account-option"
import { searchAccounts } from "@/lib/account-filter"
import type { TelegramAccount } from "@/lib/types"

type TelegramAccountSelectorBaseProps = {
  accounts: TelegramAccount[]
  className?: string
}

export type TelegramAccountSingleSelectorProps =
  TelegramAccountSelectorBaseProps & {
    mode: "single"
    value: string | undefined
    onChange: (accountID: string | undefined) => void
    loading?: boolean
    error?: string
    onRetry?: () => void
    placeholder?: string
    disabled?: boolean
    emptyText?: string
    id?: string
    "aria-label"?: string
  }

export type TelegramAccountMultipleSelectorProps =
  TelegramAccountSelectorBaseProps & {
    mode: "multiple"
    selected: string[]
    onToggle: (id: string) => void
    onSelectAll: () => void
    error?: string
    loading?: boolean
    onRetry?: () => void
    label?: string
  }

export type TelegramAccountSelectorProps =
  TelegramAccountSingleSelectorProps | TelegramAccountMultipleSelectorProps

/**
 * Selects from the caller-provided personal accounts. Single selection uses a
 * searchable combobox; multiple selection keeps the workspace's checkbox-list
 * interaction. Account eligibility and scope remain owned by the caller.
 */
export function TelegramAccountSelector(props: TelegramAccountSelectorProps) {
  if (props.mode === "single") {
    return <SingleAccountSelector {...props} />
  }
  return <MultipleAccountSelector {...props} />
}

function SingleAccountSelector({
  accounts,
  value,
  onChange,
  loading = false,
  error,
  onRetry,
  placeholder = "— حساب را انتخاب کنید —",
  disabled,
  emptyText = "حسابی یافت نشد.",
  className,
  id,
  "aria-label": ariaLabel = "حساب تلگرام",
}: Omit<TelegramAccountSingleSelectorProps, "mode">) {
  const anchor = useComboboxAnchor()
  const generatedId = React.useId()
  // A missing or stale id selects nothing; never substitute the first account.
  const chosen =
    value === undefined || value === ""
      ? undefined
      : (accounts.find((account) => account.id === value) ?? null)

  return (
    <div className={cn("w-full", className)}>
      <Combobox
        items={accounts}
        autoHighlight
        disabled={disabled}
        value={chosen}
        onValueChange={(next) => onChange((next as TelegramAccount | null)?.id)}
        itemToStringLabel={accountOptionLabel}
      >
        <ComboboxChips
          ref={anchor}
          className="w-full"
          data-disabled={disabled ? "" : undefined}
        >
          <ComboboxChipsInput
            id={id ?? generatedId}
            aria-label={ariaLabel}
            aria-busy={loading || Boolean(error)}
            placeholder={placeholder}
            className="text-sm"
          />
        </ComboboxChips>
        <ComboboxContent anchor={anchor}>
          {loading && <LoadingState label="در حال بارگذاری حساب‌ها…" />}
          {error && (
            <div
              className="flex items-center justify-between gap-2 py-2 text-xs text-destructive"
              role="alert"
            >
              <span>بارگذاری حساب‌ها ناموفق بود.</span>
              {onRetry && (
                <Button
                  type="button"
                  variant="link"
                  size="xs"
                  className="h-auto p-0 underline"
                  onClick={onRetry}
                >
                  تلاش دوباره
                </Button>
              )}
            </div>
          )}
          {!loading && !error && (
            <ComboboxEmpty>
              <EmptyState
                variant="compact"
                title={accounts.length === 0 ? "حسابی متصل نیست." : emptyText}
                className="px-2 py-3"
              />
            </ComboboxEmpty>
          )}
          <ComboboxList>
            {(account: TelegramAccount) => (
              <ComboboxItem key={account.id} value={account}>
                <TelegramAccountIdentity account={account} />
              </ComboboxItem>
            )}
          </ComboboxList>
        </ComboboxContent>
      </Combobox>
    </div>
  )
}

function MultipleAccountSelector({
  accounts,
  selected,
  onToggle,
  onSelectAll,
  error,
  loading = false,
  onRetry,
  label = "فیلتر حساب‌ها",
  className,
}: Omit<TelegramAccountMultipleSelectorProps, "mode">) {
  const [query, setQuery] = React.useState("")
  const searchId = React.useId()
  const countLabel = new Intl.NumberFormat("fa").format(selected.length)
  const only =
    selected.length === 1
      ? accounts.find((account) => account.id === selected[0])
      : undefined
  const triggerLabel =
    selected.length === 0
      ? "همه حساب‌ها"
      : only
        ? accountOptionLabel(only)
        : `${countLabel} حساب`
  const matches = searchAccounts(accounts, query)
  const checked = (id: string) => selected.includes(id)
  const allChecked = selected.length === 0

  return (
    <Popover.Root>
      <Popover.Trigger
        render={
          <Button
            data-slot="account-multi-select"
            variant="outline"
            size="sm"
            className={cn(
              "h-6 max-w-32 shrink-0 gap-1 rounded-full border-0 bg-muted px-2 font-normal text-xs",
              className
            )}
            aria-label={`${label}: ${triggerLabel}`}
            disabled={loading}
          />
        }
      >
        {loading ? <LoaderCircleIcon className="animate-spin" /> : null}
        <span className="truncate">
          {error ? "حساب‌ها نامشخص" : triggerLabel}
        </span>
        <ChevronDownIcon className="size-3.5 shrink-0" />
      </Popover.Trigger>
      <Popover.Portal>
        <Popover.Positioner
          side="bottom"
          align="start"
          sideOffset={5}
          className="z-50 max-w-[calc(100vw-1rem)] outline-none"
        >
          <Popover.Popup
            dir="rtl"
            className="w-[min(18rem,calc(100vw-1rem))] rounded-lg border bg-popover p-2 text-popover-foreground shadow-md"
          >
            <label className="sr-only" htmlFor={searchId}>
              جستجو در حساب‌ها
            </label>
            <Input
              id={searchId}
              type="search"
              aria-label="جستجو در حساب‌ها"
              value={query}
              onChange={(event) => setQuery(event.target.value)}
              placeholder="جستجو در حساب‌ها..."
              className="mb-2 h-8 rounded-md px-2 focus-visible:ring-2"
            />
            {error ? (
              <div
                className="flex items-center justify-between gap-2 py-2 text-xs text-destructive"
                role="alert"
              >
                <span>بارگذاری حساب‌ها ناموفق بود.</span>
                {onRetry && (
                  <Button
                    type="button"
                    variant="link"
                    size="xs"
                    className="h-auto p-0 underline"
                    onClick={onRetry}
                  >
                    تلاش دوباره
                  </Button>
                )}
              </div>
            ) : accounts.length === 0 ? (
              <EmptyState
                variant="compact"
                title="حسابی متصل نیست."
                className="px-2 py-3"
              />
            ) : (
              <>
                <div
                  className="max-h-52 overflow-y-auto"
                  role="group"
                  aria-label={label}
                >
                  <button
                    type="button"
                    role="checkbox"
                    aria-checked={allChecked}
                    onClick={onSelectAll}
                    className="flex w-full items-center gap-2 rounded px-2 py-1.5 text-right text-sm hover:bg-accent"
                  >
                    <Checkbox
                      checked={allChecked}
                      tabIndex={-1}
                      aria-hidden="true"
                    />
                    <span>همه حساب‌ها</span>
                  </button>
                  <div className="my-1 border-t" />
                  {matches.map((account) => (
                    <button
                      key={account.id}
                      type="button"
                      role="checkbox"
                      aria-checked={checked(account.id)}
                      onClick={() => onToggle(account.id)}
                      className="flex w-full items-center gap-2 rounded px-2 py-1.5 text-right text-sm hover:bg-accent"
                    >
                      <TelegramAccountIdentity
                        account={account}
                        className="flex-1"
                      />
                      <Checkbox
                        checked={checked(account.id)}
                        tabIndex={-1}
                        aria-hidden="true"
                      />
                    </button>
                  ))}
                  {matches.length === 0 && (
                    <EmptyState
                      variant="compact"
                      title="حسابی یافت نشد."
                      className="px-2 py-3"
                    />
                  )}
                </div>
                <div className="mt-1 border-t pt-1">
                  <Button
                    type="button"
                    variant="ghost"
                    size="xs"
                    onClick={onSelectAll}
                    className="h-7 w-full justify-start rounded px-2 text-right text-xs text-muted-foreground hover:text-foreground"
                  >
                    بازنشانی
                  </Button>
                </div>
              </>
            )}
          </Popover.Popup>
        </Popover.Positioner>
      </Popover.Portal>
    </Popover.Root>
  )
}
