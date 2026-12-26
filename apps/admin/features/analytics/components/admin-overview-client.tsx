"use client"

import * as React from "react"
import { Skeleton } from "@workspace/ui/components/skeleton"
import { Switch } from "@workspace/ui/components/switch"
import { Bot, Eye, Link2, Scissors, Users } from "lucide-react"
import useSWR from "swr"

import { BreakdownCard } from "@/features/analytics/components/breakdown-card"
import { DateRangePicker } from "@/features/analytics/components/date-range-picker"
import { KpiTile } from "@/features/analytics/components/kpi-tile"
import { TrafficChart } from "@/features/analytics/components/traffic-chart"
import { useDateRange } from "@/features/analytics/lib/date-range"
import { api } from "@/lib/api"

export function AdminOverviewClient() {
  const { rangeDays, setRangeDays, from, to } = useDateRange(30)
  const [includeBots, setIncludeBots] = React.useState(false)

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
          <DateRangePicker value={rangeDays} onChange={setRangeDays} />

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

      <TrafficChart
        data={report?.time_series ?? []}
        dateRangeLabel={
          report ? `${report.from} → ${report.to}` : `${from} → ${to}`
        }
        loading={isLoading}
      />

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
