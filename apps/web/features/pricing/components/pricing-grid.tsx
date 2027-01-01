"use client"

import * as React from "react"
import Link from "next/link"
import type {
  BillingDurationMonths,
  PlanRecord,
} from "@workspace/api-client"
import { ArrowRight, Check, Loader2, Sparkles } from "lucide-react"
import { toast } from "sonner"

import { useAuthStore } from "@/features/auth/store/auth-store"
import {
  launchProviderCheckout,
  pollOrderUntilSettled,
} from "@/features/billing/lib/checkout"
import { api } from "@/lib/api"
import { cn } from "@workspace/ui/lib/utils"

interface PlanCard {
  id: string
  name: string
  tagline: string
  monthlyINR: number
  annualINR: number
  featured?: boolean
  badge?: string
  ctaLabel: string
  ctaHref: string
  features: { label: string; soon?: boolean }[]
}

const FALLBACK_PLANS: PlanCard[] = [
  {
    id: "free",
    name: "Free",
    tagline: "Everything you need to launch your link-in-bio page.",
    monthlyINR: 0,
    annualINR: 0,
    ctaLabel: "Start free",
    ctaHref: "/register",
    features: [
      { label: "Public bio page (biolynq.in/@you)" },
      { label: "Unlimited bio links & pinned socials" },
      { label: "YouTube click-to-play embeds" },
      { label: "Dynamic theme-aware OG/Twitter cards" },
      { label: "QR code share modal (PNG)" },
      { label: "10 active short links" },
      { label: "6 core designer themes" },
      { label: "7-day analytics history" },
    ],
  },
  {
    id: "basic",
    name: "Basic",
    tagline: "Unlock all 14 themes, custom aliases, and deeper analytics.",
    monthlyINR: 199,
    annualINR: 149,
    featured: true,
    badge: "Most popular",
    ctaLabel: "Choose Basic",
    ctaHref: "/register?plan=basic",
    features: [
      { label: "100 active short links" },
      { label: "Custom short aliases (/s/your-link)" },
      { label: "Short-link expiration dates" },
      { label: "All 14 themes (incl. anime presets)" },
      { label: "Custom background images & GIFs" },
      { label: "30-day analytics & 9-dimension breakdowns" },
      { label: "Bot filter toggle" },
      { label: "Link scheduling (starts_at / ends_at)", soon: true },
      { label: "1 custom Bio Form (email / contact)", soon: true },
    ],
  },
  {
    id: "pro",
    name: "Pro",
    tagline: "Remove BioLynq branding and scale without limits.",
    monthlyINR: 399,
    annualINR: 299,
    badge: "Full power",
    ctaLabel: "Choose Pro",
    ctaHref: "/register?plan=pro",
    features: [
      { label: "Unlimited active short links" },
      { label: 'Hide "Join BioLynq" footer badge' },
      { label: "90-day analytics retention" },
      { label: "Password-protected short links", soon: true },
      { label: "Unlimited custom Bio Forms", soon: true },
      { label: "Smart routing (device / country)", soon: true },
      { label: "Analytics CSV export", soon: true },
      { label: "Custom domain (links.yourbrand.com)", soon: true },
    ],
  },
]

function formatFeatureLabel(
  name: string,
  valueType: string | undefined,
  limitValue: number | null | undefined,
): string {
  if (valueType !== "limit" || limitValue === null || limitValue === undefined) {
    return name
  }
  const formatted = limitValue === -1 ? "Unlimited" : String(limitValue)
  return `${name}: ${formatted}`
}

