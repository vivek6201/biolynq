"use client"

import * as React from "react"
import dynamic from "next/dynamic"
import Link from "next/link"
import {
  ArrowRight,
  Bot,
  Link2,
  MousePointerClick,
  Palette,
  Scissors,
  Users,
} from "lucide-react"

import { KpiCard } from "@/features/dashboard/components/kpi-card"
import { BlurFade, SpotlightCard } from "@/components/motion/primitives"
import { Badge, Skeleton } from "@/components/ui/primitives"
import { useBioLinks, useOwnerAnalytics } from "@/hooks/use-biolynq-data"
import { useEntitlements } from "@/hooks/use-entitlements"

function isoDaysAgo(days: number) {
  const d = new Date()
  d.setUTCDate(d.getUTCDate() - (days - 1))
  return d.toISOString().slice(0, 10)
}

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

export function OverviewClient() {
  const { has, limit, loaded: entitlementsLoaded } = useEntitlements()
  const maxDays = entitlementsLoaded ? limit("max_analytics_days") : 30
  const canFilterBots = !entitlementsLoaded || has("bot_filter")
  const rangeDays = maxDays > 0 && maxDays < 30 ? maxDays : 30

  const to = React.useMemo(() => new Date().toISOString().slice(0, 10), [])
  const from = React.useMemo(() => isoDaysAgo(rangeDays), [rangeDays])

  const { data: overview, isLoading: overviewLoading } = useOwnerAnalytics(
    {
      from,
      to,
      include_bots: !canFilterBots,
    },
    entitlementsLoaded,
  )
  const isLoading = !entitlementsLoaded || overviewLoading
  const { data: links = [] } = useBioLinks()

  return (
    <div className="space-y-8">
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <BlurFade>
          <KpiCard
            label={
              canFilterBots
                ? `Human Clicks (${rangeDays}d)`
                : `Total Clicks (${rangeDays}d)`
            }
            value={overview?.summary.total_clicks ?? 0}
            icon={MousePointerClick}
            loading={isLoading}
          />
        </BlurFade>
        <BlurFade delay={0.04}>
          <KpiCard
            label="Daily Unique Sum"
            value={overview?.summary.unique_visitors ?? 0}
            icon={Users}
            loading={isLoading}
            accentClass="text-violet-500"
          />
        </BlurFade>
        <BlurFade delay={0.08}>
          <KpiCard
            label="Active Bio Links"
            value={links.filter((l) => l.is_active).length}
            icon={Link2}
            loading={isLoading}
            accentClass="text-emerald-500"
          />
        </BlurFade>
        <BlurFade delay={0.12}>
          <KpiCard
            label={canFilterBots ? "Bot Clicks Filtered" : "Bot Clicks"}
            value={overview?.summary.bot_clicks ?? 0}
            icon={Bot}
            loading={isLoading}
            accentClass="text-amber-500"
          />
        </BlurFade>
      </div>

      <div className="grid gap-6 lg:grid-cols-12">
        <BlurFade delay={0.14} className="lg:col-span-8">
          <SpotlightCard className="h-full p-4 sm:p-6">
            <div className="mb-5 flex flex-wrap items-center justify-between gap-2">
              <div>
                <h2 className="text-sm font-semibold">Click Activity</h2>
                <p className="text-xs text-muted-foreground">
                  {canFilterBots
                    ? `Daily human clicks across your bio & short links (${rangeDays}d)`
                    : `Daily clicks across your bio & short links (${rangeDays}d)`}
                </p>
              </div>
              <Link
                href="/dashboard/analytics"
                className="inline-flex items-center gap-1 text-xs font-medium text-indigo-600 hover:underline dark:text-indigo-400"
              >
                Full analytics
                <ArrowRight className="h-3 w-3" />
              </Link>
            </div>
            <ClickTrendChart
              data={overview?.time_series ?? []}
              loading={isLoading}
            />
          </SpotlightCard>
        </BlurFade>

        <BlurFade delay={0.18} className="lg:col-span-4">
          <SpotlightCard className="h-full p-6">
            <h2 className="text-sm font-semibold">Quick Actions</h2>
            <p className="text-xs text-muted-foreground">
              Jump straight to what you need
            </p>
            <div className="mt-5 space-y-2.5">
              {[
                {
                  href: "/dashboard/links",
                  title: "Add a Bio Link",
                  desc: "Pin or convert to short URL",
                  icon: Link2,
                },
                {
                  href: "/dashboard/short-links",
                  title: "Shorten a URL",
                  desc: "Custom alias or auto Base62",
                  icon: Scissors,
                },
                {
                  href: "/dashboard/profile",
                  title: "Switch Bio Theme",
                  desc: "14 curated themes with live preview",
                  icon: Palette,
                },
              ].map((a) => (
                <Link
                  key={a.href}
                  href={a.href}
                  className="group flex items-center justify-between rounded-xl border border-border/70 bg-background/60 p-3.5 transition hover:border-indigo-500/40 hover:bg-accent/50"
                >
                  <div className="flex items-center gap-3">
                    <div className="flex h-9 w-9 items-center justify-center rounded-xl bg-indigo-500/10 text-indigo-600 dark:text-indigo-300">
                      <a.icon className="h-4 w-4" />
                    </div>
                    <div>
                      <p className="text-xs font-semibold text-foreground">
                        {a.title}
                      </p>
                      <p className="text-[11px] text-muted-foreground">
                        {a.desc}
                      </p>
                    </div>
                  </div>
                  <ArrowRight className="h-3.5 w-3.5 text-muted-foreground transition-transform group-hover:translate-x-0.5" />
                </Link>
              ))}
            </div>

            {links.length > 0 ? (
              <div className="mt-6 border-t border-border/60 pt-4">
                <p className="mb-2 text-[11px] font-medium uppercase tracking-wider text-muted-foreground">
                  Top Links
                </p>
                <div className="space-y-2">
                  {links.slice(0, 3).map((l) => (
                    <div
                      key={l.id}
                      className="flex items-center justify-between text-xs"
                    >
                      <span className="truncate font-medium">{l.title}</span>
                      <Badge variant={l.is_active ? "success" : "muted"}>
                        {l.click_count} clicks
                      </Badge>
                    </div>
                  ))}
                </div>
              </div>
            ) : null}
          </SpotlightCard>
        </BlurFade>
      </div>
    </div>
  )
}
