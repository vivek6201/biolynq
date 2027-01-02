"use client"

import * as React from "react"
import Link from "next/link"
import { useRouter } from "next/navigation"
import type {
  BillingDurationMonths,
  CouponValidationResult,
  PlanRecord,
} from "@workspace/api-client"
import { Badge } from "@workspace/ui/components/badge"
import { Button } from "@workspace/ui/components/button"
import { Input } from "@workspace/ui/components/input"
import {
  Check,
  Loader2,
  Lock,
  ShieldCheck,
  TicketPercent,
  X,
} from "lucide-react"
import { toast } from "sonner"

import { useAuthStore } from "@/features/auth/store/auth-store"
import {
  launchProviderCheckout,
  pollOrderUntilSettled,
} from "@/features/billing/lib/checkout"
import { api } from "@/lib/api"
import { cn } from "@workspace/ui/lib/utils"

function parseDuration(raw?: string): BillingDurationMonths {
  if (raw === "1") return 1
  if (raw === "6") return 6
  return 12
}

function formatINRFromPaise(paise: number): string {
  const rupees = paise / 100
  return `₹${Number.isInteger(rupees) ? rupees.toLocaleString("en-IN") : rupees.toLocaleString("en-IN", { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`
}

function calculateSubtotalPaise(
  plan: PlanRecord,
  duration: BillingDurationMonths,
): number {
  if (duration === 12) {
    const monthly =
      plan.price_annual_inr > 0 ? plan.price_annual_inr : plan.price_monthly_inr
    return monthly * 12 * 100
  }
  return plan.price_monthly_inr * duration * 100
}

