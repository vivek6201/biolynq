"use client"

import Link from "next/link"
import type { AdminUserRow, UserAccountStatus } from "@workspace/api-client"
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
import { Ban, CheckCircle2, Loader2 } from "lucide-react"

export function UsersTable({
  items,
  busyId,
  onToggleStatus,
}: {
  items: AdminUserRow[]
  busyId: string | null
  onToggleStatus: (user: AdminUserRow, next: UserAccountStatus) => void
}) {
  return (
    <Table>
      <TableHeader>
        <TableRow className="hover:bg-transparent">
          <TableHead>Creator</TableHead>
          <TableHead>Plan</TableHead>
          <TableHead>Status</TableHead>
          <TableHead className="text-right">Bio Links</TableHead>
          <TableHead className="text-right">Short Links</TableHead>
          <TableHead>Joined</TableHead>
          <TableHead className="text-right">Action</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {items.map((user) => {
          const isSuspended = user.status === "suspended"
          const busy = busyId === user.id

          return (
            <TableRow key={user.id}>
              <TableCell>
                <Link
                  href={`/users/${user.id}`}
                  className="font-medium text-foreground hover:underline"
                >
                  {user.display_name || user.username || "—"}
                  {user.username ? (
                    <span className="ml-1.5 font-mono text-[11px] font-normal text-muted-foreground">
                      @{user.username}
                    </span>
                  ) : null}
                </Link>
                <div className="text-[11px] text-muted-foreground">
                  {user.email}
                </div>
              </TableCell>
              <TableCell>
                <Badge
                  variant={
                    (user.plan || "free") === "free" ? "muted" : "default"
                  }
                  className="font-mono text-[10px] uppercase"
                >
                  {user.plan || "free"}
                </Badge>
              </TableCell>
              <TableCell>
                <Badge variant={isSuspended ? "destructive" : "success"}>
                  {user.status}
                </Badge>
              </TableCell>
              <TableCell className="text-right font-mono">
                {user.bio_link_count}
              </TableCell>
              <TableCell className="text-right font-mono">
                {user.short_link_count}
              </TableCell>
              <TableCell className="text-muted-foreground">
                {new Date(user.created_at).toLocaleDateString()}
              </TableCell>
              <TableCell className="text-right">
                <Button
                  type="button"
                  size="sm"
                  variant={isSuspended ? "outline" : "destructive"}
                  disabled={busy}
                  onClick={() =>
                    onToggleStatus(user, isSuspended ? "active" : "suspended")
                  }
                >
                  {busy ? (
                    <Loader2 className="h-3.5 w-3.5 animate-spin" />
                  ) : isSuspended ? (
                    <>
                      <CheckCircle2 className="h-3.5 w-3.5" />
                      Reactivate
                    </>
                  ) : (
                    <>
                      <Ban className="h-3.5 w-3.5" />
                      Suspend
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
