"use client"

import { motion } from "motion/react"
import type { BioThemePreset } from "@/features/bio/themes"
import { cn } from "@workspace/ui/lib/utils"
import { SparkleSvg } from "./svgs"

/** Stylized straw-hat + compass emblem (Grand Line vibe) */
function StrawHatSvg({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 120 72" fill="none" className={className}>
      <ellipse
        cx="60"
        cy="48"
        rx="54"
        ry="15"
        fill="#facc15"
        stroke="#78350f"
        strokeWidth="3"
      />
      <path
        d="M30 46c2-22 14-34 30-34s28 12 30 34"
        fill="#fde047"
        stroke="#78350f"
        strokeWidth="3"
      />
      <path
        d="M31 41c9 4 49 4 58 0l1 6c-10 4-50 4-60 0l1-6Z"
        fill="#dc2626"
        stroke="#7f1d1d"
        strokeWidth="1.5"
      />
    </svg>
  )
}

function WaveSvg({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 240 64" fill="currentColor" className={className}>
      <path d="M0 32c20-20 40-20 60 0s40 20 60 0 40-20 60 0 40 20 60 0v32H0V32Z" />
    </svg>
  )
}

/** Stylized golden bell charm (Pocket Sky vibe) */
function GoldenBellSvg({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 80 80" fill="none" className={className}>
      <circle
        cx="40"
        cy="40"
        r="32"
        fill="#facc15"
        stroke="#92400e"
        strokeWidth="3.5"
      />
      <rect
        x="10"
        y="30"
        width="60"
        height="8"
        rx="4"
        fill="#eab308"
        stroke="#92400e"
        strokeWidth="2.5"
      />
      <circle cx="40" cy="48" r="6" fill="#92400e" />
      <path d="M40 54v14" stroke="#92400e" strokeWidth="3.5" strokeLinecap="round" />
      <circle cx="28" cy="22" r="4" fill="white" fillOpacity="0.8" />
    </svg>
  )
}

function PocketCloudSvg({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 120 64" fill="currentColor" className={className}>
      <path d="M26 56h68c12 0 22-9 22-20s-10-20-22-20c-2 0-4 .3-6 1C83 7 74 0 62 0 49 0 38 10 36 22c-3-1-6-2-10-2-13 0-22 8-22 18s9 18 22 18Z" />
    </svg>
  )
}

/** Stylized flame & lantern (Checkered Blade vibe) */
function FlameEmblemSvg({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 80 100" fill="none" className={className}>
      <path
        d="M42 6c4 18 22 24 26 44 4 22-10 42-28 42S8 72 14 50c4-14 14-20 14-34 6 6 10 12 10 18 6-8 6-18 4-28Z"
        fill="url(#flameGrad)"
        stroke="#7f1d1d"
        strokeWidth="2"
      />
      <path
        d="M40 46c8 8 12 18 10 26-2 8-8 12-12 12s-10-4-10-12c0-10 8-18 12-26Z"
        fill="#fef08a"
      />
      <defs>
        <linearGradient id="flameGrad" x1="40" y1="6" x2="40" y2="92">
          <stop offset="0%" stopColor="#ef4444" />
          <stop offset="60%" stopColor="#f97316" />
          <stop offset="100%" stopColor="#facc15" />
        </linearGradient>
      </defs>
    </svg>
  )
}

/** Stylized drifting sakura petal (Sakura Shinobi vibe) */
function SakuraPetalSvg({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 48 48" fill="currentColor" className={className}>
      <path d="M24 4c8 6 16 14 16 24 0 8-7 16-16 16S8 36 8 28C8 18 16 10 24 4Z" />
      <path d="M24 4l-3 8 3-2 3 2-3-8Z" fill="white" fillOpacity="0.45" />
    </svg>
  )
}

function SwirlMarkSvg({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 80 80" fill="none" className={className}>
      <path
        d="M40 40c0-6 6-10 12-8 8 3 10 14 6 22-6 12-22 14-32 6-14-10-14-32 0-44 16-14 42-10 50 10"
        stroke="currentColor"
        strokeWidth="3.5"
        strokeLinecap="round"
      />
    </svg>
  )
}

