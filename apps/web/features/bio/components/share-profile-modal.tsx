"use client"

import * as React from "react"
import { AnimatePresence, motion } from "motion/react"
import { QRCodeCanvas } from "qrcode.react"
import {
  Check,
  Copy,
  Download,
  Link2,
  Mail,
  MessageCircle,
  MessageSquare,
  QrCode,
  Send,
  Share2,
  X,
} from "lucide-react"

import { cn } from "@workspace/ui/lib/utils"

interface SharePlatform {
  id: string
  name: string
  colorClass: string
  buildUrl: (url: string, text: string) => string
  icon: React.ReactNode
}

function XLogo({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 24 24" fill="currentColor" className={className}>
      <path d="M18.244 2.25h3.308l-7.227 8.26 8.502 11.24H16.17l-5.214-6.817L4.99 21.75H1.68l7.73-8.835L1.254 2.25H8.08l4.713 6.231zm-1.161 17.52h1.833L7.084 4.126H5.117z" />
    </svg>
  )
}

function FacebookLogo({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 24 24" fill="currentColor" className={className}>
      <path d="M22 12.06C22 6.505 17.523 2 12 2S2 6.505 2 12.06c0 5.022 3.657 9.184 8.438 9.94v-7.03H7.898v-2.91h2.54V9.845c0-2.522 1.492-3.915 3.777-3.915 1.094 0 2.238.197 2.238.197v2.476h-1.26c-1.243 0-1.63.775-1.63 1.57v1.887h2.773l-.443 2.91h-2.33V22C18.343 21.244 22 17.082 22 12.06Z" />
    </svg>
  )
}

function LinkedInLogo({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 24 24" fill="currentColor" className={className}>
      <path d="M20.447 20.452h-3.554v-5.569c0-1.328-.027-3.037-1.852-3.037-1.853 0-2.136 1.445-2.136 2.939v5.667H9.351V9h3.414v1.561h.046c.477-.9 1.637-1.85 3.37-1.85 3.601 0 4.267 2.37 4.267 5.455v6.286zM5.337 7.433a2.062 2.062 0 1 1 0-4.125 2.062 2.062 0 0 1 0 4.125zM7.119 20.452H3.555V9h3.564v11.452zM22.225 0H1.771C.792 0 0 .774 0 1.729v20.542C0 23.227.792 24 1.771 24h20.451C23.2 24 24 23.227 24 22.271V1.729C24 .774 23.2 0 22.222 0h.003z" />
    </svg>
  )
}

function RedditLogo({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 24 24" fill="currentColor" className={className}>
      <path d="M12 0A12 12 0 0 0 0 12a12 12 0 0 0 12 12 12 12 0 0 0 12-12A12 12 0 0 0 12 0zm5.01 4.744c.688 0 1.25.561 1.25 1.249a1.25 1.25 0 0 1-2.498.056l-2.597-.547-.8 3.747c1.824.07 3.48.632 4.674 1.488.308-.309.73-.491 1.207-.491.968 0 1.754.786 1.754 1.754 0 .716-.435 1.333-1.01 1.614a3.111 3.111 0 0 1 .042.52c0 2.694-3.13 4.87-7.004 4.87-3.874 0-7.004-2.176-7.004-4.87 0-.183.015-.366.043-.534A1.748 1.748 0 0 1 4.028 12c0-.968.786-1.754 1.754-1.754.463 0 .898.196 1.207.49 1.207-.883 2.878-1.43 4.744-1.487l.885-4.182a.342.342 0 0 1 .14-.197.35.35 0 0 1 .238-.042l2.906.617a1.214 1.214 0 0 1 1.108-.701zM9.25 12C8.561 12 8 12.562 8 13.25c0 .687.561 1.248 1.25 1.248.687 0 1.248-.561 1.248-1.249 0-.688-.561-1.249-1.249-1.249zm5.5 0c-.687 0-1.248.561-1.248 1.25 0 .687.561 1.248 1.249 1.248.688 0 1.249-.561 1.249-1.249 0-.687-.562-1.249-1.25-1.249zm-5.466 3.99a.327.327 0 0 0-.231.094.33.33 0 0 0 0 .463c.842.842 2.484.913 2.961.913.477 0 2.105-.056 2.961-.913a.361.361 0 0 0 .029-.463.33.33 0 0 0-.464 0c-.547.533-1.684.73-2.512.73-.828 0-1.979-.196-2.512-.73a.326.326 0 0 0-.232-.095z" />
    </svg>
  )
}

