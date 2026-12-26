import type { JsonObject } from "../../core/types";
import type { ShortLink } from "../shortener/shortener.types";

/** Bio link model. */
export interface BioLink {
  id: string;
  profile_id: string;
  short_link_id: string | null;
  short_link?: ShortLink | null;
  title: string;
  url: string;
  thumbnail_url: string;
  position: number;
  is_active: boolean;
  is_pinned: boolean;
  deep_link_config: JsonObject;
  click_count: number;
  created_at: string;
  updated_at: string;
}

export interface CreateBioLinkInput {
  title: string;
  url: string;
  thumbnail_url?: string;
  shorten?: boolean;
  alias?: string;
  is_pinned?: boolean;
  deep_link_config?: JsonObject;
}

export interface UpdateBioLinkInput {
  title?: string;
  url?: string;
  thumbnail_url?: string;
  shorten?: boolean;
  alias?: string;
  is_active?: boolean;
  is_pinned?: boolean;
  deep_link_config?: JsonObject;
}

export interface ReorderLinksInput {
  link_ids: string[];
}
