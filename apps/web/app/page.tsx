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
import { SpotlightCard } from "@/components/motion/primitives"
import { ThemeToggle } from "@/components/theme-toggle"
import { ClaimHandleBar } from "@/features/landing/components/claim-handle-bar"
import { LandingNavActions } from "@/features/landing/components/landing-nav-actions"
import { LandingStats } from "@/features/landing/components/landing-stats"
import { ThemeCarousel } from "@/features/landing/components/theme-carousel"
import { ThemeShowcase } from "@/features/landing/components/theme-showcase"

const FEATURES = [
  {
    icon: Palette,
    title: "14 Designer Themes & GIF Backdrops",
    desc: "Switch between Midnight Glass, Editorial Noir, Sakura Shinobi, Peach Aura, Matcha Studio, and more—complete with SVG art and animated backgrounds.",
    span: "lg:col-span-2",
  },
  {
    icon: Pin,
    title: "Icon-First Pinned Socials",
    desc: "Pin your core social profiles directly beneath your handle as crisp, recognizable brand icons.",
  },
  {
    icon: Scissors,
    title: "Inline Link Shortener",
    desc: "Turn any bio link into a clean /s/ alias with live availability checks or automatic Base62 codes.",
  },
  {
    icon: BarChart3,
    title: "Creator-Grade Analytics",
    desc: "Daily trends, top links, referrers, devices, browsers, OS, countries, and UTM campaigns—with one-click bot filtering.",
    span: "lg:col-span-2",
  },
  {
    icon: Share2,
    title: "Per-Link Share Modal",
    desc: "Every link has a quick share sheet with real platform logos for WhatsApp, X, LinkedIn, Telegram, Reddit, Email, and more.",
  },
  {
    icon: Zap,
    title: "Sub-10ms 302 Redirects",
    desc: "Redis cache-aside resolution fires redirects instantly while click telemetry queues asynchronously.",
  },
  {
    icon: ShieldCheck,
    title: "Privacy by Default",
    desc: "Raw IPs are never stored. Daily rotating salted hashes and HyperLogLog keep unique counts accurate and private.",
  },
  {
    icon: Globe,
    title: "YouTube Embeds & Rich Media",
    desc: "Drop YouTube links right into your page with lazy click-to-play embeds and custom uploaded thumbnails.",
  },
]

const STEPS = [
  {
    num: "01",
    title: "Claim your handle",
    desc: "Reserve your biolynq.in username with instant availability checks.",
  },
  {
    num: "02",
    title: "Compose & style",
    desc: "Add links, embeds, thumbnails, pinned socials, and pick one of 14 animated presets.",
  },
  {
    num: "03",
    title: "Share & measure",
    desc: "Track human clicks, referrers, devices, and campaigns from one calm studio.",
  },
]

export const metadata: Metadata = {
  alternates: { canonical: "/" },
}

