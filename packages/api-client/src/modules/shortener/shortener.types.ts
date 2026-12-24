import type { JsonObject } from "../../core/types";

/** Short link model (matches GORM model JSON shape). */
export interface ShortLink {
  ID: string;
  UserID: string;
  Code: string;
  TargetURL: string;
  IsCustomAlias: boolean;
  IsActive: boolean;
  DeepLinkConfig: JsonObject;
  ExpiresAt: string | null;
  ClickCount: number;
  CreatedAt: string;
  UpdatedAt: string;
}

export interface CreateShortLinkInput {
  target_url: string;
  alias?: string;
  deep_link_config?: JsonObject;
  expires_at?: string | null;
}

export interface UpdateShortLinkInput {
  target_url?: string;
  is_active?: boolean;
  deep_link_config?: JsonObject;
  expires_at?: string | null;
}

export interface AliasAvailability {
  code: string;
  available: boolean;
  reason?: string;
}