function mapLivePlansToCards(plans: PlanRecord[]): PlanCard[] {
  return plans
    .filter((p) => p.is_public && p.is_active)
    .map((p) => {
      const enabledFeatures = (p.features ?? [])
        .filter((pf) => pf.enabled)
        .sort((a, b) => {
          const availDiff =
            Number(Boolean(b.feature?.is_available)) -
            Number(Boolean(a.feature?.is_available))
          if (availDiff !== 0) return availDiff
          return (a.feature?.name ?? a.feature_key).localeCompare(
            b.feature?.name ?? b.feature_key,
          )
        })
        .map((pf) => ({
          label: formatFeatureLabel(
            pf.feature?.name ?? pf.feature_key,
            pf.feature?.value_type,
            pf.limit_value,
          ),
          soon: pf.feature ? !pf.feature.is_available : false,
        }))

      const featured =
        p.badge.toLowerCase().includes("popular") || p.slug === "basic"

      return {
        id: p.slug,
        name: p.name,
        tagline: p.description,
        monthlyINR: p.price_monthly_inr,
        annualINR: p.price_annual_inr,
        featured,
        badge: p.badge || undefined,
        ctaLabel: p.is_default || p.price_monthly_inr === 0
          ? "Start free"
          : `Choose ${p.name}`,
        ctaHref: p.is_default
          ? "/register"
          : `/register?plan=${encodeURIComponent(p.slug)}`,
        features: enabledFeatures,
      }
    })
}

