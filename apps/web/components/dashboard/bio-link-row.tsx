"use client"

import type { BioLink } from "@workspace/api-client"
import {
  ArrowDown,
  ArrowUp,
  Copy,
  ExternalLink,
  Pin,
  Trash2,
} from "lucide-react"
import { motion } from "motion/react"

import { SpotlightCard } from "@/components/motion/primitives"
import { Badge, Switch } from "@/components/ui/primitives"
import { useCopyToClipboard } from "@/hooks/use-copy"
import { buildPublicShortUrl } from "@/lib/api"
import { cn } from "@workspace/ui/lib/utils"

export function BioLinkRow({
  link,
  index,
  total,
  onMove,
  onTogglePin,
  onToggleActive,
  onDelete,
}: {
  link: BioLink
  index: number
  total: number
  onMove: (index: number, direction: -1 | 1) => void
  onTogglePin: (link: BioLink) => void
  onToggleActive: (link: BioLink) => void
  onDelete: (id: string) => void
}) {
  const { copy } = useCopyToClipboard()
  const trackedHref = link.ShortLink?.Code
    ? `/s/${encodeURIComponent(link.ShortLink.Code)}`
    : `/l/${encodeURIComponent(link.ID)}`

  return (
    <motion.div
      layout
      initial={{ opacity: 0, y: 8 }}
      animate={{ opacity: 1, y: 0 }}
      exit={{ opacity: 0, scale: 0.98 }}
    >
      <SpotlightCard className="flex flex-wrap items-center justify-between gap-4 p-4 sm:p-5">
        <div className="flex min-w-0 items-center gap-3">
          <div className="flex flex-col gap-0.5">
            <button
              type="button"
              onClick={() => onMove(index, -1)}
              disabled={index === 0}
              className="rounded p-0.5 text-muted-foreground hover:bg-accent hover:text-foreground disabled:opacity-25"
              aria-label="Move up"
            >
              <ArrowUp className="h-3.5 w-3.5" />
            </button>
            <button
              type="button"
              onClick={() => onMove(index, 1)}
              disabled={index === total - 1}
              className="rounded p-0.5 text-muted-foreground hover:bg-accent hover:text-foreground disabled:opacity-25"
              aria-label="Move down"
            >
              <ArrowDown className="h-3.5 w-3.5" />
            </button>
          </div>

          <div className="min-w-0">
            <div className="flex flex-wrap items-center gap-2">
              <p className="truncate text-sm font-semibold">{link.Title}</p>
              {link.IsPinned ? (
                <Badge variant="default">
                  <Pin className="h-2.5 w-2.5" />
                  Pinned
                </Badge>
              ) : null}
              {link.ShortLink?.Code ? (
                <Badge>/s/{link.ShortLink.Code}</Badge>
              ) : null}
              <Badge variant="muted">{link.ClickCount} clicks</Badge>
            </div>
            <p className="mt-0.5 truncate text-xs text-muted-foreground">
              {link.URL}
            </p>
          </div>
        </div>

        <div className="flex items-center gap-2">
          <button
            type="button"
            onClick={() => onTogglePin(link)}
            title={link.IsPinned ? "Unpin link" : "Pin below username"}
            className={cn(
              "inline-flex h-8 w-8 items-center justify-center rounded-lg border transition",
              link.IsPinned
                ? "border-indigo-500/50 bg-indigo-500/10 text-indigo-600 dark:text-indigo-300"
                : "border-border/70 text-muted-foreground hover:bg-accent hover:text-foreground",
            )}
          >
            <Pin className="h-3.5 w-3.5" />
          </button>
          <button
            type="button"
            onClick={() =>
              void copy(
                link.ShortLink?.Code
                  ? buildPublicShortUrl(link.ShortLink.Code)
                  : link.URL,
              )
            }
            title="Copy link"
            className="inline-flex h-8 w-8 items-center justify-center rounded-lg border border-border/70 text-muted-foreground transition hover:bg-accent hover:text-foreground"
          >
            <Copy className="h-3.5 w-3.5" />
          </button>
          <a
            href={trackedHref}
            target="_blank"
            rel="noopener noreferrer"
            title="Open tracked link"
            className="inline-flex h-8 w-8 items-center justify-center rounded-lg border border-border/70 text-muted-foreground transition hover:bg-accent hover:text-foreground"
          >
            <ExternalLink className="h-3.5 w-3.5" />
          </a>
          <Switch
            checked={link.IsActive}
            onCheckedChange={() => onToggleActive(link)}
            label={`Toggle ${link.Title}`}
          />
          <button
            type="button"
            onClick={() => onDelete(link.ID)}
            title="Delete link"
            className="inline-flex h-8 w-8 items-center justify-center rounded-lg border border-border/70 text-muted-foreground transition hover:border-destructive/40 hover:bg-destructive/10 hover:text-destructive"
          >
            <Trash2 className="h-3.5 w-3.5" />
          </button>
        </div>
      </SpotlightCard>
    </motion.div>
  )
}
