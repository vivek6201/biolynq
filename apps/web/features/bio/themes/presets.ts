import type { BioThemeId, BioThemePreset } from "./types"

export const BIO_THEMES: Record<BioThemeId, BioThemePreset> = {
  // ── Dark & Glow ───────────────────────────────────────────────────────────
  midnight: {
    id: "midnight",
    name: "Midnight Glass",
    tagline: "Obsidian aurora with frosted cards",
    category: "dark",
    swatch: "from-slate-950 via-indigo-950 to-violet-900",
    pageClass: "bg-[#070912] text-white",
    backdropKind: "aurora",
    decorKind: "cyber",
    auroraA: "bg-indigo-500/30",
    auroraB: "bg-violet-500/25",
    auroraC: "bg-fuchsia-500/15",
    cardClass: "bg-white/[0.04] border-white/10 backdrop-blur-xl",
    avatarRingClass:
      "ring-2 ring-indigo-400/50 shadow-[0_0_40px_rgba(99,102,241,0.35)]",
    avatarHaloClass: "from-indigo-500 via-violet-500 to-fuchsia-500",
    titleClass: "text-white font-semibold tracking-tight",
    subtitleClass: "text-indigo-200/90 font-medium",
    handlePillClass:
      "rounded-full border border-indigo-400/25 bg-indigo-500/12 px-3 py-0.5 backdrop-blur-md",
    bioClass: "text-slate-300",
    linkClass:
      "bg-white/[0.06] border border-white/12 text-white backdrop-blur-md shadow-sm",
    linkHoverClass:
      "hover:bg-white/[0.12] hover:border-indigo-400/45 hover:shadow-[0_12px_32px_rgba(99,102,241,0.28)]",
    linkRadiusClass: "rounded-2xl",
    linkIconClass:
      "rounded-xl bg-white/10 text-indigo-200 group-hover:bg-indigo-500 group-hover:text-white",
    shimmerClass: "via-white/20",
    badgeClass:
      "bg-indigo-500/20 text-indigo-200 border border-indigo-400/30 backdrop-blur-md",
    badgeShapeClass: "rounded-full",
    footerClass: "text-slate-300",
    footerPillClass: "bg-white/[0.06] border border-white/12 backdrop-blur-md",
    isDark: true,
  },
  noir: {
    id: "noir",
    name: "Editorial Noir",
    tagline: "Pitch-black luxury & hairline silver",
    category: "dark",
    swatch: "from-black via-zinc-900 to-zinc-800",
    pageClass: "bg-[#050505] text-zinc-50",
    backdropKind: "grid",
    decorKind: "cyber",
    auroraA: "bg-zinc-600/15",
    auroraB: "bg-white/5",
    auroraC: "bg-zinc-500/10",
    cardClass: "bg-zinc-950/80 border-white/12 backdrop-blur-md",
    avatarRingClass:
      "ring-1 ring-white/35 shadow-[0_0_40px_rgba(255,255,255,0.08)]",
    titleClass: "text-white font-light uppercase tracking-[0.2em]",
    subtitleClass: "text-zinc-300 font-mono uppercase tracking-[0.18em]",
    handlePillClass:
      "rounded-sm border border-white/20 bg-white/[0.03] px-3 py-0.5 text-[10px]",
    bioClass: "text-zinc-400 tracking-wide",
    linkClass: "bg-zinc-950/90 border border-white/18 text-zinc-100",
    linkHoverClass:
      "hover:bg-white hover:text-black hover:border-white hover:shadow-[0_10px_30px_rgba(255,255,255,0.16)]",
    linkRadiusClass: "rounded-none",
    linkIconClass:
      "rounded-none border border-white/20 text-zinc-300 group-hover:border-black/20 group-hover:text-black",
    shimmerClass: "via-white/25",
    badgeClass:
      "bg-transparent text-zinc-200 border border-white/25 uppercase tracking-widest text-[10px]",
    badgeShapeClass: "rounded-sm",
    footerClass: "text-zinc-400",
    footerPillClass: "bg-zinc-950 border border-white/15",
    isDark: true,
  },
  neon: {
    id: "neon",
    name: "Cyber Neon",
    tagline: "Dark slate with cyan-violet glow",
    category: "dark",
    swatch: "from-slate-950 via-cyan-950 to-fuchsia-950",
    pageClass: "bg-[#05070e] text-cyan-50",
    backdropKind: "grid",
    decorKind: "cyber",
    auroraA: "bg-cyan-500/25",
    auroraB: "bg-fuchsia-500/22",
    auroraC: "bg-blue-500/18",
    cardClass: "bg-slate-950/60 border-cyan-400/20 backdrop-blur-xl",
    avatarRingClass:
      "ring-2 ring-cyan-400/75 shadow-[0_0_32px_rgba(34,211,238,0.5)]",
    avatarHaloClass: "from-cyan-400 via-blue-500 to-fuchsia-500",
    titleClass:
      "text-cyan-50 font-black uppercase tracking-[0.06em] drop-shadow-[0_0_16px_rgba(34,211,238,0.5)]",
    subtitleClass: "text-cyan-300 font-mono",
    handlePillClass:
      "rounded-md border border-cyan-400/40 bg-cyan-500/10 px-3 py-0.5 shadow-[0_0_12px_rgba(34,211,238,0.2)]",
    bioClass: "text-slate-300",
    linkClass:
      "bg-slate-900/75 border border-cyan-400/35 text-cyan-50 backdrop-blur-md shadow-[0_0_16px_rgba(34,211,238,0.08)]",
    linkHoverClass:
      "hover:border-fuchsia-400/80 hover:bg-fuchsia-950/40 hover:shadow-[0_0_28px_rgba(232,121,249,0.38)]",
    linkRadiusClass: "rounded-xl",
    linkIconClass:
      "rounded-lg bg-cyan-400/15 text-cyan-300 group-hover:bg-fuchsia-500/30 group-hover:text-fuchsia-200",
    shimmerClass: "via-cyan-300/30",
    badgeClass:
      "bg-cyan-500/15 text-cyan-200 border border-cyan-400/40 font-mono",
    badgeShapeClass: "rounded-md",
    footerClass: "text-cyan-200/80",
    footerPillClass: "bg-slate-900/70 border border-cyan-400/25 backdrop-blur-md",
    isDark: true,
  },

  // ── Creator ───────────────────────────────────────────────────────────────
  aura: {
    id: "aura",
    name: "Peach Aura",
    tagline: "Holographic mesh & dreamy glass pills",
    category: "creator",
    swatch: "from-orange-200 via-rose-200 to-violet-300",
    pageClass:
      "bg-linear-to-br from-[#ffe6d5] via-[#ffd6e7] to-[#d9d4ff] text-zinc-900",
    backdropKind: "mesh",
    decorKind: "splash",
    auroraA: "bg-amber-300/45",
    auroraB: "bg-pink-400/35",
    auroraC: "bg-sky-300/40",
    cardClass: "bg-white/55 border-white/70 backdrop-blur-xl",
    avatarRingClass:
      "ring-2 ring-white/95 shadow-[0_12px_32px_rgba(244,114,182,0.32)]",
    avatarHaloClass: "from-amber-400 via-rose-400 to-violet-500",
    titleClass: "text-zinc-900 font-bold tracking-tight",
    subtitleClass: "text-rose-700 font-medium",
    handlePillClass:
      "rounded-full border border-white/90 bg-white/60 px-3 py-0.5 backdrop-blur-md shadow-xs",
    bioClass: "text-zinc-700",
    linkClass:
      "bg-white/70 border border-white/85 text-zinc-900 backdrop-blur-lg shadow-[0_8px_24px_rgba(236,72,153,0.08)]",
    linkHoverClass:
      "hover:bg-white/95 hover:shadow-[0_16px_36px_rgba(167,139,250,0.28)]",
    linkRadiusClass: "rounded-full",
    linkIconClass:
      "rounded-full bg-rose-100/90 text-rose-600 group-hover:bg-violet-500 group-hover:text-white",
    shimmerClass: "via-white/85",
    badgeClass:
      "bg-white/70 text-rose-700 border border-white/90 shadow-xs backdrop-blur-md",
    badgeShapeClass: "rounded-full",
    footerClass: "text-zinc-700",
    footerPillClass: "bg-white/60 border border-white/80 backdrop-blur-md",
    isDark: false,
  },
  bento: {
    id: "bento",
    name: "Lavender Bento",
    tagline: "Soft lilac creator kit & floating pills",
    category: "creator",
    swatch: "from-violet-100 via-purple-200 to-fuchsia-100",
    pageClass:
      "bg-linear-to-b from-[#f3eeff] via-[#ebe4ff] to-[#f8f5ff] text-violet-950",
    backdropKind: "mesh",
    decorKind: "splash",
    auroraA: "bg-violet-400/25",
    auroraB: "bg-fuchsia-300/30",
    auroraC: "bg-indigo-300/25",
    cardClass: "bg-white/80 border-violet-200/80 backdrop-blur-xl",
    avatarRingClass:
      "ring-2 ring-violet-400/45 shadow-[0_10px_28px_rgba(124,58,237,0.22)]",
    avatarHaloClass: "from-violet-500 via-fuchsia-400 to-indigo-400",
    titleClass: "text-violet-950 font-bold tracking-tight",
    subtitleClass: "text-violet-700 font-medium",
    handlePillClass:
      "rounded-xl border border-violet-200 bg-white/85 px-3 py-0.5 shadow-xs",
    bioClass: "text-violet-900/75",
    linkClass:
      "bg-white/95 border border-violet-200/90 text-violet-950 shadow-[0_4px_16px_rgba(124,58,237,0.08)]",
    linkHoverClass:
      "hover:border-violet-500 hover:bg-violet-600 hover:text-white hover:shadow-[0_14px_30px_rgba(124,58,237,0.25)]",
    linkRadiusClass: "rounded-3xl",
    linkIconClass:
      "rounded-2xl bg-violet-100 text-violet-700 group-hover:bg-white/20 group-hover:text-white",
    shimmerClass: "via-violet-300/35",
    badgeClass: "bg-violet-100 text-violet-800 border border-violet-200/90",
    badgeShapeClass: "rounded-xl",
    footerClass: "text-violet-700",
    footerPillClass: "bg-white/80 border border-violet-200/80 backdrop-blur-md",
    isDark: false,
  },
  sunset: {
    id: "sunset",
    name: "Sunset Glow",
    tagline: "Warm coral, amber & rose haze",
    category: "creator",
    swatch: "from-rose-400 via-orange-300 to-amber-200",
    pageClass:
      "bg-linear-to-br from-[#2b102f] via-[#5c1d45] to-[#b84a39] text-white",
    backdropKind: "mesh",
    decorKind: "splash",
    auroraA: "bg-amber-400/30",
    auroraB: "bg-rose-400/35",
    auroraC: "bg-orange-400/20",
    cardClass: "bg-white/10 border-white/20 backdrop-blur-xl",
    avatarRingClass:
      "ring-2 ring-amber-200/70 shadow-[0_0_36px_rgba(251,146,60,0.45)]",
    avatarHaloClass: "from-amber-300 via-rose-400 to-fuchsia-500",
    titleClass: "text-white font-bold tracking-tight drop-shadow-xs",
    subtitleClass: "text-amber-100 font-medium",
    handlePillClass:
      "rounded-full border border-amber-200/35 bg-white/12 px-3 py-0.5 backdrop-blur-md",
    bioClass: "text-rose-50/90",
    linkClass: "bg-white/15 border border-white/25 text-white backdrop-blur-md",
    linkHoverClass:
      "hover:bg-white/28 hover:border-amber-200/75 hover:shadow-[0_12px_30px_rgba(251,146,60,0.3)]",
    linkRadiusClass: "rounded-full",
    linkIconClass:
      "rounded-full bg-amber-300/25 text-amber-100 group-hover:bg-amber-300 group-hover:text-rose-950",
    shimmerClass: "via-amber-100/35",
    badgeClass:
      "bg-amber-300/20 text-amber-100 border border-amber-200/35 backdrop-blur-md",
    badgeShapeClass: "rounded-full",
    footerClass: "text-rose-100/90",
    footerPillClass: "bg-white/12 border border-white/20 backdrop-blur-md",
    isDark: true,
  },
  emerald: {
    id: "emerald",
    name: "Emerald Mist",
    tagline: "Calm forest sage & botanical leaves",
    category: "creator",
    swatch: "from-emerald-50 via-teal-100 to-emerald-200",
    pageClass:
      "bg-linear-to-b from-[#effaf5] via-[#f6fbf9] to-[#e4f3ec] text-emerald-950",
    backdropKind: "aurora",
    decorKind: "botanical",
    auroraA: "bg-emerald-300/35",
    auroraB: "bg-teal-300/30",
    auroraC: "bg-lime-200/25",
    cardClass: "bg-white/75 border-emerald-900/10 backdrop-blur-lg",
    avatarRingClass: "ring-2 ring-emerald-600/30 shadow-md",
    avatarHaloClass: "from-emerald-400 via-teal-400 to-lime-400",
    titleClass: "text-emerald-950 font-semibold tracking-tight",
    subtitleClass: "text-emerald-800 font-medium",
    handlePillClass:
      "rounded-full border border-emerald-700/15 bg-white/75 px-3 py-0.5",
    bioClass: "text-emerald-900/75",
    linkClass:
      "bg-white/90 border border-emerald-900/12 text-emerald-950 shadow-sm",
    linkHoverClass:
      "hover:bg-emerald-900 hover:text-white hover:border-emerald-900 hover:shadow-[0_12px_28px_rgba(6,78,59,0.22)]",
    linkRadiusClass: "rounded-full",
    linkIconClass:
      "rounded-full bg-emerald-100 text-emerald-800 group-hover:bg-white/20 group-hover:text-white",
    shimmerClass: "via-emerald-300/30",
    badgeClass: "bg-emerald-100 text-emerald-900 border border-emerald-300/60",
    badgeShapeClass: "rounded-full",
    footerClass: "text-emerald-800",
    footerPillClass: "bg-white/80 border border-emerald-900/10 backdrop-blur-md",
    isDark: false,
  },

  // ── Minimal ───────────────────────────────────────────────────────────────
  minimal: {
    id: "minimal",
    name: "Alabaster Air",
    tagline: "Editorial off-white & crisp hairlines",
    category: "minimal",
    swatch: "from-zinc-50 via-white to-zinc-200",
    pageClass: "bg-[#fafafa] text-zinc-950",
    backdropKind: "dots",
    decorKind: "doodles",
    auroraA: "bg-zinc-300/35",
    auroraB: "bg-stone-200/40",
    auroraC: "bg-zinc-200/25",
    cardClass: "bg-white/90 border-zinc-200/80 backdrop-blur-md",
    avatarRingClass: "ring-2 ring-zinc-900/12 shadow-lg",
    titleClass: "text-zinc-950 font-semibold tracking-tight",
    subtitleClass: "text-zinc-600 font-medium",
    handlePillClass:
      "rounded-full border border-zinc-200 bg-white px-3 py-0.5 shadow-xs",
    bioClass: "text-zinc-600",
    linkClass:
      "bg-white border border-zinc-200 text-zinc-900 shadow-[0_1px_3px_rgba(0,0,0,0.04)]",
    linkHoverClass:
      "hover:border-zinc-900 hover:bg-zinc-950 hover:text-white hover:shadow-[0_12px_28px_rgba(0,0,0,0.12)]",
    linkRadiusClass: "rounded-full",
    linkIconClass:
      "rounded-full bg-zinc-100 text-zinc-700 group-hover:bg-white/20 group-hover:text-white",
    shimmerClass: "via-zinc-400/20",
    badgeClass: "bg-zinc-100 text-zinc-700 border border-zinc-200",
    badgeShapeClass: "rounded-full",
    footerClass: "text-zinc-600",
    footerPillClass: "bg-white border border-zinc-200 shadow-xs",
    isDark: false,
  },
  matcha: {
    id: "matcha",
    name: "Matcha Studio",
    tagline: "Kyoto sage cream & tactile offset",
    category: "minimal",
    swatch: "from-[#e9f0dc] via-[#d7e5be] to-[#f4f1e6]",
    pageClass: "bg-[#f2f0e6] text-[#28331c]",
    backdropKind: "dots",
    decorKind: "doodles",
    auroraA: "bg-[#b7cc94]/35",
    auroraB: "bg-[#dce7c5]/40",
    auroraC: "bg-[#e9dec2]/35",
    cardClass: "bg-[#fbfaf5] border-[#28331c]/20",
    avatarRingClass: "ring-2 ring-[#28331c] shadow-[4px_4px_0_#28331c]",
    titleClass: "text-[#28331c] font-bold tracking-tight",
    subtitleClass: "text-[#28331c] font-mono",
    handlePillClass:
      "rounded-full border-2 border-[#28331c] bg-[#fbfaf5] px-3 py-0.5 shadow-[2px_2px_0_#28331c]",
    bioClass: "text-[#445136]",
    linkClass:
      "bg-[#d9e5c2] border-2 border-[#28331c] text-[#1f2915] shadow-[4px_4px_0_#28331c]",
    linkHoverClass:
      "hover:-translate-x-0.5 hover:-translate-y-0.5 hover:bg-[#c8da9e] hover:shadow-[6px_6px_0_#28331c]",
    linkRadiusClass: "rounded-full",
    linkIconClass:
      "rounded-full bg-[#28331c] text-[#f2f0e6] group-hover:scale-105",
    shimmerClass: "via-white/50",
    badgeClass:
      "bg-[#fbfaf5] text-[#28331c] border-2 border-[#28331c] font-mono shadow-[2px_2px_0_#28331c]",
    badgeShapeClass: "rounded-full",
    footerClass: "text-[#3d4d2a]",
    footerPillClass: "bg-[#fbfaf5] border border-[#28331c]/25",
    isDark: false,
  },
  paper: {
    id: "paper",
    name: "Paper Ink",
    tagline: "Warm cream stationery & crisp offset",
    category: "minimal",
    swatch: "from-amber-50 via-stone-100 to-orange-50",
    pageClass: "bg-[#f6f1e7] text-stone-900",
    backdropKind: "dots",
    decorKind: "doodles",
    auroraA: "bg-amber-200/40",
    auroraB: "bg-orange-100/50",
    auroraC: "bg-stone-200/35",
    cardClass: "bg-[#fffdf8] border-stone-900/15",
    avatarRingClass: "ring-2 ring-stone-900 shadow-[4px_4px_0_#1c1917]",
    titleClass: "text-stone-900 font-black tracking-tight",
    subtitleClass: "text-stone-900 font-mono",
    handlePillClass:
      "rounded-md border-2 border-stone-900 bg-amber-200 px-3 py-0.5 shadow-[2px_2px_0_#1c1917]",
    bioClass: "text-stone-700",
    linkClass:
      "bg-[#fffdf8] border-2 border-stone-900 text-stone-900 shadow-[4px_4px_0_#1c1917]",
    linkHoverClass:
      "hover:-translate-x-0.5 hover:-translate-y-0.5 hover:bg-amber-100 hover:shadow-[6px_6px_0_#1c1917]",
    linkRadiusClass: "rounded-xl",
    linkIconClass:
      "rounded-lg border-2 border-stone-900 bg-amber-200 text-stone-900",
    shimmerClass: "via-amber-200/40",
    badgeClass:
      "bg-amber-200 text-stone-900 border-2 border-stone-900 font-mono shadow-[2px_2px_0_#1c1917]",
    badgeShapeClass: "rounded-md",
    footerClass: "text-stone-700",
    footerPillClass: "bg-[#fffdf8] border border-stone-900/20",
    isDark: false,
  },

  // ── Anime Inspired ────────────────────────────────────────────────────────
  onepiece: {
    id: "onepiece",
    name: "Grand Line",
    tagline: "Straw hat adventure & ocean waves",
    category: "anime",
    swatch: "from-sky-300 via-amber-200 to-red-400",
    pageClass:
      "bg-linear-to-b from-[#bae6fd] via-[#fef9c3] to-[#7dd3fc] text-[#1e293b]",
    backdropKind: "mesh",
    decorKind: "anime",
    auroraA: "bg-amber-300/45",
    auroraB: "bg-sky-400/40",
    auroraC: "bg-red-400/20",
    cardClass: "bg-white/80 border-amber-700/25 backdrop-blur-md",
    avatarRingClass: "ring-3 ring-red-600 shadow-[0_6px_0_#78350f]",
    avatarHaloClass: "from-amber-400 via-red-500 to-sky-400",
    titleClass:
      "text-[#7c2d12] font-black uppercase tracking-[0.04em] drop-shadow-[0_2px_0_rgba(254,240,138,0.95)]",
    subtitleClass: "text-[#0369a1] font-semibold",
    handlePillClass:
      "rounded-md border-2 border-[#78350f] bg-red-600 px-3 py-0.5 shadow-[2px_2px_0_#78350f]",
    bioClass: "text-[#451a03]/85 font-medium",
    linkClass:
      "bg-[#fffbeb] border-2 border-[#78350f] text-[#451a03] shadow-[4px_4px_0_#b91c1c]",
    linkHoverClass:
      "hover:-translate-x-0.5 hover:-translate-y-0.5 hover:bg-[#fef08a] hover:shadow-[6px_6px_0_#b91c1c]",
    linkRadiusClass: "rounded-xl",
    linkIconClass:
      "rounded-lg bg-red-600 text-amber-100 group-hover:bg-[#78350f]",
    shimmerClass: "via-amber-200/70",
    badgeClass:
      "bg-[#fde047] text-[#78350f] border-2 border-[#78350f] font-bold shadow-[2px_2px_0_#b91c1c]",
    badgeShapeClass: "rounded-md",
    footerClass: "text-sky-950",
    footerPillClass: "bg-white/80 border border-amber-700/25 backdrop-blur-md",
    isDark: false,
  },
  doraemon: {
    id: "doraemon",
    name: "Pocket Sky",
    tagline: "Blue gadget sky, clouds & golden bell",
    category: "anime",
    swatch: "from-[#0ea5e9] via-[#38bdf8] to-white",
    pageClass:
      "bg-linear-to-b from-[#0284c7] via-[#38bdf8] to-[#e0f2fe] text-slate-900",
    backdropKind: "aurora",
    decorKind: "anime",
    auroraA: "bg-white/40",
    auroraB: "bg-yellow-300/30",
    auroraC: "bg-sky-200/45",
    cardClass: "bg-white/85 border-sky-200 backdrop-blur-xl",
    avatarRingClass:
      "ring-3 ring-red-500 shadow-[0_8px_24px_rgba(2,132,199,0.3)]",
    avatarHaloClass: "from-sky-300 via-yellow-300 to-red-400",
    titleClass:
      "text-white font-extrabold tracking-tight drop-shadow-[0_2px_0_rgba(3,105,161,0.75)]",
    subtitleClass: "text-[#0369a1] font-bold",
    handlePillClass:
      "rounded-full border-2 border-[#0369a1] bg-white px-3 py-0.5 shadow-[0_2px_0_#0284c7]",
    bioClass: "text-sky-950/90 font-medium",
    linkClass:
      "bg-white border-2 border-[#0369a1] text-[#0c4a6e] shadow-[0_4px_0_#0284c7]",
    linkHoverClass:
      "hover:-translate-y-0.5 hover:bg-yellow-300 hover:border-[#92400e] hover:text-[#451a03] hover:shadow-[0_6px_0_#92400e]",
    linkRadiusClass: "rounded-full",
    linkIconClass:
      "rounded-full bg-[#0284c7] text-white group-hover:bg-red-500",
    shimmerClass: "via-sky-200/50",
    badgeClass:
      "bg-yellow-300 text-[#78350f] border-2 border-[#92400e] font-bold shadow-[0_2px_0_#92400e]",
    badgeShapeClass: "rounded-full",
    footerClass: "text-[#0c4a6e]",
    footerPillClass: "bg-white/90 border border-sky-300",
    isDark: false,
  },
  demonslayer: {
    id: "demonslayer",
    name: "Checkered Blade",
    tagline: "Emerald ichimatsu & crimson flame glow",
    category: "anime",
    swatch: "from-black via-emerald-700 to-red-600",
    pageClass: "bg-[#08120e] text-emerald-50",
    backdropKind: "checker",
    decorKind: "anime",
    auroraA: "bg-emerald-500/25",
    auroraB: "bg-red-500/25",
    auroraC: "bg-amber-400/18",
    cardClass: "bg-black/70 border-emerald-500/30 backdrop-blur-xl",
    avatarRingClass:
      "ring-2 ring-emerald-400 shadow-[0_0_32px_rgba(16,185,129,0.45)]",
    avatarHaloClass: "from-emerald-400 via-amber-400 to-red-500",
    titleClass:
      "text-white font-black tracking-[0.04em] drop-shadow-[0_0_16px_rgba(16,185,129,0.45)]",
    subtitleClass: "text-emerald-300 font-mono",
    handlePillClass:
      "rounded-lg border border-emerald-400/50 bg-black/70 px-3 py-0.5 backdrop-blur-md",
    bioClass: "text-emerald-100/85",
    linkClass:
      "bg-zinc-950/85 border border-emerald-400/40 text-emerald-50 backdrop-blur-md shadow-[0_4px_18px_rgba(0,0,0,0.45)]",
    linkHoverClass:
      "hover:border-amber-400/85 hover:bg-emerald-950/90 hover:shadow-[0_0_26px_rgba(249,115,22,0.38)]",
    linkRadiusClass: "rounded-xl",
    linkIconClass:
      "rounded-lg bg-emerald-500/20 text-emerald-300 group-hover:bg-linear-to-tr group-hover:from-red-500 group-hover:to-amber-400 group-hover:text-white",
    shimmerClass: "via-amber-300/30",
    badgeClass:
      "bg-red-600/25 text-amber-200 border border-amber-400/45 font-semibold backdrop-blur-md",
    badgeShapeClass: "rounded-lg",
    footerClass: "text-emerald-100",
    footerPillClass: "bg-zinc-950/85 border border-emerald-400/30 backdrop-blur-md",
    isDark: true,
  },
  sakura: {
    id: "sakura",
    name: "Sakura Shinobi",
    tagline: "Blossom dusk sky & drifting petals",
    category: "anime",
    swatch: "from-orange-300 via-pink-300 to-rose-400",
    pageClass:
      "bg-linear-to-br from-[#fff1f2] via-[#ffe4e6] to-[#fed7aa] text-[#4c0519]",
    backdropKind: "mesh",
    decorKind: "anime",
    auroraA: "bg-pink-400/35",
    auroraB: "bg-orange-300/40",
    auroraC: "bg-rose-300/30",
    cardClass: "bg-white/75 border-rose-300/70 backdrop-blur-xl",
    avatarRingClass:
      "ring-2 ring-orange-500 shadow-[0_8px_28px_rgba(244,63,94,0.3)]",
    avatarHaloClass: "from-pink-400 via-rose-500 to-orange-400",
    titleClass: "text-[#881337] font-extrabold tracking-tight",
    subtitleClass: "text-[#c2410c] font-semibold",
    handlePillClass:
      "rounded-full border border-rose-300/80 bg-white/80 px-3 py-0.5 shadow-xs backdrop-blur-md",
    bioClass: "text-rose-950/80",
    linkClass:
      "bg-white/90 border-2 border-rose-400/55 text-[#881337] shadow-[0_4px_16px_rgba(244,63,94,0.12)]",
    linkHoverClass:
      "hover:bg-rose-500 hover:border-rose-600 hover:text-white hover:shadow-[0_12px_28px_rgba(244,63,94,0.3)]",
    linkRadiusClass: "rounded-full",
    linkIconClass:
      "rounded-full bg-rose-100 text-rose-600 group-hover:bg-white/25 group-hover:text-white",
    shimmerClass: "via-pink-200/60",
    badgeClass:
      "bg-orange-100/95 text-orange-800 border border-orange-300/80 font-semibold",
    badgeShapeClass: "rounded-full",
    footerClass: "text-rose-900",
    footerPillClass: "bg-white/80 border border-rose-300/70 backdrop-blur-md",
    isDark: false,
  },
}

export const BIO_THEME_LIST = Object.values(BIO_THEMES)
