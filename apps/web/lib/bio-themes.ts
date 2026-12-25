import type { JsonObject } from "@workspace/api-client"

export type BioThemeId =
  | "midnight"
  | "minimal"
  | "sunset"
  | "emerald"
  | "neon"
  | "paper"

export interface BioThemePreset {
  id: BioThemeId
  name: string
  tagline: string
  swatch: string
  pageClass: string
  auroraA: string
  auroraB: string
  cardClass: string
  avatarRingClass: string
  titleClass: string
  subtitleClass: string
  bioClass: string
  linkClass: string
  linkHoverClass: string
  badgeClass: string
  footerClass: string
  isDark: boolean
}

export const BIO_THEMES: Record<BioThemeId, BioThemePreset> = {
  midnight: {
    id: "midnight",
    name: "Midnight Glass",
    tagline: "Obsidian aurora with frosted cards",
    swatch: "from-slate-950 via-indigo-950 to-violet-900",
    pageClass: "bg-[#070912] text-white",
    auroraA: "bg-indigo-500/25",
    auroraB: "bg-violet-500/20",
    cardClass: "bg-white/[0.04] border-white/10 backdrop-blur-xl",
    avatarRingClass: "ring-2 ring-indigo-400/50 shadow-[0_0_40px_rgba(99,102,241,0.35)]",
    titleClass: "text-white font-semibold tracking-tight",
    subtitleClass: "text-indigo-200/80",
    bioClass: "text-slate-300",
    linkClass:
      "bg-white/[0.06] border border-white/12 text-white backdrop-blur-md shadow-sm",
    linkHoverClass:
      "hover:bg-white/[0.12] hover:border-indigo-400/40 hover:shadow-[0_0_24px_rgba(99,102,241,0.25)]",
    badgeClass: "bg-indigo-500/20 text-indigo-200 border border-indigo-400/25",
    footerClass: "text-slate-400",
    isDark: true,
  },
  minimal: {
    id: "minimal",
    name: "Alabaster Minimal",
    tagline: "Editorial off-white & crisp borders",
    swatch: "from-zinc-50 via-white to-zinc-200",
    pageClass: "bg-[#fafafa] text-zinc-950",
    auroraA: "bg-zinc-300/40",
    auroraB: "bg-stone-200/50",
    cardClass: "bg-white/90 border-zinc-200/80 backdrop-blur-md",
    avatarRingClass: "ring-2 ring-zinc-900/10 shadow-lg",
    titleClass: "text-zinc-950 font-semibold tracking-tight",
    subtitleClass: "text-zinc-500",
    bioClass: "text-zinc-600",
    linkClass: "bg-white border border-zinc-200 text-zinc-900 shadow-[0_1px_2px_rgba(0,0,0,0.04)]",
    linkHoverClass: "hover:border-zinc-900 hover:shadow-[0_8px_24px_rgba(0,0,0,0.06)]",
    badgeClass: "bg-zinc-100 text-zinc-600 border border-zinc-200",
    footerClass: "text-zinc-400",
    isDark: false,
  },
  sunset: {
    id: "sunset",
    name: "Sunset Glow",
    tagline: "Warm coral, amber & rose haze",
    swatch: "from-rose-400 via-orange-300 to-amber-200",
    pageClass: "bg-gradient-to-br from-[#2b102f] via-[#5c1d45] to-[#b84a39] text-white",
    auroraA: "bg-amber-400/25",
    auroraB: "bg-rose-400/30",
    cardClass: "bg-white/10 border-white/20 backdrop-blur-xl",
    avatarRingClass: "ring-2 ring-amber-200/60 shadow-[0_0_36px_rgba(251,146,60,0.4)]",
    titleClass: "text-white font-semibold tracking-tight",
    subtitleClass: "text-amber-100/90",
    bioClass: "text-rose-50/90",
    linkClass: "bg-white/15 border border-white/25 text-white backdrop-blur-md",
    linkHoverClass: "hover:bg-white/25 hover:border-amber-200/60",
    badgeClass: "bg-amber-300/20 text-amber-100 border border-amber-200/30",
    footerClass: "text-rose-100/70",
    isDark: true,
  },
  emerald: {
    id: "emerald",
    name: "Emerald Mist",
    tagline: "Calm forest sage & organic pills",
    swatch: "from-emerald-50 via-teal-100 to-emerald-200",
    pageClass: "bg-gradient-to-b from-[#effaf5] via-[#f6fbf9] to-[#e4f3ec] text-emerald-950",
    auroraA: "bg-emerald-300/35",
    auroraB: "bg-teal-300/30",
    cardClass: "bg-white/75 border-emerald-900/10 backdrop-blur-lg",
    avatarRingClass: "ring-2 ring-emerald-600/25 shadow-md",
    titleClass: "text-emerald-950 font-semibold tracking-tight",
    subtitleClass: "text-emerald-700/80",
    bioClass: "text-emerald-900/75",
    linkClass: "bg-white/90 border border-emerald-900/10 text-emerald-950 shadow-sm",
    linkHoverClass: "hover:bg-emerald-900 hover:text-white hover:border-emerald-900",
    badgeClass: "bg-emerald-100 text-emerald-800 border border-emerald-200",
    footerClass: "text-emerald-800/50",
    isDark: false,
  },
  neon: {
    id: "neon",
    name: "Cyber Neon",
    tagline: "Dark slate with cyan-violet glow",
    swatch: "from-slate-950 via-cyan-950 to-fuchsia-950",
    pageClass: "bg-[#05070e] text-cyan-50",
    auroraA: "bg-cyan-500/20",
    auroraB: "bg-fuchsia-500/20",
    cardClass: "bg-slate-950/60 border-cyan-400/20 backdrop-blur-xl",
    avatarRingClass: "ring-2 ring-cyan-400/70 shadow-[0_0_32px_rgba(34,211,238,0.45)]",
    titleClass: "text-white font-bold tracking-tight",
    subtitleClass: "text-cyan-300",
    bioClass: "text-slate-300",
    linkClass:
      "bg-slate-900/70 border border-cyan-400/25 text-cyan-50 backdrop-blur-md",
    linkHoverClass:
      "hover:border-fuchsia-400/60 hover:shadow-[0_0_24px_rgba(232,121,249,0.3)]",
    badgeClass: "bg-cyan-500/15 text-cyan-200 border border-cyan-400/30",
    footerClass: "text-slate-500",
    isDark: true,
  },
  paper: {
    id: "paper",
    name: "Paper Ink",
    tagline: "Warm cream stationery & crisp offset",
    swatch: "from-amber-50 via-stone-100 to-orange-50",
    pageClass: "bg-[#f6f1e7] text-stone-900",
    auroraA: "bg-amber-200/40",
    auroraB: "bg-orange-100/50",
    cardClass: "bg-[#fffdf8] border-stone-900/15",
    avatarRingClass: "ring-2 ring-stone-900 shadow-[4px_4px_0_#1c1917]",
    titleClass: "text-stone-900 font-bold tracking-tight",
    subtitleClass: "text-stone-600 font-mono",
    bioClass: "text-stone-700",
    linkClass:
      "bg-[#fffdf8] border-2 border-stone-900 text-stone-900 shadow-[4px_4px_0_#1c1917]",
    linkHoverClass:
      "hover:-translate-x-0.5 hover:-translate-y-0.5 hover:shadow-[6px_6px_0_#1c1917]",
    badgeClass: "bg-amber-200/80 text-stone-900 border border-stone-900/20",
    footerClass: "text-stone-500",
    isDark: false,
  },
}

export const BIO_THEME_LIST = Object.values(BIO_THEMES)

export function resolveBioTheme(themeConfig?: JsonObject | null): BioThemePreset {
  const raw = themeConfig?.preset
  if (typeof raw === "string" && raw in BIO_THEMES) {
    return BIO_THEMES[raw as BioThemeId]
  }
  return BIO_THEMES.midnight
}
