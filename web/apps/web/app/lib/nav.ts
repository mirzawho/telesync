import type * as React from "react"
import { matchPath } from "react-router"
import {
  ChartNoAxesCombinedIcon,
  ClipboardListIcon,
  FolderTreeIcon,
  GlobeIcon,
  LayoutDashboardIcon,
  SendIcon,
  UserCogIcon,
  UserRoundIcon,
  WorkflowIcon,
} from "lucide-react"

// The panel's navigation. `access` names the /auth/me access flag that makes
// the item readable; an item without one is always shown.
type AccessKind =
  "channels" | "categories" | "users" | "automation" | "servers" | "stats"
export type NavGroupId = "content" | "access" | "operations"

// Where the phone's floating bar keeps an item. The bar has room for the five
// destinations below, each a first-class 44px icon; anything after them is a
// compact "more" menu item, so the bar never grows a sixth oversized icon.
// The desktop sidebar lists every item the same way either way.
type NavPlacement = "primary" | "overflow"

// NavAccess is the part of the account's access summary the navigation reads.
// The summary reports the global viewing permission of each named area, and
// nothing else; a flag the server leaves out is read as "not granted", the same
// deny-by-default rule the API applies to the routes themselves.
export interface NavAccess {
  channels: boolean
  categories: boolean
  users: boolean
  automation: boolean
  servers: boolean
  stats?: boolean
}

interface NavItem {
  id: string
  to: string
  label: string
  icon: React.ComponentType<{ className?: string }>
  access: AccessKind | null
  group: NavGroupId
  order: number
  placement: NavPlacement
}

export interface NavGroup {
  id: NavGroupId
  label: string
  order: number
  items: NavItem[]
}

// Stable group ids/orders are part of the navigation model, not renderer
// conventions. The WordPress entry remains ungated because /auth/me omits its
// per-site grants; accounts remain ungated because their API is caller-scoped.
export const navGroupMetadata: ReadonlyArray<
  Pick<NavGroup, "id" | "label" | "order">
> = [
  { id: "content", label: "مدیریت محتوا", order: 10 },
  { id: "access", label: "حساب و دسترسی", order: 20 },
  { id: "operations", label: "عملیات", order: 30 },
]

function defineNavItem(item: Omit<NavItem, "id">): NavItem {
  return {
    ...item,
    // Derive the stable item id from the route itself; keep each destination
    // configured once instead of repeating its path as a separate identifier.
    id: item.to.split("/").filter(Boolean).join("-"),
  }
}

// DOM order is the section order everywhere: the sidebar in this sequence, and
// the phone's bar right to left in this RTL panel. The five first-class
// destinations keep their positions; personal accounts, automation, and stats
// are overflow items, which keeps the bar at its five 44px icons and puts them
// one tap behind the "more" affordance at its end.
export const navItems: NavItem[] = [
  defineNavItem({
    to: "/dashboard",
    label: "پیشخان",
    icon: LayoutDashboardIcon,
    access: null,
    group: "content",
    order: 10,
    placement: "primary",
  }),
  defineNavItem({
    to: "/categories",
    label: "دسته‌بندی‌ها",
    icon: FolderTreeIcon,
    access: "categories",
    group: "content",
    order: 20,
    placement: "primary",
  }),
  defineNavItem({
    to: "/channels",
    label: "کانال‌ها",
    icon: SendIcon,
    access: "channels",
    group: "content",
    order: 30,
    placement: "primary",
  }),
  defineNavItem({
    to: "/wordpress",
    label: "سایت‌های وردپرسی",
    icon: GlobeIcon,
    // /auth/me's access summary does not include WordPress sites, so the item
    // is always shown; the page itself answers with a forbidden state when the
    // caller lacks the right.
    access: null,
    group: "content",
    order: 40,
    placement: "primary",
  }),
  defineNavItem({
    to: "/administrators",
    label: "مدیرها",
    icon: UserCogIcon,
    access: "users",
    group: "access",
    order: 50,
    placement: "primary",
  }),
  defineNavItem({
    to: "/accounts",
    label: "حساب‌های من",
    icon: UserRoundIcon,
    // Every account owns their own Telegram accounts, so this destination has
    // no permission behind it: the list is scoped to the caller by the API, not
    // by a right that could be granted or withheld.
    access: null,
    group: "access",
    order: 60,
    placement: "overflow",
  }),
  defineNavItem({
    to: "/automation",
    label: "اتوماسیون",
    icon: WorkflowIcon,
    access: "automation",
    group: "operations",
    order: 70,
    placement: "overflow",
  }),
  defineNavItem({
    to: "/copy-queues",
    label: "صف‌های کپی",
    icon: ClipboardListIcon,
    access: "channels",
    group: "operations",
    order: 75,
    placement: "overflow",
  }),
  defineNavItem({
    to: "/stats",
    label: "آمار",
    icon: ChartNoAxesCombinedIcon,
    access: null,
    group: "operations",
    order: 80,
    placement: "overflow",
  }),
]

function readable(access?: Partial<NavAccess>): Record<AccessKind, boolean> {
  // A flag the summary omitted is not an implicit grant.
  return {
    channels: access?.channels === true,
    categories: access?.categories === true,
    users: access?.users === true,
    automation: access?.automation === true,
    servers: access?.servers === true,
    stats: access?.stats === true,
  }
}

export function visibleNavItems(access?: Partial<NavAccess>) {
  const granted = readable(access)
  return navItems
    .filter((item) => item.access === null || granted[item.access])
    .sort((left, right) => left.order - right.order)
}

// Desktop and mobile renderers share this permission-filtered, ordered model.
// A group without a visible destination is omitted rather than rendered empty.
export function visibleNavGroups(access?: Partial<NavAccess>): NavGroup[] {
  const visible = visibleNavItems(access)
  return navGroupMetadata
    .map((group) => ({
      ...group,
      items: visible
        .filter((item) => item.group === group.id)
        .sort((left, right) => left.order - right.order),
    }))
    .filter((group) => group.items.length > 0)
    .sort((left, right) => left.order - right.order)
}

function visibleGroupedNavItems(access?: Partial<NavAccess>) {
  return visibleNavGroups(access).flatMap((group) => group.items)
}

// Split the already-filtered grouped model once so both mobile surfaces always
// describe the same access snapshot and preserve the same canonical order.
export function mobileNavItems(access?: Partial<NavAccess>) {
  const items = visibleGroupedNavItems(access)
  return {
    primary: items.filter((item) => item.placement === "primary"),
    overflow: items.filter((item) => item.placement === "overflow"),
  }
}

// The phone's bar: its five first-class icons and the items behind the compact
// "more" affordance, both already filtered by access. A caller that may show
// nothing in the overflow never renders the affordance at all.
export function primaryNavItems(access?: Partial<NavAccess>) {
  return mobileNavItems(access).primary
}

export function overflowNavItems(access?: Partial<NavAccess>) {
  return mobileNavItems(access).overflow
}

export type NavItemData = (typeof navItems)[number]

// breadcrumbFor names the current section for the header and the document title.
export function navItemFor(pathname: string) {
  return navItems.find(
    (item) => pathname === item.to || pathname.startsWith(`${item.to}/`)
  )
}

// Whether the current URL belongs to a destination: the destination itself or
// anything under it, so /automation/webhooks/9 keeps the automation item marked
// current. This is the router's own segment-wise matching (`matchPath`, the same
// call `NavLink` makes for the same link), so a nav item can never disagree with
// the address bar; there is no second notion of "which tab is active" anywhere.
export function navItemActive(pathname: string, to: string) {
  return matchPath({ path: to, end: false }, pathname) !== null
}
