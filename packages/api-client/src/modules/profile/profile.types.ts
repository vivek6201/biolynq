import type { JsonObject } from "../../core/types";
import type { BioLink } from "../links/links.types";

/** Authenticated creator profile (matches GORM model JSON shape). */
export interface Profile {
  ID: string;
  UserID: string;
  Username: string;
  DisplayName: string;
  Bio: string;
  AvatarURL: string;
  ThemeConfig: JsonObject;
  IsPublished: boolean;
  BioLinks?: BioLink[];
  CreatedAt: string;
  UpdatedAt: string;
}

export interface UpdateProfileInput {
  username?: string;
  display_name?: string;
  bio?: string;
  avatar_url?: string;
  theme_config?: JsonObject;
  is_published?: boolean;
}

export interface UsernameAvailability {
  username: string;
  available: boolean;
  reason?: string;
}

export interface PublicBioLink {
  id: string;
  title: string;
  url: string;
  position: number;
  is_pinned: boolean;
  short_code?: string;
  deep_link_config?: JsonObject;
}

export interface PublicProfile {
  id: string;
  username: string;
  display_name: string;
  bio: string;
  avatar_url: string;
  theme_config: JsonObject;
  links: PublicBioLink[];
}
