export type UserStatus = "active" | "suspended";

export interface AuthUserSummary {
  id: string;
  email: string;
  status: UserStatus;
  username: string;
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
  expires_at: string;
}

export interface RegisterInput {
  email: string;
  password: string;
  username: string;
  display_name?: string;
}

export interface LoginInput {
  email: string;
  password: string;
}
