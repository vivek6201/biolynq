import type { HttpClient } from "../../core/client";
import type {
  AnalyticsQueryParams,
  AppOverviewReport,
  LinkAnalyticsTargetType,
  OwnerOverviewReport,
  TargetAnalyticsReport,
  TopLinksReport,
} from "./analytics.types";

function toQuery(params?: AnalyticsQueryParams) {
  if (!params) return undefined;
  return {
    from: params.from,
    to: params.to,
    include_bots: params.include_bots,
    limit: params.limit,
  };
}

export function createAnalyticsModule(http: HttpClient) {
  return {
    ownerOverview: (params?: AnalyticsQueryParams, signal?: AbortSignal) =>
      http.get<OwnerOverviewReport>("/v1/analytics/overview", {
        query: toQuery(params),
        signal,
      }),

    profileStats: (params?: AnalyticsQueryParams, signal?: AbortSignal) =>
      http.get<TargetAnalyticsReport>("/v1/analytics/profile", {
        query: toQuery(params),
        signal,
      }),

    linkStats: (
      targetType: LinkAnalyticsTargetType,
      id: string,
      params?: AnalyticsQueryParams,
      signal?: AbortSignal,
    ) =>
      http.get<TargetAnalyticsReport>(
        `/v1/analytics/links/${encodeURIComponent(targetType)}/${encodeURIComponent(id)}`,
        {
          query: toQuery(params),
          signal,
        },
      ),

    adminOverview: (params?: AnalyticsQueryParams, signal?: AbortSignal) =>
      http.get<AppOverviewReport>("/v1/admin/analytics/overview", {
        query: toQuery(params),
        signal,
      }),

    adminTopLinks: (params?: AnalyticsQueryParams, signal?: AbortSignal) =>
      http.get<TopLinksReport>("/v1/admin/analytics/top-links", {
        query: toQuery(params),
        signal,
      }),
  };
}
