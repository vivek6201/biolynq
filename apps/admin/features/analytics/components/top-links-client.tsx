"use client"

import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@workspace/ui/components/card"
import { Skeleton } from "@workspace/ui/components/skeleton"
import useSWR from "swr"

import { DateRangePicker } from "@/features/analytics/components/date-range-picker"
import { TopLinksTable } from "@/features/analytics/components/top-links-table"
import { useDateRange } from "@/features/analytics/lib/date-range"
import { api } from "@/lib/api"

export function TopLinksClient() {
  const { rangeDays, setRangeDays, from, to } = useDateRange(30)

  const { data, isLoading } = useSWR(
    ["admin-top-links", from, to] as const,
    () => api.analytics.adminTopLinks({ from, to, limit: 25 }),
    { revalidateOnFocus: true, keepPreviousData: true },
  )

  const links = data?.top_links ?? []

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Top Links</h1>
          <p className="text-sm text-muted-foreground">
            Highest-clicked bio links, short links, and profile pages across
            BioLynq.
          </p>
        </div>

        <DateRangePicker value={rangeDays} onChange={setRangeDays} />
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="text-sm font-semibold">
            Platform Leaderboard
          </CardTitle>
          <CardDescription className="text-xs">
            {data ? `${data.from} → ${data.to}` : `${from} → ${to}`}
          </CardDescription>
        </CardHeader>
        <CardContent>
          {isLoading ? (
            <div className="space-y-2.5">
              {Array.from({ length: 6 }).map((_, i) => (
                <Skeleton key={i} className="h-12 w-full" />
              ))}
            </div>
          ) : links.length === 0 ? (
            <p className="py-10 text-center text-xs text-muted-foreground">
              No link traffic recorded in this date range.
            </p>
          ) : (
            <TopLinksTable items={links} />
          )}
        </CardContent>
      </Card>
    </div>
  )
}
