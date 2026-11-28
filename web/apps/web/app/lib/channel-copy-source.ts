import { channelMessageCapabilities } from "@/lib/channel-message-permissions"
import type { Channel, LocalChannelDetailData } from "@/lib/types"

export interface ChannelHistoryCopySource {
  accountID: string
  channelID: string
  title: string
}

// A list row is only a request to open history copy. The fresh managed-channel
// detail remains authoritative for account identity and Telegram read access.
export function resolveChannelHistoryCopySource(
  row: Channel,
  detail: LocalChannelDetailData
): ChannelHistoryCopySource | null {
  if (
    !row.account_id?.trim() ||
    !row.client_key.trim() ||
    !Number.isSafeInteger(row.channel_id) ||
    row.channel_id <= 0 ||
    !detail.account_id ||
    !detail.client_key ||
    detail.account_id !== row.account_id ||
    detail.client_key !== row.client_key ||
    String(detail.channel.id) !== String(row.channel_id) ||
    !channelMessageCapabilities(detail.channel.permissions).read
  ) {
    return null
  }

  return {
    accountID: detail.account_id,
    channelID: detail.channel.id,
    title: detail.channel.title,
  }
}