export function PricingGrid({
  initialPlans,
}: {
  initialPlans?: PlanRecord[] | null
}) {
  const [duration, setDuration] = React.useState<BillingDurationMonths>(12)
  const [busyPlan, setBusyPlan] = React.useState<string | null>(null)
  const currentUser = useAuthStore((s) => s.user)
  const hydrate = useAuthStore((s) => s.hydrate)

  const annual = duration === 12

  function openBillingInNewTab() {
    window.open("/dashboard/billing", "_blank", "noopener,noreferrer")
  }

  React.useEffect(() => {
    if (!currentUser) {
      void hydrate()
    }
  }, [currentUser, hydrate])

  const currentPlanSlug = currentUser?.plan?.toLowerCase() ?? null

  async function handleCheckout(planSlug: string) {
    setBusyPlan(planSlug)
    try {
      const checkout = await api.billing.createCheckout({
        plan_slug: planSlug,
        duration_months: duration,
      })
      const outcome = await launchProviderCheckout(checkout)

      if (outcome.kind === "dismissed") {
        toast.info("Checkout closed. You can resume or check status in Billing.")
        return
      }
      if (outcome.kind === "failed") {
        toast.error(outcome.message)
        return
      }
      if (outcome.kind === "mock") {
        toast.success(
          `Mock order created (${checkout.provider_order_id}). Send a signed webhook or open Billing to complete.`,
          {
            action: {
              label: "Open Billing",
              onClick: openBillingInNewTab,
            },
          },
        )
        openBillingInNewTab()
        return
      }

      toast.loading("Payment received — activating your plan...", {
        id: "billing-activate",
      })
      const settled = await pollOrderUntilSettled(checkout.order_id)
      if (settled?.status === "paid") {
        await hydrate(true)
        toast.success("Your plan is now active!", {
          id: "billing-activate",
          action: {
            label: "Open Billing",
            onClick: openBillingInNewTab,
          },
        })
        openBillingInNewTab()
      } else if (settled?.status === "failed") {
        toast.error(settled.failure_reason || "Payment failed.", {
          id: "billing-activate",
        })
      } else {
        toast.info(
          "Payment is confirming. Your plan will activate automatically — check status in Billing.",
          {
            id: "billing-activate",
            action: {
              label: "Open Billing",
              onClick: openBillingInNewTab,
            },
          },
        )
        openBillingInNewTab()
      }
    } catch (err) {
      const msg =
        err instanceof Error ? err.message : "Could not start checkout"
      toast.error(msg)
    } finally {
      setBusyPlan(null)
    }
  }

  const cards = React.useMemo(() => {
    if (initialPlans && initialPlans.length > 0) {
      const mapped = mapLivePlansToCards(initialPlans)
      if (mapped.length > 0) return mapped
    }
    return FALLBACK_PLANS
  }, [initialPlans])

  return (
    <div className="space-y-10">
      {/* Billing Toggle */}
      <div className="flex items-center justify-center">
        <div className="inline-flex items-center rounded-full border border-border/80 bg-card/70 p-1 backdrop-blur-md">
          <button
            type="button"
            onClick={() => setDuration(1)}
            className={cn(
              "rounded-full px-4 py-1.5 text-xs font-medium transition",
              duration === 1
                ? "bg-foreground text-background shadow-xs"
                : "text-muted-foreground hover:text-foreground",
            )}
          >
            Monthly
          </button>
          <button
            type="button"
            onClick={() => setDuration(6)}
            className={cn(
              "rounded-full px-4 py-1.5 text-xs font-medium transition",
              duration === 6
                ? "bg-foreground text-background shadow-xs"
                : "text-muted-foreground hover:text-foreground",
            )}
          >
            6 Months
          </button>
          <button
            type="button"
            onClick={() => setDuration(12)}
            className={cn(
              "inline-flex items-center gap-1.5 rounded-full px-4 py-1.5 text-xs font-medium transition",
              duration === 12
                ? "bg-foreground text-background shadow-xs"
                : "text-muted-foreground hover:text-foreground",
            )}
          >
            <span>Annual</span>
            <span
              className={cn(
                "rounded-full px-1.5 py-0.5 text-[10px] font-semibold",
                duration === 12
                  ? "bg-emerald-500/20 text-emerald-300 dark:text-emerald-700"
                  : "bg-emerald-500/15 text-emerald-600 dark:text-emerald-400",
              )}
            >
              Save ~25%
            </span>
          </button>
        </div>
      </div>

      {/* Plan Cards */}
      <div
        className={cn(
          "grid gap-5",
          cards.length === 2
            ? "lg:grid-cols-2"
            : cards.length >= 4
              ? "md:grid-cols-2 xl:grid-cols-4"
              : "lg:grid-cols-3",
        )}
      >
        {cards.map((plan) => {
          const inr = annual ? plan.annualINR : plan.monthlyINR
          const hasDiscount =
            annual && plan.monthlyINR > 0 && plan.annualINR < plan.monthlyINR
          const discountPct = hasDiscount
            ? Math.round(
                ((plan.monthlyINR - plan.annualINR) / plan.monthlyINR) * 100,
              )
            : 0
          const yearlySavings = hasDiscount
            ? (plan.monthlyINR - plan.annualINR) * 12
            : 0
          const isCurrent = Boolean(
            currentPlanSlug && currentPlanSlug === plan.id.toLowerCase(),
          )

          return (
            <div
              key={plan.id}
              className={cn(
                "relative flex flex-col rounded-3xl border p-6 backdrop-blur-xl transition sm:p-7",
                plan.featured
                  ? "border-violet-500/60 bg-card shadow-[0_20px_60px_-20px_rgba(124,58,237,0.28)]"
                  : "border-border/70 bg-card/60 hover:border-foreground/20",
              )}
            >
              {plan.badge ? (
                <span
                  className={cn(
                    "mb-4 inline-flex w-fit items-center gap-1.5 rounded-full px-2.5 py-0.5 font-mono text-[10px] font-semibold uppercase tracking-wider",
                    plan.featured
                      ? "bg-violet-600 text-white"
                      : "border border-border bg-muted text-muted-foreground",
                  )}
                >
                  {plan.featured ? <Sparkles className="h-3 w-3" /> : null}
                  {plan.badge}
                </span>
              ) : (
                <div className="mb-4 h-5" />
              )}

              <h2 className="text-xl font-bold tracking-tight">{plan.name}</h2>
              <p className="mt-1.5 text-sm text-muted-foreground">
                {plan.tagline}
              </p>

              <div className="mt-6 flex flex-wrap items-baseline gap-2">
                {hasDiscount ? (
                  <span className="text-xl font-medium text-muted-foreground line-through decoration-muted-foreground/70">
                    ₹{plan.monthlyINR}
                  </span>
                ) : null}
                <span className="text-4xl font-bold tracking-tight">
                  ₹{inr}
                </span>
                <span className="text-sm text-muted-foreground">/ month</span>
                {hasDiscount ? (
                  <span className="inline-flex items-center rounded-full bg-emerald-500/15 px-2 py-0.5 font-mono text-[10px] font-semibold text-emerald-700 dark:text-emerald-300">
                    {discountPct}% off
                  </span>
                ) : null}
              </div>
              <p className="mt-1 font-mono text-xs text-muted-foreground">
                {inr === 0
                  ? "Free forever"
                  : duration === 6
                    ? `Billed ₹${plan.monthlyINR * 6} for 6 months (INR)`
                    : hasDiscount
                      ? `Billed ₹${plan.annualINR * 12}/yr · save ₹${yearlySavings}/yr`
                      : annual
                        ? `Billed ₹${inr * 12}/yr (INR)`
                        : "Billed monthly (INR)"}
              </p>

              {isCurrent && inr === 0 ? (
                <div className="mt-6 inline-flex h-11 w-full items-center justify-center rounded-full border border-emerald-500/40 bg-emerald-500/10 text-sm font-semibold text-emerald-700 dark:text-emerald-300">
                  Current plan
                </div>
              ) : currentUser && inr > 0 ? (
                <button
                  type="button"
                  disabled={busyPlan !== null}
                  onClick={() => handleCheckout(plan.id)}
                  className={cn(
                    "group mt-6 inline-flex h-11 w-full items-center justify-center gap-2 rounded-full text-sm font-semibold transition disabled:opacity-60",
                    plan.featured
                      ? "bg-zinc-950 text-white hover:bg-zinc-800 dark:bg-white dark:text-zinc-950 dark:hover:bg-zinc-200"
                      : "border border-border bg-background text-foreground hover:bg-accent",
                  )}
                >
                  {busyPlan === plan.id ? (
                    <Loader2 className="h-4 w-4 animate-spin" />
                  ) : null}
                  <span>
                    {busyPlan === plan.id
                      ? "Opening checkout..."
                      : isCurrent
                        ? `Extend ${plan.name}`
                        : plan.ctaLabel}
                  </span>
                  {busyPlan !== plan.id ? (
                    <ArrowRight className="h-4 w-4 transition-transform group-hover:translate-x-0.5" />
                  ) : null}
                </button>
              ) : (
                <Link
                  href={plan.ctaHref}
                  className={cn(
                    "group mt-6 inline-flex h-11 w-full items-center justify-center gap-2 rounded-full text-sm font-semibold transition",
                    plan.featured
                      ? "bg-zinc-950 text-white hover:bg-zinc-800 dark:bg-white dark:text-zinc-950 dark:hover:bg-zinc-200"
                      : "border border-border bg-background text-foreground hover:bg-accent",
                  )}
                >
                  <span>{plan.ctaLabel}</span>
                  <ArrowRight className="h-4 w-4 transition-transform group-hover:translate-x-0.5" />
                </Link>
              )}

              <ul className="mt-7 space-y-3 text-sm">
                {plan.features.map((feat) => (
                  <li key={feat.label} className="flex items-start gap-2.5">
                    <Check className="mt-0.5 h-4 w-4 shrink-0 text-emerald-500" />
                    <span className="leading-snug text-foreground/90">
                      {feat.label}
                      {feat.soon ? (
                        <span className="ml-2 inline-flex items-center rounded-full border border-border bg-muted/70 px-1.5 py-0.5 font-mono text-[9px] font-medium uppercase tracking-wider text-muted-foreground">
                          Soon
                        </span>
                      ) : null}
                    </span>
                  </li>
                ))}
              </ul>
            </div>
          )
        })}
      </div>

      <p className="text-center text-xs text-muted-foreground">
        Secure INR payments via UPI, cards, and netbanking. Plans activate
        automatically once confirmed.
      </p>
    </div>
  )
}
