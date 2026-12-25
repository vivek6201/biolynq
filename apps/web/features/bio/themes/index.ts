import type { JsonObject } from "@workspace/api-client"
import { BIO_THEMES, BIO_THEME_LIST } from "./presets"
import type { BioThemeCategory, BioThemeId, BioThemePreset } from "./types"

export const BIO_THEME_CATEGORIES: { id: "all" | BioThemeCategory; label: string }[] = [
  { id: "all", label: "All" },
  { id: "anime", label: "Anime" },
  { id: "creator", label: "Creator" },
  { id: "minimal", label: "Minimal" },
  { id: "dark", label: "Dark & Glow" },
]

export function resolveBioTheme(themeConfig?: JsonObject | null): BioThemePreset {
  const raw = themeConfig?.preset
  if (typeof raw === "string" && raw in BIO_THEMES) {
    return BIO_THEMES[raw as BioThemeId]
  }
  return BIO_THEMES.midnight
}

export { BIO_THEMES, BIO_THEME_LIST }
export type {
  BioBackdropKind,
  BioDecorKind,
  BioThemeCategory,
  BioThemeId,
  BioThemePreset,
} from "./types"
