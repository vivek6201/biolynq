export type UserStatus = "active" | "suspended";

export type UserPlan = string;

export interface FeatureValue {
  enabled: boolean;
  limit?: number; // -1 means unlimited
}

export interface PlanEntitlements {
  plan: UserPlan;
  features: Record<string, FeatureValue>;
}

export interface AuthUserSummary {
  id: string;
  email: string;
  status: UserStatus;
  username: string;
  email_verified: boolean;
  plan?: UserPlan;
}

export interface AuthSessionResponse {
  user: AuthUserSummary;
  expires_at: string;
}

export interface UserPrincipal {
  user_id: string;
  session_id: string;
  email: string;
  username: string;
  email_verified: boolean;
  plan: UserPlan;
  plan_expires_at?: string | null;
  entitlements: PlanEntitlements;
  expires_at: string;
}

export interface RegisterInput {
  email: string;
  password: string;
  username: string;
  display_name?: string;
  accepted_terms: boolean;
}

export interface LoginInput {
  email: string;
  password: string;
}

export interface UserSession {
  id: string;
  device_id: string;
  device_name: string;
  ip_address: string;
  user_agent: string;
  last_login: string;
  last_seen_at: string;
  expires_at: string;
  is_current: boolean;
}

export interface ChangePasswordInput {
  current_password: string;
  new_password: string;
}

export interface ChangePasswordResponse {
  changed: boolean;
  revoked_other_sessions: number;
}

export interface DeleteAccountInput {
  confirmation: string;
  reason: string;
}
