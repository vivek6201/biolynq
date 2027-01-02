"use client"

import * as React from "react"
import useSWR, { useSWRConfig } from "swr"
import type { PlanRecord, RedeemVoucherResult } from "@workspace/api-client"
import { Badge } from "@workspace/ui/components/badge"
import { Button } from "@workspace/ui/components/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@workspace/ui/components/dialog"
import { Input } from "@workspace/ui/components/input"
import { CalendarClock, Check, Sparkles, TicketPercent } from "lucide-react"
import { toast } from "sonner"

import { useAuthStore } from "@/features/auth/store/auth-store"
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

function formatLimit(key: string, limit?: number): string | null {
  if (limit === undefined || limit === null) return null
  if (limit === -1) return "Unlimited"
  if (key === "max_analytics_days") return `${limit} day${limit === 1 ? "" : "s"}`
  if (key === "max_short_links") return `${limit} link${limit === 1 ? "" : "s"}`
  if (key === "max_bio_forms") return `${limit} form${limit === 1 ? "" : "s"}`
  return String(limit)
}

function resolveFeatureName(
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

export function RedeemVoucherCard() {
  const user = useAuthStore((s) => s.user)
  const hydrate = useAuthStore((s) => s.hydrate)
  const { mutate } = useSWRConfig()
  const { data: publicPlans } = useSWR("public-plans", () =>
    api.plans.listPublic(),
  )

  const [code, setCode] = React.useState("")
  const [redeeming, setRedeeming] = React.useState(false)
  const [unlocked, setUnlocked] = React.useState<RedeemVoucherResult | null>(
    null,
  )

  const unlockedPerks = React.useMemo(() => {
    if (!unlocked) return []
    const entries = Object.entries(user?.entitlements?.features ?? {})
    return entries
      .filter(([, val]) => val.enabled)
      .map(([key, val]) => ({
        key,
        label: resolveFeatureName(key, publicPlans),
        limitLabel: formatLimit(key, val.limit),
      }))
      .sort((a, b) => a.label.localeCompare(b.label))
  }, [unlocked, user?.entitlements?.features, publicPlans])

  const formattedExpiry = React.useMemo(() => {
    if (!unlocked?.plan_expires_at) return null
    const d = new Date(unlocked.plan_expires_at)
    if (Number.isNaN(d.getTime())) return null
    return d.toLocaleDateString(undefined, {
      month: "short",
      day: "numeric",
      year: "numeric",
    })
  }, [unlocked?.plan_expires_at])

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    const trimmed = code.trim().toUpperCase()
    if (!trimmed) return
    setRedeeming(true)
    try {
      const res = await api.billing.redeemVoucher(trimmed)
      await Promise.all([hydrate(true), mutate("billing-vouchers")])
      setCode("")
      setUnlocked(res)
    } catch (err) {
      toast.error(
        err instanceof Error ? err.message : "Could not redeem voucher code",
      )
    } finally {
      setRedeeming(false)
    }
  }

  return (
    <>
      <form
        onSubmit={handleSubmit}
        className="flex flex-col gap-3 rounded-2xl border border-border/70 bg-card/70 p-5 sm:flex-row sm:items-center sm:justify-between"
      >
        <div className="flex items-start gap-3">
          <span className="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-violet-500/15 text-violet-600 dark:text-violet-300">
            <TicketPercent className="h-4 w-4" />
          </span>
          <div>
            <p className="text-sm font-medium text-foreground">
              Have a plan voucher?
            </p>
            <p className="text-xs text-muted-foreground">
              Redeem a gift or promo voucher to activate free plan time
              instantly.
            </p>
          </div>
        </div>

        <div className="flex w-full items-center gap-2 sm:w-auto">
          <Input
            value={code}
            onChange={(e) => setCode(e.target.value.toUpperCase())}
            placeholder="PRO3M"
            className="h-9 w-full font-mono uppercase sm:w-44"
          />
          <Button type="submit" size="sm" disabled={redeeming || !code.trim()}>
            {redeeming ? "Applying..." : "Redeem"}
          </Button>
        </div>
      </form>

      <Dialog
        open={Boolean(unlocked)}
        onOpenChange={(open) => {
          if (!open) setUnlocked(null)
        }}
      >
        <DialogContent className="max-h-[88vh] overflow-y-auto sm:max-w-md">
          <DialogHeader>
            <div className="mb-2 flex items-center gap-2">
              <span className="flex h-10 w-10 items-center justify-center rounded-2xl bg-emerald-500/15 text-emerald-600 dark:text-emerald-400">
                <Sparkles className="h-5 w-5" />
              </span>
              {unlocked ? (
                <Badge variant="success" className="font-mono text-[10px]">
                  {unlocked.code} applied
                </Badge>
              ) : null}
            </div>
            <DialogTitle className="text-xl">
              {unlocked?.plan.toUpperCase()} plan unlocked!
            </DialogTitle>
            <DialogDescription className="flex flex-wrap items-center gap-1.5 text-xs">
              <CalendarClock className="h-3.5 w-3.5 shrink-0" />
              <span>
                {formattedExpiry
                  ? `Active until ${formattedExpiry} · reverts to Free afterward.`
                  : "Your upgraded perks are now active."}
              </span>
            </DialogDescription>
          </DialogHeader>

          <div className="space-y-2">
            <p className="text-[11px] font-medium uppercase tracking-wider text-muted-foreground">
              Perks now active
            </p>
            <div className="divide-y divide-border/60 rounded-xl border border-border/70 bg-muted/20">
              {unlockedPerks.length === 0 ? (
                <p className="px-4 py-3 text-xs text-muted-foreground">
                  All features for your upgraded plan are now unlocked.
                </p>
              ) : (
                unlockedPerks.map((feat) => (
                  <div
                    key={feat.key}
                    className="flex items-center justify-between gap-3 px-3.5 py-2.5 text-xs"
                  >
                    <span className="flex items-center gap-2 text-foreground">
                      <Check className="h-3.5 w-3.5 shrink-0 text-emerald-500" />
                      <span>{feat.label}</span>
                    </span>
                    {feat.limitLabel ? (
                      <span className="shrink-0 font-mono text-[11px] font-medium text-muted-foreground">
                        {feat.limitLabel}
                      </span>
                    ) : null}
                  </div>
                ))
              )}
            </div>
          </div>

          <DialogFooter>
            <Button
              type="button"
              className="w-full rounded-full sm:w-auto"
              onClick={() => setUnlocked(null)}
            >
              Continue
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </>
  )
}
