"use client"

import * as React from "react"
import { motion } from "motion/react"
import { ArrowUpRight, ChevronLeft, ChevronRight, Globe } from "lucide-react"

import { BioDecorations } from "@/features/bio/components/bio-decorations"
import { BIO_THEME_LIST } from "@/features/bio/themes"
import { cn } from "@workspace/ui/lib/utils"

const SAMPLE_CARDS = [
  { name: "Maya Lin", handle: "@mayalin", initials: "ML" },
  { name: "Arjun Rao", handle: "@arjunrao", initials: "AR" },
  { name: "Sora Sato", handle: "@sorasato", initials: "SS" },
  { name: "Leo Park", handle: "@leopark", initials: "LP" },
]

const CARD_STRIDE = 292 // w-68 (272px) + gap-5 (20px)

export function ThemeCarousel() {
  const scrollerRef = React.useRef<HTMLDivElement>(null)
  const [paused, setPaused] = React.useState(false)
  const [activeIndex, setActiveIndex] = React.useState(0)

  const scrollByCard = React.useCallback((direction: 1 | -1) => {
    const el = scrollerRef.current
    if (!el) return
    const nextLeft = el.scrollLeft + direction * CARD_STRIDE
    if (direction === 1 && nextLeft + el.clientWidth >= el.scrollWidth - 8) {
      el.scrollTo({ left: 0, behavior: "smooth" })
      setActiveIndex(0)
      return
    }
    el.scrollTo({ left: Math.max(0, nextLeft), behavior: "smooth" })
    setActiveIndex((prev) => {
      const next = prev + direction
      if (next < 0) return BIO_THEME_LIST.length - 1
      return next % BIO_THEME_LIST.length
    })
  }, [])

  React.useEffect(() => {
    if (paused) return
    const id = setInterval(() => scrollByCard(1), 3600)
    return () => clearInterval(id)
  }, [paused, scrollByCard])

  return (
    <div
      className="relative"
      onMouseEnter={() => setPaused(true)}
      onMouseLeave={() => setPaused(false)}
    >
      {/* Controls */}
      <div className="mb-6 flex items-center justify-between gap-4">
        <div className="flex items-center gap-1.5">
          {BIO_THEME_LIST.slice(0, 6).map((t, idx) => (
            <button
              key={t.id}
              type="button"
              aria-label={`View ${t.name}`}
              onClick={() => {
                const el = scrollerRef.current
                if (!el) return
                el.scrollTo({ left: idx * CARD_STRIDE, behavior: "smooth" })
                setActiveIndex(idx)
              }}
              className={cn(
                "h-1.5 rounded-full transition-all",
                activeIndex % 6 === idx
                  ? "w-7 bg-foreground"
                  : "w-1.5 bg-foreground/20 hover:bg-foreground/40"
              )}
            />
          ))}
        </div>
        <div className="flex items-center gap-2">
          <button
            type="button"
            onClick={() => scrollByCard(-1)}
            aria-label="Previous themes"
            className="flex h-9 w-9 items-center justify-center rounded-full border border-border bg-card text-foreground shadow-xs transition hover:bg-accent"
          >
            <ChevronLeft className="h-4 w-4" />
          </button>
          <button
            type="button"
            onClick={() => scrollByCard(1)}
            aria-label="Next themes"
            className="flex h-9 w-9 items-center justify-center rounded-full border border-border bg-card text-foreground shadow-xs transition hover:bg-accent"
          >
            <ChevronRight className="h-4 w-4" />
          </button>
        </div>
      </div>

      {/* Horizontal Carousel */}
      <div
        ref={scrollerRef}
        className="scrollbar-none flex snap-x snap-mandatory gap-5 overflow-x-auto pb-4 [-ms-overflow-style:none] [&::-webkit-scrollbar]:hidden"
      >
        {BIO_THEME_LIST.map((theme, idx) => {
          const sample = SAMPLE_CARDS[idx % SAMPLE_CARDS.length]!
          return (
            <motion.div
              key={theme.id}
              initial={{ opacity: 0, y: 16 }}
              whileInView={{ opacity: 1, y: 0 }}
              viewport={{ once: true, amount: 0.2 }}
              transition={{ duration: 0.4, delay: Math.min(idx * 0.04, 0.3) }}
              whileHover={{ y: -4 }}
              className={cn(
                "relative flex h-96 w-68 shrink-0 snap-start flex-col items-center overflow-hidden rounded-4xl border p-5 text-center shadow-lg transition-shadow hover:shadow-xl",
                theme.pageClass,
                theme.isDark ? "border-white/12" : "border-black/10"
              )}
            >
              <BioDecorations theme={theme} compact />

              <div className="relative z-10 flex w-full flex-1 flex-col items-center">
                <span
                  className={cn(
                    "mb-4 rounded-full px-2.5 py-0.5 text-[10px] font-medium",
                    theme.badgeClass
                  )}
                >
                  {theme.name}
                </span>

                <div
                  className={cn(
                    "flex h-12 w-12 items-center justify-center rounded-full bg-linear-to-br from-indigo-500 via-violet-500 to-fuchsia-500 text-sm font-bold text-white",
                    theme.avatarRingClass
                  )}
                >
                  {sample.initials}
                </div>
                <p className={cn("mt-3 text-sm", theme.titleClass)}>
                  {sample.name}
                </p>
                <p
                  className={cn(
                    "mt-0.5 text-[10px] font-medium tracking-wider opacity-75",
                    theme.subtitleClass
                  )}
                >
                  {sample.handle}
                </p>

                <span
                  className={cn(
                    "mt-2 inline-flex items-center gap-1 px-2 py-0.5 text-[10px] font-medium",
                    theme.badgeShapeClass,
                    theme.badgeClass
                  )}
                >
                  <Globe className="h-2.5 w-2.5" />
                  Featured
                </span>

                <div className="mt-4 w-full space-y-2">
                  {["Portfolio & Work", "Latest Video", "Book a Call"].map(
                    (label) => (
                      <div
                        key={label}
                        className={cn(
                          "flex items-center justify-between px-3.5 py-2.5 text-[11px] font-medium",
                          theme.linkRadiusClass,
                          theme.linkClass
                        )}
                      >
                        <span className="truncate">{label}</span>
                        <span
                          className={cn(
                            "flex h-5 w-5 shrink-0 items-center justify-center",
                            theme.linkIconClass
                          )}
                        >
                          <ArrowUpRight className="h-3 w-3" />
                        </span>
                      </div>
                    )
                  )}
                </div>

                <p
                  className={cn("mt-auto pt-4 text-[10px]", theme.footerClass)}
                >
                  {theme.tagline}
                </p>
              </div>
            </motion.div>
          )
        })}
      </div>
    </div>
  )
}
