import type { JsonObject } from "@workspace/api-client"
import { BIO_THEMES, BIO_THEME_LIST } from "./presets"
import type { BioThemeId, BioThemePreset } from "./types"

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
  BioThemeId,
  BioThemePreset,
} from "./types"
