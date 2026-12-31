"use client"

import Link from "next/link"
import { motion } from "motion/react"
import { ArrowRight, Sparkles } from "lucide-react"

import { cn } from "@workspace/ui/lib/utils"

export function BioJoinFooter({
  username,
  isDark,
  compact = false,
  interactive = true,
}: {
  username: string
  isDark: boolean
  compact?: boolean
  interactive?: boolean
}) {
  if (compact || !interactive) {
    return (
      <div className="mt-auto pt-8">
        <span
          className={cn(
            "inline-flex items-center gap-1.5 rounded-full border px-3.5 py-1.5 text-[11px] font-semibold shadow-sm",
            isDark
              ? "border-white/15 bg-white text-zinc-950"
              : "border-zinc-900/15 bg-zinc-950 text-white",
          )}
        >
          <span className="h-1.5 w-1.5 rounded-full bg-violet-500" />
          <span>Join @{username} on BioLynq</span>
        </span>
      </div>
    )
  }

  return (
    <motion.div
      initial={{ opacity: 0, y: 18 }}
      animate={{ opacity: 1, y: 0 }}
      transition={{
        type: "spring",
        stiffness: 260,
        damping: 22,
        delay: 0.45,
      }}
      className="mt-auto w-full max-w-sm pt-14"
    >
      <Link
        href="/register"
        className={cn(
          "group relative flex w-full items-center justify-between gap-3 overflow-hidden rounded-full border px-5 py-3 shadow-xl transition-all duration-300 hover:-translate-y-0.5 hover:scale-[1.02] active:scale-[0.98]",
          isDark
            ? "border-white/20 bg-white text-zinc-950 shadow-black/40 hover:shadow-violet-500/20"
            : "border-zinc-900/15 bg-zinc-950 text-white shadow-zinc-950/20 hover:shadow-violet-600/25",
        )}
      >
        {/* Subtle animated light-sweep shimmer */}
        <motion.span
          aria-hidden
          animate={{ x: ["-120%", "220%"] }}
          transition={{
            duration: 3.4,
            repeat: Infinity,
            repeatDelay: 2.2,
            ease: "easeInOut",
          }}
          className={cn(
            "pointer-events-none absolute inset-y-0 w-1/2 -skew-x-12 bg-linear-to-r from-transparent to-transparent",
            isDark ? "via-violet-500/20" : "via-white/20",
          )}
        />

        <span className="relative z-10 flex min-w-0 items-center gap-2.5">
          <span
            className={cn(
              "flex h-7 w-7 shrink-0 items-center justify-center rounded-full",
              isDark
                ? "bg-zinc-950 text-white"
                : "bg-white text-zinc-950",
            )}
          >
            <Sparkles className="h-3.5 w-3.5 text-violet-500" />
          </span>
          <span className="truncate text-left">
            <span className="block text-xs font-bold leading-tight tracking-tight">
              Join @{username} on BioLynq
            </span>
            <span
              className={cn(
                "block text-[10px] leading-tight",
                isDark ? "text-zinc-600" : "text-zinc-400",
              )}
            >
              Claim your own free link-in-bio
            </span>
          </span>
        </span>

        <span
          className={cn(
            "relative z-10 inline-flex shrink-0 items-center gap-1 rounded-full px-3 py-1.5 text-[11px] font-semibold transition",
            isDark
              ? "bg-zinc-950 text-white group-hover:bg-violet-600"
              : "bg-white text-zinc-950 group-hover:bg-violet-500 group-hover:text-white",
          )}
        >
          <span>Join free</span>
          <ArrowRight className="h-3 w-3 transition-transform group-hover:translate-x-0.5" />
        </span>
      </Link>

      <div className="mt-3 flex items-center justify-center gap-3 text-[10px]">
        <Link
          href="/abuse"
          className={cn(
            "transition hover:underline",
            isDark ? "text-white/45 hover:text-white/75" : "text-black/45 hover:text-black/75",
          )}
        >
          Report
        </Link>
        <span className={isDark ? "text-white/25" : "text-black/25"}>·</span>
        <Link
          href="/privacy"
          className={cn(
            "transition hover:underline",
            isDark ? "text-white/45 hover:text-white/75" : "text-black/45 hover:text-black/75",
          )}
        >
          Privacy
        </Link>
      </div>
    </motion.div>
  )
}
