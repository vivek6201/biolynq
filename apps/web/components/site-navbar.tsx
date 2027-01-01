import type * as React from "react"
import Link from "next/link"
import { ArrowLeft } from "lucide-react"

import { BrandLogo } from "@/components/brand-logo"
import { ThemeToggle } from "@/components/theme-toggle"
import { LandingNavActions } from "@/features/landing/components/landing-nav-actions"
import { cn } from "@workspace/ui/lib/utils"

export interface SiteNavLink {
  label: string
  href: string
}

interface SiteNavbarProps {
  /** Center navigation links (hidden on narrow mobile screens). */
  navLinks?: SiteNavLink[]
  /** Optional back link rendered on the right before theme/auth actions. */
  backHref?: string
  backLabel?: string
  /** Whether to show the smart auth actions (Sign in / Get started / Dashboard). */
  showAuthActions?: boolean
  /** Optional custom action nodes rendered after the theme toggle. */
  actions?: React.ReactNode
  /** Whether the navbar sticks to the top of the viewport. */
  sticky?: boolean
  /** Whether to render the bottom hairline border and backdrop blur. */
  bordered?: boolean
  /** Max-width class for the inner container. Pass "" to span full width. */
  maxWidthClass?: string
  /** Optional class overrides for the outer <header>. */
  className?: string
  /** Optional class overrides for the inner container. */
  containerClassName?: string
  /** Brand logo destination (defaults to "/"). */
  logoHref?: string
}

export function SiteNavbar({
  navLinks = [],
  backHref,
  backLabel = "Back",
  showAuthActions = false,
  actions,
  sticky = true,
  bordered = true,
  maxWidthClass = "max-w-6xl",
  className,
  containerClassName,
  logoHref = "/",
}: SiteNavbarProps) {
  return (
    <header
      className={cn(
        "z-40",
        sticky && "sticky top-0",
        bordered && "border-b border-border/50 bg-background/75 backdrop-blur-xl",
        className,
      )}
    >
      <div
        className={cn(
          "mx-auto flex h-14 items-center justify-between gap-3 px-4 sm:h-16 sm:px-6",
          maxWidthClass,
          containerClassName,
        )}
      >
        <BrandLogo href={logoHref} />

        {navLinks.length > 0 ? (
          <nav className="hidden items-center gap-7 text-sm text-muted-foreground md:flex">
            {navLinks.map((item) =>
              item.href.startsWith("#") ? (
                <a
                  key={item.href}
                  href={item.href}
                  className="transition hover:text-foreground"
                >
                  {item.label}
                </a>
              ) : (
                <Link
                  key={item.href}
                  href={item.href}
                  className="transition hover:text-foreground"
                >
                  {item.label}
                </Link>
              ),
            )}
          </nav>
        ) : null}

        <div className="flex shrink-0 items-center gap-2 sm:gap-2.5">
          {backHref ? (
            <Link
              href={backHref}
              className="hidden items-center gap-1.5 text-xs font-medium text-muted-foreground transition hover:text-foreground sm:inline-flex"
            >
              <ArrowLeft className="h-3.5 w-3.5" />
              <span>{backLabel}</span>
            </Link>
          ) : null}
          <ThemeToggle />
          {showAuthActions ? <LandingNavActions /> : null}
          {actions}
        </div>
      </div>
    </header>
  )
}
