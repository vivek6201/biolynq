export type AnalyticsTargetType = "bio_link" | "short_link" | "profile_view";
export type LinkAnalyticsTargetType = "bio_link" | "short_link";

export interface AnalyticsQueryParams {
  from?: string;
  to?: string;
  include_bots?: boolean;
  limit?: number;
}

export interface SummaryStats {
  total_clicks: number;
  /** Sum of daily HyperLogLog unique visitor estimates across the selected range. */
  unique_visitors: number;
  bot_clicks: number;
}

export interface TimeSeriesPoint {
  date: string;
  total_clicks: number;
  unique_visitors: number;
  bot_clicks: number;
}

export interface AppSummaryStats {
  total_profile_views: number;
  total_bio_link_clicks: number;
  total_short_link_clicks: number;
  unique_visitors: number;
  bot_clicks: number;
}

export interface AppTimeSeriesPoint {
  date: string;
  total_profile_views: number;
  total_bio_link_clicks: number;
  total_short_link_clicks: number;
  unique_visitors: number;
  bot_clicks: number;
}

export interface BreakdownItem {
  value: string;
  count: number;
}

export interface Breakdowns {
  referrers: BreakdownItem[];
  devices: BreakdownItem[];
  os: BreakdownItem[];
  browsers: BreakdownItem[];
  countries: BreakdownItem[];
  cities: BreakdownItem[];
  utm_sources: BreakdownItem[];
  utm_mediums: BreakdownItem[];
  utm_campaigns: BreakdownItem[];
}

export interface TopLinkItem {
  target_type: AnalyticsTargetType;
  target_id: string;
  owner_user_id: string;
  total_clicks: number;
  unique_visitors: number;
  bot_clicks: number;
}

export interface TargetAnalyticsReport {
  target_type: AnalyticsTargetType;
  target_id: string;
  from: string;
  to: string;
  include_bots: boolean;
  summary: SummaryStats;
  time_series: TimeSeriesPoint[];
  breakdowns: Breakdowns;
}

export interface OwnerOverviewReport {
  from: string;
  to: string;
  include_bots: boolean;
  summary: SummaryStats;
  time_series: TimeSeriesPoint[];
  top_links: TopLinkItem[];
  breakdowns: Breakdowns;
}

export interface AppOverviewReport {
  from: string;
  to: string;
  include_bots: boolean;
  summary: AppSummaryStats;
  time_series: AppTimeSeriesPoint[];
  breakdowns: Breakdowns;
}

export interface TopLinksReport {
  from: string;
  to: string;
  top_links: TopLinkItem[];
}
