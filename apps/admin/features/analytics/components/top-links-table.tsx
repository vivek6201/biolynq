import type { TopLinkItem } from "@workspace/api-client"
import { Badge } from "@workspace/ui/components/badge"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@workspace/ui/components/table"

export function TopLinksTable({ items }: { items: TopLinkItem[] }) {
  return (
    <Table>
      <TableHeader>
        <TableRow className="hover:bg-transparent">
          <TableHead>#</TableHead>
          <TableHead>Type</TableHead>
          <TableHead>Target ID</TableHead>
          <TableHead>Owner ID</TableHead>
          <TableHead className="text-right">Clicks</TableHead>
          <TableHead className="text-right">Uniques</TableHead>
          <TableHead className="text-right">Bots</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {items.map((item, idx) => (
          <TableRow key={`${item.target_type}-${item.target_id}`}>
            <TableCell className="font-mono text-muted-foreground">
              {idx + 1}
            </TableCell>
            <TableCell>
              <Badge
                variant={
                  item.target_type === "short_link"
                    ? "default"
                    : item.target_type === "bio_link"
                      ? "success"
                      : "muted"
                }
              >
                {item.target_type}
              </Badge>
            </TableCell>
            <TableCell className="font-mono text-[11px]">
              {item.target_id.slice(0, 8)}…
            </TableCell>
            <TableCell className="font-mono text-[11px] text-muted-foreground">
              {item.owner_user_id.slice(0, 8)}…
            </TableCell>
            <TableCell className="text-right font-mono font-semibold">
              {item.total_clicks.toLocaleString()}
            </TableCell>
            <TableCell className="text-right font-mono text-muted-foreground">
              {item.unique_visitors.toLocaleString()}
            </TableCell>
            <TableCell className="text-right font-mono text-muted-foreground">
              {item.bot_clicks.toLocaleString()}
            </TableCell>
          </TableRow>
        ))}
      </TableBody>
    </Table>
  )
}
