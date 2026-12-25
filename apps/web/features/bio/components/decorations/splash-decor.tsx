"use client"

import { motion } from "motion/react"
import type { BioThemePreset } from "@/features/bio/themes"
import { cn } from "@workspace/ui/lib/utils"
import { CuteStarBuddySvg, SparkleSvg, SplashSvg } from "./svgs"

export function SplashDecor({
  theme,
  compact,
}: {
  theme: BioThemePreset
  compact: boolean
}) {
  return (
    <>
      <motion.div
        animate={{ rotate: [0, 8, -4, 0], scale: [1, 1.05, 0.98, 1] }}
        transition={{ duration: 14, repeat: Infinity, ease: "easeInOut" }}
        className={cn(
          "absolute -left-10 top-10",
          compact ? "h-28 w-28" : "h-56 w-56 sm:h-72 sm:w-72",
          theme.isDark ? "text-amber-300/18" : "text-rose-400/25",
        )}
      >
        <SplashSvg className="h-full w-full" />
      </motion.div>

      <motion.div
        animate={{ rotate: [0, -10, 6, 0], y: [0, -10, 8, 0] }}
        transition={{ duration: 18, repeat: Infinity, ease: "easeInOut" }}
        className={cn(
          "absolute -right-12 bottom-10",
          compact ? "h-28 w-28" : "h-60 w-60 sm:h-80 sm:w-80",
          theme.isDark ? "text-pink-400/18" : "text-violet-400/22",
        )}
      >
        <SplashSvg className="h-full w-full" />
      </motion.div>

      <motion.div
        animate={{ y: [0, -8, 0], rotate: [0, 12, 0] }}
        transition={{ duration: 5, repeat: Infinity, ease: "easeInOut" }}
        className={cn(
          "absolute left-[14%] top-[22%]",
          compact ? "h-4 w-4" : "h-7 w-7",
          theme.isDark ? "text-amber-200/70" : "text-white/90",
        )}
      >
        <SparkleSvg className="h-full w-full drop-shadow-sm" />
      </motion.div>

      <motion.div
        animate={{ y: [0, 10, 0], rotate: [0, -15, 0] }}
        transition={{ duration: 6.5, repeat: Infinity, ease: "easeInOut" }}
        className={cn(
          "absolute right-[12%] top-[34%]",
          compact ? "h-3.5 w-3.5" : "h-6 w-6",
          theme.isDark ? "text-rose-200/60" : "text-violet-500/50",
        )}
      >
        <SparkleSvg className="h-full w-full" />
      </motion.div>

      <motion.div
        animate={{ y: [0, -7, 0], scale: [1, 1.15, 1] }}
        transition={{ duration: 4.5, repeat: Infinity, ease: "easeInOut" }}
        className={cn(
          "absolute bottom-[22%] left-[18%]",
          compact ? "h-3 w-3" : "h-5 w-5",
          theme.isDark ? "text-white/55" : "text-amber-500/55",
        )}
      >
        <SparkleSvg className="h-full w-full" />
      </motion.div>

      {!compact ? (
        <motion.div
          animate={{ y: [0, -10, 0], rotate: [-8, 4, -8] }}
          transition={{ duration: 7, repeat: Infinity, ease: "easeInOut" }}
          className="absolute right-[7%] top-[16%] hidden h-16 w-16 text-amber-200/90 sm:block"
        >
          <CuteStarBuddySvg className="h-full w-full drop-shadow-md" />
        </motion.div>
      ) : null}
    </>
  )
}
