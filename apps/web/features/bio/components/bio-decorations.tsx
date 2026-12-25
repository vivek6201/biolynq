"use client"

import type { BioThemePreset } from "@/features/bio/themes"
import { AnimeDecor } from "./decorations/anime-decor"
import { BotanicalDecor } from "./decorations/botanical-decor"
import { CyberDecor } from "./decorations/cyber-decor"
import { DoodlesDecor } from "./decorations/doodles-decor"
import { SplashDecor } from "./decorations/splash-decor"

export function BioDecorations({
  theme,
  compact = false,
}: {
  theme: BioThemePreset
  compact?: boolean
}) {
  return (
    <div
      aria-hidden
      className="pointer-events-none absolute inset-0 overflow-hidden select-none"
    >
      {theme.decorKind === "anime" ? (
        <AnimeDecor theme={theme} compact={compact} />
      ) : theme.decorKind === "splash" ? (
        <SplashDecor theme={theme} compact={compact} />
      ) : theme.decorKind === "doodles" ? (
        <DoodlesDecor theme={theme} compact={compact} />
      ) : theme.decorKind === "botanical" ? (
        <BotanicalDecor compact={compact} />
      ) : (
        <CyberDecor theme={theme} compact={compact} />
      )}
    </div>
  )
}
