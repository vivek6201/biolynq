"use client"

import { Check } from "lucide-react"
import { BIO_THEME_LIST, type BioThemeId } from "@/lib/bio-themes"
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
          <button
            key={theme.id}
            type="button"
            onClick={() => onChange(theme.id)}
            className={cn(
              "flex items-center gap-3 rounded-2xl border p-3 text-left transition-all",
              selected
                ? "border-indigo-500 bg-indigo-500/5 ring-2 ring-indigo-500/20"
                : "border-border/70 bg-background/60 hover:border-foreground/30",
            )}
          >
            <span
              className={cn(
                "flex h-11 w-11 shrink-0 items-center justify-center rounded-xl bg-gradient-to-br shadow-inner",
                theme.swatch,
              )}
            >
              {selected ? (
                <Check
                  className={cn(
                    "h-4 w-4",
                    theme.isDark ? "text-white" : "text-zinc-900",
                  )}
                />
              ) : null}
            </span>
            <div className="min-w-0">
              <p className="truncate text-xs font-semibold">{theme.name}</p>
              <p className="truncate text-[11px] text-muted-foreground">
                {theme.tagline}
              </p>
            </div>
          </button>
        )
      })}
    </div>
  )
}
