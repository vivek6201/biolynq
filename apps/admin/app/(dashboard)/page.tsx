import type { Metadata } from "next"

import { AdminOverviewClient } from "@/features/analytics/components/admin-overview-client"

export const metadata: Metadata = {
  title: "Platform Overview",
}

export default function AdminHomePage() {
  return <AdminOverviewClient />
}