export default function LandingPage() {
  return (
    <div className="relative min-h-screen overflow-x-clip bg-background">
      {/* Soft static ambient glow (subtle, no distraction) */}
      <div
        aria-hidden
        className="pointer-events-none fixed inset-x-0 -top-40 -z-10 mx-auto h-112 max-w-4xl rounded-full bg-violet-500/[0.07] blur-[120px] dark:bg-violet-500/[0.11]"
      />

      {/* Subtle architectural grid texture */}
      <div
        aria-hidden
        className="pointer-events-none fixed inset-0 -z-10 bg-[linear-gradient(to_right,currentColor_1px,transparent_1px),linear-gradient(to_bottom,currentColor_1px,transparent_1px)] bg-[size:64px_64px] text-foreground/[0.02]"
      />

      {/* Sticky Studio Navbar */}
      <header className="sticky top-0 z-40 border-b border-border/50 bg-background/75 backdrop-blur-xl">
        <div className="mx-auto flex h-14 max-w-6xl items-center justify-between gap-3 px-4 sm:h-16 sm:px-6">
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
              Workflow
            </a>
            <Link href="/pricing" className="transition hover:text-foreground">
              Pricing
            </Link>
          </nav>
          <div className="flex shrink-0 items-center gap-2 sm:gap-2.5">
            <ThemeToggle />
            <LandingNavActions />
          </div>
        </div>
      </header>

      <main className="relative z-10">
        {/* Studio Hero — centered editorial typography + live interactive stage */}
        <section className="mx-auto max-w-6xl px-4 pb-12 pt-12 sm:px-6 sm:pb-20 sm:pt-20">
          <div className="mx-auto max-w-3xl text-center">
            <span className="inline-flex items-center gap-2 rounded-full border border-border/80 bg-card/70 px-3.5 py-1 text-[11px] font-medium tracking-wide text-muted-foreground uppercase backdrop-blur-md">
              <span className="h-1.5 w-1.5 rounded-full bg-emerald-500" />
              <span>Link-in-bio studio for creators</span>
            </span>

            <h1 className="mt-6 text-4xl font-semibold tracking-tight text-foreground sm:text-6xl sm:leading-[1.04] lg:text-7xl">
              Your entire world,{" "}
              <span className="text-muted-foreground">one studio link.</span>
            </h1>

            <p className="mx-auto mt-5 max-w-xl text-sm leading-relaxed text-muted-foreground sm:text-lg">
              Build an expressive bio page with animated themes, YouTube embeds,
              inline short links, and privacy-first analytics—ready in seconds.
            </p>

            <div className="mt-8">
              <ClaimHandleBar centered />
            </div>

            <div className="mt-6 flex flex-wrap items-center justify-center gap-x-6 gap-y-2 text-xs text-muted-foreground">
              <span className="inline-flex items-center gap-1.5">
                <Sparkles className="h-3.5 w-3.5 text-violet-500" />
                14 designer themes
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

            <div className="mt-7 flex justify-center">
              <a
                href="https://www.producthunt.com/products/biolynq?embed=true&utm_source=badge-featured&utm_medium=badge&utm_campaign=badge-biolynq"
                target="_blank"
                rel="noopener noreferrer"
                className="inline-block transition hover:opacity-90"
              >
                <img
                  alt="BioLynq - Link in Bio, Short Links & Real-Time Analytics | Product Hunt"
                  width={250}
                  height={54}
                  src="https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=1390244&theme=light&t=1798571385485"
                  className="h-[46px] w-auto dark:hidden"
                />
                <img
                  alt="BioLynq - Link in Bio, Short Links & Real-Time Analytics | Product Hunt"
                  width={250}
                  height={54}
                  src="https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=1390244&theme=dark&t=1798571385485"
                  className="hidden h-[46px] w-auto dark:block"
                />
              </a>
            </div>
          </div>

          {/* Interactive Phone Studio Stage */}
          <div className="relative mx-auto mt-12 max-w-4xl rounded-3xl border border-border/70 bg-card/40 px-4 py-10 backdrop-blur-xl sm:mt-16 sm:rounded-[2.5rem] sm:px-10 sm:py-14">
            <div
              aria-hidden
              className="pointer-events-none absolute inset-x-10 -top-px h-px bg-linear-to-r from-transparent via-violet-500/40 to-transparent"
            />
            <ThemeShowcase />
          </div>
        </section>

        {/* Stats Strip */}
        <section className="mx-auto max-w-6xl px-4 py-8 sm:px-6 sm:py-12">
          <LandingStats />
        </section>

        {/* Interactive Theme Carousel */}
        <section
          id="themes"
          className="mx-auto max-w-6xl px-4 py-16 sm:px-6 sm:py-24"
        >
          <div className="mb-10 flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
            <div className="max-w-xl">
              <span className="inline-flex items-center rounded-full border border-border/80 bg-muted/50 px-2.5 py-0.5 font-mono text-[10px] font-medium tracking-wider text-muted-foreground uppercase">
                Live Gallery
              </span>
              <h2 className="mt-3 text-2xl font-bold tracking-tight sm:text-4xl">
                Themes crafted to stand out
              </h2>
              <p className="mt-2 text-sm text-muted-foreground sm:text-base">
                Swipe through 14 expressive presets—each paired with its own
                motion, textures, and custom SVG illustrations.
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
        <section
          id="features"
          className="mx-auto max-w-6xl px-4 py-16 sm:px-6 sm:py-24"
        >
          <div className="mx-auto mb-12 max-w-2xl text-center">
            <span className="inline-flex items-center rounded-full border border-border/80 bg-muted/50 px-2.5 py-0.5 font-mono text-[10px] font-medium tracking-wider text-muted-foreground uppercase">
              Everything included
            </span>
            <h2 className="mt-3 text-2xl font-bold tracking-tight sm:text-4xl">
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
                  className={`p-5 transition hover:-translate-y-0.5 sm:p-6 ${f.span ?? ""}`}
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

        {/* Workflow */}
        <section
          id="how-it-works"
          className="mx-auto max-w-6xl px-4 py-16 sm:px-6 sm:py-24"
        >
          <div className="mx-auto mb-12 max-w-xl text-center">
            <span className="inline-flex items-center rounded-full border border-border/80 bg-muted/50 px-2.5 py-0.5 font-mono text-[10px] font-medium tracking-wider text-muted-foreground uppercase">
              Simple workflow
            </span>
            <h2 className="mt-3 text-2xl font-bold tracking-tight sm:text-4xl">
              Live in under a minute
            </h2>
          </div>

          <div className="grid gap-4 sm:gap-5 md:grid-cols-3">
            {STEPS.map((s) => (
              <div
                key={s.num}
                className="rounded-3xl border border-border/70 bg-card/60 p-6 backdrop-blur-md transition hover:border-foreground/20 sm:p-7"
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

        {/* High-Contrast Studio CTA */}
        <section className="mx-auto max-w-6xl px-4 pb-20 pt-8 sm:px-6 sm:pb-24 sm:pt-10">
          <div className="relative overflow-hidden rounded-3xl border border-zinc-800 bg-zinc-950 px-6 py-14 text-center text-white shadow-2xl sm:rounded-4xl sm:px-12 sm:py-20 dark:border-white/15 dark:bg-zinc-900">
            <div
              aria-hidden
              className="pointer-events-none absolute -top-24 left-1/2 h-64 w-xl -translate-x-1/2 rounded-full bg-violet-600/30 blur-[100px]"
            />
            <div className="relative z-10">
              <span className="inline-flex items-center gap-1.5 rounded-full border border-white/15 bg-white/10 px-3 py-1 font-mono text-[10px] font-medium tracking-wider text-white/90 uppercase">
                <span className="h-1.5 w-1.5 rounded-full bg-emerald-400" />
                <span>Ready when you are</span>
              </span>
              <h2 className="mt-4 text-3xl font-bold tracking-tight sm:text-5xl">
                Claim your corner of the web
              </h2>
              <p className="mx-auto mt-3 max-w-lg text-sm text-zinc-300 sm:text-base">
                Free to start, zero clutter, and built to scale with every link
                you share.
              </p>
              <div className="mt-8 flex flex-col items-stretch justify-center gap-3 sm:flex-row sm:items-center">
                <Link
                  href="/register"
                  className="group inline-flex h-12 items-center justify-center gap-2 rounded-full bg-white px-7 text-sm font-semibold text-zinc-950 shadow-lg transition hover:scale-[1.02] hover:bg-zinc-100"
                >
                  <span>Create your BioLynq</span>
                  <ArrowRight className="h-4 w-4 transition-transform group-hover:translate-x-0.5" />
                </Link>
                <Link
                  href="/login"
                  className="inline-flex h-12 items-center justify-center rounded-full border border-white/20 bg-white/5 px-6 text-sm font-medium text-white transition hover:bg-white/10"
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
          <div className="flex flex-wrap items-center justify-center gap-5">
            <a href="#themes" className="transition hover:text-foreground">
              Themes
            </a>
            <a href="#features" className="transition hover:text-foreground">
              Features
            </a>
            <Link href="/pricing" className="transition hover:text-foreground">
              Pricing
            </Link>
            <Link href="/privacy" className="transition hover:text-foreground">
              Privacy
            </Link>
            <Link href="/terms" className="transition hover:text-foreground">
              Terms
            </Link>
            <Link href="/abuse" className="transition hover:text-foreground">
              Abuse
            </Link>
            <Link href="/login" className="transition hover:text-foreground">
              Sign in
            </Link>
          </div>
          <p>© {new Date().getFullYear()} BioLynq · Built for creators.</p>
        </div>
      </footer>
    </div>
  )
}
