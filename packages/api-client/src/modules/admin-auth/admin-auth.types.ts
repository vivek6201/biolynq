export type AdminRole = "admin" | "super_admin";

export interface AdminSummary {
  id: string;
  email: string;
  name: string;
  role: AdminRole;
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
  expires_at: string;
}
