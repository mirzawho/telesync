import * as React from "react"
import { useFetcher, useNavigation } from "react-router"

import { Badge } from "@workspace/ui/components/badge"
import { Button } from "@workspace/ui/components/button"
import { Checkbox } from "@workspace/ui/components/checkbox"
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@workspace/ui/components/dialog"
import { Label } from "@workspace/ui/components/label"
import { Separator } from "@workspace/ui/components/separator"
import { Skeleton } from "@workspace/ui/components/skeleton"
import {
  Tabs,
  TabsContent,
  TabsList,
  TabsTrigger,
} from "@workspace/ui/components/tabs"

import { SubmitButton } from "@/components/submit-button"
import {
  buildReport,
  draftEquals,
  globalPermissionLabels,
  holdsGlobal,
  manageNeedsView,
  normalizeDraft,
  serializeDraft,
  toggleGlobal,
  type PermissionDraft,
  type PermissionsPayload,
  type ReportGroup,
} from "@/lib/admin-permissions"
import type { GlobalPermission, User } from "@/lib/types"

export const permissionsTabs = [
  { value: "report", label: "گزارش دسترسی‌ها" },
  { value: "channels", label: "کانال‌ها" },
  { value: "categories", label: "دسته‌بندی‌ها" },
  { value: "wordpress", label: "سایت‌های وردپرسی" },
  { value: "users", label: "مدیرها" },
  { value: "automation", label: "اتوماسیون" },
  { value: "stats", label: "آمار" },
] as const
export type PermissionsTab = (typeof permissionsTabs)[number]["value"]

const permissionGroups: Record<
  Exclude<PermissionsTab, "report">,
  GlobalPermission[]
> = {
  channels: ["channels.view", "channels.create"],
  categories: ["categories.view", "categories.create", "categories.manage_all"],
  wordpress: ["wordpress.view", "wordpress.create"],
  users: ["users.view", "users.manage"],
  automation: ["automation.view", "webhooks.manage", "workflows.manage"],
  stats: ["stats.view_all_resources", "stats.view_hardware"],
}

export function AdministratorPermissionsContent({
  user,
  draft,
  loaded,
  tab,
  onTabChange,
  pending,
  error,
  onClose,
  onDraftChange,
  onSave,
}: {
  user: User
  draft: PermissionDraft
  loaded: PermissionsPayload | null
  tab?: PermissionsTab
  onTabChange?: (tab: PermissionsTab) => void
  pending: boolean
  error?: string
  onClose: () => void
  onDraftChange: (draft: PermissionDraft) => void
  onSave: () => void
}) {
  const [innerTab, setInnerTab] = React.useState<PermissionsTab>("report")
  const activeTab = tab ?? innerTab
  return (
    <>
      <DialogHeader>
        <DialogTitle>مدیریت دسترسی‌ها</DialogTitle>
        <p className="text-sm text-muted-foreground">
          شما در حال تغییر دسترسی ها برای <span dir="ltr" className="font-bold">{user.username}</span> هستید.
        </p>
      </DialogHeader>
      <form
        id={`permissions-form-${user.id}`}
        className="flex min-h-0 flex-1 flex-col gap-4"
        noValidate
        onSubmit={(event) => {
          event.preventDefault()
          if (!pending) onSave()
        }}
      >
        <Tabs
          value={activeTab}
          onValueChange={(next) => {
            const value = next as PermissionsTab
            setInnerTab(value)
            onTabChange?.(value)
          }}
          className="flex min-h-0 flex-col"
        >
          <TabsList className="h-auto w-full flex-wrap justify-start">
            {permissionsTabs.map((item) => (
              <TabsTrigger key={item.value} value={item.value}>
                {item.label}
              </TabsTrigger>
            ))}
          </TabsList>
          <div className="mt-3 min-h-0 flex-1 overflow-y-auto pe-1">
            <TabsContent value="report" className="mt-0">
              <div className="flex flex-col gap-4">
                {loaded && !draftEquals(draft, normalizeDraft(loaded)) && (
                  <Badge variant="muted">تغییرات ذخیره‌نشده</Badge>
                )}

                <div className="grid md:grid-cols-2 gap-2">
                  {buildReport(draft, undefined, loaded).groups.map(
                    (group, index) => (
                      <React.Fragment key={group.key}>
                        <ReportSection group={group} />
                      </React.Fragment>
                    )
                  )}
                </div>
              </div>
            </TabsContent>
            {permissionsTabs
              .filter((item) => item.value !== "report")
              .map((item) => (
                <TabsContent
                  key={item.value}
                  value={item.value}
                  className="mt-0"
                >
                  <section className="flex flex-col gap-3">
                    <div className="grid md:grid-cols-2 gap-2">
                      {permissionGroups[item.value].map((permission) => (
                        <PermissionCheckbox
                          key={permission}
                          value={permission}
                          draft={draft}
                          onChange={onDraftChange}
                        />
                      ))}
                      {item.value === "channels" && (
                        <PermissionCheckbox
                          value="content.publish"
                          draft={draft}
                          onChange={onDraftChange}
                        />
                      )}
                    </div>
                  </section>
                </TabsContent>
              ))}
          </div>
        </Tabs>

        <DialogFooter>
          <Button
            type="button"
            variant="outline"
            onClick={onClose}
            disabled={pending}
          >
            انصراف
          </Button>
          <SubmitButton pending={pending} submittingLabel="در حال ذخیره...">
            ذخیره دسترسی‌ها
          </SubmitButton>
        </DialogFooter>
      </form>
    </>
  )
}

