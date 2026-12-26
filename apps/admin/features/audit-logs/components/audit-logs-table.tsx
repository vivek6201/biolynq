import type { AdminAuditLog } from "@workspace/api-client"
import { Badge } from "@workspace/ui/components/badge"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@workspace/ui/components/table"

export function AuditLogsTable({ items }: { items: AdminAuditLog[] }) {
  return (
    <Table>
      <TableHeader>
        <TableRow className="hover:bg-transparent">
          <TableHead>When</TableHead>
          <TableHead>Admin</TableHead>
          <TableHead>Action</TableHead>
          <TableHead>Target</TableHead>
          <TableHead>Details</TableHead>
          <TableHead className="text-right">IP</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {items.map((log) => (
          <TableRow key={log.id}>
            <TableCell className="text-muted-foreground">
              {new Date(log.created_at).toLocaleString()}
            </TableCell>
            <TableCell className="font-medium text-foreground">
              {log.admin_email || log.admin_id.slice(0, 8)}
            </TableCell>
            <TableCell>
              <Badge
                variant={
                  log.action.includes("suspend") ||
                  log.action.includes("disable")
                    ? "destructive"
                    : "success"
                }
              >
                {log.action}
              </Badge>
            </TableCell>
            <TableCell className="font-mono text-[11px]">
              {log.target_type}:{log.target_id.slice(0, 8)}…
            </TableCell>
            <TableCell className="max-w-xs truncate font-mono text-[11px] text-muted-foreground">
              {JSON.stringify(log.metadata ?? {})}
            </TableCell>
            <TableCell className="text-right font-mono text-[11px] text-muted-foreground">
              {log.ip_address || "—"}
            </TableCell>
          </TableRow>
        ))}
      </TableBody>
    </Table>
  )
}
