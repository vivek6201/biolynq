export type AdminRole = "viewer" | "moderator" | "admin" | "super_admin";

export interface AdminSummary {
  id: string;
  email: string;
  name: string;
  role: AdminRole;
  must_change_password?: boolean;
}

export interface AdminSessionResponse {
  admin: AdminSummary;
  expires_at: string;
}

export interface AdminPrincipal {
  admin_id: string;
  session_id: string;
  email: string;
  name: string;
  role: AdminRole;
  must_change_password?: boolean;
  expires_at: string;
}
