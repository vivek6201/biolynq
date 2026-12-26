import type { HttpClient } from "../../core/client";
import type {
  AdminAccount,
  AdminAuditLog,
  AdminAuditLogsQuery,
  AdminLinkRow,
  AdminLinksQuery,
  AdminLinkType,
  AdminUserDetail,
  AdminUserRow,
  AdminUsersQuery,
  CreateAdminInput,
  PaginatedResponse,
  UpdateAdminInput,
  UserAccountStatus,
} from "./admin.types";

function toQuery(params: Record<string, string | number | undefined>) {
  const sp = new URLSearchParams();
  for (const [k, v] of Object.entries(params)) {
    if (v !== undefined && v !== "") sp.set(k, String(v));
  }
  const qs = sp.toString();
  return qs ? `?${qs}` : "";
}

export function createAdminModule(http: HttpClient) {
  return {
    listUsers: (query: AdminUsersQuery = {}, signal?: AbortSignal) =>
      http.get<PaginatedResponse<AdminUserRow>>(
        `/v1/admin/users${toQuery({
          page: query.page,
          limit: query.limit,
          q: query.q,
          status: query.status,
        })}`,
        { signal },
      ),

    getUser: (id: string, signal?: AbortSignal) =>
      http.get<AdminUserDetail>(
        `/v1/admin/users/${encodeURIComponent(id)}`,
        { signal },
      ),

    updateUserStatus: (
      id: string,
      input: { status: UserAccountStatus; reason?: string },
      signal?: AbortSignal,
    ) =>
      http.patch<{ id: string; status: UserAccountStatus }>(
        `/v1/admin/users/${encodeURIComponent(id)}/status`,
        input,
        { signal },
      ),

    listLinks: (query: AdminLinksQuery = {}, signal?: AbortSignal) =>
      http.get<PaginatedResponse<AdminLinkRow>>(
        `/v1/admin/links${toQuery({
          page: query.page,
          limit: query.limit,
          type: query.type,
          status: query.status,
          q: query.q,
        })}`,
        { signal },
      ),

    setLinkStatus: (
      type: AdminLinkType,
      id: string,
      input: { is_active: boolean; reason?: string },
      signal?: AbortSignal,
    ) =>
      http.patch<{ id: string; type: AdminLinkType; is_active: boolean }>(
        `/v1/admin/links/${encodeURIComponent(type)}/${encodeURIComponent(id)}/disable`,
        input,
        { signal },
      ),

    listAdmins: (signal?: AbortSignal) =>
      http.get<AdminAccount[]>("/v1/admin/admins", { signal }),

    createAdmin: (input: CreateAdminInput, signal?: AbortSignal) =>
      http.post<AdminAccount>("/v1/admin/admins", input, { signal }),

    updateAdmin: (
      id: string,
      input: UpdateAdminInput,
      signal?: AbortSignal,
    ) =>
      http.patch<AdminAccount>(
        `/v1/admin/admins/${encodeURIComponent(id)}`,
        input,
        { signal },
      ),

    listAuditLogs: (query: AdminAuditLogsQuery = {}, signal?: AbortSignal) =>
      http.get<PaginatedResponse<AdminAuditLog>>(
        `/v1/admin/audit-logs${toQuery({
          page: query.page,
          limit: query.limit,
          action: query.action,
          target_type: query.target_type,
        })}`,
        { signal },
      ),
  };
}
