import type { HttpClient } from "../../core/client";
import type {
  AuthSessionResponse,
  ChangePasswordInput,
  ChangePasswordResponse,
  DeleteAccountInput,
  LoginInput,
  RegisterInput,
  UserPrincipal,
  UserSession,
} from "./auth.types";

export function createAuthModule(http: HttpClient) {
  return {
    register: (input: RegisterInput, signal?: AbortSignal) =>
      http.post<AuthSessionResponse>("/v1/auth/register", input, { signal }),

    login: (input: LoginInput, signal?: AbortSignal) =>
      http.post<AuthSessionResponse>("/v1/auth/login", input, { signal }),

    logout: (signal?: AbortSignal) =>
      http.post<{ logged_out: boolean }>("/v1/auth/logout", undefined, {
        signal,
      }),

    logoutAll: (signal?: AbortSignal) =>
      http.post<{ logged_out_all: boolean }>(
        "/v1/auth/logout-all",
        undefined,
        { signal },
      ),

    me: (signal?: AbortSignal) =>
      http.get<UserPrincipal>("/v1/auth/me", { signal }),

    listSessions: (signal?: AbortSignal) =>
      http.get<UserSession[]>("/v1/auth/sessions", { signal }),

    revokeSession: (id: string, signal?: AbortSignal) =>
      http.delete<{ revoked: boolean; session_id: string }>(
        `/v1/auth/sessions/${encodeURIComponent(id)}`,
        { signal },
      ),

    changePassword: (input: ChangePasswordInput, signal?: AbortSignal) =>
      http.post<ChangePasswordResponse>("/v1/auth/change-password", input, {
        signal,
      }),

    verifyEmail: (code: string, signal?: AbortSignal) =>
      http.post<{ verified: boolean }>(
        "/v1/auth/verify-email",
        { code },
        { signal },
      ),

    resendVerification: (signal?: AbortSignal) =>
      http.post<{ sent: boolean }>(
        "/v1/auth/resend-verification",
        undefined,
        { signal },
      ),

    requestOtp: (email: string, signal?: AbortSignal) =>
      http.post<{ sent: boolean }>(
        "/v1/auth/otp/request",
        { email },
        { signal },
      ),

    verifyOtp: (email: string, code: string, signal?: AbortSignal) =>
      http.post<AuthSessionResponse>(
        "/v1/auth/otp/verify",
        { email, code },
        { signal },
      ),

    forgotPassword: (email: string, signal?: AbortSignal) =>
      http.post<{ sent: boolean }>(
        "/v1/auth/forgot-password",
        { email },
        { signal },
      ),

    resetPassword: (
      input: { email: string; code: string; new_password: string },
      signal?: AbortSignal,
    ) =>
      http.post<{ reset: boolean }>("/v1/auth/reset-password", input, {
        signal,
      }),

    deleteAccount: (input: DeleteAccountInput, signal?: AbortSignal) =>
      http.request<{ deleted: boolean }>("DELETE", "/v1/auth/account", {
        body: input,
        signal,
      }),
  };
}
