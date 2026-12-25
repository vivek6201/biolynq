"use client"

import type { TimeSeriesPoint } from "@workspace/api-client"
import { BarChart3 } from "lucide-react"
import {
  Area,
  AreaChart,
  CartesianGrid,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts"
import { EmptyState, Skeleton } from "@/components/ui/primitives"
import { cn } from "@workspace/ui/lib/utils"

export function ClickTrendChart({
  data,
  loading = false,
  showUniques = false,
  heightClass = "h-64",
  emptyTitle = "No clicks yet",
  emptyDescription = "Share your bio page or a short link to start seeing activity here.",
}: {
  data: TimeSeriesPoint[]
  loading?: boolean
  showUniques?: boolean
  heightClass?: string
  emptyTitle?: string
  emptyDescription?: string
}) {
  if (loading) {
    return <Skeleton className={cn("w-full", heightClass)} />
  }

  if (data.length === 0) {
    return (
      <EmptyState
        icon={<BarChart3 className="h-5 w-5" />}
        title={emptyTitle}
        description={emptyDescription}
      />
    )
  }

  return (
    <div className={cn("w-full", heightClass)}>
      <ResponsiveContainer width="100%" height="100%">
        <AreaChart data={data}>
          <defs>
            <linearGradient id="biolynqClickFill" x1="0" y1="0" x2="0" y2="1">
              <stop offset="5%" stopColor="#6366f1" stopOpacity={0.32} />
              <stop offset="95%" stopColor="#6366f1" stopOpacity={0} />
            </linearGradient>
          </defs>
          <CartesianGrid
            strokeDasharray="3 3"
            stroke="currentColor"
            className="text-border"
            vertical={false}
          />
          <XAxis
            dataKey="date"
            tick={{ fontSize: 11 }}
            stroke="currentColor"
            className="text-muted-foreground"
            tickFormatter={(v: string) => v.slice(5)}
          />
          <YAxis
            tick={{ fontSize: 11 }}
            stroke="currentColor"
            className="text-muted-foreground"
            allowDecimals={false}
          />
          <Tooltip
            contentStyle={{
              backgroundColor: "var(--card)",
              borderColor: "var(--border)",
              borderRadius: "12px",
              fontSize: "12px",
            }}
          />
          <Area
            type="monotone"
            dataKey="total_clicks"
            name="Clicks"
            stroke="#6366f1"
            strokeWidth={2}
            fill="url(#biolynqClickFill)"
          />
          {showUniques ? (
            <Area
              type="monotone"
              dataKey="unique_visitors"
              name="Daily Uniques"
              stroke="#8b5cf6"
              strokeWidth={2}
              fillOpacity={0}
            />
          ) : null}
        </AreaChart>
      </ResponsiveContainer>
    </div>
  )
}
