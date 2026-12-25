import type { Metadata } from "next"
import { AnalyticsClient } from "@/features/analytics/components/analytics-client"

export const metadata: Metadata = {
  title: "Analytics",
  description: "Track clicks, devices, referrers, and campaigns across links.",
}

export default function AnalyticsPage() {
  return (
    <div className="space-y-8">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight sm:text-3xl">
          Analytics
        </h1>
        <p className="mt-1 text-sm text-muted-foreground">
          Track clicks, devices, referrers, and campaigns across all links.
        </p>
      </div>
      <AnalyticsClient />
    </div>
  )
}
