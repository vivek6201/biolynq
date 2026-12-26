"use client"

import * as React from "react"
import Link from "next/link"
import { usePathname, useRouter } from "next/navigation"
import type { AdminPrincipal } from "@workspace/api-client"
import { Badge } from "@workspace/ui/components/badge"
import { Button } from "@workspace/ui/components/button"
import {
  BarChart3,
  LogOut,
  Moon,
  Sun,
  TrendingUp,
} from "lucide-react"
import { useTheme } from "next-themes"
import { toast } from "sonner"

import { BrandLogo } from "@/components/brand-logo"
import { cn } from "@workspace/ui/lib/utils"
import { api } from "@/lib/api"

const NAV_ITEMS = [
  { href: "/", label: "Overview", icon: BarChart3 },
  { href: "/top-links", label: "Top Links", icon: TrendingUp },
]

export function AdminShell({
  admin,
  children,
}: {
  admin: AdminPrincipal
  children: React.ReactNode
}) {
  const pathname = usePathname()
  const router = useRouter()
  const { resolvedTheme, setTheme } = useTheme()
  const [signingOut, setSigningOut] = React.useState(false)

  async function handleLogout() {
    setSigningOut(true)
    try {
      await api.adminAuth.logout()
      toast.success("Signed out")
      router.replace("/login")
      router.refresh()
    } catch {
      toast.error("Failed to sign out")
    } finally {
      setSigningOut(false)
    }
  }

  return (
    <div className="flex min-h-screen bg-background">
      {/* Desktop Sidebar */}
      <aside className="sticky top-0 hidden h-screen w-64 shrink-0 flex-col border-r border-border/70 bg-card/50 px-4 py-5 backdrop-blur-xl md:flex">
        <div className="px-2">
          <BrandLogo href="/" />
        </div>

        <nav className="mt-8 flex-1 space-y-1">
          {NAV_ITEMS.map((item) => {
            const active =
              item.href === "/"
                ? pathname === "/"
                : pathname.startsWith(item.href)
            return (
              <Link
                key={item.href}
                href={item.href}
                className={cn(
                  "flex items-center gap-3 rounded-xl px-3 py-2.5 text-sm font-medium transition-colors",
                  active
                    ? "border border-border/70 bg-background text-foreground shadow-xs"
                    : "text-muted-foreground hover:bg-accent/60 hover:text-foreground",
                )}
              >
                <item.icon className="h-4 w-4 shrink-0" />
                <span>{item.label}</span>
              </Link>
            )
          })}
        </nav>

        <div className="space-y-3 border-t border-border/70 pt-4">
          <div className="flex items-center justify-between gap-2 px-1">
            <div className="min-w-0">
              <div className="flex items-center gap-1.5">
                <p className="truncate text-xs font-semibold text-foreground">
                  {admin.name || "Admin"}
                </p>
                <Badge variant="default" className="text-[10px]">
                  {admin.role === "super_admin" ? "Super" : "Admin"}
                </Badge>
              </div>
              <p className="truncate text-[11px] text-muted-foreground">
                {admin.email}
              </p>
            </div>
            <Button
              type="button"
              variant="ghost"
              size="icon-sm"
              disabled={signingOut}
              onClick={handleLogout}
              title="Sign out"
              aria-label="Sign out"
            >
              <LogOut className="h-4 w-4" />
            </Button>
          </div>
        </div>
      </aside>

      {/* Main Content */}
      <div className="flex min-w-0 flex-1 flex-col">
        <header className="sticky top-0 z-30 flex h-16 items-center justify-between border-b border-border/70 bg-background/75 px-4 backdrop-blur-xl sm:px-8">
          <div className="flex items-center gap-3">
            <div className="md:hidden">
              <BrandLogo href="/" />
            </div>
            <span className="hidden text-xs text-muted-foreground md:inline">
              Admin Portal
            </span>
          </div>

          <Button
            type="button"
            variant="outline"
            size="icon-sm"
            onClick={() =>
              setTheme(resolvedTheme === "dark" ? "light" : "dark")
            }
            aria-label="Toggle theme"
          >
            {resolvedTheme === "dark" ? (
              <Sun className="h-4 w-4" />
            ) : (
              <Moon className="h-4 w-4" />
            )}
          </Button>
        </header>

        {/* Mobile Nav */}
        <nav className="flex gap-1 overflow-x-auto border-b border-border/70 bg-card/40 px-3 py-2 md:hidden">
          {NAV_ITEMS.map((item) => {
            const active =
              item.href === "/"
                ? pathname === "/"
                : pathname.startsWith(item.href)
            return (
              <Link
                key={item.href}
                href={item.href}
                className={cn(
                  "flex shrink-0 items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-medium transition",
                  active
                    ? "bg-foreground text-background"
                    : "text-muted-foreground hover:bg-accent hover:text-foreground",
                )}
              >
                <item.icon className="h-3.5 w-3.5" />
                {item.label}
              </Link>
            )
          })}
        </nav>

        <main className="mx-auto w-full max-w-6xl flex-1 px-4 py-8 sm:px-8">
          {children}
        </main>
      </div>
    </div>
  )
}
