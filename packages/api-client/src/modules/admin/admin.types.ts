import type { AdminRole } from "../admin-auth/admin-auth.types";

export type UserAccountStatus = "active" | "suspended";
export type AdminLinkType = "bio_link" | "short_link";

export interface PaginatedResponse<T> {
  items: T[];
  page: number;
  limit: number;
  total: number;
}

export interface AdminUserRow {
  id: string;
  email: string;
  status: UserAccountStatus;
  status_reason?: string;
  plan: string;
  plan_expires_at: string | null;
  email_verified_at: string | null;
  username: string;
  display_name: string;
  bio_link_count: number;
  short_link_count: number;
  created_at: string;
}

export interface AdminUsersQuery {
  page?: number;
  limit?: number;
  q?: string;
  status?: "" | UserAccountStatus;
}

export interface AdminLinkRow {
  id: string;
  link_type: AdminLinkType;
  title: string;
  code: string;
  url: string;
  is_active: boolean;
  click_count: number;
  owner_user_id: string;
  owner_username: string;
  owner_email: string;
  created_at: string;
}

export interface AdminLinksQuery {
  page?: number;
  limit?: number;
  type?: "all" | AdminLinkType;
  status?: "all" | "active" | "disabled";
  q?: string;
}

export interface AdminAuditLog {
  id: string;
  admin_id: string;
  admin_email: string;
  action: string;
  target_type: string;
  target_id: string;
  metadata: Record<string, unknown>;
  ip_address: string;
  created_at: string;
}

export interface AdminAuditLogsQuery {
  page?: number;
  limit?: number;
  action?: string;
  target_type?: string;
}

export type AdminAccountStatus = "active" | "suspended";

export interface AdminAccount {
  id: string;
  email: string;
  name: string;
  role: AdminRole;
  status: AdminAccountStatus;
  last_login_at: string | null;
  created_at: string;
  updated_at: string;
}

export interface CreateAdminInput {
  email: string;
  name: string;
  password: string;
  role: AdminRole;
}

export interface UpdateAdminInput {
  name?: string;
  role?: AdminRole;
  status?: AdminAccountStatus;
}

export interface AdminUserDetailBioLink {
  id: string;
  title: string;
  url: string;
  is_active: boolean;
  is_pinned: boolean;
  click_count: number;
  created_at: string;
}

export interface AdminUserDetailShortLink {
  id: string;
  code: string;
  target_url: string;
  is_active: boolean;
  click_count: number;
  created_at: string;
}

export interface AdminUserDetail {
  user: AdminUserRow;
  bio: string;
  avatar_url: string;
  is_published: boolean;
  active_sessions: number;
  bio_links: AdminUserDetailBioLink[];
  short_links: AdminUserDetailShortLink[];
}

export type FeatureValueType = "boolean" | "limit";

export interface FeatureCatalogItem {
  key: string;
  name: string;
  description: string;
  value_type: FeatureValueType;
  category: string;
  is_available: boolean;
  created_at: string;
  updated_at: string;
}

export interface CreateFeatureInput {
  key: string;
  name: string;
  description?: string;
  value_type: FeatureValueType;
  category?: string;
  is_available: boolean;
}

export interface UpdateFeatureInput {
  name?: string;
  description?: string;
  value_type?: FeatureValueType;
  category?: string;
  is_available?: boolean;
}

export interface PlanFeatureRecord {
  plan_id: string;
  feature_key: string;
  enabled: boolean;
  limit_value?: number | null;
  feature?: FeatureCatalogItem;
}

export interface PlanRecord {
  id: string;
  slug: string;
  name: string;
  description: string;
  badge: string;
  price_monthly_inr: number; // rupees
  price_annual_inr: number; // rupees
  is_public: boolean;
  is_default: boolean;
  is_active: boolean;
  features: PlanFeatureRecord[];
  created_at: string;
  updated_at: string;
}

export interface PlanFeatureInput {
  feature_key: string;
  enabled: boolean;
  limit_value?: number | null;
}

export interface CreatePlanInput {
  slug: string;
  name: string;
  description?: string;
  badge?: string;
  price_monthly_inr: number;
  price_annual_inr: number;
  is_public: boolean;
  is_active: boolean;
  features: PlanFeatureInput[];
}

export interface UpdatePlanInput {
  name?: string;
  description?: string;
  badge?: string;
  price_monthly_inr?: number;
  price_annual_inr?: number;
  is_public?: boolean;
  is_active?: boolean;
  features?: PlanFeatureInput[];
}

export interface AssignUserPlanInput {
  plan_slug: string;
  expires_at?: string | null;
}
