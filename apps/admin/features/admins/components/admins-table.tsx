"use client"

import type {
  AdminAccount,
  AdminAccountStatus,
  AdminRole,
} from "@workspace/api-client"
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

import { FilterPills } from "@/components/filter-pills"

const ROLE_OPTIONS = [
  { label: "Viewer", value: "viewer" },
  { label: "Mod", value: "moderator" },
  { label: "Admin", value: "admin" },
  { label: "Super", value: "super_admin" },
] as const

export function AdminsTable({
  items,
  currentAdminId,
  canManage,
  busyId,
  onRoleChange,
  onStatusToggle,
}: {
  items: AdminAccount[]
  currentAdminId: string
  canManage: boolean
  busyId: string | null
  onRoleChange: (admin: AdminAccount, role: AdminRole) => void
  onStatusToggle: (admin: AdminAccount, next: AdminAccountStatus) => void
}) {
  return (
    <Table>
      <TableHeader>
        <TableRow className="hover:bg-transparent">
          <TableHead>Operator</TableHead>
          <TableHead>Role</TableHead>
          <TableHead>Status</TableHead>
          <TableHead>Last Login</TableHead>
          {canManage ? <TableHead className="text-right">Action</TableHead> : null}
        </TableRow>
      </TableHeader>
      <TableBody>
        {items.map((admin) => {
          const isSelf = admin.id === currentAdminId
          const isSuspended = admin.status === "suspended"
          const busy = busyId === admin.id

          return (
            <TableRow key={admin.id}>
              <TableCell>
                <div className="font-medium text-foreground">
                  {admin.name}
                  {isSelf ? (
                    <span className="ml-1.5 text-[11px] font-normal text-muted-foreground">
                      (you)
                    </span>
                  ) : null}
                </div>
                <div className="text-[11px] text-muted-foreground">
                  {admin.email}
                </div>
              </TableCell>
              <TableCell>
                {canManage && !isSelf ? (
                  <FilterPills
                    options={ROLE_OPTIONS}
                    value={admin.role}
                    onChange={(role) => onRoleChange(admin, role)}
                  />
                ) : (
                  <Badge
                    variant={
                      admin.role === "super_admin"
                        ? "default"
                        : admin.role === "admin"
                          ? "success"
                          : "muted"
                    }
                  >
                    {admin.role}
                  </Badge>
                )}
              </TableCell>
              <TableCell>
                <Badge variant={isSuspended ? "destructive" : "success"}>
                  {admin.status}
                </Badge>
              </TableCell>
              <TableCell className="text-muted-foreground">
                {admin.last_login_at
                  ? new Date(admin.last_login_at).toLocaleString()
                  : "Never"}
              </TableCell>
              {canManage ? (
                <TableCell className="text-right">
                  {isSelf ? (
                    <span className="text-[11px] text-muted-foreground">—</span>
                  ) : (
                    <Button
                      type="button"
                      size="sm"
                      variant={isSuspended ? "outline" : "destructive"}
                      disabled={busy}
                      onClick={() =>
                        onStatusToggle(
                          admin,
                          isSuspended ? "active" : "suspended",
                        )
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
                  )}
                </TableCell>
              ) : null}
            </TableRow>
          )
        })}
      </TableBody>
    </Table>
  )
}
