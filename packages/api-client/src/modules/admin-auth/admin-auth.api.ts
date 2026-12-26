import type { HttpClient } from "../../core/client";
import type { LoginInput } from "../auth/auth.types";
import type { AdminPrincipal, AdminSessionResponse } from "./admin-auth.types";

export function createAdminAuthModule(http: HttpClient) {
  return {
    login: (input: LoginInput, signal?: AbortSignal) =>
      http.post<AdminSessionResponse>("/v1/admin/auth/login", input, {
        signal,
      }),

    logout: (signal?: AbortSignal) =>
      http.post<{ logged_out: boolean }>("/v1/admin/auth/logout", undefined, {
        signal,
      }),

    me: (signal?: AbortSignal) =>
      http.get<AdminPrincipal>("/v1/admin/auth/me", { signal }),

    changePassword: (
      input: { current_password: string; new_password: string },
      signal?: AbortSignal,
    ) =>
      http.post<{ updated: boolean }>(
        "/v1/admin/auth/change-password",
        input,
        { signal },
      ),
  };
}
