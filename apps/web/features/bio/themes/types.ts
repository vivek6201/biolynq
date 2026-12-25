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

export type BioBackdropKind = "aurora" | "mesh" | "dots" | "grid"
export type BioDecorKind = "splash" | "doodles" | "botanical" | "cyber"

export interface BioThemePreset {
  id: BioThemeId
  name: string
  tagline: string
  swatch: string
  pageClass: string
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
  bioClass: string
  linkClass: string
  linkHoverClass: string
  linkRadiusClass: string
  shimmerClass: string
  badgeClass: string
  footerClass: string
  footerPillClass: string
  isDark: boolean
}
