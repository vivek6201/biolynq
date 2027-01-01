"use client"

import * as React from "react"
import Link from "next/link"
import { usePathname, useRouter } from "next/navigation"
import type { UserPrincipal } from "@workspace/api-client"
import { ConfirmDialog } from "@workspace/ui/components/confirm-dialog"
import {
  BarChart3,
  CreditCard,
  ExternalLink,
  LayoutDashboard,
  Link2,
  LogOut,
  MailWarning,
  Menu,
  Palette,
  Scissors,
  Settings,
  X,
} from "lucide-react"
import { AnimatePresence, motion } from "motion/react"
import { toast } from "sonner"

import { BrandLogo } from "@/components/brand-logo"
import { UpgradeDialog } from "@/components/shared/upgrade-dialog"
import { ThemeToggle } from "@/components/theme-toggle"
import { useAuthStore } from "@/features/auth/store/auth-store"
import { cn } from "@workspace/ui/lib/utils"

const NAV_ITEMS = [
  { href: "/dashboard", label: "Overview", icon: LayoutDashboard },
  { href: "/dashboard/links", label: "Bio Links", icon: Link2 },
  { href: "/dashboard/short-links", label: "Short Links", icon: Scissors },
  { href: "/dashboard/profile", label: "Appearance", icon: Palette },
  { href: "/dashboard/analytics", label: "Analytics", icon: BarChart3 },
  { href: "/dashboard/billing", label: "Plan & Billing", icon: CreditCard },
  { href: "/dashboard/settings", label: "Settings", icon: Settings },
]

