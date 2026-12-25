"use client"

import { motion } from "motion/react"
import type { BioThemePreset } from "@/features/bio/themes"
import { cn } from "@workspace/ui/lib/utils"
import {
  CuteCloudSvg,
  CuteSmileBadgeSvg,
  CuteStarBuddySvg,
  SplashSvg,
  SquiggleSvg,
} from "./svgs"

export function DoodlesDecor({
  theme,
  compact,
}: {
  theme: BioThemePreset
  compact: boolean
}) {
  return (
    <>
      <motion.div
        animate={{ y: [0, -8, 0], rotate: [-10, -2, -10] }}
        transition={{ duration: 6, repeat: Infinity, ease: "easeInOut" }}
        className={cn(
          "absolute",
          compact
            ? "left-2 top-8 h-9 w-9"
            : "left-[6%] top-[12%] h-14 w-14 sm:h-16 sm:w-16",
          theme.id === "matcha"
            ? "text-[#cfe0a6]"
            : theme.id === "paper"
              ? "text-amber-200"
              : "text-zinc-100",
        )}
      >
        <CuteSmileBadgeSvg className="h-full w-full drop-shadow-[3px_3px_0_rgba(28,25,23,0.18)]" />
      </motion.div>

      <motion.div
        animate={{ x: [0, 8, 0], y: [0, -5, 0] }}
        transition={{ duration: 8, repeat: Infinity, ease: "easeInOut" }}
        className={cn(
          "absolute",
          compact
            ? "-right-3 top-14 h-10 w-16"
            : "right-[5%] top-[18%] h-16 w-28 sm:h-20 sm:w-32",
          theme.id === "matcha"
            ? "text-[#e4ecd2]"
            : theme.id === "paper"
              ? "text-orange-100"
              : "text-zinc-200/80",
        )}
      >
        <CuteCloudSvg className="h-full w-full" />
      </motion.div>

      <motion.div
        animate={{ rotate: [-6, 4, -6], y: [0, 6, 0] }}
        transition={{ duration: 7.5, repeat: Infinity, ease: "easeInOut" }}
        className={cn(
          "absolute",
          compact
            ? "bottom-14 left-1 w-14"
            : "bottom-[16%] left-[8%] w-24 sm:w-28",
          theme.id === "matcha"
            ? "text-[#587039]/40"
            : theme.id === "paper"
              ? "text-stone-800/30"
              : "text-zinc-400/40",
        )}
      >
        <SquiggleSvg className="h-auto w-full" />
      </motion.div>

      <motion.div
        animate={{ y: [0, -9, 0], rotate: [6, -6, 6] }}
        transition={{ duration: 6.5, repeat: Infinity, ease: "easeInOut" }}
        className={cn(
          "absolute",
          compact
            ? "bottom-12 right-2 h-9 w-9"
            : "bottom-[14%] right-[7%] h-14 w-14 sm:h-16 sm:w-16",
          theme.id === "matcha"
            ? "text-[#d4e3b0]"
            : theme.id === "paper"
              ? "text-amber-300"
              : "text-zinc-200",
        )}
      >
        <CuteStarBuddySvg className="h-full w-full" />
      </motion.div>

      <div
        className={cn(
          "absolute -bottom-16 -left-16 opacity-35",
          compact ? "h-36 w-36" : "h-64 w-64",
          theme.id === "matcha"
            ? "text-[#bfd494]"
            : theme.id === "paper"
              ? "text-amber-200"
              : "text-zinc-200",
        )}
      >
        <SplashSvg className="h-full w-full" />
      </div>
    </>
  )
}
