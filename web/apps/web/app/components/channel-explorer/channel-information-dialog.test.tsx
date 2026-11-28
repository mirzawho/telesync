import assert from "node:assert/strict"
import test from "node:test"
import { createElement } from "react"
import { renderToStaticMarkup } from "react-dom/server"

import type { ChannelDetail } from "@/lib/types"
import {
  channelRequestKey,
  channelMessagePath,
  currentChannelDetail,
  ChannelInformationError,
  ChannelInformationLoading,
  ChannelInformationProfile,
} from "./channel-information-dialog"

test("channel information shows a loading skeleton until real details arrive", () => {
  const html = renderToStaticMarkup(createElement(ChannelInformationLoading))

  assert.match(html, /aria-busy="true"/)
  assert.doesNotMatch(html, /access.?hash|token|session/i)
})

test("channel information loading state reserves the profile avatar and muted header", () => {
  const html = renderToStaticMarkup(createElement(ChannelInformationLoading))

  assert.match(html, /bg-muted\/60/)
  assert.match(html, /size-28/)
})

const detail = (overrides: Partial<ChannelDetail> = {}): ChannelDetail => ({
  id: "-1009876543210",
  type: "channel",
  title: "خبرهای امروز",
  username: "daily_news",
  description: "خط اول\nخط دوم",
  avatar_available: false,
  is_member: true,
  is_managed: true,
  membership_status: "member",
  permissions: { read: true, new: false, edit: true, delete: false },
  verified: false,
  scam: false,
  fake: false,
  participants_count: 197,
  ...overrides,
})

function renderProfile(value: ChannelDetail) {
  return renderToStaticMarkup(
    createElement(ChannelInformationProfile, {
      detail: value,
      localChannelId: 42,
      onView: () => {},
      onEditCategories: () => {},
      onCopyHistory: () => {},
    })
  )
}

test("channel profile keeps only the channel identity and primary actions", () => {
  const html = renderProfile(detail())

  assert.match(html, /خبرهای امروز/)
  assert.match(html, />خ<\//)
  assert.match(html, /۱۹۷ مشترک/)
  assert.match(html, /@daily_news/)
  assert.doesNotMatch(html, /خط اول|توضیحات/)
  assert.doesNotMatch(
    html,
    /اطلاعات بیشتر|شناسه کانال|نوع کانال|وضعیت عضویت|وضعیت مدیریت|دسترسی‌ها|حساب متصل/
  )
  assert.match(html, /ویرایش دسته‌بندی/)
  assert.match(html, /کپی محتوا/)
  assert.doesNotMatch(html, /کپی شناسه|بیشتر/)
  assert.match(html, /grid-cols-3/)
  assert.doesNotMatch(html, /تأییدشده/)
})

test("primary actions are rendered as three equal-width buttons in RTL order", () => {
  const html = renderProfile(detail())
  const actionGrid = html.match(
    /<div class="mt-5 grid w-full grid-cols-3 gap-2">([\s\S]*?)<\/div>/
  )?.[1]

  assert.ok(actionGrid, "expected one three-column action row")
  assert.match(actionGrid, /مشاهده[\s\S]*ویرایش دسته‌بندی[\s\S]*کپی محتوا/)
  assert.match(actionGrid, /lucide-eye/)
  assert.match(actionGrid, /lucide-folder-pen/)
  assert.match(actionGrid, /lucide-copy/)
  assert.equal((actionGrid.match(/<button\b/g) ?? []).length, 3)
})

test("profile omits secondary verification and warning metadata", () => {
  const html = renderProfile(detail({ verified: true, fake: true }))

  assert.doesNotMatch(html, /تأییدشده|جعلی/)
})

test("missing counts and unavailable public links are omitted", () => {
  const html = renderProfile(
    detail({ participants_count: null, username: undefined })
  )

  assert.doesNotMatch(html, /۰ مشترک|اعضا/)
  assert.doesNotMatch(html, /t\.me|لینک کانال|کپی لینک/)
})

test("view is offered only when read permission is true and IDs remain remote", () => {
  const readable = renderProfile(detail())
  const unreadable = renderProfile(detail({ permissions: { read: false } }))

  assert.match(readable, /مشاهده/)
  assert.doesNotMatch(unreadable, /مشاهده/)
  assert.match(readable, /-1009876543210/)
  assert.doesNotMatch(readable, />42</)
})

test("changing connection or remote channel hides a previously loaded profile", () => {
  const loaded = {
    key: channelRequestKey("official", "-1009876543210"),
    detail: detail(),
  }

  assert.equal(
    currentChannelDetail(
      true,
      channelRequestKey("cat", "-1009876543210"),
      loaded
    ),
    null
  )
  assert.equal(
    currentChannelDetail(
      true,
      channelRequestKey("official", "-100123"),
      loaded
    ),
    null
  )
  assert.equal(currentChannelDetail(false, loaded.key, loaded), null)
  assert.equal(currentChannelDetail(true, loaded.key, loaded), loaded.detail)
})

test("view route uses the local managed-channel ID and preserves explorer filters", () => {
  assert.equal(
    channelMessagePath(42, "server=cat&search=news"),
    "/channels/42/messages?server=cat&search=news"
  )
  assert.equal(channelMessagePath(42, ""), "/channels/42/messages")
})

test("channel detail error remains an accessible alert", () => {
  const html = renderToStaticMarkup(
    createElement(ChannelInformationError, {
      message: "دریافت اطلاعات کانال ناموفق بود.",
      onClose: () => {},
    })
  )

  assert.match(html, /role="alert"/)
  assert.match(html, /دریافت اطلاعات کانال ناموفق بود/)
})

test("channel account identity and Telegram capabilities are not shown in the dialog", () => {
  const html = renderProfile(detail())
  assert.doesNotMatch(html, /data-slot="channel-account"|حساب متصل/)
  assert.doesNotMatch(
    html,
    /دسترسی‌ها|مشاهده پیام|ارسال پیام|ویرایش پیام|حذف پیام/
  )
})