function ThreadsLogo({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 24 24" fill="currentColor" className={className}>
      <path d="M12.186 24h-.007c-3.581-.024-6.334-1.205-8.184-3.509C2.35 18.44 1.5 15.586 1.472 12.01v-.017c.03-3.579.879-6.43 2.525-8.482C5.845 1.205 8.6.024 12.18 0h.014c2.746.02 5.043.725 6.826 2.098 1.677 1.29 2.858 3.13 3.509 5.467l-2.04.569c-1.104-3.96-3.898-5.984-8.304-6.015-2.91.022-5.11.936-6.54 2.717C4.307 6.504 3.616 8.914 3.589 12c.027 3.086.718 5.496 2.057 7.164 1.43 1.783 3.631 2.698 6.54 2.717 2.623-.02 4.358-.631 5.8-2.045 1.647-1.613 1.618-3.593 1.09-4.798-.31-.71-.873-1.3-1.634-1.75-.192 1.352-.622 2.446-1.284 3.272-.886 1.102-2.14 1.704-3.73 1.79-1.202.065-2.361-.218-3.259-.801-1.063-.689-1.685-1.74-1.752-2.964-.065-1.19.408-2.285 1.33-3.082.88-.76 2.119-1.207 3.583-1.291a13.853 13.853 0 0 1 3.02.142c-.126-.742-.375-1.332-.75-1.757-.513-.586-1.308-.883-2.359-.89h-.029c-.844 0-1.992.232-2.721 1.32L7.734 7.847c.98-1.454 2.568-2.256 4.478-2.256h.044c3.194.02 5.097 1.975 5.287 5.388.108.046.216.094.321.142 1.49.7 2.58 1.761 3.154 3.07.797 1.82.871 4.79-1.548 7.158-1.85 1.81-4.094 2.628-7.277 2.65Zm1.003-11.69c-.242 0-.487.007-.739.021-1.836.103-2.98.946-2.916 2.143.067 1.256 1.452 1.839 2.784 1.767 1.224-.065 2.818-.543 3.086-3.71a10.5 10.5 0 0 0-2.215-.221Z" />
    </svg>
  )
}

