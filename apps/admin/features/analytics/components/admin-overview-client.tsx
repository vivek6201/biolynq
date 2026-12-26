"use client"

import * as React from "react"
import type { BreakdownItem } from "@workspace/api-client"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@workspace/ui/components/card"
import { Skeleton } from "@workspace/ui/components/skeleton"
import { Switch } from "@workspace/ui/components/switch"
import {
  Bot,
  Eye,
  Link2,
  MousePointerClick,
  Scissors,
  Users,
} from "lucide-react"
import {
  Area,
  AreaChart,
  CartesianGrid,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts"
import useSWR from "swr"

import { cn } from "@workspace/ui/lib/utils"
import { api } from "@/lib/api"

function isoDaysAgo(days: number) {
  const d = new Date()
  d.setUTCDate(d.getUTCDate() - (days - 1))
  return d.toISOString().slice(0, 10)
}

function BreakdownCard({
  title,
  items,
}: {
  title: string
  items: BreakdownItem[]
}) {
  const max = Math.max(1, ...items.map((i) => i.count))
  return (
    <Card>
      <CardHeader className="pb-3">
        <CardTitle className="text-sm font-semibold">{title}</CardTitle>
      </CardHeader>
      <CardContent className="space-y-2.5">
        {items.length === 0 ? (
          <p className="py-4 text-center text-xs text-muted-foreground">
            No data yet
          </p>
        ) : (
          items.map((item) => {
            const pct = Math.round((item.count / max) * 100)
            return (
              <div key={item.value || "direct"} className="space-y-1">
                <div className="flex items-center justify-between gap-2 text-xs">
                  <span className="truncate font-medium">
                    {item.value || "Direct / Unknown"}
                  </span>
                  <span className="shrink-0 font-mono text-muted-foreground">
                    {item.count.toLocaleString()}
                  </span>
                </div>
                <div className="h-1.5 overflow-hidden rounded-full bg-muted">
                  <div
                    className="h-full rounded-full bg-linear-to-r from-indigo-500 to-violet-500 transition-all"
                    style={{ width: `${pct}%` }}
                  />
                </div>
              </div>
            )
          })
        )}
      </CardContent>
    </Card>
  )
}

function KpiTile({
  label,
  value,
  icon: Icon,
  loading,
}: {
  label: string
  value: number
  icon: React.ComponentType<{ className?: string }>
  loading: boolean
}) {
  return (
    <Card size="sm">
      <CardContent className="flex items-start justify-between gap-3">
        <div className="space-y-1">
          <p className="text-xs font-medium text-muted-foreground">{label}</p>
          {loading ? (
            <Skeleton className="h-7 w-16" />
          ) : (
            <p className="text-2xl font-bold tracking-tight">
              {value.toLocaleString()}
            </p>
          )}
        </div>
        <span className="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl border border-border/70 bg-muted/40 text-foreground">
          <Icon className="h-4 w-4" />
        </span>
      </CardContent>
    </Card>
  )
}

export function AdminOverviewClient() {
  const [rangeDays, setRangeDays] = React.useState<7 | 30 | 90>(30)
  const [includeBots, setIncludeBots] = React.useState(false)

  const to = React.useMemo(() => new Date().toISOString().slice(0, 10), [])
  const from = React.useMemo(() => isoDaysAgo(rangeDays), [rangeDays])

  const { data: report, isLoading } = useSWR(
    ["admin-overview", from, to, includeBots ? "1" : "0"] as const,
    () =>
      api.analytics.adminOverview({
        from,
        to,
        include_bots: includeBots,
        limit: 8,
      }),
    { revalidateOnFocus: true, keepPreviousData: true },
  )

  return (
    <div className="space-y-8">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">
            Platform Overview
          </h1>
          <p className="text-sm text-muted-foreground">
            Aggregate traffic across all BioLynq creators and short links.
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-3">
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

          <div className="flex items-center gap-2 rounded-xl border border-border/70 bg-card px-3 py-1.5 text-xs">
            <span className="text-muted-foreground">Include bots</span>
            <Switch
              checked={includeBots}
              onCheckedChange={setIncludeBots}
              aria-label="Include bot traffic"
            />
          </div>
        </div>
      </div>

      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-5">
        <KpiTile
          label="Profile Views"
          value={report?.summary.total_profile_views ?? 0}
          icon={Eye}
          loading={isLoading}
        />
        <KpiTile
          label="Bio Link Clicks"
          value={report?.summary.total_bio_link_clicks ?? 0}
          icon={Link2}
          loading={isLoading}
        />
        <KpiTile
          label="Short Link Clicks"
          value={report?.summary.total_short_link_clicks ?? 0}
          icon={Scissors}
          loading={isLoading}
        />
        <KpiTile
          label="Unique Visitors"
          value={report?.summary.unique_visitors ?? 0}
          icon={Users}
          loading={isLoading}
        />
        <KpiTile
          label="Bot Hits"
          value={report?.summary.bot_clicks ?? 0}
          icon={Bot}
          loading={isLoading}
        />
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2 text-sm font-semibold">
            <MousePointerClick className="h-4 w-4 text-indigo-500" />
            <span>Daily Platform Traffic</span>
          </CardTitle>
          <CardDescription className="text-xs">
            {report ? `${report.from} → ${report.to}` : `${from} → ${to}`}
          </CardDescription>
        </CardHeader>
        <CardContent>
          {isLoading ? (
            <Skeleton className="h-72 w-full" />
          ) : !report || report.time_series.length === 0 ? (
            <div className="flex h-64 items-center justify-center rounded-xl border border-dashed border-border text-xs text-muted-foreground">
              No platform traffic recorded in this range.
            </div>
          ) : (
            <div className="h-72 w-full">
              <ResponsiveContainer width="100%" height="100%">
                <AreaChart data={report.time_series}>
                  <defs>
                    <linearGradient id="adminViews" x1="0" y1="0" x2="0" y2="1">
                      <stop offset="5%" stopColor="#6366f1" stopOpacity={0.3} />
                      <stop offset="95%" stopColor="#6366f1" stopOpacity={0} />
                    </linearGradient>
                    <linearGradient id="adminClicks" x1="0" y1="0" x2="0" y2="1">
                      <stop offset="5%" stopColor="#8b5cf6" stopOpacity={0.3} />
                      <stop offset="95%" stopColor="#8b5cf6" stopOpacity={0} />
                    </linearGradient>
                  </defs>
                  <CartesianGrid
                    strokeDasharray="3 3"
                    stroke="currentColor"
                    strokeOpacity={0.08}
                  />
                  <XAxis
                    dataKey="date"
                    tick={{ fontSize: 11 }}
                    tickFormatter={(d: string) => d.slice(5)}
                  />
                  <YAxis tick={{ fontSize: 11 }} allowDecimals={false} />
                  <Tooltip />
                  <Area
                    type="monotone"
                    dataKey="total_profile_views"
                    name="Profile Views"
                    stroke="#6366f1"
                    strokeWidth={2}
                    fill="url(#adminViews)"
                  />
                  <Area
                    type="monotone"
                    dataKey="total_bio_link_clicks"
                    name="Bio Clicks"
                    stroke="#8b5cf6"
                    strokeWidth={2}
                    fill="url(#adminClicks)"
                  />
                  <Area
                    type="monotone"
                    dataKey="total_short_link_clicks"
                    name="Short Clicks"
                    stroke="#10b981"
                    strokeWidth={2}
                    fillOpacity={0}
                  />
                </AreaChart>
              </ResponsiveContainer>
            </div>
          )}
        </CardContent>
      </Card>

      {isLoading ? (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {Array.from({ length: 6 }).map((_, i) => (
            <Skeleton key={i} className="h-44 w-full" />
          ))}
        </div>
      ) : report ? (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          <BreakdownCard
            title="Top Referrers"
            items={report.breakdowns.referrers}
          />
          <BreakdownCard title="Devices" items={report.breakdowns.devices} />
          <BreakdownCard title="Browsers" items={report.breakdowns.browsers} />
          <BreakdownCard
            title="Operating Systems"
            items={report.breakdowns.os}
          />
          <BreakdownCard
            title="Countries"
            items={report.breakdowns.countries}
          />
          <BreakdownCard
            title="UTM Sources"
            items={report.breakdowns.utm_sources}
          />
        </div>
      ) : null}
    </div>
  )
}
