"use client"

import * as React from "react"
import { MoreVertical } from "lucide-react"

import { cn } from "@workspace/ui/lib/utils"

/**
 * Extracts a YouTube video ID from standard watch, short (youtu.be),
 * shorts, or embed URLs. Returns null for non-video URLs.
 */
export function extractYouTubeVideoId(rawUrl: string): string | null {
  try {
    const u = new URL(rawUrl)
    const host = u.hostname.toLowerCase().replace(/^www\./, "")

    if (host === "youtu.be") {
      const id = u.pathname.slice(1).split("/")[0]
      return id && /^[a-zA-Z0-9_-]{11}$/.test(id) ? id : null
    }
    if (
      host === "youtube.com" ||
      host === "m.youtube.com" ||
      host === "youtube-nocookie.com"
    ) {
      if (u.pathname === "/watch") {
        const v = u.searchParams.get("v")
        return v && /^[a-zA-Z0-9_-]{11}$/.test(v) ? v : null
      }
      const match = u.pathname.match(
        /^\/(embed|shorts|live)\/([a-zA-Z0-9_-]{11})/,
      )
      if (match?.[2]) return match[2]
    }
  } catch {
    return null
  }
  return null
}

/**
 * Privacy-enhanced, lazy click-to-play YouTube embed card.
 * Edge-to-edge 16:9 poster with a subtle footer bar that matches light/dark bio themes.
 */
export function YouTubeEmbedCard({
  videoId,
  title,
  thumbnailUrl,
  isDark = true,
  compact,
  interactive = true,
  onShare,
}: {
  videoId: string
  title: string
  thumbnailUrl?: string
  isDark?: boolean
  compact?: boolean
  interactive?: boolean
  onShare?: () => void
}) {
  const [playing, setPlaying] = React.useState(false)
  const poster =
    thumbnailUrl || `https://i.ytimg.com/vi/${videoId}/hqdefault.jpg`

  return (
    <div
      className={cn(
        "w-full overflow-hidden rounded-2xl border shadow-lg backdrop-blur-md",
        isDark
          ? "border-white/15 bg-black/55 text-white"
          : "border-black/10 bg-white/85 text-zinc-950",
      )}
    >
      <div className="relative aspect-video w-full overflow-hidden bg-black">
        {playing && interactive ? (
          <iframe
            src={`https://www.youtube-nocookie.com/embed/${videoId}?autoplay=1&rel=0`}
            title={title}
            allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture"
            allowFullScreen
            className="h-full w-full border-0"
          />
        ) : (
          <button
            type="button"
            disabled={!interactive}
            onClick={() => setPlaying(true)}
            aria-label={`Play ${title}`}
            className="group relative flex h-full w-full items-center justify-center overflow-hidden"
          >
            {/* eslint-disable-next-line @next/next/no-img-element */}
            <img
              src={poster}
              alt={title}
              loading="lazy"
              decoding="async"
              className="absolute inset-0 h-full w-full object-cover transition duration-300 group-hover:scale-105"
            />
            <span className="absolute inset-0 bg-linear-to-t from-black/50 via-black/10 to-transparent transition group-hover:from-black/60" />
            <span className="relative z-10 flex h-11 w-15 items-center justify-center rounded-xl bg-[#FF0000]/95 text-white shadow-xl ring-1 ring-white/20 transition duration-200 group-hover:scale-110 group-hover:bg-[#FF0000]">
              <svg
                viewBox="0 0 24 24"
                fill="currentColor"
                className="h-5 w-5 translate-x-0.5"
              >
                <path d="M8 5v14l11-7z" />
              </svg>
            </span>
          </button>
        )}
      </div>

      <div
        className={cn(
          "flex items-center justify-between gap-2.5",
          compact ? "px-3 py-2" : "px-4 py-2.5",
        )}
      >
        <div className="flex min-w-0 items-center gap-2">
          <svg
            viewBox="0 0 24 24"
            fill="currentColor"
            className="h-4 w-4 shrink-0 text-[#FF0000]"
            aria-hidden="true"
          >
            <path d="M23.5 6.19a3.02 3.02 0 0 0-2.12-2.14C19.5 3.55 12 3.55 12 3.55s-7.5 0-9.38.5A3.02 3.02 0 0 0 .5 6.19 31.3 31.3 0 0 0 0 12a31.3 31.3 0 0 0 .5 5.81 3.02 3.02 0 0 0 2.12 2.14c1.88.5 9.38.5 9.38.5s7.5 0 9.38-.5a3.02 3.02 0 0 0 2.12-2.14A31.3 31.3 0 0 0 24 12a31.3 31.3 0 0 0-.5-5.81ZM9.55 15.57V8.43L15.82 12l-6.27 3.57Z" />
          </svg>
          <p
            className={cn(
              "truncate font-medium",
              compact ? "text-xs" : "text-[13px]",
            )}
          >
            {title}
          </p>
        </div>
        {onShare && interactive ? (
          <button
            type="button"
            onClick={onShare}
            aria-label={`Share ${title}`}
            title="Share video"
            className={cn(
              "flex h-7 w-7 shrink-0 items-center justify-center rounded-full opacity-70 transition hover:opacity-100",
              isDark ? "hover:bg-white/15" : "hover:bg-black/10",
            )}
          >
            <MoreVertical className="h-3.5 w-3.5" />
          </button>
        ) : null}
      </div>
    </div>
  )
}
