import type { Metadata } from "next"
import { LinkAnalyticsClient } from "@/features/analytics/components/link-analytics-client"

export const metadata: Metadata = {
  title: "Short Link Analytics",
  description: "Detailed daily trends, referrers, devices, and countries.",
}

export default async function ShortLinkAnalyticsPage({
  params,
}: {
  params: Promise<{ id: string }>
}) {
  const { id } = await params
  return <LinkAnalyticsClient targetType="short_link" id={id} />
}
