"use client"

import * as React from "react"
import useSWR, { useSWRConfig } from "swr"
import type { RedeemVoucherResult } from "@workspace/api-client"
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
import { AlertTriangle, TicketPercent } from "lucide-react"
import { toast } from "sonner"

import { useAuthStore } from "@/features/auth/store/auth-store"
import { PlanUnlockedDialog } from "@/features/billing/components/plan-unlocked-dialog"
import { api } from "@/lib/api"

export function RedeemVoucherCard() {
  const user = useAuthStore((s) => s.user)
  const hydrate = useAuthStore((s) => s.hydrate)
  const { mutate } = useSWRConfig()
  const { data: publicPlans } = useSWR("public-plans", () =>
    api.plans.listPublic(),
  )

  const [code, setCode] = React.useState("")
  const [confirmOpen, setConfirmOpen] = React.useState(false)
  const [agreeOverride, setAgreeOverride] = React.useState(false)
  const [redeeming, setRedeeming] = React.useState(false)
  const [unlocked, setUnlocked] = React.useState<RedeemVoucherResult | null>(
    null,
  )

  const currentPlan = (user?.plan ?? "free").toLowerCase()
  const isPaid = currentPlan !== "free"
  const isLifetime = isPaid && !user?.plan_expires_at
  const currentExpiryLabel = React.useMemo(() => {
    if (!isPaid || !user?.plan_expires_at) return null
    const d = new Date(user.plan_expires_at)
    if (Number.isNaN(d.getTime())) return null
    return d.toLocaleDateString(undefined, {
      month: "short",
      day: "numeric",
      year: "numeric",
    })
  }, [isPaid, user?.plan_expires_at])

  function handleOpenConfirm(e: React.FormEvent) {
    e.preventDefault()
    const trimmed = code.trim().toUpperCase()
    if (!trimmed) return
    setAgreeOverride(false)
    setConfirmOpen(true)
  }

  async function handleConfirmRedeem() {
    if (isLifetime && !agreeOverride) return
    const trimmed = code.trim().toUpperCase()
    if (!trimmed) return
    setRedeeming(true)
    try {
      const res = await api.billing.redeemVoucher(trimmed)
      await Promise.all([hydrate(true), mutate("billing-vouchers")])
      setConfirmOpen(false)
      setCode("")
      setUnlocked(res)
    } catch (err) {
      toast.error(
        err instanceof Error ? err.message : "Could not redeem voucher code",
      )
      setConfirmOpen(false)
    } finally {
      setRedeeming(false)
    }
  }

  return (
    <>
      <form
        onSubmit={handleOpenConfirm}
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
        open={confirmOpen}
        onOpenChange={(open) => {
          if (!redeeming) setConfirmOpen(open)
        }}
      >
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <div className="mb-1 flex items-center gap-2">
              <span className="flex h-10 w-10 items-center justify-center rounded-2xl bg-amber-500/15 text-amber-600 dark:text-amber-400">
                <AlertTriangle className="h-5 w-5" />
              </span>
              <Badge variant="outline" className="font-mono text-[10px]">
                {code.trim().toUpperCase()}
              </Badge>
            </div>
            <DialogTitle className="text-lg">
              Before you activate this voucher
            </DialogTitle>
            <DialogDescription className="text-xs">
              Please review the side effects that apply to your current plan (
              <span className="font-medium text-foreground">
                {currentPlan.toUpperCase()}
                {isLifetime
                  ? " · Lifetime"
                  : currentExpiryLabel
                    ? ` · active until ${currentExpiryLabel}`
                    : ""}
              </span>
              ).
            </DialogDescription>
          </DialogHeader>

          <div className="space-y-3 text-xs">
            {isLifetime ? (
              <div className="space-y-2.5 rounded-xl border border-amber-500/40 bg-amber-500/10 p-3 text-amber-900 dark:text-amber-200">
                <p className="font-semibold">Lifetime plan warning</p>
                <p className="leading-relaxed">
                  Your account currently has Lifetime access with no expiry.
                  Redeeming this voucher will override your Lifetime access with
                  a fixed expiration date. If you do not want to lose Lifetime
                  access, cancel and upgrade to a Lifetime plan instead.
                </p>
                <label className="flex cursor-pointer items-start gap-2 pt-0.5 text-[11px] font-medium">
                  <input
                    type="checkbox"
                    checked={agreeOverride}
                    onChange={(e) => setAgreeOverride(e.target.checked)}
                    className="mt-0.5 h-3.5 w-3.5 shrink-0 accent-amber-600"
                  />
                  <span>
                    I understand and agree to override my Lifetime plan access
                    with this voucher&apos;s duration.
                  </span>
                </label>
              </div>
            ) : null}

            <ul className="space-y-2 rounded-xl border border-border/70 bg-muted/20 p-3.5 text-muted-foreground">
              <li className="flex gap-2">
                <span className="mt-0.5 text-foreground">•</span>
                <span>
                  <strong className="font-medium text-foreground">
                    Same active plan:
                  </strong>{" "}
                  voucher duration stacks onto your existing expiry date.
                </span>
              </li>
              <li className="flex gap-2">
                <span className="mt-0.5 text-foreground">•</span>
                <span>
                  <strong className="font-medium text-foreground">
                    Upgrading to a higher tier:
                  </strong>{" "}
                  switches immediately from today. Remaining time on a lower
                  paid plan is not carried over or prorated.
                </span>
              </li>
              <li className="flex gap-2">
                <span className="mt-0.5 text-foreground">•</span>
                <span>
                  <strong className="font-medium text-foreground">
                    Lower-tier vouchers:
                  </strong>{" "}
                  automatically blocked so your current plan is never downgraded
                  and the voucher is not used.
                </span>
              </li>
              <li className="flex gap-2">
                <span className="mt-0.5 text-foreground">•</span>
                <span>
                  <strong className="font-medium text-foreground">
                    Immediate &amp; final:
                  </strong>{" "}
                  takes effect right away, cannot be undone or refunded, and
                  reverts to Free when the granted duration ends. A ₹0 receipt
                  is saved to your voucher history.
                </span>
              </li>
            </ul>
          </div>

          <DialogFooter>
            <Button
              type="button"
              variant="outline"
              disabled={redeeming}
              onClick={() => setConfirmOpen(false)}
              className="w-full rounded-full sm:w-auto"
            >
              Cancel
            </Button>
            <Button
              type="button"
              disabled={redeeming || (isLifetime && !agreeOverride)}
              onClick={handleConfirmRedeem}
              className="w-full rounded-full sm:w-auto"
            >
              {redeeming ? "Activating..." : "I understand, activate voucher"}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <PlanUnlockedDialog
        unlocked={unlocked}
        publicPlans={publicPlans}
        onClose={() => setUnlocked(null)}
      />
    </>
  )
}
