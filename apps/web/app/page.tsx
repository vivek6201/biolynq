import type { Metadata } from "next"
import Link from "next/link"
import {
  ArrowRight,
  BarChart3,
  Globe,
  Palette,
  Pin,
  Scissors,
  Share2,
  ShieldCheck,
  Sparkles,
  Zap,
} from "lucide-react"

import { BrandLogo } from "@/components/brand-logo"
import { AuraBackground, SpotlightCard } from "@/components/motion/primitives"
import { ThemeToggle } from "@/components/theme-toggle"
import { ClaimHandleBar } from "@/features/landing/components/claim-handle-bar"
import { LandingNavActions } from "@/features/landing/components/landing-nav-actions"
import { LandingStats } from "@/features/landing/components/landing-stats"
import { ThemeCarousel } from "@/features/landing/components/theme-carousel"
import { ThemeShowcase } from "@/features/landing/components/theme-showcase"

const FEATURES = [
  {
    icon: Palette,
    title: "10 Designer Themes & SVG Art",
    desc: "Switch between Midnight Glass, Peach Aura, Lavender Bento, Editorial Noir, Matcha Studio, Sunset Glow, and more—complete with floating SVG illustrations.",
    span: "lg:col-span-2",
  },
  {
    icon: Pin,
    title: "Pinned Quick Badges",
    desc: "Pin your most important links so they sit as clean pill badges right beneath your @username.",
  },
  {
    icon: Scissors,
    title: "Inline Link Shortener",
    desc: "Convert any bio link into a sleek /s/ alias with live availability checks or automatic Base62 codes.",
  },
  {
    icon: BarChart3,
    title: "Creator-Grade Analytics",
    desc: "See daily trends, top links, referrers, devices, browsers, OS, countries, and UTM campaigns—with one-click bot filtering.",
    span: "lg:col-span-2",
  },
  {
    icon: Share2,
    title: "Built-in Social Share Modal",
    desc: "Visitors can share your BioLynq page in one tap to WhatsApp, X, LinkedIn, Telegram, Facebook, Threads, Reddit, Email, or SMS.",
  },
  {
    icon: Zap,
    title: "Sub-10ms 302 Redirects",
    desc: "Cache-aside + singleflight resolution fires redirects immediately while telemetry queues asynchronously.",
  },
  {
    icon: ShieldCheck,
    title: "Privacy by Default",
    desc: "Raw IPs are never saved. Daily rotating salted hashes and HyperLogLog keep unique counts accurate and private.",
  },
  {
    icon: Globe,
    title: "Built for Web & Mobile",
    desc: "Powered by a modular TypeScript SDK with shared Zod schemas designed for Next.js, SSR, and React Native.",
  },
]

const STEPS = [
  {
    num: "01",
    title: "Claim your username",
    desc: "Pick a unique handle with real-time availability checking.",
  },
  {
    num: "02",
    title: "Add, pin & style links",
    desc: "Organize links, pin highlights under your name, and pick one of 10 animated themes.",
  },
  {
    num: "03",
    title: "Share everywhere & measure",
    desc: "Track every click, referrer, device, and campaign from one calm dashboard.",
  },
]

export const metadata: Metadata = {
  alternates: { canonical: "/" },
}

