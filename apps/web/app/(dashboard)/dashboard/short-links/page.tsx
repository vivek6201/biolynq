import type { Metadata } from "next"
import { ShortLinksManager } from "@/features/links/components/short-links-manager"

export const metadata: Metadata = {
  title: "Short Links",
  description: "Create and manage tracked short URLs with custom aliases.",
}

export default function ShortLinksPage() {
  return (
    <div className="space-y-8">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight sm:text-3xl">
          Short Links
        </h1>
        <p className="mt-1 text-sm text-muted-foreground">
          Create standalone tracked URLs with custom aliases or auto Base62
          codes.
        </p>
      </div>
      <ShortLinksManager />
    </div>
  )
}
