"use client"

import type { AdminLinkRow } from "@workspace/api-client"
import { Badge } from "@workspace/ui/components/badge"
import { Button } from "@workspace/ui/components/button"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@workspace/ui/components/table"
import { Ban, CheckCircle2, ExternalLink, Loader2 } from "lucide-react"

export function LinksTable({
  items,
  busyKey,
  onToggleActive,
}: {
  items: AdminLinkRow[]
  busyKey: string | null
  onToggleActive: (link: AdminLinkRow, nextActive: boolean) => void
}) {
  return (
    <Table>
      <TableHeader>
        <TableRow className="hover:bg-transparent">
          <TableHead>Type</TableHead>
          <TableHead>Link</TableHead>
          <TableHead>Owner</TableHead>
          <TableHead>Status</TableHead>
          <TableHead className="text-right">Clicks</TableHead>
          <TableHead className="text-right">Action</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {items.map((link) => {
          const key = `${link.link_type}:${link.id}`
          const busy = busyKey === key

          return (
            <TableRow key={key}>
              <TableCell>
                <Badge
                  variant={
                    link.link_type === "short_link" ? "default" : "muted"
                  }
                >
                  {link.link_type === "short_link" ? "short" : "bio"}
                </Badge>
              </TableCell>
              <TableCell className="max-w-xs whitespace-normal">
                <div className="truncate font-medium text-foreground">
                  {link.title || (link.code ? `/${link.code}` : "—")}
                  {link.title && link.code ? (
                    <span className="ml-1.5 font-mono text-[11px] font-normal text-muted-foreground">
                      /{link.code}
                    </span>
                  ) : null}
                </div>
                <a
                  href={link.url}
                  target="_blank"
                  rel="noreferrer"
                  className="inline-flex max-w-full items-center gap-1 truncate text-[11px] text-muted-foreground hover:text-foreground"
                >
                  <span className="truncate">{link.url}</span>
                  <ExternalLink className="h-3 w-3 shrink-0" />
                </a>
              </TableCell>
              <TableCell>
                <div className="font-medium text-foreground">
                  {link.owner_username ? `@${link.owner_username}` : "—"}
                </div>
                <div className="text-[11px] text-muted-foreground">
                  {link.owner_email}
                </div>
              </TableCell>
              <TableCell>
                <Badge variant={link.is_active ? "success" : "destructive"}>
                  {link.is_active ? "active" : "disabled"}
                </Badge>
              </TableCell>
              <TableCell className="text-right font-mono font-semibold">
                {link.click_count.toLocaleString()}
              </TableCell>
              <TableCell className="text-right">
                <Button
                  type="button"
                  size="sm"
                  variant={link.is_active ? "destructive" : "outline"}
                  disabled={busy}
                  onClick={() => onToggleActive(link, !link.is_active)}
                >
                  {busy ? (
                    <Loader2 className="h-3.5 w-3.5 animate-spin" />
                  ) : link.is_active ? (
                    <>
                      <Ban className="h-3.5 w-3.5" />
                      Disable
                    </>
                  ) : (
                    <>
                      <CheckCircle2 className="h-3.5 w-3.5" />
                      Enable
                    </>
                  )}
                </Button>
              </TableCell>
            </TableRow>
          )
        })}
      </TableBody>
    </Table>
  )
}
