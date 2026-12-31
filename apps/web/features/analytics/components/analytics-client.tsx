"use client"

import * as React from "react"
import Link from "next/link"
import dynamic from "next/dynamic"
import {
  Tabs,
  TabsList,
  TabsTrigger,
} from "@workspace/ui/components/tabs"
import {
  ArrowRight,
  Bot,
  Eye,
  LayoutDashboard,
  Lock,
  MousePointerClick,
  Users,
} from "lucide-react"

import { BreakdownCard } from "@/features/analytics/components/breakdown-card"
import { KpiCard } from "@/features/dashboard/components/kpi-card"
import { SpotlightCard } from "@/components/motion/primitives"
import { Skeleton, Switch } from "@/components/ui/primitives"
import {
  useOwnerAnalytics,
  useProfileAnalytics,
} from "@/hooks/use-biolynq-data"
import {
  toastUpgradeRequired,
  useEntitlements,
} from "@/hooks/use-entitlements"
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
  const { has, limit, loaded: entitlementsLoaded } = useEntitlements()
  const maxDays = entitlementsLoaded ? limit("max_analytics_days") : 90
  const canFilterBots = !entitlementsLoaded || has("bot_filter")
  const canFullBreakdowns = !entitlementsLoaded || has("full_breakdowns")

  const [scope, setScope] = React.useState<"overview" | "profile">("overview")
  const [rangeDays, setRangeDays] = React.useState<7 | 30 | 90>(30)
  const [includeBots, setIncludeBots] = React.useState(false)

  const effectiveRangeDays = React.useMemo<7 | 30 | 90>(() => {
    if (maxDays > 0 && rangeDays > maxDays) {
      if (maxDays >= 30) return 30
      return 7
    }
    return rangeDays
  }, [maxDays, rangeDays])

  const effectiveIncludeBots = canFilterBots ? includeBots : true

  const to = React.useMemo(() => new Date().toISOString().slice(0, 10), [])
  const from = React.useMemo(
    () => isoDaysAgo(effectiveRangeDays),
    [effectiveRangeDays],
  )

  const queryParams = React.useMemo(
    () => ({ from, to, include_bots: effectiveIncludeBots, limit: 8 }),
    [from, to, effectiveIncludeBots],
  )

  const ownerQuery = useOwnerAnalytics(
    queryParams,
    entitlementsLoaded && scope === "overview",
  )
  const profileQuery = useProfileAnalytics(
    queryParams,
    entitlementsLoaded && scope === "profile",
  )

  const activeQuery = scope === "overview" ? ownerQuery : profileQuery
  const report = activeQuery.data
  const isLoading = !entitlementsLoaded || activeQuery.isLoading

  return (
    <div className="space-y-8">
      <div className="flex flex-col gap-3 sm:flex-row sm:flex-wrap sm:items-center sm:justify-between">
        <Tabs
          value={scope}
          onValueChange={(next) => setScope(next as "overview" | "profile")}
          className="w-full sm:w-auto"
        >
          <TabsList className="w-full sm:w-fit">
            <TabsTrigger value="overview" className="flex-1 px-4 sm:flex-initial">
              <LayoutDashboard />
              <span>Overview</span>
            </TabsTrigger>
            <TabsTrigger value="profile" className="flex-1 px-4 sm:flex-initial">
              <Eye />
              <span>Profile Page</span>
            </TabsTrigger>
          </TabsList>
        </Tabs>

        <div className="flex flex-wrap items-center gap-3">
          <div className="inline-flex rounded-xl border border-border/70 bg-card p-1">
            {([7, 30, 90] as const).map((d) => {
              const locked = maxDays > 0 && d > maxDays
              const active = effectiveRangeDays === d
              return (
                <button
                  key={d}
                  type="button"
                  onClick={() => {
                    if (locked) {
                      toastUpgradeRequired(
                        `${d}-day analytics history requires an upgraded plan.`,
                      )
                      return
                    }
                    setRangeDays(d)
                  }}
                  className={cn(
                    "inline-flex items-center gap-1 rounded-lg px-3 py-1 text-xs font-medium transition",
                    active
                      ? "bg-foreground text-background"
                      : locked
                        ? "text-muted-foreground/60 hover:text-foreground"
                        : "text-muted-foreground hover:text-foreground",
                  )}
                >
                  <span>{d}d</span>
                  {locked ? <Lock className="h-3 w-3 text-amber-500" /> : null}
                </button>
              )
            })}
          </div>

          <div className="flex items-center gap-2 rounded-xl border border-border/70 bg-card px-3 py-1.5 text-xs">
            <span className="inline-flex items-center gap-1 text-muted-foreground">
              <span>Include bots</span>
              {!canFilterBots ? (
                <Lock className="h-3 w-3 text-amber-500" />
              ) : null}
            </span>
            <Switch
              checked={effectiveIncludeBots}
              onCheckedChange={(checked) => {
                if (!canFilterBots) {
                  toastUpgradeRequired(
                    "Bot filtering is available on Basic and Pro plans.",
                  )
                  return
                }
                setIncludeBots(checked)
              }}
              label="Include bot clicks"
            />
          </div>
        </div>
      </div>

      <div className="grid gap-4 sm:grid-cols-3">
        <KpiCard
          label={
            scope === "profile"
              ? effectiveIncludeBots
                ? "Total Views"
                : "Human Views"
              : effectiveIncludeBots
                ? "Total Clicks"
                : "Human Clicks"
          }
          value={report?.summary.total_clicks ?? 0}
          icon={scope === "profile" ? Eye : MousePointerClick}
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
          label={scope === "profile" ? "Bot Views" : "Bot Clicks"}
          value={report?.summary.bot_clicks ?? 0}
          icon={Bot}
          loading={isLoading}
          accentClass="text-amber-500"
        />
      </div>

      <SpotlightCard className="p-4 sm:p-6">
        <h2 className="text-sm font-semibold">
          {scope === "profile" ? "Profile View Trend" : "Daily Trend"}
        </h2>
        <p className="mb-5 text-xs text-muted-foreground">
          {report ? `${report.from} → ${report.to}` : `${from} → ${to}`}
        </p>
        <ClickTrendChart
          data={report?.time_series ?? []}
          loading={isLoading}
          showUniques
          heightClass="h-72"
          emptyTitle={
            scope === "profile"
              ? "No profile views in this range"
              : "No traffic in this range"
          }
          emptyDescription={
            scope === "profile"
              ? "Share your BioLynq page URL to start tracking profile visits."
              : "Try a wider date range or share one of your links."
          }
        />
      </SpotlightCard>

      {!canFullBreakdowns ? (
        <SpotlightCard className="flex flex-col items-center justify-between gap-4 p-6 text-center sm:flex-row sm:text-left">
          <div className="flex items-start gap-3">
            <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-amber-500/15 text-amber-600 dark:text-amber-300">
              <Lock className="h-4 w-4" />
            </span>
            <div>
              <h3 className="text-sm font-semibold">
                Unlock 9-dimension breakdowns
              </h3>
              <p className="mt-0.5 text-xs text-muted-foreground">
                See top referrers, devices, browsers, OS, countries, cities, and
                UTM sources on Basic and Pro plans.
              </p>
            </div>
          </div>
          <Link
            href="/pricing"
            className="inline-flex h-9 shrink-0 items-center gap-1.5 rounded-full bg-foreground px-4 text-xs font-medium text-background transition hover:opacity-90"
          >
            <span>View plans</span>
            <ArrowRight className="h-3.5 w-3.5" />
          </Link>
        </SpotlightCard>
      ) : isLoading ? (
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
