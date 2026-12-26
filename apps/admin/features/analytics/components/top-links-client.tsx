"use client"

import * as React from "react"
import { Badge } from "@workspace/ui/components/badge"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@workspace/ui/components/card"
import { Skeleton } from "@workspace/ui/components/skeleton"
import useSWR from "swr"

import { cn } from "@workspace/ui/lib/utils"
import { api } from "@/lib/api"

function isoDaysAgo(days: number) {
  const d = new Date()
  d.setUTCDate(d.getUTCDate() - (days - 1))
  return d.toISOString().slice(0, 10)
}

export function TopLinksClient() {
  const [rangeDays, setRangeDays] = React.useState<7 | 30 | 90>(30)
  const to = React.useMemo(() => new Date().toISOString().slice(0, 10), [])
  const from = React.useMemo(() => isoDaysAgo(rangeDays), [rangeDays])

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

        <div className="inline-flex rounded-xl border border-border/70 bg-card p-1">
          {([7, 30, 90] as const).map((d) => (
            <button
              key={d}
              type="button"
              onClick={() => setRangeDays(d)}
              className={cn(
                "rounded-lg px-3 py-1 text-xs font-medium transition",
                rangeDays === d
                  ? "bg-foreground text-background"
                  : "text-muted-foreground hover:text-foreground",
              )}
            >
              {d}d
            </button>
          ))}
        </div>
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
            <div className="overflow-x-auto">
              <table className="w-full text-left text-xs">
                <thead>
                  <tr className="border-b border-border/70 text-[11px] uppercase tracking-wider text-muted-foreground">
                    <th className="py-2.5 pr-4 font-medium">#</th>
                    <th className="py-2.5 pr-4 font-medium">Type</th>
                    <th className="py-2.5 pr-4 font-medium">Target ID</th>
                    <th className="py-2.5 pr-4 font-medium">Owner ID</th>
                    <th className="py-2.5 pr-4 text-right font-medium">
                      Clicks
                    </th>
                    <th className="py-2.5 pr-4 text-right font-medium">
                      Uniques
                    </th>
                    <th className="py-2.5 text-right font-medium">Bots</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-border/50">
                  {links.map((item, idx) => (
                    <tr key={`${item.target_type}-${item.target_id}`}>
                      <td className="py-3 pr-4 font-mono text-muted-foreground">
                        {idx + 1}
                      </td>
                      <td className="py-3 pr-4">
                        <Badge
                          variant={
                            item.target_type === "short_link"
                              ? "default"
                              : item.target_type === "bio_link"
                                ? "success"
                                : "muted"
                          }
                        >
                          {item.target_type}
                        </Badge>
                      </td>
                      <td className="py-3 pr-4 font-mono text-[11px]">
                        {item.target_id.slice(0, 8)}…
                      </td>
                      <td className="py-3 pr-4 font-mono text-[11px] text-muted-foreground">
                        {item.owner_user_id.slice(0, 8)}…
                      </td>
                      <td className="py-3 pr-4 text-right font-mono font-semibold">
                        {item.total_clicks.toLocaleString()}
                      </td>
                      <td className="py-3 pr-4 text-right font-mono text-muted-foreground">
                        {item.unique_visitors.toLocaleString()}
                      </td>
                      <td className="py-3 text-right font-mono text-muted-foreground">
                        {item.bot_clicks.toLocaleString()}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  )
}
