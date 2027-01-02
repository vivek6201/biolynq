"use client"

import * as React from "react"
import type {
  CouponKind,
  CouponRecord,
  DiscountType,
} from "@workspace/api-client"
import { Button } from "@workspace/ui/components/button"
import { DatePicker } from "@workspace/ui/components/date-picker"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@workspace/ui/components/dialog"
import { Input } from "@workspace/ui/components/input"
import { Label } from "@workspace/ui/components/label"
import { Switch } from "@workspace/ui/components/switch"
import { toast } from "sonner"

import { api } from "@/lib/api"

function toLocalDateTimeInput(iso?: string): string {
  if (!iso) return ""
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return ""
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, "0")
  const day = String(d.getDate()).padStart(2, "0")
  const hh = String(d.getHours()).padStart(2, "0")
  const mm = String(d.getMinutes()).padStart(2, "0")
  return `${y}-${m}-${day}T${hh}:${mm}`
}

export function CouponFormDialog({
  open,
  onOpenChange,
  coupon,
  onSaved,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  coupon?: CouponRecord | null
  onSaved: () => void
}) {
  const isEditing = Boolean(coupon)
  const [kind, setKind] = React.useState<CouponKind>("discount")
  const [code, setCode] = React.useState("")
  const [description, setDescription] = React.useState("")
  const [discountType, setDiscountType] =
    React.useState<DiscountType>("percent")
  const [discountValue, setDiscountValue] = React.useState("20")
  const [maxDiscountINR, setMaxDiscountINR] = React.useState("")
  const [minOrderINR, setMinOrderINR] = React.useState("0")
  const [grantPlanSlug, setGrantPlanSlug] = React.useState("pro")
  const [grantDurationMonths, setGrantDurationMonths] = React.useState("3")
  const [plansCSV, setPlansCSV] = React.useState("")
  const [durations, setDurations] = React.useState<number[]>([])
  const [maxRedemptions, setMaxRedemptions] = React.useState("")
  const [perUserLimit, setPerUserLimit] = React.useState("1")
  const [firstPurchaseOnly, setFirstPurchaseOnly] = React.useState(false)
  const [expiresAt, setExpiresAt] = React.useState("")
  const [saving, setSaving] = React.useState(false)

  function toggleDuration(d: number) {
    setDurations((prev) =>
      prev.includes(d) ? prev.filter((x) => x !== d) : [...prev, d],
    )
  }

  function reset() {
    setCode("")
    setDescription("")
    setDiscountValue("20")
    setMaxDiscountINR("")
    setMinOrderINR("0")
    setPlansCSV("")
    setDurations([])
    setMaxRedemptions("")
    setPerUserLimit("1")
    setFirstPurchaseOnly(false)
    setExpiresAt("")
  }

  React.useEffect(() => {
    if (!open) return
    if (coupon) {
      setKind(coupon.kind)
      setCode(coupon.code)
      setDescription(coupon.description ?? "")
      setDiscountType(coupon.discount_type ?? "percent")
      setDiscountValue(String(coupon.discount_value || 0))
      setMaxDiscountINR(
        coupon.max_discount_inr ? String(coupon.max_discount_inr) : "",
      )
      setMinOrderINR(String(coupon.min_order_inr ?? 0))
      setGrantPlanSlug(coupon.grant_plan_slug ?? "pro")
      setGrantDurationMonths(String(coupon.grant_duration_months ?? 3))
      setPlansCSV((coupon.applicable_plans ?? []).join(", "))
      setDurations(coupon.applicable_durations ?? [])
      setMaxRedemptions(
        coupon.max_redemptions ? String(coupon.max_redemptions) : "",
      )
      setPerUserLimit(String(coupon.per_user_limit || 1))
      setFirstPurchaseOnly(Boolean(coupon.first_purchase_only))
      setExpiresAt(toLocalDateTimeInput(coupon.expires_at))
    } else {
      reset()
    }
  }, [open, coupon])

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    setSaving(true)
    try {
      const applicablePlans = plansCSV
        .split(",")
        .map((s) => s.trim().toLowerCase())
        .filter(Boolean)

      if (coupon) {
        await api.billing.adminUpdateCoupon(coupon.id, {
          description: description.trim(),
          discount_type: kind === "discount" ? discountType : undefined,
          discount_value: kind === "discount" ? Number(discountValue) : undefined,
          max_discount_inr:
            kind === "discount" && maxDiscountINR.trim()
              ? Number(maxDiscountINR)
              : undefined,
          min_order_inr: kind === "discount" ? Number(minOrderINR) || 0 : undefined,
          applicable_plans: kind === "discount" ? applicablePlans : undefined,
          applicable_durations: kind === "discount" ? durations : undefined,
          max_redemptions: maxRedemptions.trim()
            ? Number(maxRedemptions)
            : undefined,
          per_user_limit: Number(perUserLimit) || 1,
          first_purchase_only: firstPurchaseOnly,
          expires_at: expiresAt ? new Date(expiresAt).toISOString() : undefined,
        })
        toast.success(
          `${kind === "voucher" ? "Voucher" : "Coupon"} ${coupon.code} updated`,
        )
      } else {
        await api.billing.adminCreateCoupon({
          code: code.trim().toUpperCase(),
          description: description.trim(),
          kind,
          discount_type: kind === "discount" ? discountType : undefined,
          discount_value: kind === "discount" ? Number(discountValue) : 0,
          max_discount_inr:
            kind === "discount" && maxDiscountINR.trim()
              ? Number(maxDiscountINR)
              : undefined,
          min_order_inr: Number(minOrderINR) || 0,
          grant_plan_slug:
            kind === "voucher" ? grantPlanSlug.trim().toLowerCase() : undefined,
          grant_duration_months:
            kind === "voucher" ? Number(grantDurationMonths) : undefined,
          applicable_plans: kind === "discount" ? applicablePlans : undefined,
          applicable_durations: kind === "discount" ? durations : undefined,
          max_redemptions: maxRedemptions.trim()
            ? Number(maxRedemptions)
            : undefined,
          per_user_limit: Number(perUserLimit) || 1,
          first_purchase_only: firstPurchaseOnly,
          expires_at: expiresAt ? new Date(expiresAt).toISOString() : undefined,
          is_active: true,
        })
        toast.success(
          `${kind === "voucher" ? "Voucher" : "Coupon"} ${code.trim().toUpperCase()} created`,
        )
      }

      reset()
      onOpenChange(false)
      onSaved()
    } catch (err) {
      toast.error(
        err instanceof Error
          ? err.message
          : `Failed to ${isEditing ? "update" : "create"} code`,
      )
    } finally {
      setSaving(false)
    }
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[90vh] overflow-y-auto sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>
            {isEditing
              ? `Edit ${kind === "voucher" ? "Voucher" : "Coupon"}`
              : "Create Coupon or Voucher"}
          </DialogTitle>
          <DialogDescription>
            {isEditing
              ? "Update limits, expiry, description, or eligibility rules."
              : "Discount coupons lower checkout price. Vouchers grant free plan time directly without calling Razorpay."}
          </DialogDescription>
        </DialogHeader>

        <form onSubmit={handleSubmit} className="space-y-4">
          {!isEditing ? (
            <div className="grid grid-cols-2 gap-2 rounded-xl border border-border/70 bg-muted/30 p-1">
              {(["discount", "voucher"] as const).map((k) => (
                <button
                  key={k}
                  type="button"
                  onClick={() => setKind(k)}
                  className={`rounded-lg py-1.5 text-xs font-medium capitalize transition ${
                    kind === k
                      ? "bg-background text-foreground shadow-xs"
                      : "text-muted-foreground hover:text-foreground"
                  }`}
                >
                  {k === "discount" ? "Discount Coupon" : "Plan Voucher"}
                </button>
              ))}
            </div>
          ) : null}

          <div className="grid gap-3 sm:grid-cols-2">
            <div className="space-y-1.5">
              <Label htmlFor="coupon-code">Code</Label>
              <Input
                id="coupon-code"
                required
                disabled={isEditing}
                placeholder={kind === "discount" ? "LAUNCH25" : "PRO3M"}
                value={code}
                onChange={(e) => setCode(e.target.value.toUpperCase())}
                className="font-mono uppercase"
              />
            </div>
            <div className="space-y-1.5">
              <Label>Expires at (optional)</Label>
              <DatePicker
                value={expiresAt}
                onChange={setExpiresAt}
                showTime
                placeholder="No expiry"
              />
            </div>
          </div>

          <div className="space-y-1.5">
            <Label htmlFor="coupon-desc">Internal note</Label>
            <Input
              id="coupon-desc"
              placeholder="e.g. Launch week promo for first 500 creators"
              value={description}
              onChange={(e) => setDescription(e.target.value)}
            />
          </div>

          {kind === "discount" ? (
            <>
              <div className="grid gap-3 sm:grid-cols-3">
                <div className="space-y-1.5">
                  <Label>Type</Label>
                  <select
                    value={discountType}
                    onChange={(e) =>
                      setDiscountType(e.target.value as DiscountType)
                    }
                    className="h-9 w-full rounded-md border border-input bg-background px-2.5 text-xs"
                  >
                    <option value="percent">Percent (%)</option>
                    <option value="fixed_inr">Fixed (₹)</option>
                  </select>
                </div>
                <div className="space-y-1.5">
                  <Label htmlFor="disc-val">Value</Label>
                  <Input
                    id="disc-val"
                    type="number"
                    min={1}
                    max={discountType === "percent" ? 100 : undefined}
                    required
                    value={discountValue}
                    onChange={(e) => setDiscountValue(e.target.value)}
                  />
                </div>
                <div className="space-y-1.5">
                  <Label htmlFor="max-disc">Max cap (₹)</Label>
                  <Input
                    id="max-disc"
                    type="number"
                    min={1}
                    placeholder="No cap"
                    value={maxDiscountINR}
                    onChange={(e) => setMaxDiscountINR(e.target.value)}
                    disabled={discountType !== "percent"}
                  />
                </div>
              </div>

              <div className="grid gap-3 sm:grid-cols-2">
                <div className="space-y-1.5">
                  <Label htmlFor="plans-csv">Plans (blank = all paid)</Label>
                  <Input
                    id="plans-csv"
                    placeholder="basic, pro"
                    value={plansCSV}
                    onChange={(e) => setPlansCSV(e.target.value)}
                  />
                </div>
                <div className="space-y-1.5">
                  <Label>Durations (blank = all)</Label>
                  <div className="flex gap-1.5 pt-1">
                    {[1, 6, 12].map((d) => (
                      <button
                        key={d}
                        type="button"
                        onClick={() => toggleDuration(d)}
                        className={`rounded-md border px-2.5 py-1 text-xs font-medium transition ${
                          durations.includes(d)
                            ? "border-foreground bg-foreground text-background"
                            : "border-border bg-background text-muted-foreground hover:text-foreground"
                        }`}
                      >
                        {d}m
                      </button>
                    ))}
                  </div>
                </div>
              </div>
            </>
          ) : (
            <div className="grid gap-3 sm:grid-cols-2">
              <div className="space-y-1.5">
                <Label htmlFor="grant-plan">Grant Plan Slug</Label>
                <Input
                  id="grant-plan"
                  required
                  disabled={isEditing}
                  placeholder="pro"
                  value={grantPlanSlug}
                  onChange={(e) => setGrantPlanSlug(e.target.value)}
                />
              </div>
              <div className="space-y-1.5">
                <Label htmlFor="grant-months">Duration (months)</Label>
                <Input
                  id="grant-months"
                  type="number"
                  min={1}
                  max={36}
                  required
                  disabled={isEditing}
                  value={grantDurationMonths}
                  onChange={(e) => setGrantDurationMonths(e.target.value)}
                />
              </div>
            </div>
          )}

          <div className="grid gap-3 sm:grid-cols-3">
            <div className="space-y-1.5">
              <Label htmlFor="max-red">First X uses</Label>
              <Input
                id="max-red"
                type="number"
                min={1}
                placeholder="Unlimited"
                value={maxRedemptions}
                onChange={(e) => setMaxRedemptions(e.target.value)}
              />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="per-user">Per user limit</Label>
              <Input
                id="per-user"
                type="number"
                min={1}
                value={perUserLimit}
                onChange={(e) => setPerUserLimit(e.target.value)}
              />
            </div>
            {kind === "discount" ? (
              <div className="space-y-1.5">
                <Label htmlFor="min-order">Min order (₹)</Label>
                <Input
                  id="min-order"
                  type="number"
                  min={0}
                  value={minOrderINR}
                  onChange={(e) => setMinOrderINR(e.target.value)}
                />
              </div>
            ) : null}
          </div>

          <div className="flex items-center justify-between rounded-xl border border-border/70 bg-muted/20 px-3.5 py-2.5">
            <div>
              <p className="text-xs font-medium">First-time buyers only</p>
              <p className="text-[11px] text-muted-foreground">
                Block accounts with any prior paid order
              </p>
            </div>
            <Switch
              checked={firstPurchaseOnly}
              onCheckedChange={setFirstPurchaseOnly}
            />
          </div>

          <DialogFooter>
            <Button
              type="button"
              variant="outline"
              onClick={() => onOpenChange(false)}
            >
              Cancel
            </Button>
            <Button type="submit" disabled={saving}>
              {saving
                ? isEditing
                  ? "Saving..."
                  : "Creating..."
                : isEditing
                  ? "Save changes"
                  : "Create"}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
