"use client"

import * as React from "react"
import dynamic from "next/dynamic"
import Link from "next/link"
import type { LinkAnalyticsTargetType } from "@workspace/api-client"
import {
  ArrowLeft,
  ArrowRight,
  Bot,
  Copy,
  ExternalLink,
  Lock,
  MousePointerClick,
  Users,
} from "lucide-react"

import { SpotlightCard } from "@/components/motion/primitives"
import { Skeleton, Switch } from "@/components/ui/primitives"
import { BreakdownCard } from "@/features/analytics/components/breakdown-card"
import { KpiCard } from "@/features/dashboard/components/kpi-card"
import { useBioLinks, useLinkAnalytics, useShortLinks } from "@/hooks/use-biolynq-data"
import { useCopyToClipboard } from "@/hooks/use-copy"
import {
  toastUpgradeRequired,
  useEntitlements,
} from "@/hooks/use-entitlements"
import { buildPublicShortUrl } from "@/lib/api"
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

export function LinkAnalyticsClient({
  targetType,
  id,
}: {
  targetType: LinkAnalyticsTargetType
  id: string
}) {
  const { has, limit, loaded: entitlementsLoaded } = useEntitlements()
  const maxDays = entitlementsLoaded ? limit("max_analytics_days") : 90
  const canFilterBots = !entitlementsLoaded || has("bot_filter")
  const canFullBreakdowns = !entitlementsLoaded || has("full_breakdowns")

  const [rangeDays, setRangeDays] = React.useState<7 | 30 | 90>(30)
  const [includeBots, setIncludeBots] = React.useState(false)
  const { copy } = useCopyToClipboard("Copied short URL")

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

  const { data: shortLinks = [] } = useShortLinks()
  const { data: bioLinks = [] } = useBioLinks()

  const isBio = targetType === "bio_link"
  const shortLink = React.useMemo(
    () => (!isBio ? shortLinks.find((l) => l.id === id) : undefined),
    [shortLinks, isBio, id],
  )
  const bioLink = React.useMemo(
    () => (isBio ? bioLinks.find((l) => l.id === id) : undefined),
    [bioLinks, isBio, id],
  )
  const linkedBioForShort = React.useMemo(
    () =>
      !isBio && shortLink
        ? bioLinks.find((bl) => bl.short_link_id === shortLink.id)
        : undefined,
    [bioLinks, isBio, shortLink],
  )

  const backHref = isBio ? "/dashboard/links" : "/dashboard/short-links"
  const backLabel = isBio ? "Back to Bio Links" : "Back to Short Links"
  const heading = isBio
    ? bioLink?.title || "Bio Link Analytics"
    : shortLink
      ? `/s/${shortLink.code}`
      : "Link Analytics"
  const subtitle = isBio ? bioLink?.url : shortLink?.target_url
  const openHref = isBio
    ? bioLink?.short_link?.code
      ? `/s/${encodeURIComponent(bioLink.short_link.code)}`
      : bioLink
        ? `/l/${encodeURIComponent(bioLink.id)}`
        : undefined
    : shortLink
      ? `/s/${encodeURIComponent(shortLink.code)}`
      : undefined
  const copyUrl = shortLink
    ? buildPublicShortUrl(shortLink.code)
    : bioLink?.short_link?.code
      ? buildPublicShortUrl(bioLink.short_link.code)
      : bioLink?.url

  const { data: report, isLoading: queryLoading } = useLinkAnalytics(
    targetType,
    id,
    {
      from,
      to,
      include_bots: effectiveIncludeBots,
      limit: 8,
    },
    entitlementsLoaded,
  )
  const isLoading = !entitlementsLoaded || queryLoading

  return (
    <div className="space-y-8">
      {/* Header / Controls */}
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div className="space-y-2">
          <Link
            href={backHref}
            className="inline-flex items-center gap-1.5 text-xs font-medium text-muted-foreground transition hover:text-foreground"
          >
            <ArrowLeft className="h-3.5 w-3.5" />
            <span>{backLabel}</span>
          </Link>

          <div className="flex flex-wrap items-center gap-2.5">
            <h1
              className={cn(
                "text-xl font-bold tracking-tight",
                !isBio
                  ? "font-mono text-indigo-600 dark:text-indigo-400"
                  : "text-foreground",
              )}
            >
              {heading}
            </h1>
            {copyUrl ? (
              <button
                type="button"
                onClick={() => void copy(copyUrl)}
                title="Copy URL"
                className="inline-flex h-8 w-8 items-center justify-center rounded-lg border border-border/70 text-muted-foreground transition hover:bg-accent hover:text-foreground"
              >
                <Copy className="h-3.5 w-3.5" />
              </button>
            ) : null}
            {openHref ? (
              <a
                href={openHref}
                target="_blank"
                rel="noopener noreferrer"
                title="Open link"
                className="inline-flex h-8 w-8 items-center justify-center rounded-lg border border-border/70 text-muted-foreground transition hover:bg-accent hover:text-foreground"
              >
                <ExternalLink className="h-3.5 w-3.5" />
              </a>
            ) : null}
          </div>

          {subtitle ? (
            <p className="max-w-lg truncate text-xs text-muted-foreground">
              {subtitle}
            </p>
          ) : null}

          {linkedBioForShort ? (
            <p className="text-xs text-muted-foreground">
              Attached to bio link:{" "}
              <Link
                href={`/dashboard/links/${encodeURIComponent(linkedBioForShort.id)}`}
                className="font-medium text-foreground underline underline-offset-4 hover:text-indigo-600 dark:hover:text-indigo-400"
              >
                {linkedBioForShort.title}
              </Link>
            </p>
          ) : null}
        </div>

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
                    "Bot filtering requires an upgraded plan.",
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

      {/* KPIs */}
      <div className="grid gap-4 sm:grid-cols-3">
        <KpiCard
          label={effectiveIncludeBots ? "Total Clicks" : "Human Clicks"}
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

      {/* Daily Trend */}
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
          emptyDescription="Share this short link to start seeing detailed click trends."
        />
      </SpotlightCard>

      {/* Breakdowns */}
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
                UTM sources on an upgraded plan.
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
