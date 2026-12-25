"use client"

import { motion } from "motion/react"
import type { BioThemePreset } from "@/features/bio/themes"
import { cn } from "@workspace/ui/lib/utils"

export function BioBackdrop({ theme }: { theme: BioThemePreset }) {
  return (
    <div
      aria-hidden
      className="pointer-events-none absolute inset-0 overflow-hidden"
    >
      {theme.backgroundImage ? (
        <>
          {/* eslint-disable-next-line @next/next/no-img-element */}
          <img
            src={theme.backgroundImage}
            alt=""
            className="absolute inset-0 h-full w-full object-cover object-center opacity-85"
          />
          {theme.backgroundOverlayClass ? (
            <div
              className={cn("absolute inset-0", theme.backgroundOverlayClass)}
            />
          ) : null}
        </>
      ) : null}

      {theme.backdropKind === "dots" ? (
        <div
          className="absolute inset-0 opacity-[0.35]"
          style={{
            backgroundImage: theme.isDark
              ? "radial-gradient(rgba(255,255,255,0.18) 1px, transparent 1px)"
              : "radial-gradient(rgba(24,24,27,0.14) 1px, transparent 1px)",
            backgroundSize: "20px 20px",
          }}
        />
      ) : null}

      {theme.backdropKind === "grid" ? (
        <div
          className="absolute inset-0 opacity-[0.22]"
          style={{
            backgroundImage:
              "linear-gradient(to right, rgba(255,255,255,0.12) 1px, transparent 1px), linear-gradient(to bottom, rgba(255,255,255,0.12) 1px, transparent 1px)",
            backgroundSize: "36px 36px",
          }}
        />
      ) : null}

      {theme.backdropKind === "checker" ? (
        <div
          className="absolute inset-0 opacity-[0.28]"
          style={{
            backgroundImage:
              "linear-gradient(45deg, rgba(16,185,129,0.22) 25%, transparent 25%), linear-gradient(-45deg, rgba(16,185,129,0.22) 25%, transparent 25%), linear-gradient(45deg, transparent 75%, rgba(16,185,129,0.22) 75%), linear-gradient(-45deg, transparent 75%, rgba(16,185,129,0.22) 75%)",
            backgroundSize: "40px 40px",
            backgroundPosition: "0 0, 0 20px, 20px -20px, -20px 0",
          }}
        />
      ) : null}

      <motion.div
        animate={{
          x: [0, 28, -16, 0],
          y: [0, -24, 18, 0],
          scale: [1, 1.08, 0.96, 1],
        }}
        transition={{ duration: 16, repeat: Infinity, ease: "easeInOut" }}
        className={cn(
          "absolute -left-24 -top-28 h-80 w-80 rounded-full blur-[96px]",
          theme.auroraA,
        )}
      />
      <motion.div
        animate={{
          x: [0, -26, 20, 0],
          y: [0, 26, -18, 0],
          scale: [1, 0.95, 1.08, 1],
        }}
        transition={{ duration: 20, repeat: Infinity, ease: "easeInOut" }}
        className={cn(
          "absolute -bottom-28 -right-20 h-96 w-96 rounded-full blur-[108px]",
          theme.auroraB,
        )}
      />
      {theme.backdropKind === "mesh" || theme.backdropKind === "aurora" ? (
        <motion.div
          animate={{
            x: [0, 20, -24, 0],
            y: [0, 18, -20, 0],
          }}
          transition={{ duration: 18, repeat: Infinity, ease: "easeInOut" }}
          className={cn(
            "absolute left-1/3 top-1/2 h-72 w-72 rounded-full blur-[100px]",
            theme.auroraC,
          )}
        />
      ) : null}
    </div>
  )
}
