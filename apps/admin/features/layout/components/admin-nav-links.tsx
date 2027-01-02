"use client"

import Link from "next/link"
import { usePathname } from "next/navigation"
import type { AdminRole } from "@workspace/api-client"
import { cn } from "@workspace/ui/lib/utils"
import {
  BarChart3,
  CreditCard,
  Layers,
  Link2,
  ScrollText,
  ShieldCheck,
  TicketPercent,
  TrendingUp,
  Users,
} from "lucide-react"

const NAV_ITEMS: Array<{
  href: string
  label: string
  icon: typeof BarChart3
  allowedRoles?: AdminRole[]
}> = [
  { href: "/", label: "Overview", icon: BarChart3 },
  { href: "/top-links", label: "Top Links", icon: TrendingUp },
  { href: "/users", label: "Users", icon: Users },
  { href: "/links", label: "Links", icon: Link2 },
  { href: "/plans", label: "Plans", icon: Layers },
  { href: "/payments", label: "Payments", icon: CreditCard },
  { href: "/coupons", label: "Coupons", icon: TicketPercent },
  {
    href: "/admins",
    label: "Admins",
    icon: ShieldCheck,
    allowedRoles: ["admin", "super_admin"],
  },
  { href: "/audit-logs", label: "Audit Logs", icon: ScrollText },
]

export function AdminNavLinks({
  variant,
  role,
}: {
  variant: "sidebar" | "mobile"
  role: AdminRole
}) {
  const pathname = usePathname()
  const visibleItems = NAV_ITEMS.filter(
    (item) => !item.allowedRoles || item.allowedRoles.includes(role),
  )

  return (
    <nav
      className={
        variant === "sidebar"
          ? "mt-8 flex-1 space-y-1"
          : "flex gap-1 overflow-x-auto border-b border-border/70 bg-card/40 px-3 py-2 md:hidden"
      }
    >
      {visibleItems.map((item) => {
        const active =
          item.href === "/" ? pathname === "/" : pathname.startsWith(item.href)

        return (
          <Link
            key={item.href}
            href={item.href}
            className={
              variant === "sidebar"
                ? cn(
                    "flex items-center gap-3 rounded-xl px-3 py-2.5 text-sm font-medium transition-colors",
                    active
                      ? "border border-border/70 bg-background text-foreground shadow-xs"
                      : "text-muted-foreground hover:bg-accent/60 hover:text-foreground",
                  )
                : cn(
                    "flex shrink-0 items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-medium transition",
                    active
                      ? "bg-foreground text-background"
                      : "text-muted-foreground hover:bg-accent hover:text-foreground",
                  )
            }
          >
            <item.icon
              className={
                variant === "sidebar" ? "h-4 w-4 shrink-0" : "h-3.5 w-3.5"
              }
            />
            <span>{item.label}</span>
          </Link>
        )
      })}
    </nav>
  )
}
