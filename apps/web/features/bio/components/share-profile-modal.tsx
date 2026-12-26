"use client"

import * as React from "react"
import { Button } from "@workspace/ui/components/button"
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from "@workspace/ui/components/dialog"
import { Label } from "@workspace/ui/components/label"
import {
  Tabs,
  TabsContent,
  TabsList,
  TabsTrigger,
} from "@workspace/ui/components/tabs"
import { motion } from "motion/react"
import { QRCodeCanvas } from "qrcode.react"
import {
  Check,
  Copy,
  Download,
  Link2,
  QrCode,
  Share2,
} from "lucide-react"

import { useCopyToClipboard } from "@/hooks/use-copy"
import { cn } from "@workspace/ui/lib/utils"

interface SharePlatform {
  id: string
  name: string
  colorClass: string
  buildUrl: (url: string, text: string) => string
  icon: React.ReactNode
}

function WhatsAppLogo({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 24 24" fill="currentColor" className={className}>
      <path d="M17.472 14.382c-.297-.149-1.758-.867-2.03-.967-.273-.099-.471-.148-.67.15-.197.297-.767.966-.94 1.164-.173.199-.347.223-.644.075-.297-.15-1.255-.463-2.39-1.475-.883-.788-1.48-1.761-1.653-2.059-.173-.297-.018-.458.13-.606.134-.133.298-.347.446-.52.149-.174.198-.298.298-.497.099-.198.05-.371-.025-.52-.075-.149-.669-1.612-.916-2.207-.242-.579-.487-.5-.669-.51a13.3 13.3 0 0 0-.57-.01c-.198 0-.52.074-.792.372-.272.297-1.04 1.016-1.04 2.479 0 1.462 1.065 2.875 1.213 3.074.149.198 2.096 3.2 5.077 4.487.709.306 1.262.489 1.694.625.712.227 1.36.195 1.871.118.571-.085 1.758-.719 2.006-1.413.248-.694.248-1.289.173-1.413-.074-.124-.272-.198-.57-.347m-5.421 7.403h-.004a9.87 9.87 0 0 1-5.031-1.378l-.361-.214-3.741.982.998-3.648-.235-.374a9.86 9.86 0 0 1-1.51-5.26c.001-5.45 4.436-9.884 9.888-9.884 2.64 0 5.122 1.03 6.988 2.898a9.825 9.825 0 0 1 2.893 6.994c-.003 5.45-4.437 9.884-9.885 9.884m8.413-18.297A11.815 11.815 0 0 0 12.05 0C5.495 0 .16 5.335.157 11.892c0 2.096.547 4.142 1.588 5.945L.057 24l6.305-1.654a11.882 11.882 0 0 0 5.683 1.448h.005c6.554 0 11.89-5.335 11.893-11.893a11.821 11.821 0 0 0-3.48-8.413Z" />
    </svg>
  )
}

