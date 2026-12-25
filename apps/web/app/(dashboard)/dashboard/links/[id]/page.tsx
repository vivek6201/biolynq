import type { Metadata } from "next"
import { LinkAnalyticsClient } from "@/features/analytics/components/link-analytics-client"

export const metadata: Metadata = {
  title: "Bio Link Analytics",
  description: "Detailed daily trends, referrers, devices, and countries.",
}

export default async function BioLinkAnalyticsPage({
  params,
}: {
  params: Promise<{ id: string }>
}) {
  const { id } = await params
  return <LinkAnalyticsClient targetType="bio_link" id={id} />
}
