import type { JsonObject } from "../../core/types";
import type { BioLink } from "../links/links.types";

/** Authenticated creator profile. */
export interface Profile {
  id: string;
  user_id: string;
  username: string;
  display_name: string;
  bio: string;
  avatar_url: string;
  theme_config: JsonObject;
  is_published: boolean;
  bio_links?: BioLink[];
  created_at: string;
  updated_at: string;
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

export interface PublishedProfileEntry {
  username: string;
  updated_at: string;
}

export interface PublicBioLink {
  id: string;
  title: string;
  url: string;
  thumbnail_url?: string;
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
