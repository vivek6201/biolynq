import Link from "next/link"

import { BrandLogo } from "@/components/brand-logo"
import { cn } from "@workspace/ui/lib/utils"

export interface FooterLink {
  label: string
  href: string
  external?: boolean
}

const DEFAULT_FOOTER_LINKS: FooterLink[] = [
  { label: "Pricing", href: "/pricing" },
  { label: "Privacy", href: "/privacy" },
  { label: "Terms", href: "/terms" },
  { label: "Abuse", href: "/abuse" },
]

export function SiteFooter({
  links = DEFAULT_FOOTER_LINKS,
  maxWidthClass = "max-w-6xl",
  logoSize = 24,
  note,
  className,
}: {
  links?: FooterLink[]
  maxWidthClass?: string
  logoSize?: number
  note?: string
  className?: string
}) {
  return (
    <footer className={cn("border-t border-border/50 py-8", className)}>
      <div
        className={cn(
          "mx-auto flex flex-col items-center justify-between gap-4 px-4 text-xs text-muted-foreground sm:flex-row sm:px-6",
          maxWidthClass,
        )}
      >
        <BrandLogo size={logoSize} />

        <div className="flex flex-wrap items-center justify-center gap-5">
          {links.map((item) =>
            item.external || item.href.startsWith("#") || item.href.startsWith("mailto:") ? (
              <a
                key={item.label}
                href={item.href}
                className="transition hover:text-foreground"
              >
                {item.label}
              </a>
            ) : (
              <Link
                key={item.label}
                href={item.href}
                className="transition hover:text-foreground"
              >
                {item.label}
              </Link>
            ),
          )}
        </div>

        <p>
          © {new Date().getFullYear()} BioLynq{note ? ` · ${note}` : ""}
        </p>
      </div>
    </footer>
  )
}
