"use client"

import Link from "next/link"
import type { BioLink, ShortLink } from "@workspace/api-client"
import { BarChart3, Copy, ExternalLink, Link2, Pencil, Trash2 } from "lucide-react"

import { SpotlightCard } from "@/components/motion/primitives"
import { Badge, Switch } from "@/components/ui/primitives"
import { useCopyToClipboard } from "@/hooks/use-copy"
import { buildPublicShortUrl } from "@/lib/api"

export function ShortLinkRow({
  link,
  linkedBioLink,
  onEdit,
  onToggleActive,
  onDelete,
}: {
  link: ShortLink
  linkedBioLink?: BioLink
  onEdit: (link: ShortLink) => void
  onToggleActive: (link: ShortLink) => void
  onDelete: (id: string) => void
}) {
  const { copy } = useCopyToClipboard("Copied short URL")

  return (
    <SpotlightCard className="p-4 sm:p-5">
      <div className="flex flex-col gap-3 md:flex-row md:items-center md:justify-between md:gap-4">
        <div className="min-w-0 flex-1">
          <div className="flex flex-wrap items-center gap-2">
            <span className="font-mono text-sm font-semibold text-indigo-600 dark:text-indigo-400">
              /s/{link.code}
            </span>
            {link.is_custom_alias ? <Badge variant="default">Custom</Badge> : null}
            {linkedBioLink ? (
              <Link
                href={`/dashboard/links/${encodeURIComponent(linkedBioLink.id)}`}
                title={`Attached to bio link "${linkedBioLink.title}"`}
                className="transition hover:opacity-85"
              >
                <Badge variant="success">
                  <Link2 className="h-2.5 w-2.5" />
                  Bio: {linkedBioLink.title}
                </Badge>
              </Link>
            ) : null}
            <Badge variant="muted">{link.click_count} clicks</Badge>
          </div>
          <p className="mt-0.5 truncate text-xs text-muted-foreground">
            {link.target_url}
          </p>
        </div>

        <div className="flex items-center justify-between gap-2 border-t border-border/50 pt-3 md:shrink-0 md:justify-end md:border-0 md:pt-0">
          <div className="flex flex-wrap items-center gap-1.5 sm:flex-nowrap sm:gap-2">
            <Link
              href={`/dashboard/short-links/${encodeURIComponent(link.id)}`}
              title="View detailed analytics"
              className="inline-flex h-8 shrink-0 items-center gap-1.5 rounded-lg border border-border/70 px-2.5 text-xs font-medium text-muted-foreground transition hover:bg-accent hover:text-foreground"
            >
              <BarChart3 className="h-3.5 w-3.5" />
              <span className="hidden lg:inline">Analytics</span>
            </Link>
            <button
              type="button"
              onClick={() => void copy(buildPublicShortUrl(link.code))}
              title="Copy short URL"
              className="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-lg border border-border/70 text-muted-foreground transition hover:bg-accent hover:text-foreground"
            >
              <Copy className="h-3.5 w-3.5" />
            </button>
            <a
              href={`/s/${encodeURIComponent(link.code)}`}
              target="_blank"
              rel="noopener noreferrer"
              title="Open short link"
              className="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-lg border border-border/70 text-muted-foreground transition hover:bg-accent hover:text-foreground"
            >
              <ExternalLink className="h-3.5 w-3.5" />
            </a>
            <button
              type="button"
              onClick={() => onEdit(link)}
              title="Edit short link"
              aria-label={`Edit ${link.code}`}
              className="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-lg border border-border/70 text-muted-foreground transition hover:bg-accent hover:text-foreground"
            >
              <Pencil className="h-3.5 w-3.5" />
            </button>
            <button
              type="button"
              onClick={() => onDelete(link.id)}
              title="Delete short link"
              className="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-lg border border-border/70 text-muted-foreground transition hover:border-destructive/40 hover:bg-destructive/10 hover:text-destructive"
            >
              <Trash2 className="h-3.5 w-3.5" />
            </button>
          </div>

          <div className="flex shrink-0 items-center md:border-l md:border-border/60 md:pl-2">
            <Switch
              checked={link.is_active}
              onCheckedChange={() => onToggleActive(link)}
              label={`Toggle ${link.code}`}
            />
          </div>
        </div>
      </div>
    </SpotlightCard>
  )
}
