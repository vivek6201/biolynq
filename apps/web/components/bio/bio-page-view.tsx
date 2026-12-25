"use client"

import * as React from "react"
import { motion } from "motion/react"
import { ExternalLink, Pin } from "lucide-react"

import { AuraBackground } from "@/components/motion/primitives"
import { resolveBioTheme, type BioThemeId } from "@/lib/bio-themes"
import { cn } from "@workspace/ui/lib/utils"

export interface PreviewLinkItem {
  id: string
  title: string
  url: string
  is_pinned?: boolean
  short_code?: string
}

export function BioPageView({
  username,
  displayName,
  bio,
  avatarUrl,
  themePreset,
  links,
  compact = false,
  interactive = true,
}: {
  username: string
  displayName: string
  bio: string
  avatarUrl?: string
  themePreset: BioThemeId | string
  links: PreviewLinkItem[]
  compact?: boolean
  interactive?: boolean
}) {
  const theme = resolveBioTheme({ preset: themePreset })
  const initials = (displayName || username || "BL")
    .split(" ")
    .map((s) => s[0])
    .join("")
    .slice(0, 2)
    .toUpperCase()

  const pinnedLinks = links.filter((l) => l.is_pinned)
  const regularLinks = links.filter((l) => !l.is_pinned)
  const hrefFor = (link: PreviewLinkItem) =>
    link.short_code
      ? `/s/${encodeURIComponent(link.short_code)}`
      : `/l/${encodeURIComponent(link.id)}`

  return (
    <div
      className={cn(
        "relative flex flex-col overflow-hidden transition-all duration-500",
        theme.pageClass,
        compact
          ? "min-h-[560px] rounded-[2.25rem] border-[6px] border-zinc-900/90 p-5 shadow-2xl dark:border-zinc-800"
          : "min-h-screen px-4 py-14 sm:px-6 sm:py-20",
      )}
    >
      <AuraBackground blobAClass={theme.auroraA} blobBClass={theme.auroraB} />

      <div
        className={cn(
          "relative z-10 mx-auto flex w-full flex-1 flex-col items-center text-center",
          compact ? "max-w-xs pt-4" : "max-w-lg",
        )}
      >
        {/* Avatar */}
        {avatarUrl ? (
          // eslint-disable-next-line @next/next/no-img-element
          <img
            src={avatarUrl}
            alt={displayName || username}
            className={cn(
              "rounded-full object-cover",
              compact ? "h-16 w-16" : "h-24 w-24",
              theme.avatarRingClass,
            )}
          />
        ) : (
          <div
            className={cn(
              "flex items-center justify-center rounded-full bg-gradient-to-br from-indigo-500 via-violet-500 to-fuchsia-500 font-bold text-white",
              compact ? "h-16 w-16 text-lg" : "h-24 w-24 text-2xl",
              theme.avatarRingClass,
            )}
          >
            {initials}
          </div>
        )}

        <h1
          className={cn(
            "mt-4",
            compact ? "text-lg" : "text-2xl sm:text-3xl",
            theme.titleClass,
          )}
        >
          {displayName || username}
        </h1>
        <p className={cn("mt-0.5 text-xs sm:text-sm", theme.subtitleClass)}>
          @{username}
        </p>

        {/* Pinned Link Badges below @username */}
        {pinnedLinks.length > 0 ? (
          <div className="mt-3 flex flex-wrap items-center justify-center gap-1.5">
            {pinnedLinks.map((link) => {
              const badgeClasses = cn(
                "inline-flex items-center gap-1 rounded-full px-2.5 py-1 text-[11px] font-medium backdrop-blur-md transition hover:scale-[1.04]",
                theme.badgeClass,
              )
              return interactive ? (
                <a
                  key={`pin-${link.id}`}
                  href={hrefFor(link)}
                  target="_blank"
                  rel="noopener noreferrer"
                  className={badgeClasses}
                >
                  <Pin className="h-3 w-3" />
                  <span className="max-w-[140px] truncate">{link.title}</span>
                </a>
              ) : (
                <span key={`pin-${link.id}`} className={badgeClasses}>
                  <Pin className="h-3 w-3" />
                  <span className="max-w-[120px] truncate">{link.title}</span>
                </span>
              )
            })}
          </div>
        ) : null}

        {bio ? (
          <p
            className={cn(
              "mt-3 max-w-md leading-relaxed",
              compact ? "text-xs" : "text-sm sm:text-[15px]",
              theme.bioClass,
            )}
          >
            {bio}
          </p>
        ) : null}

        {/* Links (unpinned only; pinned links appear as badges above) */}
        <div className={cn("w-full space-y-3", compact ? "mt-6" : "mt-9")}>
          {regularLinks.length === 0 ? (
            pinnedLinks.length === 0 ? (
              <div
                className={cn(
                  "rounded-2xl border border-dashed px-4 py-6 text-xs opacity-70",
                  theme.cardClass,
                )}
              >
                No links published yet.
              </div>
            ) : null
          ) : (
            regularLinks.map((link, idx) => {
              const content = (
                <>
                  <span className="truncate">{link.title}</span>
                  <span className="flex shrink-0 items-center gap-2">
                    {link.short_code ? (
                      <span
                        className={cn(
                          "rounded-full px-2 py-0.5 font-mono text-[10px]",
                          theme.badgeClass,
                        )}
                      >
                        /{link.short_code}
                      </span>
                    ) : null}
                    <ExternalLink className="h-3.5 w-3.5 opacity-60 transition-transform group-hover:translate-x-0.5" />
                  </span>
                </>
              )

              const classes = cn(
                "group flex w-full items-center justify-between gap-3 rounded-2xl font-medium transition-all duration-200",
                compact
                  ? "px-4 py-3 text-xs"
                  : "px-5 py-4 text-sm sm:text-[15px]",
                theme.linkClass,
                theme.linkHoverClass,
              )

              return interactive ? (
                <motion.a
                  key={link.id}
                  href={hrefFor(link)}
                  target="_blank"
                  rel="noopener noreferrer"
                  initial={{ opacity: 0, y: 12 }}
                  animate={{ opacity: 1, y: 0 }}
                  transition={{
                    duration: 0.35,
                    delay: Math.min(idx * 0.05, 0.4),
                  }}
                  whileHover={{ scale: 1.015 }}
                  whileTap={{ scale: 0.985 }}
                  className={classes}
                >
                  {content}
                </motion.a>
              ) : (
                <div key={link.id} className={classes}>
                  {content}
                </div>
              )
            })
          )}
        </div>

        <div
          className={cn(
            "mt-auto pt-10 text-[11px] font-medium tracking-wide",
            theme.footerClass,
          )}
        >
          Powered by BioLynq
        </div>
      </div>
    </div>
  )
}
