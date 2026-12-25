import Link from "next/link"
import {
  ArrowRight,
  BarChart3,
  Globe,
  Palette,
  Pin,
  Scissors,
  ShieldCheck,
  Sparkles,
  Zap,
} from "lucide-react"

import { BrandLogo } from "@/components/brand-logo"
import { ClaimHandleBar } from "@/components/landing/claim-handle-bar"
import { ThemeShowcase } from "@/components/landing/theme-showcase"
import { AuraBackground, SpotlightCard } from "@/components/motion/primitives"
import { ThemeToggle } from "@/components/theme-toggle"

const FEATURES = [
  {
    icon: Palette,
    title: "6 Editorial Themes",
    desc: "Switch between Midnight Glass, Sunset Glow, Alabaster Minimal, Emerald Mist, Cyber Neon, and Paper Ink with real-time preview.",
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
    desc: "Powered by a modular TypeScript SDK designed for Next.js, SSR, and future React Native apps.",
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
    title: "Add, pin & shorten links",
    desc: "Organize links, pin highlights under your name, and pick your favorite theme.",
  },
  {
    num: "03",
    title: "Share everywhere & measure",
    desc: "Track every click, referrer, device, and campaign from one calm dashboard.",
  },
]

export default function LandingPage() {
  return (
    <div className="relative min-h-screen overflow-x-clip bg-background">
      <AuraBackground />

      {/* Glass Navbar */}
      <header className="sticky top-0 z-40 border-b border-border/50 bg-background/70 backdrop-blur-xl">
        <div className="mx-auto flex h-16 max-w-6xl items-center justify-between px-4 sm:px-6">
          <BrandLogo />
          <div className="hidden items-center gap-6 text-sm text-muted-foreground md:flex">
            <a href="#features" className="transition hover:text-foreground">
              Features
            </a>
            <a href="#how-it-works" className="transition hover:text-foreground">
              How it works
            </a>
          </div>
          <div className="flex items-center gap-2 sm:gap-3">
            <ThemeToggle />
            <Link
              href="/login"
              className="rounded-full px-4 py-2 text-sm font-medium text-foreground/80 transition hover:bg-accent hover:text-foreground"
            >
              Log in
            </Link>
            <Link
              href="/register"
              className="inline-flex items-center gap-1.5 rounded-full bg-foreground px-4 py-2 text-sm font-medium text-background shadow-sm transition hover:opacity-90"
            >
              Sign up free
            </Link>
          </div>
        </div>
      </header>

      <main className="relative z-10">
        {/* Hero */}
        <section className="mx-auto max-w-6xl px-4 pb-20 pt-14 sm:px-6 sm:pt-24">
          <div className="grid items-center gap-14 lg:grid-cols-12">
            <div className="space-y-6 lg:col-span-7">
              <span className="inline-flex items-center gap-1.5 rounded-full border border-indigo-500/25 bg-indigo-500/10 px-3.5 py-1 text-xs font-medium text-indigo-600 dark:text-indigo-300">
                <Sparkles className="h-3.5 w-3.5" />
                The modern link-in-bio studio
              </span>

              <h1 className="text-4xl font-semibold tracking-tight text-foreground sm:text-6xl sm:leading-[1.06]">
                Everything you share,{" "}
                <span className="bg-gradient-to-r from-indigo-500 via-violet-500 to-fuchsia-500 bg-clip-text text-transparent">
                  beautifully linked.
                </span>
              </h1>

              <p className="max-w-xl text-base leading-relaxed text-muted-foreground sm:text-lg">
                Create a signature bio page, pin your top links as badges,
                shorten URLs with custom aliases, and understand every click
                with privacy-first analytics.
              </p>

              <div className="pt-2">
                <ClaimHandleBar />
              </div>

              <div className="flex flex-wrap items-center gap-6 pt-2 text-xs text-muted-foreground">
                <div>
                  <span className="font-semibold text-foreground">&lt;10ms</span>{" "}
                  cached redirects
                </div>
                <div>
                  <span className="font-semibold text-foreground">6</span>{" "}
                  curated themes
                </div>
                <div>
                  <span className="font-semibold text-foreground">100%</span>{" "}
                  light &amp; dark mode
                </div>
              </div>
            </div>

            <div className="lg:col-span-5">
              <ThemeShowcase />
            </div>
          </div>
        </section>

        {/* How it works */}
        <section
          id="how-it-works"
          className="border-y border-border/60 bg-card/30 py-20 backdrop-blur-sm"
        >
          <div className="mx-auto max-w-6xl px-4 sm:px-6">
            <div className="mb-12 max-w-xl">
              <p className="text-xs font-semibold uppercase tracking-wider text-indigo-600 dark:text-indigo-400">
                How it works
              </p>
              <h2 className="mt-2 text-2xl font-semibold tracking-tight sm:text-3xl">
                From handle to live page in under a minute
              </h2>
            </div>

            <div className="grid gap-6 md:grid-cols-3">
              {STEPS.map((step) => (
                <div
                  key={step.num}
                  className="rounded-2xl border border-border/70 bg-background/80 p-6"
                >
                  <span className="font-mono text-xs font-semibold text-indigo-600 dark:text-indigo-400">
                    {step.num}
                  </span>
                  <h3 className="mt-3 text-base font-semibold text-foreground">
                    {step.title}
                  </h3>
                  <p className="mt-1.5 text-sm leading-relaxed text-muted-foreground">
                    {step.desc}
                  </p>
                </div>
              ))}
            </div>
          </div>
        </section>

        {/* Bento Features */}
        <section
          id="features"
          className="mx-auto max-w-6xl px-4 py-24 sm:px-6"
        >
          <div className="mb-12 max-w-2xl">
            <p className="text-xs font-semibold uppercase tracking-wider text-indigo-600 dark:text-indigo-400">
              Features
            </p>
            <h2 className="mt-2 text-2xl font-semibold tracking-tight sm:text-3xl">
              Designed like a studio. Engineered for speed.
            </h2>
            <p className="mt-2 text-sm text-muted-foreground sm:text-base">
              No heavy trackers or cluttered templates—just crisp pages, short
              URLs, and analytics you actually enjoy reading.
            </p>
          </div>

          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {FEATURES.map((feat) => (
              <SpotlightCard
                key={feat.title}
                className={`p-6 ${feat.span ?? ""}`}
              >
                <div className="mb-4 flex h-10 w-10 items-center justify-center rounded-xl border border-border bg-background text-indigo-500 shadow-xs">
                  <feat.icon className="h-5 w-5" />
                </div>
                <h3 className="text-sm font-semibold text-foreground">
                  {feat.title}
                </h3>
                <p className="mt-1.5 text-sm leading-relaxed text-muted-foreground">
                  {feat.desc}
                </p>
              </SpotlightCard>
            ))}
          </div>
        </section>

        {/* Bottom CTA */}
        <section className="mx-auto max-w-6xl px-4 pb-24 sm:px-6">
          <div className="relative overflow-hidden rounded-[2rem] border border-indigo-500/20 bg-gradient-to-br from-indigo-600 via-violet-600 to-fuchsia-600 px-6 py-16 text-center text-white shadow-2xl shadow-indigo-500/20 sm:px-12">
            <h2 className="mx-auto max-w-2xl text-3xl font-semibold tracking-tight sm:text-4xl">
              Make your link in bio unforgettable.
            </h2>
            <p className="mx-auto mt-3 max-w-lg text-sm text-indigo-100 sm:text-base">
              Join creators building faster, cleaner pages with real-time
              analytics built right in.
            </p>
            <div className="mt-8 flex flex-wrap justify-center gap-3">
              <Link
                href="/register"
                className="inline-flex h-11 items-center gap-2 rounded-full bg-white px-7 text-sm font-semibold text-indigo-700 shadow-md transition hover:scale-[1.02]"
              >
                Get started free
                <ArrowRight className="h-4 w-4" />
              </Link>
              <Link
                href="/login"
                className="inline-flex h-11 items-center rounded-full border border-white/30 bg-white/10 px-6 text-sm font-medium text-white backdrop-blur-sm transition hover:bg-white/20"
              >
                Sign in
              </Link>
            </div>
          </div>
        </section>
      </main>

      <footer className="relative z-10 border-t border-border/60 py-8">
        <div className="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-4 px-4 text-xs text-muted-foreground sm:px-6">
          <BrandLogo />
          <span>Built with Go, Fiber, PostgreSQL, Redis &amp; Next.js</span>
        </div>
      </footer>
    </div>
  )
}