export default function LandingPage() {
  return (
    <div className="relative min-h-screen overflow-x-clip bg-background">
      <AuraBackground />

      {/* Glass Navbar */}
      <header className="sticky top-0 z-40 border-b border-border/50 bg-background/70 backdrop-blur-xl">
        <div className="mx-auto flex h-16 max-w-6xl items-center justify-between px-4 sm:px-6">
          <BrandLogo />
          <nav className="hidden items-center gap-7 text-sm text-muted-foreground md:flex">
            <a href="#themes" className="transition hover:text-foreground">
              Themes
            </a>
            <a href="#features" className="transition hover:text-foreground">
              Features
            </a>
            <a
              href="#how-it-works"
              className="transition hover:text-foreground"
            >
              How it works
            </a>
          </nav>
          <div className="flex items-center gap-2 sm:gap-3">
            <ThemeToggle />
            <LandingNavActions />
          </div>
        </div>
      </header>

      <main className="relative z-10">
        {/* Hero */}
        <section className="mx-auto max-w-6xl px-4 pb-16 pt-14 sm:px-6 sm:pt-22">
          <div className="grid items-center gap-14 lg:grid-cols-12">
            <div className="space-y-6 lg:col-span-7">
              <span className="inline-flex items-center gap-1.5 rounded-full border border-border/80 bg-card/70 px-3.5 py-1 text-xs font-medium text-foreground shadow-xs backdrop-blur-md">
                <span className="h-1.5 w-1.5 rounded-full bg-violet-500" />
                <span>The modern link-in-bio studio</span>
              </span>

              <h1 className="text-4xl font-bold tracking-tight text-foreground sm:text-6xl sm:leading-[1.05]">
                Everything you share,{" "}
                <span className="bg-linear-to-r from-indigo-500 via-violet-500 to-fuchsia-500 bg-clip-text text-transparent">
                  one stunning link.
                </span>
              </h1>

              <p className="max-w-xl text-base leading-relaxed text-muted-foreground sm:text-lg">
                Create an expressive bio page with animated themes and floating
                SVG art, shorten URLs inline, and measure real human clicks with
                privacy-first analytics.
              </p>

              <div className="pt-1">
                <ClaimHandleBar />
              </div>

              <div className="flex flex-wrap items-center gap-x-6 gap-y-2 pt-1 text-xs text-muted-foreground">
                <span className="inline-flex items-center gap-1.5">
                  <Sparkles className="h-3.5 w-3.5 text-violet-500" />
                  10 designer themes
                </span>
                <span className="inline-flex items-center gap-1.5">
                  <Zap className="h-3.5 w-3.5 text-violet-500" />
                  Sub-10ms redirects
                </span>
                <span className="inline-flex items-center gap-1.5">
                  <ShieldCheck className="h-3.5 w-3.5 text-violet-500" />
                  No raw IPs stored
                </span>
              </div>
            </div>

            <div className="lg:col-span-5">
              <ThemeShowcase />
            </div>
          </div>
        </section>

        {/* Stats Strip */}
        <section className="mx-auto max-w-6xl px-4 py-10 sm:px-6">
          <LandingStats />
        </section>

        {/* Interactive Theme Carousel */}
        <section id="themes" className="mx-auto max-w-6xl px-4 py-20 sm:px-6">
          <div className="mb-10 flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
            <div className="max-w-xl">
              <span className="inline-flex items-center rounded-full border border-border/80 bg-muted/50 px-2.5 py-0.5 text-[11px] font-medium text-muted-foreground">
                Live Gallery
              </span>
              <h2 className="mt-3 text-3xl font-bold tracking-tight sm:text-4xl">
                Themes crafted to stand out
              </h2>
              <p className="mt-2 text-sm text-muted-foreground sm:text-base">
                Swipe through 10 expressive presets inspired by editorial design
                — each paired with its own motion, textures, and SVG art.
              </p>
            </div>
            <Link
              href="/register"
              className="group inline-flex shrink-0 items-center gap-1.5 text-sm font-medium text-foreground underline-offset-4 hover:underline"
            >
              <span>Try all themes free</span>
              <ArrowRight className="h-4 w-4 transition-transform group-hover:translate-x-0.5" />
            </Link>
          </div>
          <ThemeCarousel />
        </section>

        {/* Feature Bento Grid */}
        <section id="features" className="mx-auto max-w-6xl px-4 py-20 sm:px-6">
          <div className="mx-auto mb-12 max-w-2xl text-center">
            <span className="inline-flex items-center rounded-full border border-border/80 bg-muted/50 px-2.5 py-0.5 text-[11px] font-medium text-muted-foreground">
              Everything included
            </span>
            <h2 className="mt-3 text-3xl font-bold tracking-tight sm:text-4xl">
              Built for creators who care about craft
            </h2>
            <p className="mt-3 text-sm text-muted-foreground sm:text-base">
              Fast redirects, calm dashboards, and expressive public pages
              without the bloat.
            </p>
          </div>

          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {FEATURES.map((f) => {
              const Icon = f.icon
              return (
                <SpotlightCard
                  key={f.title}
                  className={`p-6 transition hover:-translate-y-0.5 ${f.span ?? ""}`}
                >
                  <div className="mb-4 flex h-10 w-10 items-center justify-center rounded-xl border border-border/70 bg-background text-foreground shadow-xs">
                    <Icon className="h-4.5 w-4.5" />
                  </div>
                  <h3 className="text-base font-semibold tracking-tight">
                    {f.title}
                  </h3>
                  <p className="mt-1.5 text-sm leading-relaxed text-muted-foreground">
                    {f.desc}
                  </p>
                </SpotlightCard>
              )
            })}
          </div>
        </section>

        {/* How It Works */}
        <section
          id="how-it-works"
          className="mx-auto max-w-6xl px-4 py-20 sm:px-6"
        >
          <div className="mx-auto mb-12 max-w-xl text-center">
            <span className="inline-flex items-center rounded-full border border-border/80 bg-muted/50 px-2.5 py-0.5 text-[11px] font-medium text-muted-foreground">
              Simple setup
            </span>
            <h2 className="mt-3 text-3xl font-bold tracking-tight sm:text-4xl">
              Live in under a minute
            </h2>
          </div>

          <div className="grid gap-5 md:grid-cols-3">
            {STEPS.map((s) => (
              <div
                key={s.num}
                className="rounded-3xl border border-border/70 bg-card/60 p-7 backdrop-blur-md transition hover:border-foreground/20"
              >
                <span className="font-mono text-xs font-semibold text-violet-600 dark:text-violet-400">
                  {s.num}
                </span>
                <h3 className="mt-3 text-lg font-semibold tracking-tight">
                  {s.title}
                </h3>
                <p className="mt-2 text-sm leading-relaxed text-muted-foreground">
                  {s.desc}
                </p>
              </div>
            ))}
          </div>
        </section>

        {/* Bottom CTA — Swiss Minimal high-contrast */}
        <section className="mx-auto max-w-6xl px-4 pb-24 pt-10 sm:px-6">
          <div className="relative overflow-hidden rounded-4xl border border-zinc-800 bg-zinc-950 px-6 py-16 text-center text-white shadow-2xl sm:px-12 dark:border-white/15 dark:bg-zinc-900">
            <div
              aria-hidden
              className="pointer-events-none absolute -top-24 left-1/2 h-64 w-xl -translate-x-1/2 rounded-full bg-violet-600/30 blur-[100px]"
            />
            <div className="relative z-10">
              <span className="inline-flex items-center gap-1.5 rounded-full border border-white/15 bg-white/10 px-3 py-1 text-xs font-medium text-white/90">
                <span className="h-1.5 w-1.5 rounded-full bg-violet-400" />
                <span>Ready when you are</span>
              </span>
              <h2 className="mt-4 text-3xl font-bold tracking-tight sm:text-5xl">
                Claim your corner of the web
              </h2>
              <p className="mx-auto mt-3 max-w-lg text-sm text-zinc-300 sm:text-base">
                Free to start, zero clutter, and built to scale with every link
                you share.
              </p>
              <div className="mt-8 flex flex-wrap items-center justify-center gap-3">
                <Link
                  href="/register"
                  className="group inline-flex h-12 items-center gap-2 rounded-full bg-white px-7 text-sm font-semibold text-zinc-950 shadow-lg transition hover:scale-[1.02] hover:bg-zinc-100"
                >
                  <span>Create your BioLynq</span>
                  <ArrowRight className="h-4 w-4 transition-transform group-hover:translate-x-0.5" />
                </Link>
                <Link
                  href="/login"
                  className="inline-flex h-12 items-center rounded-full border border-white/20 bg-white/5 px-6 text-sm font-medium text-white transition hover:bg-white/10"
                >
                  Sign in
                </Link>
              </div>
            </div>
          </div>
        </section>
      </main>

      <footer className="border-t border-border/50 py-8">
        <div className="mx-auto flex max-w-6xl flex-col items-center justify-between gap-4 px-4 text-xs text-muted-foreground sm:flex-row sm:px-6">
          <BrandLogo size={26} />
          <p>© {new Date().getFullYear()} BioLynq · Built for creators.</p>
        </div>
      </footer>
    </div>
  )
}
