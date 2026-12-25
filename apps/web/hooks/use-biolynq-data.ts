"use client"

import useSWR from "swr"
import type { AnalyticsQueryParams } from "@workspace/api-client"
import { api } from "@/lib/api"

export function useMyProfile() {
  return useSWR("my-profile", () => api.profile.getMe(), {
    revalidateOnFocus: false,
  })
}

export function useBioLinks() {
  return useSWR("bio-links", () => api.links.list(), {
    revalidateOnFocus: false,
  })
}

export function useShortLinks() {
  return useSWR("short-links", () => api.shortener.list(), {
    revalidateOnFocus: false,
  })
}

export function useOwnerAnalytics(params?: AnalyticsQueryParams) {
  const key = [
    "owner-analytics",
    params?.from ?? "",
    params?.to ?? "",
    params?.include_bots ? "1" : "0",
    params?.limit ?? 10,
  ] as const

  return useSWR(key, () => api.analytics.ownerOverview(params), {
    revalidateOnFocus: false,
    keepPreviousData: true,
  })
}
