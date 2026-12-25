"use client"

import { motion } from "motion/react"
import type { BioThemePreset } from "@/features/bio/themes"
import { cn } from "@workspace/ui/lib/utils"
import { CyberOrbitSvg, SparkleSvg, SplashSvg } from "./svgs"

export function CyberDecor({
  theme,
  compact,
}: {
  theme: BioThemePreset
  compact: boolean
}) {
  return (
    <>
      <motion.div
        animate={{ rotate: 360 }}
        transition={{ duration: 36, repeat: Infinity, ease: "linear" }}
        className={cn(
          "absolute -right-12 top-12",
          compact ? "h-28 w-28" : "h-48 w-48 sm:h-64 sm:w-64",
          theme.id === "neon"
            ? "text-cyan-400/55"
            : theme.id === "noir"
              ? "text-white/30"
              : "text-indigo-400/45",
        )}
      >
        <CyberOrbitSvg className="h-full w-full" />
      </motion.div>

      <motion.div
        animate={{ rotate: -360 }}
        transition={{ duration: 48, repeat: Infinity, ease: "linear" }}
        className={cn(
          "absolute -left-16 bottom-12",
          compact ? "h-28 w-28" : "h-48 w-48 sm:h-60 sm:w-60",
          theme.id === "neon"
            ? "text-fuchsia-400/45"
            : theme.id === "noir"
              ? "text-white/20"
              : "text-violet-400/40",
        )}
      >
        <CyberOrbitSvg className="h-full w-full" />
      </motion.div>

      <div
        className={cn(
          "absolute -left-10 top-24 opacity-15",
          compact ? "h-28 w-28" : "h-60 w-60",
          theme.id === "neon"
            ? "text-cyan-400"
            : theme.id === "noir"
              ? "text-zinc-500"
              : "text-indigo-500",
        )}
      >
        <SplashSvg className="h-full w-full" />
      </div>

      <motion.div
        animate={{ scale: [1, 1.25, 1], opacity: [0.45, 0.95, 0.45] }}
        transition={{ duration: 3.5, repeat: Infinity, ease: "easeInOut" }}
        className={cn(
          "absolute left-[14%] top-[20%]",
          compact ? "h-3.5 w-3.5" : "h-5 w-5",
          theme.id === "neon" ? "text-cyan-300" : "text-white/75",
        )}
      >
        <SparkleSvg className="h-full w-full" />
      </motion.div>

      <motion.div
        animate={{ scale: [1, 1.2, 1], opacity: [0.35, 0.85, 0.35] }}
        transition={{
          duration: 4.2,
          repeat: Infinity,
          ease: "easeInOut",
          delay: 0.6,
        }}
        className={cn(
          "absolute bottom-[24%] right-[16%]",
          compact ? "h-3 w-3" : "h-4 w-4",
          theme.id === "neon" ? "text-fuchsia-300" : "text-indigo-200/80",
        )}
      >
        <SparkleSvg className="h-full w-full" />
      </motion.div>
    </>
  )
}
