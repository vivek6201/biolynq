import Link from "next/link"
import { ArrowLeft } from "lucide-react"

import { BrandLogo } from "@/components/brand-logo"
import { ThemeToggle } from "@/components/theme-toggle"
import { cn } from "@workspace/ui/lib/utils"

const LEGAL_LINKS = [
  { href: "/privacy", label: "Privacy" },
  { href: "/terms", label: "Terms" },
  { href: "/abuse", label: "Acceptable Use" },
]

export function LegalShell({
  activeHref,
  title,
  subtitle,
  lastUpdated,
  children,
}: {
  activeHref: "/privacy" | "/terms" | "/abuse"
  title: string
  subtitle: string
  lastUpdated: string
  children: React.ReactNode
}) {
  return (
    <div className="min-h-screen bg-background text-foreground">
      <header className="sticky top-0 z-40 border-b border-border/50 bg-background/80 backdrop-blur-xl">
        <div className="mx-auto flex h-14 max-w-5xl items-center justify-between gap-4 px-4 sm:h-16 sm:px-6">
          <div className="flex items-center gap-4">
            <BrandLogo />
            <span className="hidden text-border sm:inline">|</span>
            <span className="hidden text-xs font-medium tracking-wide text-muted-foreground uppercase sm:inline">
              Trust Center
            </span>
          </div>
          <div className="flex items-center gap-3">
            <Link
              href="/"
              className="hidden items-center gap-1.5 text-xs font-medium text-muted-foreground transition hover:text-foreground sm:inline-flex"
            >
              <ArrowLeft className="h-3.5 w-3.5" />
              <span>Back home</span>
            </Link>
            <ThemeToggle />
          </div>
        </div>
      </header>

      <main className="mx-auto max-w-3xl px-4 py-12 sm:px-6 sm:py-16">
        <nav
          aria-label="Trust Center navigation"
          className="mb-8 flex flex-wrap items-center gap-2"
        >
          {LEGAL_LINKS.map((item) => {
            const active = item.href === activeHref
            return (
              <Link
                key={item.href}
                href={item.href}
                className={cn(
                  "rounded-full border px-3.5 py-1.5 text-xs font-medium transition",
                  active
                    ? "border-foreground bg-foreground text-background"
                    : "border-border/80 bg-card/60 text-muted-foreground hover:text-foreground",
                )}
              >
                {item.label}
              </Link>
            )
          })}
        </nav>

        <header className="mb-10 border-b border-border/60 pb-8">
          <h1 className="text-3xl font-bold tracking-tight sm:text-4xl">
            {title}
          </h1>
          <p className="mt-3 text-sm leading-relaxed text-muted-foreground sm:text-base">
            {subtitle}
          </p>
          <p className="mt-4 font-mono text-[11px] uppercase tracking-wider text-muted-foreground">
            Last updated: {lastUpdated}
          </p>
        </header>

        <article className="space-y-8 text-sm leading-relaxed text-muted-foreground sm:text-[15px] [&_h2]:mb-3 [&_h2]:text-lg [&_h2]:font-semibold [&_h2]:tracking-tight [&_h2]:text-foreground [&_li]:leading-relaxed [&_strong]:font-semibold [&_strong]:text-foreground [&_ul]:list-disc [&_ul]:space-y-1.5 [&_ul]:pl-5">
          {children}
        </article>
      </main>

      <footer className="border-t border-border/50 py-8">
        <div className="mx-auto flex max-w-5xl flex-col items-center justify-between gap-4 px-4 text-xs text-muted-foreground sm:flex-row sm:px-6">
          <BrandLogo size={24} />
          <div className="flex flex-wrap items-center justify-center gap-5">
            {LEGAL_LINKS.map((item) => (
              <Link
                key={item.href}
                href={item.href}
                className="transition hover:text-foreground"
              >
                {item.label}
              </Link>
            ))}
            <a
              href="mailto:support@biolynq.in"
              className="transition hover:text-foreground"
            >
              support@biolynq.in
            </a>
          </div>
          <p>© {new Date().getFullYear()} BioLynq</p>
        </div>
      </footer>
    </div>
  )
}