export function CheckoutClient({
  initialPlans,
  initialPlanSlug,
  initialDuration,
}: {
  initialPlans: PlanRecord[] | null
  initialPlanSlug?: string
  initialDuration?: string
}) {
  const router = useRouter()
  const currentUser = useAuthStore((s) => s.user)
  const hydrate = useAuthStore((s) => s.hydrate)

  React.useEffect(() => {
    if (!currentUser) {
      void hydrate()
    }
  }, [currentUser, hydrate])

  const purchasablePlans = React.useMemo(
    () =>
      (initialPlans ?? []).filter(
        (p) => p.is_public && p.is_active && !p.is_default && p.price_monthly_inr > 0,
      ),
    [initialPlans],
  )

  const [selectedSlug, setSelectedSlug] = React.useState(() => {
    const normalized = initialPlanSlug?.toLowerCase().trim()
    if (normalized && purchasablePlans.some((p) => p.slug === normalized)) {
      return normalized
    }
    return purchasablePlans[0]?.slug ?? ""
  })
  const [duration, setDuration] = React.useState<BillingDurationMonths>(() =>
    parseDuration(initialDuration),
  )

  const [couponInput, setCouponInput] = React.useState("")
  const [validatingCoupon, setValidatingCoupon] = React.useState(false)
  const [couponError, setCouponError] = React.useState<string | null>(null)
  const [appliedCoupon, setAppliedCoupon] =
    React.useState<CouponValidationResult | null>(null)

  const [paying, setPaying] = React.useState(false)

  const selectedPlan =
    purchasablePlans.find((p) => p.slug === selectedSlug) ?? null

  // Clear applied coupon if user switches plan or duration so pricing stays exact.
  React.useEffect(() => {
    setAppliedCoupon(null)
    setCouponError(null)
  }, [selectedSlug, duration])

  function redirectToBilling(unlocked?: { plan: string; code?: string }) {
    if (!unlocked) {
      router.replace("/dashboard/billing")
      return
    }
    const qs = new URLSearchParams({
      unlocked: "1",
      plan: unlocked.plan,
    })
    if (unlocked.code) qs.set("code", unlocked.code)
    router.replace(`/dashboard/billing?${qs.toString()}`)
  }

  async function handleApplyCoupon(e: React.FormEvent) {
    e.preventDefault()
    if (!selectedPlan) return
    const code = couponInput.trim().toUpperCase()
    if (!code) return

    setValidatingCoupon(true)
    setCouponError(null)
    try {
      const res = await api.billing.validateCoupon({
        code,
        plan_slug: selectedPlan.slug,
        duration_months: duration,
      })
      setAppliedCoupon(res)
      toast.success(`Coupon ${res.code} applied — ${res.label}`)
    } catch (err) {
      setAppliedCoupon(null)
      setCouponError(
        err instanceof Error ? err.message : "Invalid or ineligible promo code",
      )
    } finally {
      setValidatingCoupon(false)
    }
  }

  async function handlePay() {
    if (!selectedPlan) return
    setPaying(true)
    try {
      const checkout = await api.billing.createCheckout({
        plan_slug: selectedPlan.slug,
        duration_months: duration,
        coupon_code: appliedCoupon?.code,
      })

      if (checkout.status === "paid") {
        await hydrate(true)
        toast.success("Promo code applied! Your plan is now active.")
        redirectToBilling({
          plan: selectedPlan.slug,
          code: appliedCoupon?.code,
        })
        return
      }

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
          `Mock order created (${checkout.provider_order_id}). Open Billing to verify.`,
        )
        redirectToBilling()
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
        })
        redirectToBilling({
          plan: selectedPlan.slug,
          code: appliedCoupon?.code,
        })
      } else if (settled?.status === "failed") {
        toast.error(settled.failure_reason || "Payment failed.", {
          id: "billing-activate",
        })
      } else {
        toast.info(
          "Payment is confirming. Your plan will activate automatically — check status in Billing.",
          {
            id: "billing-activate",
          },
        )
        redirectToBilling()
      }
    } catch (err) {
      toast.error(
        err instanceof Error ? err.message : "Could not start checkout",
      )
    } finally {
      setPaying(false)
    }
  }

  if (!selectedPlan) {
    return (
      <div className="rounded-2xl border border-border/70 bg-card/70 p-10 text-center">
        <h1 className="text-xl font-semibold">No purchasable plans found</h1>
        <p className="mt-2 text-sm text-muted-foreground">
          Please head back to pricing and try again.
        </p>
        <Link
          href="/pricing"
          className="mt-5 inline-flex h-10 items-center rounded-full bg-foreground px-5 text-xs font-semibold text-background"
        >
          View pricing
        </Link>
      </div>
    )
  }

  const subtotalPaise = calculateSubtotalPaise(selectedPlan, duration)
  const discountPaise = appliedCoupon?.discount_paise ?? 0
  const totalPaise = appliedCoupon?.final_paise ?? subtotalPaise

  const annualSavingsPaise =
    duration === 12 &&
    selectedPlan.price_annual_inr > 0 &&
    selectedPlan.price_annual_inr < selectedPlan.price_monthly_inr
      ? (selectedPlan.price_monthly_inr - selectedPlan.price_annual_inr) *
        12 *
        100
      : 0

  const perks = (selectedPlan.features ?? [])
    .filter((f) => f.enabled && (f.feature?.is_available ?? true))
    .slice(0, 6)

  return (
    <div className="grid gap-8 lg:grid-cols-12">
      {/* Left: Plan & Duration Picker */}
      <div className="space-y-6 lg:col-span-7">
        <div>
          <h1 className="text-2xl font-bold tracking-tight sm:text-3xl">
            Complete your upgrade
          </h1>
          <p className="mt-1.5 text-sm text-muted-foreground">
            Choose your plan duration, apply a discount coupon if you have one,
            and pay securely in INR.
          </p>
        </div>

        {/* Plan Selector */}
        <div className="space-y-2.5">
          <p className="text-xs font-medium uppercase tracking-wider text-muted-foreground">
            Plan
          </p>
          <div className="grid gap-3 sm:grid-cols-2">
            {purchasablePlans.map((p) => {
              const active = p.slug === selectedSlug
              return (
                <button
                  key={p.id}
                  type="button"
                  onClick={() => setSelectedSlug(p.slug)}
                  className={cn(
                    "flex flex-col items-start rounded-2xl border p-4 text-left transition",
                    active
                      ? "border-foreground bg-card shadow-sm"
                      : "border-border/70 bg-card/50 hover:border-foreground/30",
                  )}
                >
                  <div className="flex w-full items-center justify-between gap-2">
                    <span className="font-semibold text-foreground">
                      {p.name}
                    </span>
                    {p.badge ? (
                      <Badge variant="default" className="text-[10px]">
                        {p.badge}
                      </Badge>
                    ) : null}
                  </div>
                  <p className="mt-1 text-xs text-muted-foreground">
                    ₹{p.price_monthly_inr}/mo · ₹
                    {p.price_annual_inr || p.price_monthly_inr}/mo annual
                  </p>
                </button>
              )
            })}
          </div>
        </div>

        {/* Duration Selector */}
        <div className="space-y-2.5">
          <p className="text-xs font-medium uppercase tracking-wider text-muted-foreground">
            Billing duration
          </p>
          <div className="grid grid-cols-3 gap-2.5">
            {([1, 6, 12] as const).map((m) => {
              const active = duration === m
              const label =
                m === 1 ? "1 month" : m === 6 ? "6 months" : "12 months"
              return (
                <button
                  key={m}
                  type="button"
                  onClick={() => setDuration(m)}
                  className={cn(
                    "flex flex-col items-center rounded-xl border px-3 py-3 text-xs font-medium transition",
                    active
                      ? "border-foreground bg-foreground text-background"
                      : "border-border/70 bg-card/60 text-foreground hover:border-foreground/30",
                  )}
                >
                  <span>{label}</span>
                  {m === 12 ? (
                    <span
                      className={cn(
                        "mt-0.5 text-[10px]",
                        active
                          ? "text-emerald-300 dark:text-emerald-700"
                          : "text-emerald-600 dark:text-emerald-400",
                      )}
                    >
                      Best value
                    </span>
                  ) : null}
                </button>
              )
            })}
          </div>
        </div>

        {/* Included Highlights */}
        {perks.length > 0 ? (
          <div className="rounded-2xl border border-border/70 bg-card/50 p-5">
            <p className="mb-3 text-xs font-semibold uppercase tracking-wider text-muted-foreground">
              Included with {selectedPlan.name}
            </p>
            <div className="grid gap-2.5 text-xs sm:grid-cols-2">
              {perks.map((f) => (
                <div key={f.feature_key} className="flex items-center gap-2">
                  <Check className="h-3.5 w-3.5 shrink-0 text-emerald-500" />
                  <span className="text-foreground/90">
                    {f.feature?.name ?? f.feature_key}
                  </span>
                </div>
              ))}
            </div>
          </div>
        ) : null}

        <p className="text-xs text-muted-foreground">
          Have a free plan <strong>voucher</strong> code? Redeem it anytime in{" "}
          <Link
            href="/dashboard/billing"
            className="font-medium text-foreground underline underline-offset-4"
          >
            Dashboard → Plan &amp; Billing
          </Link>
          .
        </p>
      </div>

      {/* Right: Coupon & Order Summary */}
      <div className="lg:col-span-5">
        <div className="sticky top-24 space-y-5 rounded-2xl border border-border/70 bg-card p-6 shadow-sm">
          <h2 className="text-base font-semibold">Order summary</h2>

          {/* Discount Coupon Input */}
          <div className="space-y-2">
            <label className="flex items-center gap-1.5 text-xs font-medium text-muted-foreground">
              <TicketPercent className="h-3.5 w-3.5" />
              <span>Discount coupon</span>
            </label>

            {appliedCoupon ? (
              <div className="flex items-center justify-between gap-2 rounded-xl border border-emerald-500/40 bg-emerald-500/10 px-3 py-2 text-xs">
                <div>
                  <span className="font-mono font-bold text-emerald-700 dark:text-emerald-300">
                    {appliedCoupon.code}
                  </span>
                  <span className="ml-2 text-emerald-700/90 dark:text-emerald-300/90">
                    {appliedCoupon.label}
                  </span>
                </div>
                <button
                  type="button"
                  onClick={() => {
                    setAppliedCoupon(null)
                    setCouponInput("")
                    setCouponError(null)
                  }}
                  aria-label="Remove coupon"
                  className="text-emerald-700 hover:opacity-75 dark:text-emerald-300"
                >
                  <X className="h-3.5 w-3.5" />
                </button>
              </div>
            ) : (
              <form onSubmit={handleApplyCoupon} className="flex gap-2">
                <Input
                  value={couponInput}
                  onChange={(e) => {
                    setCouponInput(e.target.value.toUpperCase())
                    if (couponError) setCouponError(null)
                  }}
                  placeholder="LAUNCH25"
                  className="h-9 font-mono uppercase"
                />
                <Button
                  type="submit"
                  variant="outline"
                  size="sm"
                  disabled={validatingCoupon || !couponInput.trim()}
                >
                  {validatingCoupon ? (
                    <Loader2 className="h-3.5 w-3.5 animate-spin" />
                  ) : (
                    "Apply"
                  )}
                </Button>
              </form>
            )}

            {couponError ? (
              <p className="text-[11px] text-destructive">{couponError}</p>
            ) : null}
          </div>

          <div className="space-y-2.5 border-t border-border/60 pt-4 text-sm">
            <div className="flex justify-between text-muted-foreground">
              <span>
                {selectedPlan.name} ({duration} month{duration === 1 ? "" : "s"})
              </span>
              <span className="tabular-nums">
                {formatINRFromPaise(subtotalPaise)}
              </span>
            </div>

            {annualSavingsPaise > 0 ? (
              <div className="flex justify-between text-xs text-emerald-600 dark:text-emerald-400">
                <span>Annual billing savings</span>
                <span className="tabular-nums">
                  −{formatINRFromPaise(annualSavingsPaise)}
                </span>
              </div>
            ) : null}

            {discountPaise > 0 ? (
              <div className="flex justify-between text-emerald-600 dark:text-emerald-400">
                <span>Coupon ({appliedCoupon?.code})</span>
                <span className="tabular-nums">
                  −{formatINRFromPaise(discountPaise)}
                </span>
              </div>
            ) : null}

            <div className="flex items-baseline justify-between border-t border-border/60 pt-3 text-base font-bold">
              <span>Total payable</span>
              <span className="tabular-nums">
                {formatINRFromPaise(totalPaise)}
              </span>
            </div>
          </div>

          {currentUser ? (
            <Button
              type="button"
              size="lg"
              disabled={paying}
              onClick={handlePay}
              className="h-11 w-full rounded-full text-sm font-semibold"
            >
              {paying ? <Loader2 className="h-4 w-4 animate-spin" /> : null}
              <span>
                {paying
                  ? "Opening checkout..."
                  : totalPaise === 0
                    ? `Activate ${selectedPlan.name} free`
                    : `Pay ${formatINRFromPaise(totalPaise)}`}
              </span>
            </Button>
          ) : (
            <Link
              href={`/login?next=${encodeURIComponent(`/checkout?plan=${selectedPlan.slug}&duration=${duration}`)}`}
              className="inline-flex h-11 w-full items-center justify-center rounded-full bg-foreground text-sm font-semibold text-background transition hover:opacity-90"
            >
              Sign in to pay
            </Link>
          )}

          <div className="space-y-1.5 text-[11px] leading-relaxed text-muted-foreground">
            <p className="flex items-center gap-1.5">
              <ShieldCheck className="h-3.5 w-3.5 shrink-0 text-emerald-500" />
              <span>One-time INR payment · no silent auto-renewal</span>
            </p>
            <p className="flex items-center gap-1.5">
              <Lock className="h-3.5 w-3.5 shrink-0" />
              <span>Secured by Razorpay · instant invoice after payment</span>
            </p>
          </div>
        </div>
      </div>
    </div>
  )
}
