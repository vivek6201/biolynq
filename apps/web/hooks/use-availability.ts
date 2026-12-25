"use client"

import * as React from "react"
import useSWR from "swr"
import { api } from "@/lib/api"

function useDebouncedValue<T>(value: T, delayMs = 350): T {
  const [debounced, setDebounced] = React.useState(value)

  React.useEffect(() => {
    const t = setTimeout(() => setDebounced(value), delayMs)
    return () => clearTimeout(t)
  }, [value, delayMs])

  return debounced
}

/**
 * Debounces a username input and polls GET /v1/public/profiles/check-username via SWR.
 * Passing `currentUsername` marks the user's existing handle as unchanged/available.
 */
export function useUsernameAvailability(
  rawUsername: string,
  currentUsername?: string,
) {
  const normalized = rawUsername.trim().toLowerCase()
  const debounced = useDebouncedValue(normalized)

  const isUnchanged =
    Boolean(currentUsername) &&
    debounced === currentUsername?.trim().toLowerCase()
  const shouldFetch = debounced.length >= 3 && !isUnchanged

  const { data, isLoading, isValidating } = useSWR(
    shouldFetch ? (["check-username", debounced] as const) : null,
    ([, u]) => api.profile.checkUsername(u),
    {
      revalidateOnFocus: false,
      dedupingInterval: 1000,
    },
  )

  return {
    checking:
      (normalized !== debounced && normalized.length >= 3) ||
      isLoading ||
      isValidating,
    isUnchanged,
    available: isUnchanged ? true : data?.available,
    reason: isUnchanged ? undefined : data?.reason,
  }
}

/**
 * Debounces a short-link alias and polls GET /v1/s/check-alias via SWR.
 */
export function useAliasAvailability(rawAlias: string, enabled: boolean) {
  const normalized = rawAlias.trim()
  const debounced = useDebouncedValue(normalized)

  const shouldFetch = enabled && debounced.length >= 3

  const { data, isLoading, isValidating } = useSWR(
    shouldFetch ? (["check-alias", debounced] as const) : null,
    ([, code]) => api.shortener.checkAlias(code),
    {
      revalidateOnFocus: false,
      dedupingInterval: 1000,
    },
  )

  return {
    checking:
      (enabled && normalized !== debounced && normalized.length >= 3) ||
      isLoading ||
      isValidating,
    available: data?.available,
    reason: data?.reason,
  }
}
