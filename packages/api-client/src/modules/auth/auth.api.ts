import type { HttpClient } from "../../core/client";
import type {
  AuthSessionResponse,
  LoginInput,
  RegisterInput,
  UserPrincipal,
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
  };
}
