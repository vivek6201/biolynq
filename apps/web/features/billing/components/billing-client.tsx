"use client"

import * as React from "react"
import Link from "next/link"
import { useRouter, useSearchParams } from "next/navigation"
import useSWR from "swr"
import type { PlanRecord } from "@workspace/api-client"
import { Badge } from "@workspace/ui/components/badge"
import { Skeleton } from "@workspace/ui/components/skeleton"
import {
  Tabs,
  TabsContent,
  TabsList,
  TabsTrigger,
} from "@workspace/ui/components/tabs"
import { ArrowRight, Check, Lock, Receipt, Sparkles } from "lucide-react"

import { BlurFade } from "@/components/motion/primitives"
import { useAuthStore } from "@/features/auth/store/auth-store"
import { PaymentHistoryCard } from "@/features/billing/components/payment-history-card"
import {
  PlanUnlockedDialog,
  type PlanUnlockedState,
} from "@/features/billing/components/plan-unlocked-dialog"
import { RedeemVoucherCard } from "@/features/billing/components/redeem-voucher-card"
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
  const router = useRouter()
  const searchParams = useSearchParams()
  const user = useAuthStore((s) => s.user)
  const { plan: currentSlug, entitlements, loaded } = useEntitlements()
  const { data: publicPlans, isLoading: plansLoading } = useSWR(
    "public-plans",
    () => api.plans.listPublic(),
  )
  const [unlockedState, setUnlockedState] =
    React.useState<PlanUnlockedState | null>(null)

  React.useEffect(() => {
    if (searchParams.get("unlocked") !== "1" || !loaded) return
    const planParam = searchParams.get("plan") || currentSlug
    const codeParam = searchParams.get("code") || undefined
    setUnlockedState({
      plan: planParam,
      code: codeParam,
      plan_expires_at: user?.plan_expires_at ?? null,
    })
  }, [searchParams, loaded, currentSlug, user?.plan_expires_at])

  function handleCloseUnlocked() {
    setUnlockedState(null)
    if (searchParams.get("unlocked") === "1") {
      router.replace("/dashboard/billing")
    }
  }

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
        label: "No expiry",
        sub: "Default plan",
        expiringSoon: false,
      }
    }
    if (!user?.plan_expires_at) {
      return {
        label: "Lifetime",
        sub: "Never expires",
        expiringSoon: false,
      }
    }
    const exp = new Date(user.plan_expires_at)
    if (Number.isNaN(exp.getTime())) {
      return {
        label: "Lifetime",
        sub: "Never expires",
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
      label: formatted,
      sub:
        daysLeft === 0
          ? "Expires today"
          : `${daysLeft} day${daysLeft === 1 ? "" : "s"} left`,
      expiringSoon: daysLeft <= 7,
    }
  }, [isFree, user?.plan_expires_at])

  if (!loaded || plansLoading) {
    return (
      <div className="space-y-8">
        <Skeleton className="h-44 w-full rounded-3xl" />
        <Skeleton className="h-64 w-full rounded-2xl" />
      </div>
    )
  }

  return (
    <div className="space-y-8">
      {/* Current Plan Hero */}
      <BlurFade>
        <section className="overflow-hidden rounded-2xl border border-border/70 bg-card/80 backdrop-blur-sm">
          <div className="flex flex-col gap-5 p-5 sm:flex-row sm:items-center sm:justify-between sm:p-6">
            <div className="space-y-2">
              <div className="flex flex-wrap items-center gap-2.5">
                <h2 className="text-2xl font-semibold tracking-tight text-foreground">
                  {currentPlanMeta?.name ?? currentSlug.toUpperCase()}
                </h2>
                <Badge
                  variant={isFree ? "muted" : "success"}
                  className="font-mono text-[10px] uppercase tracking-wider"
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
              <p className="max-w-lg text-sm text-muted-foreground">
                {currentPlanMeta?.description ||
                  (isCustomPrivate
                    ? "A custom plan assigned to your account."
                    : "Everything you need to launch your link-in-bio page.")}
              </p>
            </div>

            <div className="flex shrink-0 flex-col items-start gap-3 sm:items-end">
              {currentPlanMeta ? (
                <div className="flex items-baseline gap-1">
                  <span className="text-3xl font-semibold tracking-tight tabular-nums">
                    ₹{currentPlanMeta.price_monthly_inr}
                  </span>
                  <span className="text-xs text-muted-foreground">/mo</span>
                </div>
              ) : null}
              <Link
                href="/pricing"
                className="inline-flex h-10 items-center gap-2 rounded-full bg-foreground px-5 text-xs font-semibold text-background transition hover:opacity-90"
              >
                <Sparkles className="h-3.5 w-3.5" />
                <span>{isFree ? "Upgrade plan" : "Change plan"}</span>
                <ArrowRight className="h-3.5 w-3.5" />
              </Link>
            </div>
          </div>

          <div className="grid gap-5 border-t border-border/60 bg-muted/20 px-5 py-4 sm:grid-cols-3 sm:px-6">
            <div className="space-y-0.5">
              <p className="text-[11px] font-medium uppercase tracking-wider text-muted-foreground">
                Expiry
              </p>
              <p
                className={
                  expiryInfo.expiringSoon
                    ? "text-sm font-semibold text-amber-600 dark:text-amber-400"
                    : "text-sm font-semibold text-foreground"
                }
              >
                {expiryInfo.label}
              </p>
              <p className="text-xs text-muted-foreground">{expiryInfo.sub}</p>
            </div>

            <div className="space-y-0.5">
              <p className="text-[11px] font-medium uppercase tracking-wider text-muted-foreground">
                Billing
              </p>
              <p className="text-sm font-semibold text-foreground">
                {isFree
                  ? "Free forever"
                  : currentPlanMeta?.price_annual_inr
                    ? `₹${currentPlanMeta.price_annual_inr}/mo annually`
                    : "Assigned"}
              </p>
              <p className="text-xs text-muted-foreground">INR · One-time orders</p>
            </div>

            <div className="space-y-0.5">
              <p className="text-[11px] font-medium uppercase tracking-wider text-muted-foreground">
                Perks
              </p>
              <p className="text-sm font-semibold text-foreground">
                {enabledFeatures.length} active
              </p>
              <p className="text-xs text-muted-foreground">
                Applied across your studio
              </p>
            </div>
          </div>
        </section>
      </BlurFade>

      {/* Tabbed Details: Perks | Payment History */}
      <BlurFade delay={0.05}>
        <Tabs defaultValue="perks" className="space-y-5">
          <TabsList className="w-fit">
            <TabsTrigger value="perks" className="gap-1.5 px-4">
              <Check className="h-3.5 w-3.5" />
              <span>Included perks</span>
            </TabsTrigger>
            <TabsTrigger value="history" className="gap-1.5 px-4">
              <Receipt className="h-3.5 w-3.5" />
              <span>Payment history</span>
            </TabsTrigger>
          </TabsList>

          <TabsContent value="perks" className="mt-0">
            <div className="overflow-hidden rounded-2xl border border-border/70 bg-card/70">
              {enabledFeatures.length === 0 ? (
                <p className="px-6 py-10 text-center text-sm text-muted-foreground">
                  No gated features enabled on this plan yet.
                </p>
              ) : (
                <div className="grid divide-y divide-border/60 sm:grid-cols-2 sm:divide-y-0">
                  {enabledFeatures.map((feat, idx) => (
                    <div
                      key={feat.key}
                      className={`flex items-center justify-between gap-3 px-6 py-4 text-sm ${
                        idx >= 2 ? "sm:border-t sm:border-border/60" : ""
                      } ${idx % 2 === 1 ? "sm:border-l sm:border-border/60" : ""}`}
                    >
                      <span className="flex items-center gap-2.5 text-foreground">
                        <Check className="h-4 w-4 shrink-0 text-emerald-500" />
                        <span>{feat.label}</span>
                      </span>
                      {feat.limitLabel ? (
                        <span className="shrink-0 font-mono text-xs font-medium text-muted-foreground">
                          {feat.limitLabel}
                        </span>
                      ) : null}
                    </div>
                  ))}
                </div>
              )}
            </div>
          </TabsContent>

          <TabsContent value="history" className="mt-0">
            <PaymentHistoryCard />
          </TabsContent>
        </Tabs>
      </BlurFade>

      <BlurFade delay={0.08}>
        <RedeemVoucherCard />
      </BlurFade>

      {/* Available Upgrades */}
      {upgradePlans.length > 0 ? (
        <BlurFade delay={0.1}>
          <section className="space-y-4">
            <div className="flex items-baseline justify-between gap-2">
              <h3 className="text-sm font-semibold text-foreground">
                Available upgrades
              </h3>
              <Link
                href="/pricing"
                className="text-xs font-medium text-muted-foreground transition hover:text-foreground"
              >
                Compare all plans →
              </Link>
            </div>

            <div className="grid gap-4 sm:grid-cols-2">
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
                  <div
                    key={plan.id}
                    className="flex flex-col justify-between gap-5 rounded-2xl border border-border/70 bg-card/70 p-6 transition hover:border-foreground/20"
                  >
                    <div className="space-y-1.5">
                      <div className="flex items-center justify-between gap-2">
                        <h4 className="text-base font-semibold text-foreground">
                          {plan.name}
                        </h4>
                        {plan.badge ? (
                          <Badge
                            variant="default"
                            className="font-mono text-[10px]"
                          >
                            {plan.badge}
                          </Badge>
                        ) : null}
                      </div>
                      <p className="text-xs leading-relaxed text-muted-foreground">
                        {plan.description}
                      </p>
                    </div>

                    <div className="flex items-center justify-between gap-3">
                      <div className="flex flex-wrap items-baseline gap-1.5">
                        {hasDiscount ? (
                          <span className="text-xs text-muted-foreground line-through">
                            ₹{plan.price_monthly_inr}
                          </span>
                        ) : null}
                        <span className="text-xl font-semibold tabular-nums text-foreground">
                          ₹
                          {hasDiscount
                            ? plan.price_annual_inr
                            : plan.price_monthly_inr}
                        </span>
                        <span className="text-xs text-muted-foreground">/mo</span>
                        {pct > 0 ? (
                          <span className="ml-0.5 rounded-full bg-emerald-500/15 px-1.5 py-0.5 font-mono text-[10px] font-semibold text-emerald-700 dark:text-emerald-300">
                            -{pct}%
                          </span>
                        ) : null}
                      </div>

                      <Link
                        href="/pricing"
                        className="inline-flex h-8 items-center gap-1 rounded-full border border-border bg-background px-3.5 text-xs font-medium text-foreground transition hover:bg-accent"
                      >
                        <span>Upgrade</span>
                        <ArrowRight className="h-3 w-3" />
                      </Link>
                    </div>
                  </div>
                )
              })}
            </div>
          </section>
        </BlurFade>
      ) : null}

      <PlanUnlockedDialog
        unlocked={unlockedState}
        publicPlans={publicPlans}
        onClose={handleCloseUnlocked}
      />
    </div>
  )
}
