"use client"

import * as React from "react"
import { motion } from "motion/react"
import { ArrowUpRight, Pin, TrendingUp } from "lucide-react"

import { BioDecorations } from "@/features/bio/components/bio-decorations"
import { AuraBackground } from "@/components/motion/primitives"
import { BIO_THEME_LIST, type BioThemeId } from "@/features/bio/themes"
import { cn } from "@workspace/ui/lib/utils"

const DEMO_PINNED = [
  { title: "Newsletter" },
  { title: "Book Call" },
]

const DEMO_LINKS = [
  { title: "Portfolio & Case Studies", badge: "/work" },
  { title: "Latest YouTube Breakdown", badge: "/yt" },
  { title: "Design System Starter Kit", badge: "/kit" },
]

export function ThemeShowcase() {
  const [themeId, setThemeId] = React.useState<BioThemeId>("midnight")
  const theme = BIO_THEME_LIST.find((t) => t.id === themeId) ?? BIO_THEME_LIST[0]!

  return (
    <div className="relative mx-auto w-full max-w-90">
      {/* Floating analytics pill */}
      <motion.div
        initial={{ opacity: 0, x: -16 }}
        animate={{ opacity: 1, x: 0, y: [0, -6, 0] }}
        transition={{
          opacity: { duration: 0.5 },
          y: { duration: 6, repeat: Infinity, ease: "easeInOut" },
        }}
        className="absolute -left-8 top-14 z-20 hidden rounded-2xl border border-border/80 bg-card/95 px-3.5 py-2.5 shadow-xl backdrop-blur-md sm:block"
      >
        <div className="flex items-center gap-2">
          <span className="flex h-7 w-7 items-center justify-center rounded-lg bg-emerald-500/15 text-emerald-600 dark:text-emerald-400">
            <TrendingUp className="h-3.5 w-3.5" />
          </span>
          <div>
            <p className="text-[11px] font-semibold leading-none">+1,248 clicks</p>
            <p className="mt-0.5 text-[10px] text-muted-foreground">
              Last 7 days · 94% human
            </p>
          </div>
        </div>
      </motion.div>

      {/* Phone Mockup */}
      <div
        className={cn(
          "relative overflow-hidden rounded-[2.6rem] border-[7px] border-zinc-900 p-6 shadow-[0_30px_80px_-20px_rgba(79,70,229,0.35)] transition-all duration-500 dark:border-zinc-800",
          theme.pageClass,
        )}
      >
        <AuraBackground
          blobAClass={theme.auroraA}
          blobBClass={theme.auroraB}
        />
        <BioDecorations theme={theme} compact />

        <div className="relative z-10 flex flex-col items-center text-center">
          <div className="mb-4 h-1.5 w-16 rounded-full bg-current opacity-15" />

          <div className="relative">
            {theme.avatarHaloClass ? (
              <motion.div
                aria-hidden
                animate={{ rotate: 360 }}
                transition={{ duration: 10, repeat: Infinity, ease: "linear" }}
                className={cn(
                  "absolute -inset-1 rounded-full bg-linear-to-tr opacity-75 blur-[3px]",
                  theme.avatarHaloClass,
                )}
              />
            ) : null}
            <div
              className={cn(
                "relative flex h-16 w-16 items-center justify-center rounded-full bg-linear-to-br from-indigo-500 via-violet-500 to-fuchsia-500 text-lg font-bold text-white",
                theme.avatarRingClass,
              )}
            >
              ML
            </div>
          </div>
          <h3 className={cn("mt-3.5 text-lg", theme.titleClass)}>Maya Lin</h3>
          <p
            className={cn(
              "mt-0.5 text-[10px] font-medium tracking-wider opacity-75",
              theme.subtitleClass,
            )}
          >
            @mayalin
          </p>

          {/* Pinned badges preview */}
          <div className="mt-2.5 flex flex-wrap justify-center gap-1.5">
            {DEMO_PINNED.map((p) => (
              <span
                key={p.title}
                className={cn(
                  "inline-flex items-center gap-1 px-2.5 py-0.5 text-[10px] font-medium",
                  theme.badgeShapeClass,
                  theme.badgeClass,
                )}
              >
                <Pin className="h-2.5 w-2.5" />
                {p.title}
              </span>
            ))}
          </div>

          <p className={cn("mt-2.5 text-xs leading-relaxed", theme.bioClass)}>
            Product designer &amp; indie maker sharing tools, essays, and
            creative experiments.
          </p>

          <div className="mt-5 w-full space-y-2.5">
            {DEMO_LINKS.map((item, i) => (
              <motion.div
                key={`${themeId}-${item.title}`}
                initial={{ opacity: 0, y: 10 }}
                animate={{ opacity: 1, y: 0 }}
                transition={{
                  type: "spring",
                  stiffness: 300,
                  damping: 22,
                  delay: 0.06 * i,
                }}
                whileHover={{ y: -2, scale: 1.02 }}
                className={cn(
                  "group relative flex items-center justify-between overflow-hidden px-4 py-3 text-xs font-medium transition-all",
                  theme.linkRadiusClass,
                  theme.linkClass,
                  theme.linkHoverClass,
                )}
              >
                <span
                  aria-hidden
                  className={cn(
                    "pointer-events-none absolute inset-0 -translate-x-full bg-linear-to-r from-transparent to-transparent transition-transform duration-700 ease-out group-hover:translate-x-full",
                    theme.shimmerClass,
                  )}
                />
                <span className="relative z-10 truncate">{item.title}</span>
                <span className="relative z-10 flex shrink-0 items-center gap-1.5">
                  <span
                    className={cn(
                      "rounded-full px-2 py-0.5 font-mono text-[10px]",
                      theme.badgeClass,
                    )}
                  >
                    {item.badge}
                  </span>
                  <span
                    className={cn(
                      "flex h-6 w-6 items-center justify-center transition-all",
                      theme.linkIconClass,
                    )}
                  >
                    <ArrowUpRight className="h-3 w-3 transition-transform group-hover:-translate-y-0.5 group-hover:translate-x-0.5" />
                  </span>
                </span>
              </motion.div>
            ))}
          </div>
          <p className={cn("mt-6 text-[10px] font-medium", theme.footerClass)}>
            Powered by BioLynq
          </p>
        </div>
      </div>

      {/* Interactive Theme Pills */}
      <div className="mt-5 flex flex-wrap items-center justify-center gap-1.5">
        {BIO_THEME_LIST.map((t) => (
          <button
            key={t.id}
            type="button"
            onClick={() => setThemeId(t.id)}
            className={cn(
              "relative rounded-full px-3 py-1.5 text-[11px] font-medium transition",
              themeId === t.id
                ? "text-foreground"
                : "text-muted-foreground hover:text-foreground",
            )}
          >
            {themeId === t.id ? (
              <motion.span
                layoutId="landing-theme-pill"
                className="absolute inset-0 -z-10 rounded-full border border-border bg-card shadow-sm"
                transition={{ type: "spring", bounce: 0.2, duration: 0.35 }}
              />
            ) : null}
            {t.name.split(" ")[0]}
          </button>
        ))}
      </div>
    </div>
  )
}
