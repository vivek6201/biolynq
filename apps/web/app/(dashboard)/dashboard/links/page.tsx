import type { Metadata } from "next"
import { LinksManager } from "@/features/links/components/links-manager"

export const metadata: Metadata = {
  title: "Bio Links",
  description: "Add, pin, reorder, and upload thumbnails for your bio links.",
}

export default function BioLinksPage() {
  return (
    <div className="space-y-8">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight sm:text-3xl">
          Bio Links
        </h1>
        <p className="mt-1 text-sm text-muted-foreground">
          Add, pin, reorder, toggle, or convert links into tracked short URLs.
        </p>
      </div>
      <LinksManager />
    </div>
  )
}
