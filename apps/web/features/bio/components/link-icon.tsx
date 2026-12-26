"use client"

import { Globe, Mail, MessageCircle, Play, Send } from "lucide-react"

import { cn } from "@workspace/ui/lib/utils"

function GitHubMark({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 24 24" fill="currentColor" className={className}>
      <path d="M12 .5A12 12 0 0 0 8.21 23.88c.6.11.82-.26.82-.58v-2.05c-3.34.73-4.04-1.61-4.04-1.61-.55-1.39-1.34-1.76-1.34-1.76-1.09-.75.08-.73.08-.73 1.21.08 1.85 1.24 1.85 1.24 1.07 1.84 2.81 1.31 3.5 1 .11-.78.42-1.31.76-1.61-2.66-.3-5.47-1.33-5.47-5.93 0-1.31.47-2.38 1.24-3.22-.12-.3-.54-1.52.12-3.17 0 0 1.01-.32 3.3 1.23a11.5 11.5 0 0 1 6 0c2.29-1.55 3.3-1.23 3.3-1.23.66 1.65.24 2.87.12 3.17.77.84 1.24 1.91 1.24 3.22 0 4.61-2.81 5.63-5.48 5.92.43.37.81 1.1.81 2.22v3.29c0 .32.22.7.82.58A12 12 0 0 0 12 .5Z" />
    </svg>
  )
}

function XMark({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 24 24" fill="currentColor" className={className}>
      <path d="M18.244 2.25h3.308l-7.227 8.26 8.502 11.24H16.17l-5.214-6.817L4.99 21.75H1.68l7.73-8.835L1.254 2.25H8.08l4.713 6.231zm-1.161 17.52h1.833L7.084 4.126H5.117z" />
    </svg>
  )
}

function InstagramMark({ className }: { className?: string }) {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      className={className}
    >
      <rect width="20" height="20" x="2" y="2" rx="5" ry="5" />
      <path d="M16 11.37A4 4 0 1 1 12.63 8 4 4 0 0 1 16 11.37z" />
      <line x1="17.5" x2="17.51" y1="6.5" y2="6.5" />
    </svg>
  )
}

function LinkedInMark({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 24 24" fill="currentColor" className={className}>
      <path d="M20.447 20.452h-3.554v-5.569c0-1.328-.027-3.037-1.852-3.037-1.853 0-2.136 1.445-2.136 2.939v5.667H9.351V9h3.414v1.561h.046c.477-.9 1.637-1.85 3.37-1.85 3.601 0 4.267 2.37 4.267 5.455v6.286zM5.337 7.433a2.062 2.062 0 1 1 0-4.125 2.062 2.062 0 0 1 0 4.125zM7.119 20.452H3.555V9h3.564v11.452zM22.225 0H1.771C.792 0 0 .774 0 1.729v20.542C0 23.227.792 24 1.771 24h20.451C23.2 24 24 23.227 24 22.271V1.729C24 .774 23.2 0 22.222 0h.003z" />
    </svg>
  )
}

function extractHost(rawUrl: string): string {
  try {
    return new URL(rawUrl).hostname.toLowerCase().replace(/^www\./, "")
  } catch {
    return ""
  }
}

/**
 * Renders the pinned link's uploaded thumbnail/logo when available,
 * or a matching platform icon inferred from the URL (falling back to Globe).
 */
export function LinkIcon({
  url,
  thumbnailUrl,
  className,
}: {
  url: string
  thumbnailUrl?: string
  className?: string
}) {
  if (thumbnailUrl) {
    return (
      // eslint-disable-next-line @next/next/no-img-element
      <img
        src={thumbnailUrl}
        alt=""
        loading="lazy"
        decoding="async"
        className={cn("h-3.5 w-3.5 shrink-0 rounded-full object-cover", className)}
      />
    )
  }

  if (url.toLowerCase().startsWith("mailto:")) {
    return <Mail className={cn("h-3 w-3 shrink-0", className)} />
  }

  const host = extractHost(url)
  if (host.includes("github.")) {
    return <GitHubMark className={cn("h-3 w-3 shrink-0", className)} />
  }
  if (host === "x.com" || host.endsWith(".x.com") || host.includes("twitter.")) {
    return <XMark className={cn("h-3 w-3 shrink-0", className)} />
  }
  if (host.includes("instagram.")) {
    return <InstagramMark className={cn("h-3 w-3 shrink-0", className)} />
  }
  if (host.includes("linkedin.")) {
    return <LinkedInMark className={cn("h-3 w-3 shrink-0", className)} />
  }
  if (host.includes("youtube.") || host === "youtu.be") {
    return <Play className={cn("h-3 w-3 shrink-0 fill-current", className)} />
  }
  if (host === "t.me" || host.includes("telegram.")) {
    return <Send className={cn("h-3 w-3 shrink-0", className)} />
  }
  if (host === "wa.me" || host.includes("whatsapp.")) {
    return <MessageCircle className={cn("h-3 w-3 shrink-0", className)} />
  }

  return <Globe className={cn("h-3 w-3 shrink-0", className)} />
}
