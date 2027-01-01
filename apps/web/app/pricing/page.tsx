import * as React from "react"
import type { Metadata } from "next"
import { Skeleton } from "@workspace/ui/components/skeleton"

import { SiteFooter } from "@/components/site-footer"
import { SiteNavbar } from "@/components/site-navbar"
import { PricingGrid } from "@/features/pricing/components/pricing-grid"
import { createServerApi } from "@/lib/api"

export const dynamic = "force-dynamic"

export const metadata: Metadata = {
  title: "Pricing",
  description:
    "Simple, transparent pricing for BioLynq. Start free and upgrade to Basic or Pro as your links grow.",
  alternates: { canonical: "/pricing" },
}

async function PricingPlansContent() {
  let plans = null
  try {
    plans = await createServerApi().plans.listPublic()
  } catch {
    plans = null
  }
  return <PricingGrid initialPlans={plans} />
}

function PricingGridSkeleton() {
  return (
    <div className="space-y-10" aria-busy="true" aria-label="Loading plans">
      <div className="flex justify-center">
        <Skeleton className="h-9 w-64 rounded-full" />
      </div>
      <div className="grid gap-5 lg:grid-cols-3">
        {[0, 1, 2].map((i) => (
          <div
            key={i}
            className="flex flex-col rounded-3xl border border-border/70 bg-card/60 p-6 sm:p-7"
          >
            <Skeleton className="mb-4 h-5 w-24 rounded-full" />
            <Skeleton className="h-6 w-28" />
            <Skeleton className="mt-2 h-4 w-full" />
            <Skeleton className="mt-6 h-10 w-32" />
            <Skeleton className="mt-2 h-3 w-40" />
            <Skeleton className="mt-6 h-11 w-full rounded-full" />
            <div className="mt-7 space-y-3">
              {[0, 1, 2, 3, 4].map((j) => (
                <Skeleton key={j} className="h-4 w-5/6" />
              ))}
            </div>
          </div>
        ))}
      </div>
    </div>
  )
}

export default function PricingPage() {
  return (
    <div className="min-h-screen bg-background text-foreground">
      <SiteNavbar backHref="/" backLabel="Back home" showAuthActions />

      <main className="mx-auto max-w-6xl px-4 py-14 sm:px-6 sm:py-20">
        <div className="mx-auto mb-10 max-w-2xl text-center">
          <span className="inline-flex items-center rounded-full border border-border/80 bg-muted/50 px-2.5 py-0.5 font-mono text-[10px] font-medium uppercase tracking-wider text-muted-foreground">
            Simple Pricing
          </span>
          <h1 className="mt-4 text-3xl font-bold tracking-tight sm:text-5xl">
            Start free. Upgrade when you need more.
          </h1>
          <p className="mt-3 text-sm leading-relaxed text-muted-foreground sm:text-base">
            Fast link-in-bio pages, custom short links, and privacy-first
            analytics—priced for creators, not enterprises.
          </p>
        </div>

        <React.Suspense fallback={<PricingGridSkeleton />}>
          <PricingPlansContent />
        </React.Suspense>
      </main>

      <SiteFooter
        links={[
          { label: "Privacy", href: "/privacy" },
          { label: "Terms", href: "/terms" },
          { label: "Abuse", href: "/abuse" },
        ]}
      />
    </div>
  )
}
