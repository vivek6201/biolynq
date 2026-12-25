import type { Metadata } from "next"
import Link from "next/link"
import { Link2, Palette } from "lucide-react"
import { OverviewClient } from "@/features/dashboard/components/overview-client"

export const metadata: Metadata = {
  title: "Overview",
  description: "Your last 30 days of clicks, visitors, and link performance.",
}

export default function DashboardOverviewPage() {
  return (
    <div className="space-y-8">
      <div className="flex flex-wrap items-end justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight sm:text-3xl">
            Overview
          </h1>
          <p className="mt-1 text-sm text-muted-foreground">
            Your last 30 days of clicks, visitors, and link performance.
          </p>
        </div>
        <div className="flex flex-wrap gap-2">
          <Link
            href="/dashboard/profile"
            className="inline-flex h-9 items-center gap-1.5 rounded-xl border border-border bg-card px-3.5 text-xs font-medium transition hover:bg-accent"
          >
            <Palette className="h-3.5 w-3.5" />
            Customize theme
          </Link>
          <Link
            href="/dashboard/links"
            className="inline-flex h-9 items-center gap-1.5 rounded-xl bg-linear-to-r from-indigo-600 to-violet-600 px-3.5 text-xs font-medium text-white shadow-sm transition hover:opacity-95"
          >
            <Link2 className="h-3.5 w-3.5" />
            Manage links
          </Link>
        </div>
      </div>

      <OverviewClient />
    </div>
  )
}
