"use client"

import * as React from "react"
import { motion } from "motion/react"
import { ArrowUpRight, BarChart3, Link2, Palette, Pin, Sparkles } from "lucide-react"

import { SparkleSvg, SplashSvg } from "@/features/bio/components/decorations/svgs"
import { cn } from "@workspace/ui/lib/utils"

const HIGHLIGHTS = [
  { icon: Palette, label: "10+ designer themes & SVG art" },
  { icon: BarChart3, label: "Real-time human-filtered analytics" },
  { icon: Link2, label: "Instant custom short links" },
]

const SHOWCASE_LINKS = [
  { title: "Portfolio & Case Studies", badge: "/work" },
  { title: "Latest YouTube Video", badge: "/yt" },
  { title: "UI Kit & Templates", badge: "/kit" },
]

const THEME_CYCLES = [
  {
    name: "Peach Aura",
    bg: "from-[#ffe6d5] via-[#ffd6e7] to-[#d9d4ff]",
    isDark: false,
    pill: "bg-white/75 border-white/90 text-zinc-900",
    badge: "bg-white/70 text-rose-700 border-white",
    handle: "text-rose-700/80",
    splashA: "text-rose-400/25",
    splashB: "text-violet-400/25",
  },
  {
    name: "Midnight Glass",
    bg: "from-[#090d1f] via-[#131a3a] to-[#261447]",
    isDark: true,
    pill: "bg-white/10 border-white/15 text-white backdrop-blur-md",
    badge: "bg-indigo-500/25 text-indigo-200 border-indigo-400/30",
    handle: "text-indigo-200/80",
    splashA: "text-indigo-400/20",
    splashB: "text-fuchsia-400/20",
  },
  {
    name: "Matcha Studio",
    bg: "from-[#f2f0e6] via-[#e7edd8] to-[#f4f1e6]",
    isDark: false,
    pill: "bg-[#d9e5c2] border-2 border-[#28331c] text-[#1f2915] shadow-[3px_3px_0_#28331c]",
    badge: "bg-[#fbfaf5] text-[#28331c] border-[#28331c]/30",
    handle: "text-[#4c6034]",
    splashA: "text-[#9fb870]/30",
    splashB: "text-[#cbd9ae]/45",
  },
]

