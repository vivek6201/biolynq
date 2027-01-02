"use client"

import * as React from "react"
import useSWR from "swr"
import type { CouponRecord } from "@workspace/api-client"
import { Badge } from "@workspace/ui/components/badge"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@workspace/ui/components/dialog"
import { Skeleton } from "@workspace/ui/components/skeleton"

import { api } from "@/lib/api"

function formatDate(iso: string): string {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  return d.toLocaleString(undefined, {
    month: "short",
    day: "numeric",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  })
}

export function CouponRedemptionsDialog({
  coupon,
  onOpenChange,
}: {
  coupon: CouponRecord | null
  onOpenChange: (open: boolean) => void
}) {
  const { data: items = [], isLoading } = useSWR(
    coupon ? ["admin-coupon-redemptions", coupon.id] : null,
    () => (coupon ? api.billing.adminListCouponRedemptions(coupon.id) : []),
  )

  return (
    <Dialog open={Boolean(coupon)} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[85vh] overflow-y-auto sm:max-w-lg">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <span>Redemption History</span>
            {coupon ? (
              <Badge variant="outline" className="font-mono text-[10px]">
                {coupon.code}
              </Badge>
            ) : null}
          </DialogTitle>
          <DialogDescription>
            {coupon
              ? `Total uses: ${coupon.used_count}${coupon.max_redemptions ? ` / ${coupon.max_redemptions}` : " (unlimited)"}`
              : ""}
          </DialogDescription>
        </DialogHeader>

        {isLoading ? (
          <div className="space-y-2.5">
            {[0, 1, 2].map((i) => (
              <Skeleton key={i} className="h-12 w-full rounded-xl" />
            ))}
          </div>
        ) : items.length === 0 ? (
          <p className="py-8 text-center text-xs text-muted-foreground">
            No redemptions recorded yet.
          </p>
        ) : (
          <div className="divide-y divide-border/60 rounded-xl border border-border/70 bg-muted/15">
            {items.map((row) => (
              <div
                key={row.id}
                className="flex items-center justify-between gap-3 px-4 py-3 text-xs"
              >
                <div className="min-w-0 space-y-0.5">
                  <p className="truncate font-medium text-foreground">
                    {row.user_email || row.user_id}
                  </p>
                  <p className="font-mono text-[11px] text-muted-foreground">
                    {formatDate(row.redeemed_at)}
                    {row.payment_id ? ` · Order ${row.payment_id.slice(0, 8)}` : ""}
                  </p>
                </div>
                <span className="shrink-0 font-mono text-[11px] font-medium text-muted-foreground">
                  {row.discount_paise > 0
                    ? `−₹${Math.round(row.discount_paise / 100)}`
                    : "Voucher"}
                </span>
              </div>
            ))}
          </div>
        )}
      </DialogContent>
    </Dialog>
  )
}
