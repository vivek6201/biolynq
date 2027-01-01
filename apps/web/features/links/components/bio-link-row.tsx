"use client"

import Link from "next/link"
import type { BioLink } from "@workspace/api-client"
import {
  ArrowDown,
  ArrowUp,
  BarChart3,
  Copy,
  ExternalLink,
  Pencil,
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
  onEdit,
  onTogglePin,
  onToggleActive,
  onDelete,
}: {
  link: BioLink
  index: number
  total: number
  onMove: (index: number, direction: -1 | 1) => void
  onEdit: (link: BioLink) => void
  onTogglePin: (link: BioLink) => void
  onToggleActive: (link: BioLink) => void
  onDelete: (id: string) => void
}) {
  const { copy } = useCopyToClipboard()
  const trackedHref = link.short_link?.code
    ? `/s/${encodeURIComponent(link.short_link.code)}`
    : `/l/${encodeURIComponent(link.id)}`

  return (
    <motion.div
      layout
      initial={{ opacity: 0, y: 8 }}
      animate={{ opacity: 1, y: 0 }}
      exit={{ opacity: 0, scale: 0.98 }}
    >
      <SpotlightCard className="p-4 sm:p-5">
        <div className="flex flex-col gap-3 md:flex-row md:items-center md:justify-between md:gap-4">
          <div className="flex min-w-0 flex-1 items-center gap-3">
            <div className="flex shrink-0 flex-col gap-0.5">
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

            {link.thumbnail_url ? (
              // eslint-disable-next-line @next/next/no-img-element
              <img
                src={link.thumbnail_url}
                alt=""
                className="h-10 w-10 shrink-0 rounded-xl object-cover ring-1 ring-border"
              />
            ) : null}

            <div className="min-w-0 flex-1">
              <div className="flex flex-wrap items-center gap-2">
                <p className="truncate text-sm font-semibold">{link.title}</p>
                {link.is_pinned ? (
                  <Badge variant="default">
                    <Pin className="h-2.5 w-2.5" />
                    Pinned
                  </Badge>
                ) : null}
                {link.short_link?.code ? (
                  <Badge>/s/{link.short_link.code}</Badge>
                ) : null}
                <Badge variant="muted">{link.click_count} clicks</Badge>
              </div>
              <p className="mt-0.5 truncate text-xs text-muted-foreground">
                {link.url}
              </p>
            </div>
          </div>

          <div className="flex items-center justify-between gap-2 border-t border-border/50 pt-3 md:shrink-0 md:justify-end md:border-0 md:pt-0">
            <div className="flex flex-wrap items-center gap-1.5 sm:flex-nowrap sm:gap-2">
              <Link
                href={`/dashboard/links/${encodeURIComponent(link.id)}`}
                title="View link analytics"
                className="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-lg border border-border/70 text-muted-foreground transition hover:bg-accent hover:text-foreground"
              >
                <BarChart3 className="h-3.5 w-3.5" />
              </Link>
              <button
                type="button"
                onClick={() => onEdit(link)}
                title="Edit link"
                className="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-lg border border-border/70 text-muted-foreground transition hover:bg-accent hover:text-foreground"
              >
                <Pencil className="h-3.5 w-3.5" />
              </button>
              <button
                type="button"
                onClick={() => onTogglePin(link)}
                title={link.is_pinned ? "Unpin link" : "Pin below username"}
                className={cn(
                  "inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-lg border transition",
                  link.is_pinned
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
                    link.short_link?.code
                      ? buildPublicShortUrl(link.short_link.code)
                      : link.url,
                  )
                }
                title="Copy link"
                className="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-lg border border-border/70 text-muted-foreground transition hover:bg-accent hover:text-foreground"
              >
                <Copy className="h-3.5 w-3.5" />
              </button>
              <a
                href={trackedHref}
                target="_blank"
                rel="noopener noreferrer"
                title="Open tracked link"
                className="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-lg border border-border/70 text-muted-foreground transition hover:bg-accent hover:text-foreground"
              >
                <ExternalLink className="h-3.5 w-3.5" />
              </a>
              <button
                type="button"
                onClick={() => onDelete(link.id)}
                title="Delete link"
                className="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-lg border border-border/70 text-muted-foreground transition hover:border-destructive/40 hover:bg-destructive/10 hover:text-destructive"
              >
                <Trash2 className="h-3.5 w-3.5" />
              </button>
            </div>

            <div className="flex shrink-0 items-center md:border-l md:border-border/60 md:pl-2">
              <Switch
                checked={link.is_active}
                onCheckedChange={() => onToggleActive(link)}
                label={`Toggle ${link.title}`}
              />
            </div>
          </div>
        </div>
      </SpotlightCard>
    </motion.div>
  )
}