export function AuthShowcase() {
  const [index, setIndex] = React.useState(0)

  React.useEffect(() => {
    const id = setInterval(() => {
      setIndex((prev) => (prev + 1) % THEME_CYCLES.length)
    }, 4200)
    return () => clearInterval(id)
  }, [])

  const theme = THEME_CYCLES[index]!

  return (
    <div className="relative hidden h-full w-full flex-col justify-between overflow-hidden rounded-3xl border border-border/60 bg-zinc-950 p-8 text-white shadow-2xl lg:flex xl:p-10">
      {/* Ambient shifting gradient backdrop */}
      <motion.div
        key={theme.name}
        initial={{ opacity: 0.35 }}
        animate={{ opacity: 1 }}
        transition={{ duration: 0.8 }}
        className={cn(
          "absolute inset-0 bg-linear-to-br opacity-95 transition-colors duration-700",
          theme.bg,
        )}
      />

      {/* Decorative SVG splashes */}
      <motion.div
        animate={{ rotate: [0, 10, -4, 0], scale: [1, 1.06, 0.98, 1] }}
        transition={{ duration: 16, repeat: Infinity, ease: "easeInOut" }}
        className={cn(
          "pointer-events-none absolute -left-16 -top-16 h-72 w-72 select-none",
          theme.splashA,
        )}
      >
        <SplashSvg className="h-full w-full" />
      </motion.div>
      <motion.div
        animate={{ rotate: [0, -10, 6, 0], y: [0, -12, 8, 0] }}
        transition={{ duration: 19, repeat: Infinity, ease: "easeInOut" }}
        className={cn(
          "pointer-events-none absolute -bottom-20 -right-16 h-80 w-80 select-none",
          theme.splashB,
        )}
      >
        <SplashSvg className="h-full w-full" />
      </motion.div>

      {/* Top badge */}
      <div className="relative z-10 flex items-center justify-between">
        <span
          className={cn(
            "inline-flex items-center gap-1.5 rounded-full border px-3 py-1 text-[11px] font-medium backdrop-blur-md",
            theme.badge,
          )}
        >
          <Sparkles className="h-3 w-3" />
          <span>{theme.name}</span>
        </span>
        <div className="flex items-center gap-1.5">
          {THEME_CYCLES.map((item, i) => (
            <button
              key={item.name}
              type="button"
              onClick={() => setIndex(i)}
              aria-label={`Preview ${item.name} theme`}
              className={cn(
                "h-1.5 rounded-full transition-all",
                i === index
                  ? theme.isDark
                    ? "w-6 bg-white"
                    : "w-6 bg-zinc-900"
                  : theme.isDark
                    ? "w-1.5 bg-white/35 hover:bg-white/60"
                    : "w-1.5 bg-zinc-900/25 hover:bg-zinc-900/50",
              )}
            />
          ))}
        </div>
      </div>

      {/* Center Floating Bio Card Mockup */}
      <div className="relative z-10 mx-auto my-8 w-full max-w-sm">
        <motion.div
          animate={{ y: [0, -6, 0] }}
          transition={{ duration: 6, repeat: Infinity, ease: "easeInOut" }}
          className={cn(
            "relative rounded-[2rem] border p-6 shadow-2xl backdrop-blur-xl transition-colors duration-500",
            theme.isDark
              ? "border-white/15 bg-black/35 text-white"
              : "border-white/80 bg-white/55 text-zinc-900",
          )}
        >
          {/* Floating sparkle */}
          <motion.div
            animate={{ rotate: [0, 14, 0], scale: [1, 1.15, 1] }}
            transition={{ duration: 4.5, repeat: Infinity, ease: "easeInOut" }}
            className={cn(
              "pointer-events-none absolute -right-3 -top-3 h-7 w-7",
              theme.isDark ? "text-amber-300" : "text-violet-500",
            )}
          >
            <SparkleSvg className="h-full w-full drop-shadow-sm" />
          </motion.div>

          <div className="flex flex-col items-center text-center">
            <div className="relative">
              <motion.div
                animate={{ rotate: 360 }}
                transition={{ duration: 10, repeat: Infinity, ease: "linear" }}
                className="absolute -inset-1 rounded-full bg-linear-to-tr from-indigo-500 via-violet-500 to-fuchsia-500 opacity-80 blur-[2px]"
              />
              <div className="relative flex h-16 w-16 items-center justify-center rounded-full bg-linear-to-br from-indigo-500 via-violet-500 to-fuchsia-500 text-lg font-bold text-white ring-2 ring-white/80">
                ML
              </div>
            </div>
            <h3 className="mt-3.5 text-lg font-bold tracking-tight">Maya Lin</h3>
            <p className={cn("text-xs font-medium", theme.handle)}>@mayalin</p>

            {/* Pinned badge preview */}
            <div className="mt-2.5 flex items-center gap-1.5">
              <span
                className={cn(
                  "inline-flex items-center gap-1 rounded-full border px-2.5 py-0.5 text-[10px] font-medium",
                  theme.badge,
                )}
              >
                <Pin className="h-2.5 w-2.5" />
                Newsletter
              </span>
              <span
                className={cn(
                  "inline-flex items-center gap-1 rounded-full border px-2.5 py-0.5 text-[10px] font-medium",
                  theme.badge,
                )}
              >
                <Pin className="h-2.5 w-2.5" />
                Book Call
              </span>
            </div>

            <div className="mt-5 w-full space-y-2.5">
              {SHOWCASE_LINKS.map((link, i) => (
                <motion.div
                  key={`${theme.name}-${link.title}`}
                  initial={{ opacity: 0, y: 8 }}
                  animate={{ opacity: 1, y: 0 }}
                  transition={{ delay: i * 0.06, duration: 0.35 }}
                  className={cn(
                    "flex items-center justify-between rounded-2xl border px-4 py-2.5 text-xs font-medium transition-colors duration-300",
                    theme.pill,
                  )}
                >
                  <span>{link.title}</span>
                  <span className="flex items-center gap-1.5">
                    <span
                      className={cn(
                        "rounded-full border px-2 py-0.5 font-mono text-[10px]",
                        theme.badge,
                      )}
                    >
                      {link.badge}
                    </span>
                    <ArrowUpRight className="h-3.5 w-3.5 opacity-60" />
                  </span>
                </motion.div>
              ))}
            </div>
          </div>
        </motion.div>
      </div>

      {/* Bottom Highlights */}
      <div
        className={cn(
          "relative z-10 space-y-2.5",
          theme.isDark ? "text-white/90" : "text-zinc-900/90",
        )}
      >
        <p className="text-lg font-semibold leading-snug tracking-tight">
          One link, designed to look unforgettable.
        </p>
        <div className="flex flex-wrap gap-x-5 gap-y-2 pt-1">
          {HIGHLIGHTS.map(({ icon: Icon, label }) => (
            <div key={label} className="flex items-center gap-1.5 text-xs opacity-85">
              <Icon className="h-3.5 w-3.5" />
              <span>{label}</span>
            </div>
          ))}
        </div>
      </div>
    </div>
  )
}
