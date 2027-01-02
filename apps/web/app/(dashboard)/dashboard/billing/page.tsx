import * as React from "react"
import type { Metadata } from "next"
import { Skeleton } from "@workspace/ui/components/skeleton"

import { BillingClient } from "@/features/billing/components/billing-client"

export const metadata: Metadata = {
  title: "Plan & Billing · BioLynq",
}

export default function BillingPage() {
  return (
    <div className="space-y-6">
      <div className="space-y-1">
        <h1 className="text-2xl font-semibold tracking-tight">Plan &amp; Billing</h1>
        <p className="text-sm text-muted-foreground">
          Manage your subscription, active perks, and invoices.
        </p>
      </div>
      <React.Suspense
        fallback={
          <div className="space-y-8">
            <Skeleton className="h-44 w-full rounded-3xl" />
            <Skeleton className="h-64 w-full rounded-2xl" />
          </div>
        }
      >
        <BillingClient />
      </React.Suspense>
    </div>
  )
}