export function DashboardShell({
  initialUser,
  children,
}: {
  initialUser: UserPrincipal
  children: React.ReactNode
}) {
  const pathname = usePathname()
  const router = useRouter()
  const storeUser = useAuthStore((s) => s.user)
  const setUser = useAuthStore((s) => s.setUser)
  const logout = useAuthStore((s) => s.logout)
  const [logoutOpen, setLogoutOpen] = React.useState(false)
  const [signingOut, setSigningOut] = React.useState(false)
  const [mobileNavOpen, setMobileNavOpen] = React.useState(false)

  // Close the mobile drawer whenever the route changes.
  React.useEffect(() => {
    setMobileNavOpen(false)
  }, [pathname])

  // Seed Zustand immediately with the server-verified user so child components
  // can read auth state with zero extra client round-trip or loading flash.
  React.useEffect(() => {
    setUser(initialUser)
  }, [initialUser, setUser])

  const user = storeUser ?? initialUser

  async function handleLogout() {
    setSigningOut(true)
    try {
      await logout()
      toast.success("Signed out")
      router.replace("/login")
      router.refresh()
    } catch {
      toast.error("Failed to sign out")
    } finally {
      setSigningOut(false)
      setLogoutOpen(false)
    }
  }

  return (
    <div className="flex min-h-screen bg-background">
      {/* Desktop Sidebar */}
      <aside className="sticky top-0 hidden h-screen w-64 shrink-0 flex-col border-r border-border/70 bg-card/50 px-4 py-5 backdrop-blur-xl lg:flex">
        <div className="px-2">
          <BrandLogo href="/dashboard" />
        </div>

        <nav className="mt-8 flex-1 space-y-1">
          {NAV_ITEMS.map((item) => {
            const active =
              item.href === "/dashboard"
                ? pathname === "/dashboard"
                : pathname.startsWith(item.href)
            return (
              <Link
                key={item.href}
                href={item.href}
                className={cn(
                  "relative flex items-center gap-3 rounded-xl px-3 py-2.5 text-sm font-medium transition-colors",
                  active
                    ? "text-foreground"
                    : "text-muted-foreground hover:bg-accent/60 hover:text-foreground",
                )}
              >
                {active ? (
                  <motion.span
                    layoutId="sidebar-active-pill"
                    className="absolute inset-0 -z-10 rounded-xl border border-border/70 bg-background shadow-xs"
                    transition={{ type: "spring", bounce: 0.18, duration: 0.35 }}
                  />
                ) : null}
                <item.icon className="h-4 w-4 shrink-0" />
                {item.label}
              </Link>
            )
          })}
        </nav>

        <div className="space-y-3 border-t border-border/70 pt-4">
          <Link
            href="/dashboard/billing"
            className="flex items-center justify-between rounded-xl border border-border/70 bg-muted/40 px-3 py-2 text-xs transition hover:bg-accent"
          >
            <span className="flex items-center gap-2">
              <span className="rounded bg-violet-500/15 px-1.5 py-0.5 font-mono text-[10px] font-semibold uppercase text-violet-700 dark:text-violet-300">
                {user.plan || "free"}
              </span>
              <span className="text-muted-foreground">Plan</span>
            </span>
            <span className="font-medium text-foreground">
              {(user.plan || "free") === "free" ? "Upgrade" : "Manage"}
            </span>
          </Link>

          <Link
            href={`/${user.username}`}
            target="_blank"
            className="flex items-center justify-between rounded-xl border border-border/70 bg-background/80 px-3 py-2 text-xs font-medium text-foreground transition hover:bg-accent"
          >
            <span className="truncate">/{user.username}</span>
            <ExternalLink className="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
          </Link>

          <div className="flex items-center justify-between gap-2 px-1">
            <div className="min-w-0">
              <p className="truncate text-xs font-medium text-foreground">
                @{user.username}
              </p>
              <p className="truncate text-[11px] text-muted-foreground">
                {user.email}
              </p>
            </div>
            <button
              type="button"
              onClick={() => setLogoutOpen(true)}
              title="Sign out"
              aria-label="Sign out"
              className="inline-flex h-8 w-8 shrink-0 cursor-pointer items-center justify-center rounded-lg text-muted-foreground transition hover:bg-accent hover:text-foreground"
            >
              <LogOut className="h-4 w-4" />
            </button>
          </div>
        </div>
      </aside>

      {/* Main Content */}
      <div className="flex min-w-0 flex-1 flex-col">
        <header className="sticky top-0 z-30 flex h-14 items-center justify-between border-b border-border/70 bg-background/75 px-4 backdrop-blur-xl sm:h-16 sm:px-8">
          <div className="flex items-center gap-3">
            <button
              type="button"
              onClick={() => setMobileNavOpen(true)}
              aria-label="Open navigation menu"
              className="inline-flex h-9 w-9 shrink-0 items-center justify-center rounded-xl border border-border/70 bg-card/80 text-foreground transition hover:bg-accent lg:hidden"
            >
              <Menu className="h-4 w-4" />
            </button>
            <div className="lg:hidden">
              <BrandLogo href="/dashboard" />
            </div>
            <span className="hidden text-xs text-muted-foreground lg:inline">
              Creator Studio
            </span>
          </div>

          <div className="flex items-center gap-2">
            <Link
              href={`/${user.username}`}
              target="_blank"
              className="hidden shrink-0 items-center gap-1.5 whitespace-nowrap rounded-xl border border-border/70 bg-card/80 px-3 py-1.5 text-xs font-medium text-foreground transition hover:bg-accent sm:inline-flex"
            >
              View bio
              <ExternalLink className="h-3 w-3 text-muted-foreground" />
            </Link>
            <ThemeToggle />
          </div>
        </header>

        {/* Collapsible Mobile Sidebar Drawer */}
        <AnimatePresence>
          {mobileNavOpen ? (
            <div className="fixed inset-0 z-50 lg:hidden">
              <motion.div
                initial={{ opacity: 0 }}
                animate={{ opacity: 1 }}
                exit={{ opacity: 0 }}
                transition={{ duration: 0.18 }}
                onClick={() => setMobileNavOpen(false)}
                className="fixed inset-0 bg-black/55 backdrop-blur-xs"
              />
              <motion.aside
                initial={{ x: "-100%" }}
                animate={{ x: 0 }}
                exit={{ x: "-100%" }}
                transition={{ type: "spring", stiffness: 360, damping: 34 }}
                className="fixed inset-y-0 left-0 flex w-72 max-w-[85vw] flex-col border-r border-border/70 bg-card px-4 py-5 shadow-2xl"
              >
                <div className="flex items-center justify-between px-2">
                  <BrandLogo href="/dashboard" />
                  <button
                    type="button"
                    onClick={() => setMobileNavOpen(false)}
                    aria-label="Close navigation menu"
                    className="inline-flex h-8 w-8 items-center justify-center rounded-lg text-muted-foreground transition hover:bg-accent hover:text-foreground"
                  >
                    <X className="h-4 w-4" />
                  </button>
                </div>

                <nav className="mt-7 flex-1 space-y-1 overflow-y-auto">
                  {NAV_ITEMS.map((item) => {
                    const active =
                      item.href === "/dashboard"
                        ? pathname === "/dashboard"
                        : pathname.startsWith(item.href)
                    return (
                      <Link
                        key={item.href}
                        href={item.href}
                        onClick={() => setMobileNavOpen(false)}
                        className={cn(
                          "flex items-center gap-3 rounded-xl px-3 py-2.5 text-sm font-medium transition-colors",
                          active
                            ? "border border-border/70 bg-background text-foreground shadow-xs"
                            : "text-muted-foreground hover:bg-accent/60 hover:text-foreground",
                        )}
                      >
                        <item.icon className="h-4 w-4 shrink-0" />
                        {item.label}
                      </Link>
                    )
                  })}
                </nav>

                <div className="space-y-3 border-t border-border/70 pt-4">
                  <Link
                    href="/dashboard/billing"
                    onClick={() => setMobileNavOpen(false)}
                    className="flex items-center justify-between rounded-xl border border-border/70 bg-muted/40 px-3 py-2 text-xs transition hover:bg-accent"
                  >
                    <span className="flex items-center gap-2">
                      <span className="rounded bg-violet-500/15 px-1.5 py-0.5 font-mono text-[10px] font-semibold uppercase text-violet-700 dark:text-violet-300">
                        {user.plan || "free"}
                      </span>
                      <span className="text-muted-foreground">Plan</span>
                    </span>
                    <span className="font-medium text-foreground">
                      {(user.plan || "free") === "free" ? "Upgrade" : "Manage"}
                    </span>
                  </Link>

                  <Link
                    href={`/${user.username}`}
                    target="_blank"
                    className="flex items-center justify-between rounded-xl border border-border/70 bg-background/80 px-3 py-2 text-xs font-medium text-foreground transition hover:bg-accent"
                  >
                    <span className="truncate">/{user.username}</span>
                    <ExternalLink className="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
                  </Link>

                  <div className="flex items-center justify-between gap-2 px-1">
                    <div className="min-w-0">
                      <p className="truncate text-xs font-medium text-foreground">
                        @{user.username}
                      </p>
                      <p className="truncate text-[11px] text-muted-foreground">
                        {user.email}
                      </p>
                    </div>
                    <button
                      type="button"
                      onClick={() => {
                        setMobileNavOpen(false)
                        setLogoutOpen(true)
                      }}
                      title="Sign out"
                      aria-label="Sign out"
                      className="inline-flex h-8 w-8 shrink-0 cursor-pointer items-center justify-center rounded-lg text-muted-foreground transition hover:bg-accent hover:text-foreground"
                    >
                      <LogOut className="h-4 w-4" />
                    </button>
                  </div>
                </div>
              </motion.aside>
            </div>
          ) : null}
        </AnimatePresence>

        <main className="mx-auto w-full max-w-6xl flex-1 px-4 py-5 sm:px-8 sm:py-8">
          {!user.email_verified ? (
            <div className="mb-6 flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-amber-500/30 bg-amber-500/10 px-4 py-3 text-xs text-amber-900 dark:text-amber-200">
              <div className="flex items-center gap-2.5">
                <MailWarning className="h-4 w-4 shrink-0 text-amber-600 dark:text-amber-400" />
                <span>
                  Please verify <span className="font-semibold">{user.email}</span>{" "}
                  to secure your BioLynq account.
                </span>
              </div>
              <Link
                href="/verify-email"
                className="inline-flex h-7 shrink-0 items-center rounded-lg bg-amber-600 px-3 text-xs font-semibold text-white transition hover:bg-amber-700"
              >
                Verify now
              </Link>
            </div>
          ) : null}
          {children}
        </main>
      </div>

      <ConfirmDialog
        open={logoutOpen}
        onOpenChange={setLogoutOpen}
        title="Sign out of BioLynq?"
        description="You'll need to sign in again to manage your bio page and links."
        confirmLabel="Sign out"
        variant="destructive"
        loading={signingOut}
        onConfirm={handleLogout}
      />
      <UpgradeDialog />
    </div>
  )
}
