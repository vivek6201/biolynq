"use client"

import * as React from "react"
import { useRouter } from "next/navigation"
import { useAuthStore } from "@/stores/auth-store"

/**
 * Hydrates the Zustand auth store once and redirects to /login ONLY after
 * /v1/auth/me confirms the session is unauthenticated (safe under Strict Mode).
 */
export function useRequireAuth() {
  const router = useRouter()
  const user = useAuthStore((s) => s.user)
  const status = useAuthStore((s) => s.status)
  const hydrate = useAuthStore((s) => s.hydrate)
  const logout = useAuthStore((s) => s.logout)

  React.useEffect(() => {
    if (status === "idle") {
      void hydrate()
    } else if (status === "unauthenticated") {
      router.replace("/login")
    }
  }, [status, hydrate, router])

  return {
    user,
    status,
    isReady: status === "authenticated" && user !== null,
    logout,
  }
}
