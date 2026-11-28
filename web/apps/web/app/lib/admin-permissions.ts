import type { GlobalPermission } from "@/lib/types"

export interface PermissionsPayload {
  global: string[]
}

export interface PermissionDraft {
  globals: GlobalPermission[]
}

export const globalPermissionLabels: Record<GlobalPermission, string> = {
  "users.view": "مشاهده مدیرها",
  "users.manage": "مدیریت مدیرها",
  "channels.view": "مشاهده کانال‌ها",
  "channels.create": "مدیریت کانال‌ها",
  "categories.view": "مشاهده دسته‌بندی‌ها",
  "categories.create": "مدیریت دسته‌بندی‌ها",
  "categories.manage_all": "مدیریت همه دسته‌بندی‌ها",
  "wordpress.view": "مشاهده سایت‌های وردپرسی",
  "wordpress.create": "مدیریت سایت‌های وردپرسی",
  "servers.view": "مشاهده وضعیت سرورهای تلگرامی",
  "stats.view": "دسترسی قدیمی آمار",
  "stats.view_all_resources": "نمایش همه حساب‌های تلگرامی و سایت‌های وردپرسی",
  "stats.view_hardware": "نمایش وضعیت منابع سخت‌افزاری",
  "content.publish": "ارسال و انتشار محتوا",
  "automation.view": "مشاهده اتوماسیون",
  "webhooks.manage": "مدیریت وب‌هوک‌ها",
  "workflows.manage": "مدیریت ورک‌فلوها",
}

export const manageNeedsView: Partial<
  Record<GlobalPermission, GlobalPermission>
> = {
  "users.manage": "users.view",
  "channels.create": "channels.view",
  "categories.create": "categories.view",
  "categories.manage_all": "categories.view",
  "wordpress.create": "wordpress.view",
  "webhooks.manage": "automation.view",
  "workflows.manage": "automation.view",
}

export function withViewDependencies(selected: Iterable<GlobalPermission>) {
  const out = new Set(selected)
  for (const [manage, view] of Object.entries(manageNeedsView)) {
    if (out.has(manage as GlobalPermission)) out.add(view as GlobalPermission)
  }
  return out
}

export function normalizeDraft(loaded: PermissionsPayload): PermissionDraft {
  const known = loaded.global.filter(
    (value): value is GlobalPermission =>
      value in globalPermissionLabels && value !== "stats.view"
  )
  return { globals: [...withViewDependencies(known)].sort() }
}

export function toggleGlobal(
  draft: PermissionDraft,
  value: GlobalPermission
): PermissionDraft {
  const next = new Set(draft.globals)
  if (next.delete(value)) {
    for (const [manage, view] of Object.entries(manageNeedsView)) {
      if (view === value) next.delete(manage as GlobalPermission)
    }
  } else {
    next.add(value)
  }
  return { globals: [...withViewDependencies(next)].sort() }
}

export function holdsGlobal(draft: PermissionDraft, value: GlobalPermission) {
  return draft.globals.includes(value)
}

export function draftEquals(a: PermissionDraft, b: PermissionDraft) {
  return (
    a.globals.length === b.globals.length &&
    a.globals.every((value) => b.globals.includes(value))
  )
}

export function serializeDraft(draft: PermissionDraft): Record<string, string> {
  return { global_permissions: JSON.stringify(draft.globals) }
}

export interface ReportLine {
  key: GlobalPermission
  label: string
  state: "allowed" | "denied"
}

export interface ReportGroup {
  key: string
  title: string
  lines: ReportLine[]
}

const groups: Array<{
  key: string
  title: string
  permissions: GlobalPermission[]
}> = [
  {
    key: "channels",
    title: "کانال‌ها",
    permissions: ["channels.view", "channels.create"],
  },
  {
    key: "categories",
    title: "دسته‌بندی‌ها",
    permissions: ["categories.view", "categories.create", "categories.manage_all"],
  },
  {
    key: "wordpress",
    title: "سایت‌های وردپرسی",
    permissions: ["wordpress.view", "wordpress.create"],
  },
  {
    key: "users",
    title: "مدیرها",
    permissions: ["users.view", "users.manage"],
  },
  {
    key: "automation",
    title: "اتوماسیون",
    permissions: ["automation.view", "webhooks.manage", "workflows.manage"],
  },
  {
    key: "system",
    title: "سایر",
    permissions: [
      "servers.view",
      "stats.view_all_resources",
      "stats.view_hardware",
      "content.publish",
    ],
  },
]

export function buildReport(
  draft: PermissionDraft,
  _catalog?: unknown,
  loaded?: PermissionsPayload | null
) {
  return {
    unsaved: loaded ? !draftEquals(draft, normalizeDraft(loaded)) : false,
    groups: groups.map((group) => ({
      key: group.key,
      title: group.title,
      lines: group.permissions.map((key) => ({
        key,
        label: globalPermissionLabels[key],
        state: draft.globals.includes(key)
          ? ("allowed" as const)
          : ("denied" as const),
      })),
    })),
  }
}
