import type { Metadata } from "next"

import { TopLinksClient } from "@/features/analytics/components/top-links-client"

export const metadata: Metadata = {
  title: "Top Links",
}

export default function AdminTopLinksPage() {
  return <TopLinksClient />
}
