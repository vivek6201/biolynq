import type { JsonObject } from "../../core/types";

/** Short link model. */
export interface ShortLink {
  id: string;
  user_id: string;
  code: string;
  target_url: string;
  is_custom_alias: boolean;
  is_active: boolean;
  deep_link_config: JsonObject;
  expires_at: string | null;
  click_count: number;
  created_at: string;
  updated_at: string;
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
