import type { Metadata } from "next"

import { PaymentsClient } from "@/features/payments/components/payments-client"

export const metadata: Metadata = {
  title: "Payments · BioLynq Admin",
}

export default function AdminPaymentsPage() {
  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold tracking-tight">Payments</h1>
        <p className="mt-1 text-sm text-muted-foreground">
          Verify Razorpay orders, reconcile stuck pending checkouts, issue
          refunds, and inspect invoices.
        </p>
      </div>
      <PaymentsClient />
    </div>
  )
}