const SHARE_PLATFORMS: SharePlatform[] = [
  {
    id: "whatsapp",
    name: "WhatsApp",
    colorClass: "bg-[#25D366]/15 text-[#15803d] dark:text-[#4ade80] border-[#25D366]/25",
    buildUrl: (url, text) =>
      `https://wa.me/?text=${encodeURIComponent(`${text} ${url}`)}`,
    icon: <MessageCircle className="h-5 w-5" />,
  },
  {
    id: "x",
    name: "X",
    colorClass: "bg-zinc-900/10 text-zinc-900 dark:bg-white/10 dark:text-white border-zinc-900/15 dark:border-white/15",
    buildUrl: (url, text) =>
      `https://twitter.com/intent/tweet?text=${encodeURIComponent(text)}&url=${encodeURIComponent(url)}`,
    icon: <XLogo className="h-4 w-4" />,
  },
  {
    id: "linkedin",
    name: "LinkedIn",
    colorClass: "bg-[#0A66C2]/15 text-[#0A66C2] dark:text-[#60a5fa] border-[#0A66C2]/25",
    buildUrl: (url) =>
      `https://www.linkedin.com/sharing/share-offsite/?url=${encodeURIComponent(url)}`,
    icon: <LinkedInLogo className="h-4 w-4" />,
  },
  {
    id: "telegram",
    name: "Telegram",
    colorClass: "bg-[#26A5E4]/15 text-[#0284c7] dark:text-[#38bdf8] border-[#26A5E4]/25",
    buildUrl: (url, text) =>
      `https://t.me/share/url?url=${encodeURIComponent(url)}&text=${encodeURIComponent(text)}`,
    icon: <Send className="h-4 w-4" />,
  },
  {
    id: "facebook",
    name: "Facebook",
    colorClass: "bg-[#1877F2]/15 text-[#1877F2] dark:text-[#60a5fa] border-[#1877F2]/25",
    buildUrl: (url) =>
      `https://www.facebook.com/sharer/sharer.php?u=${encodeURIComponent(url)}`,
    icon: <FacebookLogo className="h-5 w-5" />,
  },
  {
    id: "threads",
    name: "Threads",
    colorClass: "bg-zinc-900/10 text-zinc-900 dark:bg-white/10 dark:text-white border-zinc-900/15 dark:border-white/15",
    buildUrl: (url, text) =>
      `https://www.threads.net/intent/post?text=${encodeURIComponent(`${text} ${url}`)}`,
    icon: <ThreadsLogo className="h-4 w-4" />,
  },
  {
    id: "reddit",
    name: "Reddit",
    colorClass: "bg-[#FF4500]/15 text-[#ea580c] dark:text-[#fb923c] border-[#FF4500]/25",
    buildUrl: (url, text) =>
      `https://www.reddit.com/submit?url=${encodeURIComponent(url)}&title=${encodeURIComponent(text)}`,
    icon: <RedditLogo className="h-5 w-5" />,
  },
  {
    id: "email",
    name: "Email",
    colorClass: "bg-violet-500/15 text-violet-700 dark:text-violet-300 border-violet-500/25",
    buildUrl: (url, text) =>
      `mailto:?subject=${encodeURIComponent(text)}&body=${encodeURIComponent(`Check out this BioLynq page: ${url}`)}`,
    icon: <Mail className="h-4 w-4" />,
  },
  {
    id: "sms",
    name: "SMS",
    colorClass: "bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 border-emerald-500/25",
    buildUrl: (url, text) =>
      `sms:?&body=${encodeURIComponent(`${text} ${url}`)}`,
    icon: <MessageSquare className="h-4 w-4" />,
  },
]

