import * as React from "react"
import type { Metadata } from "next"
import { Skeleton } from "@workspace/ui/components/skeleton"

import { SiteFooter } from "@/components/site-footer"
import { SiteNavbar } from "@/components/site-navbar"
import { CheckoutClient } from "@/features/billing/components/checkout-client"
import { createServerApi } from "@/lib/api"

export const dynamic = "force-dynamic"

export const metadata: Metadata = {
  title: "Checkout",
  description: "Review your BioLynq plan, apply a discount coupon, and pay securely in INR.",
}

async function CheckoutContent({
  planSlug,
  duration,
}: {
  planSlug?: string
  duration?: string
}) {
  let plans = null
  try {
    plans = await createServerApi().plans.listPublic()
  } catch {
    plans = null
  }
  return (
    <CheckoutClient
      initialPlans={plans}
      initialPlanSlug={planSlug}
      initialDuration={duration}
    />
  )
}

export default async function CheckoutPage({
  searchParams,
}: {
  searchParams: Promise<{ plan?: string; duration?: string }>
}) {
  const params = await searchParams

  return (
    <div className="min-h-screen bg-background text-foreground">
      <SiteNavbar backHref="/pricing" backLabel="Back to pricing" showAuthActions />

      <main className="mx-auto max-w-5xl px-4 py-10 sm:px-6 sm:py-14">
        <React.Suspense
          fallback={
            <div className="grid gap-6 lg:grid-cols-12">
              <Skeleton className="h-80 rounded-2xl lg:col-span-7" />
              <Skeleton className="h-96 rounded-2xl lg:col-span-5" />
            </div>
          }
        >
          <CheckoutContent planSlug={params.plan} duration={params.duration} />
        </React.Suspense>
      </main>

      <SiteFooter
        maxWidthClass="max-w-5xl"
        links={[
          { label: "Pricing", href: "/pricing" },
          { label: "Privacy", href: "/privacy" },
          { label: "Terms", href: "/terms" },
          { label: "Abuse", href: "/abuse" },
        ]}
      />
    </div>
  )
}
