"use client"

import { ApiError } from "@workspace/api-client"
import { toast } from "sonner"

import { useAuthStore } from "@/features/auth/store/auth-store"

/** Core presets included on the Free plan (must match backend freeThemePresets). */
export const FREE_THEME_PRESETS = new Set([
  "midnight",
  "noir",
  "minimal",
  "paper",
  "sunset",
  "bento",
])

export function isPlanUpgradeError(err: unknown): err is ApiError {
  return err instanceof ApiError && err.code === "PLAN_UPGRADE_REQUIRED"
}

export function toastUpgradeRequired(message: string) {
  toast.error(message, {
    action: {
      label: "View plans",
      onClick: () => {
        window.location.href = "/pricing"
      },
    },
  })
}

/**
 * Reads the authenticated creator's dynamic DB-driven plan entitlements
 * from the auth store (populated by /v1/auth/me).
 */
export function useEntitlements() {
  const user = useAuthStore((s) => s.user)
  const entitlements = user?.entitlements
  const plan = user?.plan || entitlements?.plan || "free"

  function has(featureKey: string): boolean {
    return Boolean(entitlements?.features?.[featureKey]?.enabled)
  }

  function limit(featureKey: string): number {
    const entry = entitlements?.features?.[featureKey]
    if (!entry?.enabled || entry.limit === undefined || entry.limit === null) {
      return 0
    }
    return entry.limit
  }

  return {
    plan,
    entitlements,
    loaded: Boolean(entitlements),
    has,
    limit,
  }
}