export function ShareProfileModal({
  open,
  onClose,
  username,
  displayName,
  avatarUrl,
  initials,
}: {
  open: boolean
  onClose: () => void
  username: string
  displayName: string
  avatarUrl?: string
  initials: string
}) {
  const [copied, setCopied] = React.useState(false)
  const [tab, setTab] = React.useState<"share" | "qr">("share")
  const [shareUrl, setShareUrl] = React.useState("")
  const [canNativeShare, setCanNativeShare] = React.useState(false)
  const qrCanvasRef = React.useRef<HTMLDivElement>(null)

  function handleDownloadQr() {
    const canvas = qrCanvasRef.current?.querySelector("canvas")
    if (!canvas) return
    const link = document.createElement("a")
    link.download = `biolynq-${username}.png`
    link.href = canvas.toDataURL("image/png")
    link.click()
  }

  React.useEffect(() => {
    if (!open || typeof window === "undefined") return
    setShareUrl(window.location.href)
    setCanNativeShare(typeof navigator.share === "function")
  }, [open])

  React.useEffect(() => {
    if (!open) return
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape") onClose()
    }
    window.addEventListener("keydown", onKeyDown)
    return () => window.removeEventListener("keydown", onKeyDown)
  }, [open, onClose])

  const shareText = `Check out ${displayName || `@${username}`} on BioLynq`

  async function handleCopy() {
    if (!shareUrl) return
    try {
      await navigator.clipboard.writeText(shareUrl)
      setCopied(true)
      setTimeout(() => setCopied(false), 1800)
    } catch {
      // Ignore clipboard failures in restricted contexts
    }
  }

  async function handleNativeShare() {
    if (!shareUrl || !navigator.share) return
    try {
      await navigator.share({ title: shareText, url: shareUrl })
    } catch {
      // User dismissed share sheet
    }
  }

  return (
    <AnimatePresence>
      {open ? (
        <div
          className="fixed inset-0 z-50 flex items-end justify-center p-4 sm:items-center"
          role="dialog"
          aria-modal="true"
          aria-label="Share profile"
        >
          {/* Backdrop */}
          <motion.div
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0 }}
            transition={{ duration: 0.2 }}
            onClick={onClose}
            className="absolute inset-0 bg-black/55 backdrop-blur-sm"
          />

          {/* Modal Card */}
          <motion.div
            initial={{ opacity: 0, y: 24, scale: 0.96 }}
            animate={{ opacity: 1, y: 0, scale: 1 }}
            exit={{ opacity: 0, y: 16, scale: 0.96 }}
            transition={{ type: "spring", stiffness: 320, damping: 26 }}
            className="relative z-10 w-full max-w-md overflow-hidden rounded-3xl border border-zinc-200/80 bg-white p-6 text-zinc-950 shadow-2xl dark:border-white/12 dark:bg-zinc-950 dark:text-white"
          >
            {/* Header */}
            <div className="flex items-center justify-between">
              <h2 className="text-base font-semibold tracking-tight">
                Share BioLynq
              </h2>
              <button
                type="button"
                onClick={onClose}
                aria-label="Close share modal"
                className="flex h-8 w-8 items-center justify-center rounded-full border border-zinc-200 text-zinc-500 transition hover:bg-zinc-100 hover:text-zinc-900 dark:border-white/12 dark:text-zinc-400 dark:hover:bg-white/10 dark:hover:text-white"
              >
                <X className="h-4 w-4" />
              </button>
            </div>

            {/* Profile Preview Card */}
            <div className="mt-4 flex items-center gap-3.5 rounded-2xl border border-zinc-200/80 bg-zinc-50 p-3.5 dark:border-white/10 dark:bg-white/[0.04]">
              {avatarUrl ? (
                // eslint-disable-next-line @next/next/no-img-element
                <img
                  src={avatarUrl}
                  alt={displayName || username}
                  className="h-12 w-12 shrink-0 rounded-full object-cover ring-2 ring-white dark:ring-white/20"
                />
              ) : (
                <div className="flex h-12 w-12 shrink-0 items-center justify-center rounded-full bg-linear-to-br from-indigo-500 via-violet-500 to-fuchsia-500 text-sm font-bold text-white ring-2 ring-white dark:ring-white/20">
                  {initials}
                </div>
              )}
              <div className="min-w-0">
                <p className="truncate text-sm font-semibold">
                  {displayName || username}
                </p>
                <p className="truncate text-xs text-zinc-500 dark:text-zinc-400">
                  @{username}
                </p>
              </div>
            </div>

            {/* Segmented Share / QR Tab */}
            <div className="mt-4 grid grid-cols-2 rounded-xl border border-zinc-200 bg-zinc-100/80 p-1 dark:border-white/10 dark:bg-white/[0.04]">
              {(
                [
                  { id: "share", label: "Share link", icon: Share2 },
                  { id: "qr", label: "QR code", icon: QrCode },
                ] as const
              ).map(({ id, label, icon: Icon }) => (
                <button
                  key={id}
                  type="button"
                  onClick={() => setTab(id)}
                  className={cn(
                    "inline-flex items-center justify-center gap-1.5 rounded-lg py-1.5 text-xs font-medium transition",
                    tab === id
                      ? "bg-white text-zinc-950 shadow-xs dark:bg-zinc-800 dark:text-white"
                      : "text-zinc-500 hover:text-zinc-900 dark:text-zinc-400 dark:hover:text-white",
                  )}
                >
                  <Icon className="h-3.5 w-3.5" />
                  <span>{label}</span>
                </button>
              ))}
            </div>

            {tab === "qr" ? (
              <div className="mt-5 flex flex-col items-center text-center">
                <div
                  ref={qrCanvasRef}
                  className="rounded-2xl border border-zinc-200 bg-white p-4 shadow-sm"
                >
                  <QRCodeCanvas
                    value={shareUrl || `https://biolynq.app/${username}`}
                    size={188}
                    level="M"
                    fgColor="#09090b"
                    bgColor="#ffffff"
                  />
                </div>
                <p className="mt-3 text-xs text-zinc-500 dark:text-zinc-400">
                  Scan to open <span className="font-medium text-zinc-900 dark:text-white">@{username}</span>
                </p>
                <button
                  type="button"
                  onClick={handleDownloadQr}
                  className="mt-4 inline-flex h-10 w-full items-center justify-center gap-2 rounded-xl bg-zinc-950 text-xs font-semibold text-white transition hover:bg-zinc-800 dark:bg-white dark:text-zinc-950 dark:hover:bg-zinc-200"
                >
                  <Download className="h-3.5 w-3.5" />
                  <span>Download QR code (PNG)</span>
                </button>
              </div>
            ) : (
              <>
                {/* Copy Link Bar */}
                <div className="mt-4">
                  <label className="mb-1.5 block text-xs font-medium text-zinc-500 dark:text-zinc-400">
                    Copy profile link
                  </label>
                  <div className="flex items-center gap-2 rounded-2xl border border-zinc-200 bg-zinc-50 p-1.5 pl-3 dark:border-white/12 dark:bg-white/[0.04]">
                    <Link2 className="h-4 w-4 shrink-0 text-zinc-400" />
                    <span className="min-w-0 flex-1 truncate font-mono text-xs text-zinc-700 dark:text-zinc-300">
                      {shareUrl || `/${username}`}
                    </span>
                    <button
                      type="button"
                      onClick={handleCopy}
                      className={cn(
                        "inline-flex h-8 shrink-0 items-center gap-1.5 rounded-xl px-3 text-xs font-medium transition",
                        copied
                          ? "bg-emerald-600 text-white"
                          : "bg-zinc-950 text-white hover:bg-zinc-800 dark:bg-white dark:text-zinc-950 dark:hover:bg-zinc-200",
                      )}
                    >
                      {copied ? (
                        <>
                          <Check className="h-3.5 w-3.5" />
                          <span>Copied</span>
                        </>
                      ) : (
                        <>
                          <Copy className="h-3.5 w-3.5" />
                          <span>Copy</span>
                        </>
                      )}
                    </button>
                  </div>
                </div>

                {/* Social Handles Grid */}
                <div className="mt-5">
                  <p className="mb-2.5 text-xs font-medium text-zinc-500 dark:text-zinc-400">
                    Share on social
                  </p>
                  <div className="grid grid-cols-3 gap-2.5">
                    {SHARE_PLATFORMS.map((platform) => (
                      <motion.a
                        key={platform.id}
                        href={platform.buildUrl(
                          shareUrl || `/${username}`,
                          shareText,
                        )}
                        target="_blank"
                        rel="noopener noreferrer"
                        whileHover={{ y: -2 }}
                        whileTap={{ scale: 0.96 }}
                        className="flex flex-col items-center gap-1.5 rounded-2xl border border-zinc-200/70 bg-zinc-50/70 px-2 py-3 text-center transition hover:border-zinc-300 hover:bg-zinc-100 dark:border-white/8 dark:bg-white/[0.03] dark:hover:border-white/20 dark:hover:bg-white/[0.07]"
                      >
                        <span
                          className={cn(
                            "flex h-9 w-9 items-center justify-center rounded-xl border",
                            platform.colorClass,
                          )}
                        >
                          {platform.icon}
                        </span>
                        <span className="text-[11px] font-medium text-zinc-700 dark:text-zinc-300">
                          {platform.name}
                        </span>
                      </motion.a>
                    ))}
                  </div>
                </div>

                {/* Native Share Option */}
                {canNativeShare ? (
                  <button
                    type="button"
                    onClick={handleNativeShare}
                    className="mt-4 inline-flex h-10 w-full items-center justify-center gap-2 rounded-xl border border-zinc-200 bg-zinc-50 text-xs font-medium text-zinc-900 transition hover:bg-zinc-100 dark:border-white/12 dark:bg-white/[0.05] dark:text-white dark:hover:bg-white/10"
                  >
                    <Share2 className="h-3.5 w-3.5" />
                    <span>More share options</span>
                  </button>
                ) : null}
              </>
            )}
          </motion.div>
        </div>
      ) : null}
    </AnimatePresence>
  )
}
