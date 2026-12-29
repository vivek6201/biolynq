"use client"

import * as React from "react"
import Link from "next/link"
import { ArrowRight, LayoutDashboard } from "lucide-react"

import { useAuthStore } from "@/features/auth/store/auth-store"

export function LandingNavActions() {
  const status = useAuthStore((s) => s.status)
  const hydrate = useAuthStore((s) => s.hydrate)

  React.useEffect(() => {
    if (status === "idle") {
      void hydrate()
    }
  }, [status, hydrate])

  if (status === "authenticated") {
    return (
      <Link
        href="/dashboard"
        className="group inline-flex shrink-0 items-center gap-1.5 whitespace-nowrap rounded-full bg-foreground px-3.5 py-2 text-xs font-medium text-background shadow-sm transition hover:opacity-90 sm:px-4 sm:text-sm"
      >
        <LayoutDashboard className="h-3.5 w-3.5" />
        <span>Dashboard</span>
        <ArrowRight className="h-3.5 w-3.5 transition-transform group-hover:translate-x-0.5" />
      </Link>
    )
  }

  return (
    <>
      <Link
        href="/login"
        className="hidden shrink-0 whitespace-nowrap rounded-full px-3.5 py-2 text-sm font-medium text-foreground/80 transition hover:bg-accent hover:text-foreground sm:inline-flex"
      >
        Log in
      </Link>
      <Link
        href="/register"
        className="inline-flex shrink-0 items-center gap-1.5 whitespace-nowrap rounded-full bg-foreground px-3.5 py-2 text-xs font-medium text-background shadow-sm transition hover:opacity-90 sm:px-4 sm:text-sm"
      >
        Start free
      </Link>
    </>
  )
}
