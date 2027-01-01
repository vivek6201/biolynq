import type { Metadata } from "next"

import { BillingClient } from "@/features/billing/components/billing-client"

export const metadata: Metadata = {
  title: "Plan & Billing · BioLynq",
}

export default function BillingPage() {
  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold tracking-tight">Plan &amp; Billing</h1>
        <p className="mt-1 text-sm text-muted-foreground">
          Review your current plan, active perks, and available upgrades.
        </p>
      </div>
      <BillingClient />
    </div>
  )
}
