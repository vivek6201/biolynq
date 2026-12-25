"use client"

import * as React from "react"
import dynamic from "next/dynamic"
import { Bot, MousePointerClick, Users } from "lucide-react"

import { BreakdownCard } from "@/features/analytics/components/breakdown-card"
import { KpiCard } from "@/features/dashboard/components/kpi-card"
import { SpotlightCard } from "@/components/motion/primitives"
import { Skeleton, Switch } from "@/components/ui/primitives"
import { useOwnerAnalytics } from "@/hooks/use-biolynq-data"
import { cn } from "@workspace/ui/lib/utils"

const ClickTrendChart = dynamic(
  () =>
    import("@/features/analytics/components/click-trend-chart").then(
      (m) => m.ClickTrendChart,
    ),
  {
    ssr: false,
    loading: () => <Skeleton className="h-64 w-full" />,
  },
)

function isoDaysAgo(days: number) {
  const d = new Date()
  d.setUTCDate(d.getUTCDate() - (days - 1))
  return d.toISOString().slice(0, 10)
}

export function AnalyticsClient() {
  const [rangeDays, setRangeDays] = React.useState<7 | 30 | 90>(30)
  const [includeBots, setIncludeBots] = React.useState(false)

  const to = React.useMemo(() => new Date().toISOString().slice(0, 10), [])
  const from = React.useMemo(() => isoDaysAgo(rangeDays), [rangeDays])

  const { data: report, isLoading } = useOwnerAnalytics({
    from,
    to,
    include_bots: includeBots,
    limit: 8,
  })

  return (
    <div className="space-y-8">
      <div className="flex flex-wrap items-center justify-end gap-3">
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
            label="Include bot clicks"
          />
        </div>
      </div>

      <div className="grid gap-4 sm:grid-cols-3">
        <KpiCard
          label={includeBots ? "Total Clicks" : "Human Clicks"}
          value={report?.summary.total_clicks ?? 0}
          icon={MousePointerClick}
          loading={isLoading}
        />
        <KpiCard
          label="Daily Unique Sum"
          value={report?.summary.unique_visitors ?? 0}
          icon={Users}
          loading={isLoading}
          accentClass="text-violet-500"
        />
        <KpiCard
          label="Bot Clicks"
          value={report?.summary.bot_clicks ?? 0}
          icon={Bot}
          loading={isLoading}
          accentClass="text-amber-500"
        />
      </div>

      <SpotlightCard className="p-6">
        <h2 className="text-sm font-semibold">Daily Trend</h2>
        <p className="mb-5 text-xs text-muted-foreground">
          {report ? `${report.from} → ${report.to}` : `${from} → ${to}`}
        </p>
        <ClickTrendChart
          data={report?.time_series ?? []}
          loading={isLoading}
          showUniques
          heightClass="h-72"
          emptyTitle="No traffic in this range"
          emptyDescription="Try a wider date range or share one of your links."
        />
      </SpotlightCard>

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
