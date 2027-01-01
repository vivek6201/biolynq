"use client"

import useSWR from "swr"
import type {
  AnalyticsQueryParams,
  LinkAnalyticsTargetType,
} from "@workspace/api-client"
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

export function useOwnerAnalytics(
  params?: AnalyticsQueryParams,
  enabled = true,
) {
  const key = enabled
    ? ([
        "owner-analytics",
        params?.from ?? "",
        params?.to ?? "",
        params?.include_bots ? "1" : "0",
        params?.limit ?? 10,
      ] as const)
    : null

  return useSWR(key, () => api.analytics.ownerOverview(params), {
    revalidateOnFocus: true,
    keepPreviousData: true,
  })
}

export function useProfileAnalytics(
  params?: AnalyticsQueryParams,
  enabled = true,
) {
  const key = enabled
    ? ([
        "profile-analytics",
        params?.from ?? "",
        params?.to ?? "",
        params?.include_bots ? "1" : "0",
        params?.limit ?? 8,
      ] as const)
    : null

  return useSWR(key, () => api.analytics.profileStats(params), {
    revalidateOnFocus: true,
    keepPreviousData: true,
  })
}

export function useLinkAnalytics(
  targetType: LinkAnalyticsTargetType,
  id: string,
  params?: AnalyticsQueryParams,
  enabled = true,
) {
  const key =
    id && enabled
      ? ([
          "link-analytics",
          targetType,
          id,
          params?.from ?? "",
          params?.to ?? "",
          params?.include_bots ? "1" : "0",
          params?.limit ?? 8,
        ] as const)
      : null

  return useSWR(key, () => api.analytics.linkStats(targetType, id, params), {
    revalidateOnFocus: true,
    keepPreviousData: true,
  })
}
