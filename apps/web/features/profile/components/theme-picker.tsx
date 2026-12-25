"use client"

import { Check } from "lucide-react"
import { motion } from "motion/react"
import { BIO_THEME_LIST, type BioThemeId } from "@/features/bio/themes"
import { cn } from "@workspace/ui/lib/utils"

export function ThemePicker({
  value,
  onChange,
}: {
  value: BioThemeId
  onChange: (next: BioThemeId) => void
}) {
  return (
    <div className="grid gap-3 sm:grid-cols-2">
      {BIO_THEME_LIST.map((theme) => {
        const selected = value === theme.id
        return (
          <motion.button
            key={theme.id}
            type="button"
            whileHover={{ y: -1 }}
            whileTap={{ scale: 0.98 }}
            onClick={() => onChange(theme.id)}
            className={cn(
              "relative flex items-center gap-3 rounded-2xl border p-3 text-left transition-colors",
              selected
                ? "border-indigo-500 bg-indigo-500/5"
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
                "relative flex h-12 w-12 shrink-0 flex-col items-center justify-center gap-1 rounded-xl bg-linear-to-br p-1.5 shadow-inner",
                theme.swatch,
              )}
            >
              <span
                className={cn(
                  "h-2.5 w-2.5 rounded-full",
                  theme.isDark ? "bg-white/85" : "bg-zinc-900/75",
                )}
              />
              <span
                className={cn(
                  "h-1.5 w-7 rounded-full",
                  theme.isDark ? "bg-white/40" : "bg-zinc-900/25",
                )}
              />
              <span
                className={cn(
                  "h-1.5 w-6 rounded-full",
                  theme.isDark ? "bg-white/25" : "bg-zinc-900/15",
                )}
              />
              {selected ? (
                <span className="absolute -right-1 -top-1 flex h-4 w-4 items-center justify-center rounded-full bg-indigo-600 text-white shadow-sm">
                  <Check className="h-2.5 w-2.5" />
                </span>
              ) : null}
            </span>

            <div className="min-w-0">
              <p className="truncate text-xs font-semibold">{theme.name}</p>
              <p className="truncate text-[11px] text-muted-foreground">
                {theme.tagline}
              </p>
            </div>
          </motion.button>
        )
      })}
    </div>
  )
}