function TelegramLogo({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 24 24" fill="currentColor" className={className}>
      <path d="M11.944 0A12 12 0 0 0 0 12a12 12 0 0 0 12 12 12 12 0 0 0 12-12A12 12 0 0 0 12 0a12 12 0 0 0-.056 0zm4.962 7.224c.1-.002.321.023.465.14a.506.506 0 0 1 .171.325c.016.093.036.306.02.472-.18 1.898-.962 6.502-1.36 8.627-.168.9-.499 1.201-.82 1.23-.696.065-1.225-.46-1.9-.902-1.056-.693-1.653-1.124-2.678-1.8-1.185-.78-.417-1.21.258-1.91.177-.184 3.247-2.977 3.307-3.23.007-.032.014-.15-.056-.212s-.174-.041-.249-.024c-.106.024-1.793 1.14-5.061 3.345-.48.33-.913.49-1.302.48-.428-.008-1.252-.241-1.865-.44-.752-.245-1.349-.374-1.297-.789.027-.216.325-.437.893-.663 3.498-1.524 5.83-2.529 6.998-3.014 3.332-1.386 4.025-1.627 4.476-1.635z" />
    </svg>
  )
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

function GmailLogo({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 24 24" className={className}>
      <path
        fill="#4285F4"
        d="M22.5 6.9v11.1c0 .9-.7 1.6-1.6 1.6H18V10.5l-6 4.5-6-4.5v9.1H3.1c-.9 0-1.6-.7-1.6-1.6V6.9c0-1.4 1.5-2.2 2.6-1.4L12 11.4l7.9-5.9c1.1-.8 2.6 0 2.6 1.4z"
      />
      <path fill="#34A853" d="M18 10.5v9.1h2.9c.9 0 1.6-.7 1.6-1.6V7.5L18 10.5z" />
      <path fill="#EA4335" d="M6 10.5 1.5 7.5V18c0 .9.7 1.6 1.6 1.6H6v-9.1z" />
      <path
        fill="#FBBC04"
        d="M22.5 6.9c0-1.4-1.5-2.2-2.6-1.4L18 6.9v3.6l4.5-3.4V6.9z"
      />
      <path
        fill="#C5221F"
        d="M1.5 6.9v.2L6 10.5V6.9L4.1 5.5C3 4.7 1.5 5.5 1.5 6.9z"
      />
    </svg>
  )
}

function MessagesLogo({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 24 24" fill="currentColor" className={className}>
      <path d="M12 2C6.48 2 2 5.91 2 10.75c0 2.58 1.29 4.9 3.35 6.51L4.5 22l4.75-2.37c.88.18 1.8.27 2.75.27 5.52 0 10-3.91 10-8.75S17.52 2 12 2zm-4 9.75a1.25 1.25 0 1 1 0-2.5 1.25 1.25 0 0 1 0 2.5zm4 0a1.25 1.25 0 1 1 0-2.5 1.25 1.25 0 0 1 0 2.5zm4 0a1.25 1.25 0 1 1 0-2.5 1.25 1.25 0 0 1 0 2.5z" />
    </svg>
  )
}

const SHARE_PLATFORMS: SharePlatform[] = [
  {
    id: "whatsapp",
    name: "WhatsApp",
    colorClass: "bg-[#25D366] text-white border-transparent shadow-sm",
    buildUrl: (url, text) =>
      `https://wa.me/?text=${encodeURIComponent(`${text} ${url}`)}`,
    icon: <WhatsAppLogo className="h-5 w-5" />,
  },
  {
    id: "x",
    name: "X",
    colorClass: "bg-zinc-950 text-white dark:bg-white dark:text-zinc-950 border-transparent shadow-sm",
    buildUrl: (url, text) =>
      `https://twitter.com/intent/tweet?text=${encodeURIComponent(text)}&url=${encodeURIComponent(url)}`,
    icon: <XLogo className="h-4.5 w-4.5" />,
  },
  {
    id: "linkedin",
    name: "LinkedIn",
    colorClass: "bg-[#0A66C2] text-white border-transparent shadow-sm",
    buildUrl: (url) =>
      `https://www.linkedin.com/sharing/share-offsite/?url=${encodeURIComponent(url)}`,
    icon: <LinkedInLogo className="h-4.5 w-4.5" />,
  },
  {
    id: "telegram",
    name: "Telegram",
    colorClass: "bg-[#26A5E4] text-white border-transparent shadow-sm",
    buildUrl: (url, text) =>
      `https://t.me/share/url?url=${encodeURIComponent(url)}&text=${encodeURIComponent(text)}`,
    icon: <TelegramLogo className="h-5 w-5" />,
  },
  {
    id: "facebook",
    name: "Facebook",
    colorClass: "bg-[#1877F2] text-white border-transparent shadow-sm",
    buildUrl: (url) =>
      `https://www.facebook.com/sharer/sharer.php?u=${encodeURIComponent(url)}`,
    icon: <FacebookLogo className="h-5 w-5" />,
  },
  {
    id: "threads",
    name: "Threads",
    colorClass: "bg-zinc-950 text-white dark:bg-white dark:text-zinc-950 border-transparent shadow-sm",
    buildUrl: (url, text) =>
      `https://www.threads.net/intent/post?text=${encodeURIComponent(`${text} ${url}`)}`,
    icon: <ThreadsLogo className="h-4.5 w-4.5" />,
  },
  {
    id: "reddit",
    name: "Reddit",
    colorClass: "bg-[#FF4500] text-white border-transparent shadow-sm",
    buildUrl: (url, text) =>
      `https://www.reddit.com/submit?url=${encodeURIComponent(url)}&title=${encodeURIComponent(text)}`,
    icon: <RedditLogo className="h-5 w-5" />,
  },
  {
    id: "email",
    name: "Email",
    colorClass: "bg-white border-zinc-200 dark:bg-zinc-900 dark:border-white/15 shadow-sm",
    buildUrl: (url, text) =>
      `mailto:?subject=${encodeURIComponent(text)}&body=${encodeURIComponent(`Check this out: ${url}`)}`,
    icon: <GmailLogo className="h-5 w-5" />,
  },
  {
    id: "sms",
    name: "Messages",
    colorClass: "bg-[#34C759] text-white border-transparent shadow-sm",
    buildUrl: (url, text) =>
      `sms:?&body=${encodeURIComponent(`${text} ${url}`)}`,
    icon: <MessagesLogo className="h-5 w-5" />,
  },
]

export function ShareProfileModal({
  open,
  onClose,
  username,
  displayName,
  avatarUrl,
  initials,
  shareUrlOverride,
  modalTitle,
  itemTitle,
  itemSubtitle,
}: {
  open: boolean
  onClose: () => void
  username: string
  displayName: string
  avatarUrl?: string
  initials: string
  shareUrlOverride?: string
  modalTitle?: string
  itemTitle?: string
  itemSubtitle?: string
}) {
  const { copied, copy } = useCopyToClipboard("Link copied!")
  const [pageUrl, setPageUrl] = React.useState("")
  const [origin, setOrigin] = React.useState("")
  const [canNativeShare, setCanNativeShare] = React.useState(false)
  const qrCanvasRef = React.useRef<HTMLDivElement>(null)

  const effectiveUrl = React.useMemo(() => {
    if (!shareUrlOverride) return pageUrl
    if (shareUrlOverride.startsWith("/")) {
      return origin ? `${origin}${shareUrlOverride}` : shareUrlOverride
    }
    return shareUrlOverride
  }, [shareUrlOverride, pageUrl, origin])
  const effectiveTitle = itemTitle || displayName || `@${username}`
  const effectiveSubtitle = itemSubtitle || `@${username}`
  const shareText = itemTitle
    ? `Check out "${itemTitle}" by @${username}`
    : `Check out ${displayName || `@${username}`} on BioLynq`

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
    setPageUrl(window.location.href)
    setOrigin(window.location.origin)
    setCanNativeShare(typeof navigator.share === "function")
  }, [open])

  async function handleCopy() {
    if (!effectiveUrl) return
    await copy(effectiveUrl)
  }

  async function handleNativeShare() {
    if (!effectiveUrl || !navigator.share) return
    try {
      await navigator.share({ title: shareText, url: effectiveUrl })
    } catch {
      // User dismissed share sheet
    }
  }

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        if (!next) onClose()
      }}
    >
      <DialogContent className="sm:max-w-md">
        <DialogHeader className="pr-8">
          <DialogTitle>{modalTitle || "Share BioLynq"}</DialogTitle>
        </DialogHeader>

        {/* Preview Card */}
        <div className="flex items-center gap-3.5 rounded-2xl border border-border/80 bg-muted/40 p-3.5">
          {avatarUrl ? (
            // eslint-disable-next-line @next/next/no-img-element
            <img
              src={avatarUrl}
              alt={effectiveTitle}
              className="h-12 w-12 shrink-0 rounded-2xl object-cover ring-2 ring-background"
            />
          ) : (
            <div className="flex h-12 w-12 shrink-0 items-center justify-center rounded-2xl bg-linear-to-br from-indigo-500 via-violet-500 to-fuchsia-500 text-sm font-bold text-white ring-2 ring-background">
              {initials}
            </div>
          )}
          <div className="min-w-0">
            <p className="truncate text-sm font-semibold">{effectiveTitle}</p>
            <p className="truncate text-xs text-muted-foreground">
              {effectiveSubtitle}
            </p>
          </div>
        </div>

        {/* Share / QR Tabs */}
        <Tabs defaultValue="share" className="gap-4">
          <TabsList className="grid w-full grid-cols-2">
            <TabsTrigger value="share">
              <Share2 />
              <span>Share link</span>
            </TabsTrigger>
            <TabsTrigger value="qr">
              <QrCode />
              <span>QR code</span>
            </TabsTrigger>
          </TabsList>

          <TabsContent value="qr" className="flex flex-col items-center pt-1 text-center">
            <div
              ref={qrCanvasRef}
              className="rounded-2xl border border-zinc-200 bg-white p-4 shadow-sm"
            >
              <QRCodeCanvas
                value={effectiveUrl || `https://biolynq.in/${username}`}
                size={188}
                level="M"
                fgColor="#09090b"
                bgColor="#ffffff"
              />
            </div>
            <p className="mt-3 text-xs text-muted-foreground">
              Scan to open{" "}
              <span className="font-medium text-foreground">
                {effectiveTitle}
              </span>
            </p>
            <Button
              type="button"
              onClick={handleDownloadQr}
              className="mt-4 h-10 w-full rounded-xl text-xs font-semibold"
            >
              <Download className="h-3.5 w-3.5" />
              <span>Download QR code (PNG)</span>
            </Button>
          </TabsContent>

          <TabsContent value="share" className="space-y-4">
            {/* Copy Link Bar */}
            <div>
              <Label className="mb-1.5 block text-xs text-muted-foreground">
                Copy link
              </Label>
              <div className="flex items-center gap-2 rounded-2xl border border-border bg-muted/40 p-1.5 pl-3">
                <Link2 className="h-4 w-4 shrink-0 text-muted-foreground" />
                <span className="min-w-0 flex-1 truncate font-mono text-xs text-foreground/80">
                  {effectiveUrl || `/${username}`}
                </span>
                <Button
                  type="button"
                  size="sm"
                  onClick={handleCopy}
                  className={cn(
                    "h-8 shrink-0 rounded-xl px-3 text-xs",
                    copied && "bg-emerald-600 text-white hover:bg-emerald-600/90",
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
                </Button>
              </div>
            </div>

            {/* Real Brand Logo Grid */}
            <div>
              <p className="mb-2.5 text-xs font-medium text-muted-foreground">
                Share on social
              </p>
              <div className="grid grid-cols-3 gap-2.5">
                {SHARE_PLATFORMS.map((platform) => (
                  <motion.a
                    key={platform.id}
                    href={platform.buildUrl(
                      effectiveUrl || `/${username}`,
                      shareText,
                    )}
                    target="_blank"
                    rel="noopener noreferrer"
                    whileHover={{ y: -2 }}
                    whileTap={{ scale: 0.96 }}
                    className="flex flex-col items-center gap-1.5 rounded-2xl border border-border/70 bg-muted/30 px-2 py-3 text-center transition hover:border-border hover:bg-muted/70"
                  >
                    <span
                      className={cn(
                        "flex h-10 w-10 items-center justify-center rounded-xl border",
                        platform.colorClass,
                      )}
                    >
                      {platform.icon}
                    </span>
                    <span className="text-[11px] font-medium text-foreground/85">
                      {platform.name}
                    </span>
                  </motion.a>
                ))}
              </div>
            </div>

            {/* Native Share Option */}
            {canNativeShare ? (
              <Button
                type="button"
                variant="outline"
                onClick={handleNativeShare}
                className="h-10 w-full rounded-xl text-xs"
              >
                <Share2 className="h-3.5 w-3.5" />
                <span>More share options</span>
              </Button>
            ) : null}
          </TabsContent>
        </Tabs>
      </DialogContent>
    </Dialog>
  )
}