export function AnimeDecor({
  theme,
  compact,
}: {
  theme: BioThemePreset
  compact: boolean
}) {
  if (theme.id === "onepiece") {
    return (
      <>
        {/* Straw Hat badge */}
        <motion.div
          animate={{ y: [0, -8, 0], rotate: [-8, 4, -8] }}
          transition={{ duration: 6, repeat: Infinity, ease: "easeInOut" }}
          className={cn(
            "absolute",
            compact
              ? "left-2 top-8 w-14"
              : "left-[6%] top-[12%] w-24 sm:w-28",
          )}
        >
          <StrawHatSvg className="h-auto w-full drop-shadow-md" />
        </motion.div>

        {/* Sun sparkle */}
        <motion.div
          animate={{ rotate: [0, 20, 0], scale: [1, 1.15, 1] }}
          transition={{ duration: 5, repeat: Infinity, ease: "easeInOut" }}
          className={cn(
            "absolute right-[10%] top-[14%] text-amber-300",
            compact ? "h-5 w-5" : "h-9 w-9",
          )}
        >
          <SparkleSvg className="h-full w-full drop-shadow-sm" />
        </motion.div>

        {/* Bottom ocean waves */}
        <motion.div
          animate={{ x: [0, -16, 0] }}
          transition={{ duration: 8, repeat: Infinity, ease: "easeInOut" }}
          className="absolute -bottom-1 left-0 right-0 text-sky-600/35"
        >
          <WaveSvg className={cn("w-[112%]", compact ? "h-10" : "h-16 sm:h-20")} />
        </motion.div>
        <motion.div
          animate={{ x: [-12, 6, -12] }}
          transition={{ duration: 10, repeat: Infinity, ease: "easeInOut" }}
          className="absolute -bottom-2 left-0 right-0 text-blue-700/25"
        >
          <WaveSvg className={cn("w-[112%]", compact ? "h-8" : "h-14 sm:h-16")} />
        </motion.div>
      </>
    )
  }

  if (theme.id === "doraemon") {
    return (
      <>
        {/* Floating fluffy clouds */}
        <motion.div
          animate={{ x: [0, 14, 0] }}
          transition={{ duration: 12, repeat: Infinity, ease: "easeInOut" }}
          className={cn(
            "absolute text-white/75",
            compact
              ? "-left-3 top-12 w-20"
              : "left-[4%] top-[10%] w-32 sm:w-40",
          )}
        >
          <PocketCloudSvg className="h-auto w-full drop-shadow-xs" />
        </motion.div>

        <motion.div
          animate={{ x: [0, -12, 0] }}
          transition={{ duration: 15, repeat: Infinity, ease: "easeInOut" }}
          className={cn(
            "absolute text-white/65",
            compact
              ? "-right-4 top-28 w-16"
              : "right-[5%] top-[22%] w-28 sm:w-36",
          )}
        >
          <PocketCloudSvg className="h-auto w-full" />
        </motion.div>

        {/* Golden bell charm */}
        <motion.div
          animate={{ y: [0, -10, 0], rotate: [-12, 12, -12] }}
          transition={{ duration: 5.5, repeat: Infinity, ease: "easeInOut" }}
          className={cn(
            "absolute",
            compact
              ? "bottom-14 right-3 h-10 w-10"
              : "bottom-[14%] right-[8%] h-16 w-16 sm:h-20 sm:w-20",
          )}
        >
          <GoldenBellSvg className="h-full w-full drop-shadow-md" />
        </motion.div>

        {/* Sparkle */}
        <motion.div
          animate={{ scale: [1, 1.2, 1], opacity: [0.6, 1, 0.6] }}
          transition={{ duration: 3.5, repeat: Infinity, ease: "easeInOut" }}
          className={cn(
            "absolute bottom-[26%] left-[12%] text-yellow-200",
            compact ? "h-4 w-4" : "h-7 w-7",
          )}
        >
          <SparkleSvg className="h-full w-full" />
        </motion.div>
      </>
    )
  }

  if (theme.id === "demonslayer") {
    return (
      <>
        {/* Stylized flame emblem */}
        <motion.div
          animate={{ y: [0, -8, 0], scale: [1, 1.06, 1] }}
          transition={{ duration: 4.5, repeat: Infinity, ease: "easeInOut" }}
          className={cn(
            "absolute opacity-85",
            compact
              ? "right-2 top-10 h-14 w-12"
              : "right-[7%] top-[12%] h-24 w-20 sm:h-28 sm:w-24",
          )}
        >
          <FlameEmblemSvg className="h-full w-full drop-shadow-[0_0_24px_rgba(249,115,22,0.45)]" />
        </motion.div>

        {/* Floating embers */}
        <motion.div
          animate={{ y: [0, -24, 0], opacity: [0.4, 1, 0.4] }}
          transition={{ duration: 5, repeat: Infinity, ease: "easeInOut" }}
          className="absolute bottom-[22%] left-[14%] h-2.5 w-2.5 rounded-full bg-amber-400 shadow-[0_0_12px_rgba(251,191,36,0.9)]"
        />
        <motion.div
          animate={{ y: [0, -30, 0], opacity: [0.3, 0.9, 0.3] }}
          transition={{ duration: 6.5, repeat: Infinity, ease: "easeInOut", delay: 0.8 }}
          className="absolute bottom-[30%] right-[16%] h-2 w-2 rounded-full bg-rose-400 shadow-[0_0_12px_rgba(251,113,133,0.9)]"
        />
        <motion.div
          animate={{ y: [0, -18, 0], rotate: [0, 18, 0] }}
          transition={{ duration: 7, repeat: Infinity, ease: "easeInOut" }}
          className={cn(
            "absolute left-[8%] top-[24%] text-emerald-400/75",
            compact ? "h-4 w-4" : "h-7 w-7",
          )}
        >
          <SparkleSvg className="h-full w-full" />
        </motion.div>
      </>
    )
  }

  // "sakura" (Sakura Shinobi vibe)
  return (
    <>
      {/* Drifting sakura petals */}
      <motion.div
        animate={{ y: [0, 14, 0], x: [0, 8, 0], rotate: [0, 35, 0] }}
        transition={{ duration: 7, repeat: Infinity, ease: "easeInOut" }}
        className={cn(
          "absolute left-[10%] top-[14%] text-pink-300/90",
          compact ? "h-6 w-6" : "h-10 w-10",
        )}
      >
        <SakuraPetalSvg className="h-full w-full drop-shadow-xs" />
      </motion.div>

      <motion.div
        animate={{ y: [0, 18, 0], x: [0, -10, 0], rotate: [20, -25, 20] }}
        transition={{ duration: 9, repeat: Infinity, ease: "easeInOut", delay: 0.5 }}
        className={cn(
          "absolute right-[10%] top-[26%] text-rose-300/85",
          compact ? "h-5 w-5" : "h-9 w-9",
        )}
      >
        <SakuraPetalSvg className="h-full w-full" />
      </motion.div>

      <motion.div
        animate={{ y: [0, -10, 0], x: [0, 6, 0], rotate: [-10, 24, -10] }}
        transition={{ duration: 8, repeat: Infinity, ease: "easeInOut", delay: 1 }}
        className={cn(
          "absolute bottom-[20%] right-[14%] text-pink-200/85",
          compact ? "h-5 w-5" : "h-8 w-8",
        )}
      >
        <SakuraPetalSvg className="h-full w-full" />
      </motion.div>

      {/* Stylized swirl emblem */}
      <motion.div
        animate={{ rotate: 360 }}
        transition={{ duration: 30, repeat: Infinity, ease: "linear" }}
        className={cn(
          "absolute bottom-[14%] left-[6%] text-orange-400/35",
          compact ? "h-12 w-12" : "h-20 w-20 sm:h-24 sm:w-24",
        )}
      >
        <SwirlMarkSvg className="h-full w-full" />
      </motion.div>
    </>
  )
}
