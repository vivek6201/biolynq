import type { Metadata } from "next"
import Link from "next/link"
import { ArrowLeft } from "lucide-react"

import { BrandLogo } from "@/components/brand-logo"
import { ThemeToggle } from "@/components/theme-toggle"
import { PricingGrid } from "@/features/pricing/components/pricing-grid"
import { createServerApi } from "@/lib/api"

export const dynamic = "force-dynamic"

export const metadata: Metadata = {
  title: "Pricing",
  description:
    "Simple, transparent pricing for BioLynq. Start free and upgrade to Basic or Pro as your links grow.",
  alternates: { canonical: "/pricing" },
}

export default async function PricingPage() {
  let plans = null
  try {
    plans = await createServerApi().plans.listPublic()
  } catch {
    plans = null
  }
  return (
    <div className="min-h-screen bg-background text-foreground">
      <header className="sticky top-0 z-40 border-b border-border/50 bg-background/80 backdrop-blur-xl">
        <div className="mx-auto flex h-14 max-w-6xl items-center justify-between gap-4 px-4 sm:h-16 sm:px-6">
          <BrandLogo />
          <div className="flex items-center gap-3">
            <Link
              href="/"
              className="hidden items-center gap-1.5 text-xs font-medium text-muted-foreground transition hover:text-foreground sm:inline-flex"
            >
              <ArrowLeft className="h-3.5 w-3.5" />
              <span>Back home</span>
            </Link>
            <ThemeToggle />
            <Link
              href="/login"
              className="text-xs font-medium text-muted-foreground transition hover:text-foreground"
            >
              Sign in
            </Link>
          </div>
        </div>
      </header>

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

        <PricingGrid initialPlans={plans} />
      </main>

      <footer className="border-t border-border/50 py-8">
        <div className="mx-auto flex max-w-6xl flex-col items-center justify-between gap-4 px-4 text-xs text-muted-foreground sm:flex-row sm:px-6">
          <BrandLogo size={24} />
          <div className="flex flex-wrap items-center justify-center gap-5">
            <Link href="/privacy" className="transition hover:text-foreground">
              Privacy
            </Link>
            <Link href="/terms" className="transition hover:text-foreground">
              Terms
            </Link>
            <Link href="/abuse" className="transition hover:text-foreground">
              Abuse
            </Link>
          </div>
          <p>© {new Date().getFullYear()} BioLynq</p>
        </div>
      </footer>
    </div>
  )
}
