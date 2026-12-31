"use client"

import * as React from "react"
import dynamic from "next/dynamic"
import { motion } from "motion/react"
import { ArrowUpRight, MoreVertical, Share2 } from "lucide-react"

import { BioBackdrop } from "@/features/bio/components/bio-backdrop"
import { BioDecorations } from "@/features/bio/components/bio-decorations"
import { BioJoinFooter } from "@/features/bio/components/bio-join-footer"
import { LinkIcon } from "@/features/bio/components/link-icon"
import {
  YouTubeEmbedCard,
  extractYouTubeVideoId,
} from "@/features/bio/components/youtube-embed"
import { resolveBioTheme } from "@/features/bio/themes"
import { cn } from "@workspace/ui/lib/utils"

const ShareProfileModal = dynamic(
  () =>
    import("@/features/bio/components/share-profile-modal").then(
      (m) => m.ShareProfileModal,
    ),
  { ssr: false },
)

export interface PreviewLinkItem {
  id: string
  title: string
  url: string
  thumbnail_url?: string
  is_pinned?: boolean
  short_code?: string
}

export function BioPageView({
  username,
  displayName,
  bio,
  avatarUrl,
  backgroundImage,
  themePreset,
  links,
  hideBranding = false,
  compact = false,
  interactive = true,
}: {
  username: string
  displayName: string
  bio: string
  avatarUrl?: string
  backgroundImage?: string
  themePreset: string
  links: PreviewLinkItem[]
  hideBranding?: boolean
  compact?: boolean
  interactive?: boolean
}) {
  const baseTheme = resolveBioTheme({ preset: themePreset })
  const theme = backgroundImage
    ? {
        ...baseTheme,
        backgroundImage,
        backgroundOverlayClass:
          baseTheme.backgroundOverlayClass ??
          (baseTheme.isDark ? "bg-black/50" : "bg-white/35"),
      }
    : baseTheme
  const [shareOpen, setShareOpen] = React.useState(false)
  const [shareLink, setShareLink] = React.useState<PreviewLinkItem | null>(null)
  const shareYtId = shareLink ? extractYouTubeVideoId(shareLink.url) : null
  const sharePreviewImage =
    shareLink?.thumbnail_url ||
    (shareYtId
      ? `https://i.ytimg.com/vi/${shareYtId}/hqdefault.jpg`
      : undefined) ||
    avatarUrl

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
          ? "min-h-140 rounded-[2.25rem] border-[6px] border-zinc-900/90 p-5 shadow-2xl dark:border-zinc-800"
          : "min-h-screen px-4 py-14 sm:px-6 sm:py-20"
      )}
    >
      <BioBackdrop theme={theme} />
      <BioDecorations theme={theme} compact={compact} />

      {/* Top Share Pill (public page only) */}
      {!compact && interactive ? (
        <motion.button
          type="button"
          onClick={() => setShareOpen(true)}
          initial={{ opacity: 0, y: -8 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.4, delay: 0.1 }}
          whileHover={{ scale: 1.05 }}
          whileTap={{ scale: 0.94 }}
          aria-label="Share profile"
          className={cn(
            "absolute top-4 right-4 z-20 inline-flex items-center gap-1.5 rounded-full px-3.5 py-2 text-xs font-medium transition sm:top-6 sm:right-6",
            theme.footerPillClass,
            theme.footerClass
          )}
        >
          <Share2 className="h-3.5 w-3.5" />
          <span>Share</span>
        </motion.button>
      ) : null}

      <div
        className={cn(
          "relative z-10 mx-auto flex w-full flex-1 flex-col items-center text-center",
          compact ? "max-w-xs pt-4" : "max-w-lg"
        )}
      >
        {/* Avatar with optional animated gradient halo */}
        <motion.div
          initial={interactive ? { opacity: 0, scale: 0.8 } : false}
          animate={{ opacity: 1, scale: 1 }}
          transition={{ type: "spring", stiffness: 260, damping: 20 }}
          className="relative"
        >
          {theme.avatarHaloClass ? (
            <motion.div
              aria-hidden
              animate={{ rotate: 360 }}
              transition={{ duration: 10, repeat: Infinity, ease: "linear" }}
              className={cn(
                "absolute -inset-1 rounded-full bg-linear-to-tr opacity-75 blur-[3px]",
                theme.avatarHaloClass
              )}
            />
          ) : null}

          {avatarUrl ? (
            // eslint-disable-next-line @next/next/no-img-element
            <img
              src={avatarUrl}
              alt={displayName || username}
              className={cn(
                "relative rounded-full object-cover",
                compact ? "h-16 w-16" : "h-24 w-24",
                theme.avatarRingClass
              )}
            />
          ) : (
            <div
              className={cn(
                "relative flex items-center justify-center rounded-full bg-linear-to-br from-indigo-500 via-violet-500 to-fuchsia-500 font-bold text-white",
                compact ? "h-16 w-16 text-lg" : "h-24 w-24 text-2xl",
                theme.avatarRingClass
              )}
            >
              {initials}
            </div>
          )}
        </motion.div>

        {/* Name & Handle */}
        <motion.h1
          initial={interactive ? { opacity: 0, y: 10 } : false}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.4, delay: 0.08 }}
          className={cn(
            "mt-4",
            compact ? "text-lg" : "text-2xl sm:text-3xl",
            theme.titleClass
          )}
        >
          {displayName || username}
        </motion.h1>
        <motion.p
          initial={interactive ? { opacity: 0, y: 6 } : false}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.35, delay: 0.14 }}
          className={cn(
            "mt-0.5 text-[11px] font-medium tracking-wider opacity-75 sm:text-xs",
            theme.subtitleClass
          )}
        >
          @{username}
        </motion.p>

        {/* Pinned Social Logo Row below @username */}
        {pinnedLinks.length > 0 ? (
          <motion.div
            initial={interactive ? { opacity: 0, y: 8 } : false}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.35, delay: 0.2 }}
            className="mt-4 flex flex-wrap items-center justify-center gap-2.5"
          >
            {pinnedLinks.map((link, idx) => {
              const iconClasses = cn(
                "inline-flex h-10 w-10 items-center justify-center rounded-full transition-all duration-200 hover:-translate-y-0.5 hover:scale-110",
                theme.isDark
                  ? "text-white/90 hover:bg-white/12 hover:text-white"
                  : "text-zinc-900/90 hover:bg-black/8 hover:text-zinc-950"
              )
              return interactive ? (
                <motion.a
                  key={`pin-${link.id}`}
                  href={hrefFor(link)}
                  target="_blank"
                  rel="noopener noreferrer"
                  title={link.title}
                  aria-label={link.title}
                  initial={{ opacity: 0, scale: 0.85 }}
                  animate={{ opacity: 1, scale: 1 }}
                  transition={{
                    type: "spring",
                    stiffness: 320,
                    damping: 22,
                    delay: 0.2 + idx * 0.05,
                  }}
                  whileTap={{ scale: 0.92 }}
                  className={iconClasses}
                >
                  <LinkIcon url={link.url} thumbnailUrl={link.thumbnail_url} />
                </motion.a>
              ) : (
                <span
                  key={`pin-${link.id}`}
                  title={link.title}
                  className={cn(iconClasses, "h-8 w-8")}
                >
                  <LinkIcon
                    url={link.url}
                    thumbnailUrl={link.thumbnail_url}
                    className="h-4 w-4"
                  />
                </span>
              )
            })}
          </motion.div>
        ) : null}

        {bio ? (
          <motion.p
            initial={interactive ? { opacity: 0, y: 8 } : false}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.4, delay: 0.22 }}
            className={cn(
              "mt-3.5 max-w-md leading-relaxed",
              compact ? "text-xs" : "text-sm sm:text-[15px]",
              theme.bioClass
            )}
          >
            {bio}
          </motion.p>
        ) : null}

        {/* Link Stack with staggered spring entrance & shimmer sweep */}
        <div className={cn("w-full space-y-3", compact ? "mt-6" : "mt-9")}>
          {regularLinks.length === 0 ? (
            pinnedLinks.length === 0 ? (
              <div
                className={cn(
                  "rounded-2xl border border-dashed px-4 py-6 text-xs opacity-70",
                  theme.cardClass
                )}
              >
                No links published yet.
              </div>
            ) : null
          ) : (
            regularLinks.map((link, idx) => {
              const ytVideoId = extractYouTubeVideoId(link.url)
              if (ytVideoId) {
                return (
                  <motion.div
                    key={link.id}
                    initial={interactive ? { opacity: 0, y: 18, scale: 0.97 } : false}
                    animate={{ opacity: 1, y: 0, scale: 1 }}
                    transition={{
                      type: "spring",
                      stiffness: 280,
                      damping: 22,
                      delay: Math.min(0.24 + idx * 0.06, 0.72),
                    }}
                  >
                    <YouTubeEmbedCard
                      videoId={ytVideoId}
                      title={link.title}
                      thumbnailUrl={link.thumbnail_url}
                      isDark={theme.isDark}
                      compact={compact}
                      interactive={interactive}
                      onShare={() => {
                        setShareLink(link)
                        setShareOpen(true)
                      }}
                    />
                  </motion.div>
                )
              }

              const content = (
                <>
                  {/* Hover shimmer light sweep */}
                  <span
                    aria-hidden
                    className={cn(
                      "pointer-events-none absolute inset-0 -translate-x-full bg-linear-to-r from-transparent to-transparent transition-transform duration-700 ease-out group-hover:translate-x-full",
                      theme.shimmerClass
                    )}
                  />
                  <span className="relative z-10 flex min-w-0 items-center gap-3">
                    {link.thumbnail_url ? (
                      // eslint-disable-next-line @next/next/no-img-element
                      <img
                        src={link.thumbnail_url}
                        alt=""
                        loading="lazy"
                        decoding="async"
                        className={cn(
                          "shrink-0 rounded-full object-cover ring-1 ring-black/10 dark:ring-white/15",
                          compact ? "h-7 w-7" : "h-9 w-9",
                        )}
                      />
                    ) : null}
                    <span className="truncate">{link.title}</span>
                  </span>
                  <span className="relative z-10 flex shrink-0 items-center gap-1.5">
                    {link.short_code ? (
                      <span
                        className={cn(
                          "rounded-full px-2 py-0.5 font-mono text-[10px]",
                          theme.badgeClass
                        )}
                      >
                        /{link.short_code}
                      </span>
                    ) : null}
                    {interactive ? (
                      <button
                        type="button"
                        onClick={(e) => {
                          e.preventDefault()
                          e.stopPropagation()
                          setShareLink(link)
                          setShareOpen(true)
                        }}
                        aria-label={`Share ${link.title}`}
                        title="Share link"
                        className="flex h-7 w-7 items-center justify-center rounded-full opacity-65 transition hover:bg-black/10 hover:opacity-100 dark:hover:bg-white/15"
                      >
                        <MoreVertical className="h-3.5 w-3.5" />
                      </button>
                    ) : (
                      <span
                        className={cn(
                          "flex h-7 w-7 items-center justify-center transition-all duration-200",
                          theme.linkIconClass
                        )}
                      >
                        <ArrowUpRight className="h-3.5 w-3.5 transition-transform duration-200 group-hover:translate-x-0.5 group-hover:-translate-y-0.5" />
                      </span>
                    )}
                  </span>
                </>
              )

              const classes = cn(
                "group relative flex w-full items-center justify-between gap-3 overflow-hidden font-medium transition-all duration-250",
                theme.linkRadiusClass,
                compact
                  ? "px-4 py-3 text-xs"
                  : "px-5 py-4 text-sm sm:text-[15px]",
                theme.linkClass,
                theme.linkHoverClass
              )

              return interactive ? (
                <motion.a
                  key={link.id}
                  href={hrefFor(link)}
                  target="_blank"
                  rel="noopener noreferrer"
                  initial={{ opacity: 0, y: 18, scale: 0.97 }}
                  animate={{ opacity: 1, y: 0, scale: 1 }}
                  transition={{
                    type: "spring",
                    stiffness: 280,
                    damping: 22,
                    delay: Math.min(0.24 + idx * 0.06, 0.72),
                  }}
                  whileHover={{ y: -2, scale: 1.015 }}
                  whileTap={{ scale: 0.98 }}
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

        {!hideBranding ? (
          <BioJoinFooter
            username={username}
            isDark={theme.isDark}
            compact={compact}
            interactive={interactive}
          />
        ) : null}
      </div>

      {!compact && interactive && shareOpen ? (
        <ShareProfileModal
          open={shareOpen}
          onClose={() => {
            setShareOpen(false)
            setShareLink(null)
          }}
          username={username}
          displayName={displayName}
          avatarUrl={sharePreviewImage}
          initials={initials}
          shareUrlOverride={shareLink ? hrefFor(shareLink) : undefined}
          modalTitle={shareLink ? "Share link" : "Share BioLynq"}
          itemTitle={shareLink?.title}
          itemSubtitle={shareLink ? `@${username}` : undefined}
        />
      ) : null}
    </div>
  )
}