function PermissionCheckbox({
  value,
  draft,
  onChange,
}: {
  value: GlobalPermission
  draft: PermissionDraft
  onChange: (draft: PermissionDraft) => void
}) {
  const id = `permission-${value}`
  const needs = manageNeedsView[value]
  return (
    <Label
      htmlFor={id}
      className="flex cursor-pointer items-center gap-2 rounded-lg border px-3 py-2 hover:bg-muted/50"
    >
      <Checkbox
        id={id}
        checked={holdsGlobal(draft, value)}
        disabled={Boolean(needs && !holdsGlobal(draft, needs))}
        onCheckedChange={() => onChange(toggleGlobal(draft, value))}
      />
      <span className="text-sm">{globalPermissionLabels[value]}</span>
    </Label>
  )
}

function ReportSection({ group }: { group: ReportGroup }) {
  return (
    <section className="flex flex-col gap-2 p-4 rounded-xl border h-fit">
      <h3 className="text-sm font-medium">{group.title}</h3>
      <ul className="flex flex-col gap-1.5">
        {group.lines.map((line) => (
          <li key={line.key} className="flex items-center justify-between gap-2 text-sm">
            <span className="text-muted-foreground">{line.label}</span>
            {line.state === "allowed" ? (
              <Badge variant="success">مجاز</Badge>
            ) : (
              <Badge variant="muted">غیرمجاز</Badge>
            )}
          </li>
        ))}
      </ul>
    </section>
  )
}

export function AdministratorPermissionsDialog({
  user,
  error,
  onClose,
  onSave,
}: {
  user: User
  error?: string
  onClose: () => void
  onSave: (form: Record<string, string>) => void
}) {
  const fetcher = useFetcher<PermissionsLoadResult>()
  const navigation = useNavigation()
  const pending = navigation.state === "submitting"
  const [draft, setDraft] = React.useState<PermissionDraft | null>(null)
  const requested = React.useRef(false)
  const retry = () => loadPermissions(fetcher, user.id)
  React.useEffect(() => {
    if (!requested.current) {
      requested.current = true
      loadPermissions(fetcher, user.id)
    }
  }, [fetcher, user.id])
  React.useEffect(() => {
    if (fetcher.data?.permissions)
      setDraft(normalizeDraft(fetcher.data.permissions))
  }, [fetcher.data])
  return (
    <Dialog open onOpenChange={(next) => !next && !pending && onClose()}>
      <DialogContent className="flex max-h-[88dvh] max-w-[840px] flex-col overflow-hidden">
        {!draft ? (
          <>
            <DialogHeader>
              <DialogTitle>مدیریت دسترسی‌ها</DialogTitle>
              <p className="text-sm text-muted-foreground">
                مدیر: <span dir="ltr">{user.username}</span>
              </p>
            </DialogHeader>
            {fetcher.data?.permissionsError ? (
              <div className="flex flex-col gap-3">
                <p
                  role="alert"
                  className="rounded-lg bg-destructive/10 px-3 py-2 text-sm text-destructive"
                >
                  {fetcher.data.permissionsError}
                </p>
                <Button
                  variant="outline"
                  size="sm"
                  onClick={retry}
                  className="self-start"
                >
                  تلاش دوباره
                </Button>
              </div>
            ) : (
              <div className="flex flex-col gap-3" aria-busy="true">
                <span className="sr-only">در حال بارگذاری دسترسی‌ها…</span>
                <Skeleton className="h-9 w-full" />
                <Skeleton className="h-24 w-full" />
              </div>
            )}
          </>
        ) : (
          <AdministratorPermissionsContent
            user={user}
            draft={draft}
            loaded={fetcher.data?.permissions ?? null}
            pending={pending}
            error={error}
            onClose={onClose}
            onDraftChange={setDraft}
            onSave={() =>
              onSave({
                intent: "permissions",
                id: String(user.id),
                ...serializeDraft(draft),
              })
            }
          />
        )}
      </DialogContent>
    </Dialog>
  )
}

interface PermissionsLoadResult {
  permissions?: PermissionsPayload
  permissionsError?: string
}
function loadPermissions(
  fetcher: {
    submit: (
      data: Record<string, string>,
      options: { method: "post" }
    ) => Promise<unknown>
  },
  id: number
) {
  void fetcher.submit(
    { intent: "permissions-load", id: String(id) },
    { method: "post" }
  )
}
