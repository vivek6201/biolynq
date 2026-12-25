export type BioThemeId =
  | "midnight"
  | "minimal"
  | "sunset"
  | "emerald"
  | "neon"
  | "paper"
  | "bento"
  | "aura"
  | "noir"
  | "matcha"
  | "onepiece"
  | "doraemon"
  | "demonslayer"
  | "sakura"

export type BioThemeCategory = "creator" | "minimal" | "dark" | "anime"

export type BioBackdropKind = "aurora" | "mesh" | "dots" | "grid" | "checker"
export type BioDecorKind =
  | "splash"
  | "doodles"
  | "botanical"
  | "cyber"
  | "anime"

export interface BioThemePreset {
  id: BioThemeId
  name: string
  tagline: string
  category: BioThemeCategory
  swatch: string
  pageClass: string
  backgroundImage?: string
  backgroundOverlayClass?: string
  backdropKind: BioBackdropKind
  decorKind: BioDecorKind
  auroraA: string
  auroraB: string
  auroraC: string
  cardClass: string
  avatarRingClass: string
  avatarHaloClass?: string
  titleClass: string
  subtitleClass: string
  handlePillClass: string
  bioClass: string
  linkClass: string
  linkHoverClass: string
  linkRadiusClass: string
  linkIconClass: string
  shimmerClass: string
  badgeClass: string
  badgeShapeClass: string
  footerClass: string
  footerPillClass: string
  isDark: boolean
}
