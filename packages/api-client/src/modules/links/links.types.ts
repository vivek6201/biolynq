import type { JsonObject } from "../../core/types";
import type { ShortLink } from "../shortener/shortener.types";

/** Bio link model (matches GORM model JSON shape). */
export interface BioLink {
  ID: string;
  ProfileID: string;
  ShortLinkID: string | null;
  ShortLink?: ShortLink | null;
  Title: string;
  URL: string;
  Position: number;
  IsActive: boolean;
  DeepLinkConfig: JsonObject;
  ClickCount: number;
  CreatedAt: string;
  UpdatedAt: string;
}

export interface CreateBioLinkInput {
  title: string;
  url: string;
  shorten?: boolean;
  alias?: string;
  deep_link_config?: JsonObject;
}

export interface UpdateBioLinkInput {
  title?: string;
  url?: string;
  is_active?: boolean;
  deep_link_config?: JsonObject;
}

export interface ReorderLinksInput {
  link_ids: string[];
}
