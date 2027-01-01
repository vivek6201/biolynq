"use client"

import * as React from "react"
import Link from "next/link"
import useSWR from "swr"
import type { PlanRecord } from "@workspace/api-client"
import { Badge } from "@workspace/ui/components/badge"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@workspace/ui/components/card"
import { Skeleton } from "@workspace/ui/components/skeleton"
import { ArrowRight, CalendarClock, Check, CreditCard, Lock, Sparkles } from "lucide-react"

import { BlurFade } from "@/components/motion/primitives"
import { useAuthStore } from "@/features/auth/store/auth-store"
import { useEntitlements } from "@/hooks/use-entitlements"
import { api } from "@/lib/api"

const FEATURE_LABELS: Record<string, string> = {
  max_short_links: "Active short links limit",
  custom_aliases: "Custom short aliases",
  link_expiration: "Short-link expiration dates",
  all_themes: "All 14 themes (incl. anime)",
  custom_bg: "Custom backgrounds & GIFs",
  max_analytics_days: "Analytics retention (days)",
  full_breakdowns: "9-dimension breakdowns",
  bot_filter: "Bot filter toggle",
  hide_branding: "Hide BioLynq footer badge",
  link_scheduling: "Link scheduling",
  max_bio_forms: "Custom Bio Forms limit",
  password_links: "Password-protected short links",
  smart_routing: "Smart device & geo routing",
  csv_export: "Analytics CSV export",
  custom_domain: "Custom domain",
}

function formatFeatureValue(key: string, limit?: number): string | null {
  if (limit === undefined || limit === null) return null
  if (limit === -1) return "Unlimited"
  if (key === "max_analytics_days") return `${limit} day${limit === 1 ? "" : "s"}`
  if (key === "max_short_links") return `${limit} link${limit === 1 ? "" : "s"}`
  if (key === "max_bio_forms") return `${limit} form${limit === 1 ? "" : "s"}`
  return String(limit)
}

function formatFeatureName(
  key: string,
  publicPlans: PlanRecord[] | undefined,
): string {
  if (publicPlans) {
    for (const plan of publicPlans) {
      const match = plan.features?.find((f) => f.feature_key === key)
      if (match?.feature?.name) return match.feature.name
    }
  }
  return FEATURE_LABELS[key] ?? key.replace(/_/g, " ")
}

