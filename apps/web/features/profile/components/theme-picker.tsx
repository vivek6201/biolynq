"use client"

import * as React from "react"
import { Check, Lock } from "lucide-react"
import { motion } from "motion/react"

import {
  BIO_THEME_CATEGORIES,
  BIO_THEME_LIST,
  type BioThemeCategory,
  type BioThemeId,
} from "@/features/bio/themes"
import {
  FREE_THEME_PRESETS,
  toastUpgradeRequired,
} from "@/hooks/use-entitlements"
import { cn } from "@workspace/ui/lib/utils"

export function ThemePicker({
  value,
  onChange,
  canUseAllThemes = true,
}: {
  value: BioThemeId
  onChange: (next: BioThemeId) => void
  canUseAllThemes?: boolean
}) {
  const [category, setCategory] = React.useState<"all" | BioThemeCategory>("all")

  const filtered =
    category === "all"
      ? BIO_THEME_LIST
      : BIO_THEME_LIST.filter((t) => t.category === category)

  return (
    <div className="space-y-4">
      {/* Category filter pills */}
      <div className="flex flex-wrap items-center gap-1.5">
        {BIO_THEME_CATEGORIES.map((cat) => {
          const active = category === cat.id
          return (
            <button
              key={cat.id}
              type="button"
              onClick={() => setCategory(cat.id)}
              className={cn(
                "relative rounded-full px-3 py-1.5 text-[11px] font-medium transition-colors",
                active
                  ? "text-background"
                  : "border border-border/70 bg-muted/40 text-muted-foreground hover:text-foreground",
              )}
            >
              {active ? (
                <motion.span
                  layoutId="theme-category-pill"
                  className="absolute inset-0 rounded-full bg-foreground shadow-xs"
                  transition={{ type: "spring", stiffness: 380, damping: 30 }}
                />
              ) : null}
              <span className="relative z-10">{cat.label}</span>
            </button>
          )
        })}
      </div>

      {/* Theme Grid */}
      <div className="grid gap-3 sm:grid-cols-2">
        {filtered.map((theme) => {
          const selected = value === theme.id
          const locked = !canUseAllThemes && !FREE_THEME_PRESETS.has(theme.id)
          return (
            <motion.button
              key={theme.id}
              layout
              type="button"
              whileHover={{ y: -1 }}
              whileTap={{ scale: 0.98 }}
              onClick={() => {
                if (locked) {
                  toastUpgradeRequired(
                    `${theme.name} is a Basic/Pro theme. Upgrade to unlock all 14 themes.`,
                  )
                  return
                }
                onChange(theme.id)
              }}
              className={cn(
                "relative flex items-center gap-3 rounded-2xl border p-3 text-left transition-colors",
                selected
                  ? "border-indigo-500 bg-indigo-500/5"
                  : locked
                    ? "border-border/50 bg-muted/20 opacity-80 hover:border-violet-500/40"
                    : "border-border/70 bg-background/60 hover:border-foreground/30",
              )}
            >
              {selected ? (
                <motion.span
                  layoutId="active-theme-ring"
                  className="pointer-events-none absolute inset-0 rounded-2xl ring-2 ring-indigo-500/25"
                  transition={{ type: "spring", stiffness: 320, damping: 26 }}
                />
              ) : null}

              {/* Mini bio card preview swatch */}
              <span
                className={cn(
                  "relative flex h-12 w-12 shrink-0 flex-col items-center justify-center gap-1 overflow-hidden rounded-xl bg-linear-to-br p-1.5 shadow-inner",
                  theme.swatch,
                )}
              >
                {theme.backgroundImage ? (
                  // eslint-disable-next-line @next/next/no-img-element
                  <img
                    src={theme.backgroundImage}
                    alt=""
                    loading="lazy"
                    decoding="async"
                    className="absolute inset-0 h-full w-full object-cover"
                  />
                ) : null}
                <span
                  className={cn(
                    "relative z-10 h-2.5 w-2.5 rounded-full",
                    theme.isDark ? "bg-white/85" : "bg-zinc-900/75",
                  )}
                />
                <span
                  className={cn(
                    "relative z-10 h-1.5 w-7 rounded-full",
                    theme.isDark ? "bg-white/40" : "bg-zinc-900/25",
                  )}
                />
                <span
                  className={cn(
                    "relative z-10 h-1.5 w-6 rounded-full",
                    theme.isDark ? "bg-white/25" : "bg-zinc-900/15",
                  )}
                />
                {selected ? (
                  <span className="absolute -right-1 -top-1 z-20 flex h-4 w-4 items-center justify-center rounded-full bg-indigo-600 text-white shadow-sm">
                    <Check className="h-2.5 w-2.5" />
                  </span>
                ) : null}
              </span>

              <div className="min-w-0">
                <div className="flex items-center gap-1.5">
                  <p className="truncate text-xs font-semibold">{theme.name}</p>
                  {locked ? (
                    <span className="inline-flex shrink-0 items-center gap-0.5 rounded-full bg-amber-500/15 px-1.5 py-0.5 text-[9px] font-semibold uppercase tracking-wide text-amber-700 dark:text-amber-300">
                      <Lock className="h-2.5 w-2.5" />
                      Pro
                    </span>
                  ) : null}
                  {theme.category === "anime" ? (
                    <span className="shrink-0 rounded-full bg-violet-500/12 px-1.5 py-0.5 text-[9px] font-semibold uppercase tracking-wide text-violet-600 dark:text-violet-300">
                      Anime
                    </span>
                  ) : null}
                </div>
                <p className="truncate text-[11px] text-muted-foreground">
                  {theme.tagline}
                </p>
              </div>
            </motion.button>
          )
        })}
      </div>
    </div>
  )
}
