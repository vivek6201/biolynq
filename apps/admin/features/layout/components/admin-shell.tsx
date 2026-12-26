"use client"

import * as React from "react"
import type { AdminPrincipal } from "@workspace/api-client"

import { BrandLogo } from "@/components/brand-logo"
import { ThemeToggle } from "@/components/theme-toggle"
import { AdminNavLinks } from "@/features/layout/components/admin-nav-links"
import { AdminSidebarFooter } from "@/features/layout/components/admin-sidebar-footer"

export function AdminShell({
  admin,
  children,
}: {
  admin: AdminPrincipal
  children: React.ReactNode
}) {
  return (
    <div className="flex min-h-screen bg-background">
      {/* Desktop Sidebar */}
      <aside className="sticky top-0 hidden h-screen w-64 shrink-0 flex-col border-r border-border/70 bg-card/50 px-4 py-5 backdrop-blur-xl md:flex">
        <div className="px-2">
          <BrandLogo href="/" />
        </div>

        <AdminNavLinks variant="sidebar" role={admin.role} />
        <AdminSidebarFooter admin={admin} />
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

          <ThemeToggle />
        </header>

        <AdminNavLinks variant="mobile" role={admin.role} />

        <main className="mx-auto w-full max-w-6xl flex-1 px-4 py-8 sm:px-8">
          {children}
        </main>
      </div>
    </div>
  )
}