export function BillingClient() {
  const user = useAuthStore((s) => s.user)
  const { plan: currentSlug, entitlements, loaded } = useEntitlements()
  const { data: publicPlans, isLoading: plansLoading } = useSWR(
    "public-plans",
    () => api.plans.listPublic(),
  )

  const currentPlanMeta = React.useMemo(
    () =>
      publicPlans?.find(
        (p) => p.slug.toLowerCase() === currentSlug.toLowerCase(),
      ) ?? null,
    [publicPlans, currentSlug],
  )

  const enabledFeatures = React.useMemo(() => {
    const entries = Object.entries(entitlements?.features ?? {})
    return entries
      .filter(([, val]) => val.enabled)
      .map(([key, val]) => ({
        key,
        label: formatFeatureName(key, publicPlans),
        limitLabel: formatFeatureValue(key, val.limit),
      }))
      .sort((a, b) => a.label.localeCompare(b.label))
  }, [entitlements, publicPlans])

  const upgradePlans = React.useMemo(() => {
    if (!publicPlans || !currentPlanMeta) return []
    const currentPrice = currentPlanMeta.price_monthly_inr
    return publicPlans.filter(
      (p) =>
        p.slug.toLowerCase() !== currentSlug.toLowerCase() &&
        p.price_monthly_inr > currentPrice &&
        !p.is_default,
    )
  }, [publicPlans, currentPlanMeta, currentSlug])

  const isFree = currentSlug.toLowerCase() === "free"
  const isCustomPrivate = !isFree && !currentPlanMeta

  const expiryInfo = React.useMemo(() => {
    if (isFree) {
      return {
        label: "No expiry (default plan)",
        sub: "You stay on Free indefinitely unless you upgrade.",
        expiringSoon: false,
      }
    }
    if (!user?.plan_expires_at) {
      return {
        label: "Lifetime access",
        sub: "Your plan does not expire.",
        expiringSoon: false,
      }
    }
    const exp = new Date(user.plan_expires_at)
    if (Number.isNaN(exp.getTime())) {
      return {
        label: "Lifetime access",
        sub: "Your plan does not expire.",
        expiringSoon: false,
      }
    }
    const msLeft = exp.getTime() - Date.now()
    const daysLeft = Math.max(0, Math.ceil(msLeft / (1000 * 60 * 60 * 24)))
    const formatted = exp.toLocaleDateString(undefined, {
      month: "short",
      day: "numeric",
      year: "numeric",
    })
    return {
      label: `Expires ${formatted}`,
      sub:
        daysLeft === 0
          ? "Expires today — reverts to Free afterward."
          : `${daysLeft} day${daysLeft === 1 ? "" : "s"} remaining · reverts to Free on expiry.`,
      expiringSoon: daysLeft <= 7,
    }
  }, [isFree, user?.plan_expires_at])

  if (!loaded || plansLoading) {
    return (
      <div className="space-y-6">
        <Skeleton className="h-44 w-full rounded-2xl" />
        <Skeleton className="h-64 w-full rounded-2xl" />
      </div>
    )
  }

  return (
    <div className="space-y-6">
      {/* Current Plan Summary */}
      <BlurFade>
        <Card className="overflow-hidden border-border/80">
          <CardHeader className="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
            <div className="space-y-1.5">
              <div className="flex flex-wrap items-center gap-2">
                <span className="flex h-9 w-9 items-center justify-center rounded-xl bg-violet-500/15 text-violet-600 dark:text-violet-300">
                  <CreditCard className="h-4 w-4" />
                </span>
                <h2 className="text-xl font-bold tracking-tight">
                  {currentPlanMeta?.name ?? currentSlug.toUpperCase()} Plan
                </h2>
                <Badge
                  variant={isFree ? "muted" : "default"}
                  className="font-mono text-[10px] uppercase"
                >
                  {isFree ? "Free tier" : "Active"}
                </Badge>
                {isCustomPrivate ? (
                  <Badge
                    variant="outline"
                    className="inline-flex items-center gap-1 font-mono text-[10px]"
                  >
                    <Lock className="h-2.5 w-2.5" />
                    Custom
                  </Badge>
                ) : null}
              </div>
              <CardDescription className="text-xs leading-relaxed">
                {currentPlanMeta?.description ||
                  (isCustomPrivate
                    ? "You are on a custom plan assigned to your account."
                    : "Everything you need to launch your link-in-bio page.")}
              </CardDescription>
            </div>

            <div className="flex flex-col items-start gap-2 sm:items-end">
              {currentPlanMeta ? (
                <div className="flex items-baseline gap-1.5">
                  <span className="text-2xl font-bold tracking-tight">
                    ₹{currentPlanMeta.price_monthly_inr}
                  </span>
                  <span className="text-xs text-muted-foreground">/ month</span>
                </div>
              ) : null}
              <Link
                href="/pricing"
                className="inline-flex h-9 items-center gap-1.5 rounded-full bg-foreground px-4 text-xs font-medium text-background transition hover:opacity-90"
              >
                <Sparkles className="h-3.5 w-3.5" />
                <span>{isFree ? "Upgrade plan" : "Compare plans"}</span>
                <ArrowRight className="h-3.5 w-3.5" />
              </Link>
            </div>
          </CardHeader>

          <CardContent className="border-t border-border/60 bg-muted/20 py-3.5">
            <div className="grid gap-3 text-xs sm:grid-cols-3">
              <div className="flex items-start gap-2.5">
                <CalendarClock
                  className={
                    expiryInfo.expiringSoon
                      ? "mt-0.5 h-4 w-4 shrink-0 text-amber-500"
                      : "mt-0.5 h-4 w-4 shrink-0 text-muted-foreground"
                  }
                />
                <div>
                  <p className="font-medium text-foreground">
                    {expiryInfo.label}
                  </p>
                  <p className="text-[11px] text-muted-foreground">
                    {expiryInfo.sub}
                  </p>
                </div>
              </div>
              <div>
                <p className="font-medium text-foreground">
                  {enabledFeatures.length} active perk
                  {enabledFeatures.length === 1 ? "" : "s"}
                </p>
                <p className="text-[11px] text-muted-foreground">
                  Enforced automatically across your studio
                </p>
              </div>
              <div>
                <p className="font-medium text-foreground">
                  {isFree
                    ? "Free forever"
                    : currentPlanMeta?.price_annual_inr
                      ? `₹${currentPlanMeta.price_annual_inr}/mo billed annually`
                      : "Custom / assigned"}
                </p>
                <p className="text-[11px] text-muted-foreground">
                  Currency: INR (India)
                </p>
              </div>
            </div>
          </CardContent>
        </Card>
      </BlurFade>

      {/* Current Plan Perks */}
      <BlurFade delay={0.05}>
        <Card>
          <CardHeader>
            <CardTitle className="text-sm font-semibold">
              Included in your current plan
            </CardTitle>
            <CardDescription className="text-xs">
              Live entitlements currently active on your account.
            </CardDescription>
          </CardHeader>
          <CardContent>
            {enabledFeatures.length === 0 ? (
              <p className="text-xs text-muted-foreground">
                No gated features enabled on this plan yet.
              </p>
            ) : (
              <div className="grid gap-2.5 sm:grid-cols-2">
                {enabledFeatures.map((feat) => (
                  <div
                    key={feat.key}
                    className="flex items-center justify-between gap-2 rounded-xl border border-border/60 bg-muted/25 px-3.5 py-2.5 text-xs"
                  >
                    <span className="flex items-center gap-2 font-medium text-foreground">
                      <Check className="h-3.5 w-3.5 shrink-0 text-emerald-500" />
                      <span>{feat.label}</span>
                    </span>
                    {feat.limitLabel ? (
                      <span className="shrink-0 rounded-md bg-background px-2 py-0.5 font-mono text-[10px] font-semibold text-foreground ring-1 ring-border">
                        {feat.limitLabel}
                      </span>
                    ) : null}
                  </div>
                ))}
              </div>
            )}
          </CardContent>
        </Card>
      </BlurFade>

      {/* Available Upgrades */}
      {upgradePlans.length > 0 ? (
        <BlurFade delay={0.1}>
          <div className="space-y-3">
            <div>
              <h3 className="text-sm font-semibold">Available upgrades</h3>
              <p className="text-xs text-muted-foreground">
                Unlock more links, themes, branding control, and deeper
                analytics.
              </p>
            </div>
            <div className="grid gap-4 md:grid-cols-2">
              {upgradePlans.map((plan) => {
                const hasDiscount =
                  plan.price_monthly_inr > 0 &&
                  plan.price_annual_inr < plan.price_monthly_inr
                const pct = hasDiscount
                  ? Math.round(
                      ((plan.price_monthly_inr - plan.price_annual_inr) /
                        plan.price_monthly_inr) *
                        100,
                    )
                  : 0

                return (
                  <Card key={plan.id} className="flex flex-col justify-between">
                    <CardHeader className="pb-3">
                      <div className="flex items-center justify-between gap-2">
                        <CardTitle className="text-base font-semibold">
                          {plan.name}
                        </CardTitle>
                        {plan.badge ? (
                          <Badge
                            variant="default"
                            className="font-mono text-[10px]"
                          >
                            {plan.badge}
                          </Badge>
                        ) : null}
                      </div>
                      <CardDescription className="text-xs">
                        {plan.description}
                      </CardDescription>
                    </CardHeader>
                    <CardContent className="flex flex-wrap items-center justify-between gap-3 pt-0">
                      <div className="flex flex-wrap items-baseline gap-1.5">
                        {hasDiscount ? (
                          <span className="text-sm text-muted-foreground line-through">
                            ₹{plan.price_monthly_inr}
                          </span>
                        ) : null}
                        <span className="text-xl font-bold">
                          ₹
                          {hasDiscount
                            ? plan.price_annual_inr
                            : plan.price_monthly_inr}
                        </span>
                        <span className="text-xs text-muted-foreground">
                          /mo
                        </span>
                        {pct > 0 ? (
                          <span className="rounded-full bg-emerald-500/15 px-1.5 py-0.5 font-mono text-[10px] font-semibold text-emerald-700 dark:text-emerald-300">
                            {pct}% off
                          </span>
                        ) : null}
                      </div>
                      <Link
                        href="/pricing"
                        className="inline-flex h-8 items-center gap-1 rounded-lg border border-border bg-background px-3 text-xs font-medium transition hover:bg-accent"
                      >
                        <span>View perks</span>
                        <ArrowRight className="h-3 w-3" />
                      </Link>
                    </CardContent>
                  </Card>
                )
              })}
            </div>
          </div>
        </BlurFade>
      ) : null}
    </div>
  )
}
