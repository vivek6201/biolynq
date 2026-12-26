"use client"

import * as React from "react"
import type { AdminUserRow, UserAccountStatus } from "@workspace/api-client"
import { ApiError } from "@workspace/api-client"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@workspace/ui/components/card"
import { Skeleton } from "@workspace/ui/components/skeleton"
import { toast } from "sonner"
import useSWR from "swr"

import { ConfirmDialog } from "@workspace/ui/components/confirm-dialog"
import { FilterPills } from "@/components/filter-pills"
import { PaginationBar } from "@/components/pagination-bar"
import { ReasonDialog } from "@/components/reason-dialog"
import { SearchInput } from "@/components/search-input"
import { UsersTable } from "@/features/users/components/users-table"
import { api } from "@/lib/api"

const STATUS_OPTIONS = [
  { label: "All", value: "" },
  { label: "Active", value: "active" },
  { label: "Suspended", value: "suspended" },
] as const

const PAGE_LIMIT = 20

export function UsersClient() {
  const [page, setPage] = React.useState(1)
  const [status, setStatus] = React.useState<"" | UserAccountStatus>("")
  const [query, setQuery] = React.useState("")
  const [debouncedQuery, setDebouncedQuery] = React.useState("")
  const [busyId, setBusyId] = React.useState<string | null>(null)
  const [pendingSuspend, setPendingSuspend] =
    React.useState<AdminUserRow | null>(null)
  const [pendingReactivate, setPendingReactivate] =
    React.useState<AdminUserRow | null>(null)

  React.useEffect(() => {
    const id = window.setTimeout(() => {
      setDebouncedQuery(query.trim())
      setPage(1)
    }, 250)
    return () => window.clearTimeout(id)
  }, [query])

  const { data, isLoading, mutate } = useSWR(
    ["admin-users", page, status, debouncedQuery] as const,
    () =>
      api.admin.listUsers({
        page,
        limit: PAGE_LIMIT,
        status,
        q: debouncedQuery,
      }),
    { keepPreviousData: true },
  )

  async function commitStatus(
    user: AdminUserRow,
    next: UserAccountStatus,
    reason?: string,
  ) {
    setBusyId(user.id)
    try {
      await api.admin.updateUserStatus(user.id, { status: next, reason })
      toast.success(
        next === "suspended"
          ? `Suspended ${user.email} and revoked active sessions`
          : `Reactivated ${user.email}`,
      )
      setPendingSuspend(null)
      setPendingReactivate(null)
      await mutate()
    } catch (err) {
      toast.error(
        err instanceof ApiError ? err.message : "Failed to update user status",
      )
    } finally {
      setBusyId(null)
    }
  }

  function handleToggleStatus(user: AdminUserRow, next: UserAccountStatus) {
    if (next === "suspended") {
      setPendingSuspend(user)
      return
    }
    setPendingReactivate(user)
  }

  const items = data?.items ?? []

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold tracking-tight">Users</h1>
        <p className="text-sm text-muted-foreground">
          Manage creator accounts and suspend abusive users (immediately revokes
          active sessions).
        </p>
      </div>

      <div className="flex flex-wrap items-center justify-between gap-3">
        <SearchInput
          value={query}
          onChange={setQuery}
          placeholder="Search email, username, or name…"
        />
        <FilterPills
          options={STATUS_OPTIONS}
          value={status}
          onChange={(val) => {
            setStatus(val)
            setPage(1)
          }}
        />
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="text-sm font-semibold">
            Creator Accounts
          </CardTitle>
          <CardDescription className="text-xs">
            {data ? `${data.total.toLocaleString()} total users` : "Loading…"}
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          {isLoading ? (
            <div className="space-y-2.5">
              {Array.from({ length: 6 }).map((_, i) => (
                <Skeleton key={i} className="h-12 w-full" />
              ))}
            </div>
          ) : items.length === 0 ? (
            <p className="py-10 text-center text-xs text-muted-foreground">
              No users match your filters.
            </p>
          ) : (
            <UsersTable
              items={items}
              busyId={busyId}
              onToggleStatus={handleToggleStatus}
            />
          )}

          {data && data.total > 0 ? (
            <PaginationBar
              page={data.page}
              limit={data.limit}
              total={data.total}
              onPageChange={setPage}
            />
          ) : null}
        </CardContent>
      </Card>

      <ReasonDialog
        open={Boolean(pendingSuspend)}
        onOpenChange={(open) => {
          if (!open) setPendingSuspend(null)
        }}
        title="Suspend creator account"
        description={
          pendingSuspend
            ? `Suspend ${pendingSuspend.email} and immediately revoke all active sessions.`
            : ""
        }
        confirmLabel="Suspend user"
        submitting={pendingSuspend ? busyId === pendingSuspend.id : false}
        onConfirm={(reason) => {
          if (pendingSuspend) {
            void commitStatus(pendingSuspend, "suspended", reason)
          }
        }}
      />

      <ConfirmDialog
        open={Boolean(pendingReactivate)}
        onOpenChange={(open) => {
          if (!open) setPendingReactivate(null)
        }}
        title="Reactivate creator account"
        description={
          pendingReactivate
            ? `Allow ${pendingReactivate.email} to sign in again.`
            : ""
        }
        confirmLabel="Reactivate user"
        loading={
          pendingReactivate ? busyId === pendingReactivate.id : false
        }
        onConfirm={() => {
          if (pendingReactivate) {
            return commitStatus(pendingReactivate, "active")
          }
        }}
      />
    </div>
  )
}
