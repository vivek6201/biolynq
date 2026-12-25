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
        className="group inline-flex items-center gap-1.5 rounded-full bg-foreground px-4 py-2 text-sm font-medium text-background shadow-sm transition hover:opacity-90"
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
    </>
  )
}
