"use client"

import { create } from "zustand"
import type { UserPrincipal } from "@workspace/api-client"
import { api } from "@/lib/api"

type AuthStatus = "idle" | "loading" | "authenticated" | "unauthenticated"

interface AuthState {
  user: UserPrincipal | null
  status: AuthStatus
  setUser: (user: UserPrincipal | null) => void
  hydrate: (force?: boolean) => Promise<UserPrincipal | null>
  logout: () => Promise<void>
}

// Module-level in-flight promise so concurrent callers (e.g. React Strict Mode
// double-mount) await the SAME /v1/auth/me request instead of receiving null.
let inflightHydrate: Promise<UserPrincipal | null> | null = null

export const useAuthStore = create<AuthState>((set, get) => ({
  user: null,
  status: "idle",

  setUser: (user) =>
    set({
      user,
      status: user ? "authenticated" : "unauthenticated",
    }),

  hydrate: (force = false) => {
    if (!force && get().status === "authenticated" && get().user) {
      return Promise.resolve(get().user)
    }
    if (inflightHydrate) {
      return inflightHydrate
    }

    set({ status: "loading" })
    inflightHydrate = api.auth
      .me()
      .then((user) => {
        set({ user, status: "authenticated" })
        return user
      })
      .catch(() => {
        set({ user: null, status: "unauthenticated" })
        return null
      })
      .finally(() => {
        inflightHydrate = null
      })

    return inflightHydrate
  },

  logout: async () => {
    await api.auth.logout()
    set({ user: null, status: "unauthenticated" })
  },
}))
