import type { Metadata } from "next"

import { LinksClient } from "@/features/links/components/links-client"

export const metadata: Metadata = {
  title: "Links · BioLynq Admin",
}

export default function AdminLinksPage() {
  return <LinksClient />
}
