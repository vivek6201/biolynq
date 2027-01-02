import type { Metadata } from "next"

import { CouponsClient } from "@/features/coupons/components/coupons-client"

export const metadata: Metadata = {
  title: "Coupons & Vouchers · BioLynq Admin",
}

export default function AdminCouponsPage() {
  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold tracking-tight">
          Coupons &amp; Vouchers
        </h1>
        <p className="mt-1 text-sm text-muted-foreground">
          Create limited-time promo codes, free plan vouchers, usage caps, and
          instant pause controls.
        </p>
      </div>
      <CouponsClient />
    </div>
  )
}
