"use client"

import type { ShortLink } from "@workspace/api-client"
import { Copy, ExternalLink, Trash2 } from "lucide-react"

import { SpotlightCard } from "@/components/motion/primitives"
import { Badge, Switch } from "@/components/ui/primitives"
import { useCopyToClipboard } from "@/hooks/use-copy"
import { buildPublicShortUrl } from "@/lib/api"

export function ShortLinkRow({
  link,
  onToggleActive,
  onDelete,
}: {
  link: ShortLink
  onToggleActive: (link: ShortLink) => void
  onDelete: (id: string) => void
}) {
  const { copy } = useCopyToClipboard("Copied short URL")

  return (
    <SpotlightCard className="flex flex-wrap items-center justify-between gap-4 p-4 sm:p-5">
      <div className="min-w-0">
        <div className="flex flex-wrap items-center gap-2">
          <span className="font-mono text-sm font-semibold text-indigo-600 dark:text-indigo-400">
            /s/{link.code}
          </span>
          {link.is_custom_alias ? <Badge variant="default">Custom</Badge> : null}
          <Badge variant="muted">{link.click_count} clicks</Badge>
        </div>
        <p className="mt-0.5 truncate text-xs text-muted-foreground">
          {link.target_url}
        </p>
      </div>

      <div className="flex items-center gap-2">
        <button
          type="button"
          onClick={() => void copy(buildPublicShortUrl(link.code))}
          title="Copy short URL"
          className="inline-flex h-8 w-8 items-center justify-center rounded-lg border border-border/70 text-muted-foreground transition hover:bg-accent hover:text-foreground"
        >
          <Copy className="h-3.5 w-3.5" />
        </button>
        <a
          href={`/s/${encodeURIComponent(link.code)}`}
          target="_blank"
          rel="noopener noreferrer"
          title="Open short link"
          className="inline-flex h-8 w-8 items-center justify-center rounded-lg border border-border/70 text-muted-foreground transition hover:bg-accent hover:text-foreground"
        >
          <ExternalLink className="h-3.5 w-3.5" />
        </a>
        <Switch
          checked={link.is_active}
          onCheckedChange={() => onToggleActive(link)}
          label={`Toggle ${link.code}`}
        />
        <button
          type="button"
          onClick={() => onDelete(link.id)}
          title="Delete short link"
          className="inline-flex h-8 w-8 items-center justify-center rounded-lg border border-border/70 text-muted-foreground transition hover:border-destructive/40 hover:bg-destructive/10 hover:text-destructive"
        >
          <Trash2 className="h-3.5 w-3.5" />
        </button>
      </div>
    </SpotlightCard>
  )
}
