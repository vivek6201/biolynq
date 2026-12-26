"use client"

import * as React from "react"
import type {
  AdminAccount,
  AdminAccountStatus,
  AdminPrincipal,
  AdminRole,
} from "@workspace/api-client"
import { ApiError } from "@workspace/api-client"
import { Button } from "@workspace/ui/components/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@workspace/ui/components/card"
import { Skeleton } from "@workspace/ui/components/skeleton"
import { UserPlus } from "lucide-react"
import { toast } from "sonner"
import useSWR from "swr"

import { ConfirmDialog } from "@workspace/ui/components/confirm-dialog"
import { AdminsTable } from "@/features/admins/components/admins-table"
import { CreateAdminDialog } from "@/features/admins/components/create-admin-dialog"
import { api } from "@/lib/api"

export function AdminsClient({ currentAdmin }: { currentAdmin: AdminPrincipal }) {
  const [createOpen, setCreateOpen] = React.useState(false)
  const [busyId, setBusyId] = React.useState<string | null>(null)
  const [pendingRole, setPendingRole] = React.useState<{
    admin: AdminAccount
    role: AdminRole
  } | null>(null)
  const [pendingStatus, setPendingStatus] = React.useState<{
    admin: AdminAccount
    next: AdminAccountStatus
  } | null>(null)
  const isSuperAdmin = currentAdmin.role === "super_admin"

  const { data: items, isLoading, mutate } = useSWR(
    "admin-accounts",
    () => api.admin.listAdmins(),
  )

  async function commitRoleChange(admin: AdminAccount, role: AdminRole) {
    setBusyId(admin.id)
    try {
      await api.admin.updateAdmin(admin.id, { role })
      toast.success(`Updated ${admin.email} to ${role}`)
      setPendingRole(null)
      await mutate()
    } catch (err) {
      toast.error(
        err instanceof ApiError ? err.message : "Failed to update role",
      )
    } finally {
      setBusyId(null)
    }
  }

  function handleRoleChange(admin: AdminAccount, role: AdminRole) {
    if (admin.role === role) return
    setPendingRole({ admin, role })
  }

  async function commitStatusToggle(
    admin: AdminAccount,
    next: AdminAccountStatus,
  ) {
    setBusyId(admin.id)
    try {
      await api.admin.updateAdmin(admin.id, { status: next })
      toast.success(
        next === "suspended"
          ? `Suspended ${admin.email}`
          : `Reactivated ${admin.email}`,
      )
      setPendingStatus(null)
      await mutate()
    } catch (err) {
      toast.error(
        err instanceof ApiError ? err.message : "Failed to update status",
      )
    } finally {
      setBusyId(null)
    }
  }

  function handleStatusToggle(admin: AdminAccount, next: AdminAccountStatus) {
    setPendingStatus({ admin, next })
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Admins & Roles</h1>
          <p className="text-sm text-muted-foreground">
            Manage internal operators across viewer, moderator, admin, and
            super_admin roles.
          </p>
        </div>

        {isSuperAdmin ? (
          <Button type="button" onClick={() => setCreateOpen(true)}>
            <UserPlus className="h-4 w-4" />
            New Admin
          </Button>
        ) : null}
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="text-sm font-semibold">
            Operator Accounts
          </CardTitle>
          <CardDescription className="text-xs">
            {isSuperAdmin
              ? "You can create operators, change roles, and suspend accounts."
              : "Read-only view. Contact a super_admin to modify roles."}
          </CardDescription>
        </CardHeader>
        <CardContent>
          {isLoading ? (
            <div className="space-y-2.5">
              {Array.from({ length: 4 }).map((_, i) => (
                <Skeleton key={i} className="h-12 w-full" />
              ))}
            </div>
          ) : !items || items.length === 0 ? (
            <p className="py-10 text-center text-xs text-muted-foreground">
              No admin accounts found.
            </p>
          ) : (
            <AdminsTable
              items={items}
              currentAdminId={currentAdmin.admin_id}
              canManage={isSuperAdmin}
              busyId={busyId}
              onRoleChange={handleRoleChange}
              onStatusToggle={handleStatusToggle}
            />
          )}
        </CardContent>
      </Card>

      <CreateAdminDialog
        open={createOpen}
        onOpenChange={setCreateOpen}
        onCreated={mutate}
      />

      <ConfirmDialog
        open={Boolean(pendingRole)}
        onOpenChange={(open) => {
          if (!open) setPendingRole(null)
        }}
        title="Change admin role"
        description={
          pendingRole
            ? `Change ${pendingRole.admin.email} from ${pendingRole.admin.role} to ${pendingRole.role}?`
            : ""
        }
        confirmLabel="Update role"
        loading={pendingRole ? busyId === pendingRole.admin.id : false}
        onConfirm={() => {
          if (pendingRole) {
            return commitRoleChange(pendingRole.admin, pendingRole.role)
          }
        }}
      />

      <ConfirmDialog
        open={Boolean(pendingStatus)}
        onOpenChange={(open) => {
          if (!open) setPendingStatus(null)
        }}
        title={
          pendingStatus?.next === "suspended"
            ? "Suspend admin account"
            : "Reactivate admin account"
        }
        description={
          pendingStatus
            ? pendingStatus.next === "suspended"
              ? `Suspend ${pendingStatus.admin.email} and revoke their active admin sessions.`
              : `Allow ${pendingStatus.admin.email} to access the Admin Portal again.`
            : ""
        }
        confirmLabel={
          pendingStatus?.next === "suspended"
            ? "Suspend admin"
            : "Reactivate admin"
        }
        variant={
          pendingStatus?.next === "suspended" ? "destructive" : "default"
        }
        loading={pendingStatus ? busyId === pendingStatus.admin.id : false}
        onConfirm={() => {
          if (pendingStatus) {
            return commitStatusToggle(pendingStatus.admin, pendingStatus.next)
          }
        }}
      />
    </div>
  )
}
