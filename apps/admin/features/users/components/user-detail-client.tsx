"use client"

import * as React from "react"
import Link from "next/link"
import { ApiError } from "@workspace/api-client"
import { Badge } from "@workspace/ui/components/badge"
import { Button } from "@workspace/ui/components/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@workspace/ui/components/card"
import { Skeleton } from "@workspace/ui/components/skeleton"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@workspace/ui/components/table"
import { ArrowLeft, Ban, CheckCircle2, ExternalLink } from "lucide-react"
import { toast } from "sonner"
import useSWR from "swr"

import { ConfirmDialog } from "@workspace/ui/components/confirm-dialog"
import { ReasonDialog } from "@/components/reason-dialog"
import { AssignPlanCard } from "@/features/users/components/assign-plan-card"
import { api } from "@/lib/api"

export function UserDetailClient({
  userId,
  canManagePlan = false,
}: {
  userId: string
  canManagePlan?: boolean
}) {
  const [suspendOpen, setSuspendOpen] = React.useState(false)
  const [reactivateOpen, setReactivateOpen] = React.useState(false)
  const [busy, setBusy] = React.useState(false)

  const { data, isLoading, error, mutate } = useSWR(
    ["admin-user-detail", userId] as const,
    () => api.admin.getUser(userId),
  )

  async function updateStatus(status: "active" | "suspended", reason?: string) {
    setBusy(true)
    try {
      await api.admin.updateUserStatus(userId, { status, reason })
      toast.success(
        status === "suspended"
          ? "Account suspended and active sessions revoked"
          : "Account reactivated",
      )
      setSuspendOpen(false)
      setReactivateOpen(false)
      await mutate()
    } catch (err) {
      toast.error(
        err instanceof ApiError ? err.message : "Failed to update user status",
      )
    } finally {
      setBusy(false)
    }
  }

  if (isLoading) {
    return (
      <div className="space-y-6">
        <Skeleton className="h-8 w-48" />
        <Skeleton className="h-32 w-full" />
        <Skeleton className="h-64 w-full" />
      </div>
    )
  }

  if (error || !data) {
    return (
      <div className="space-y-4">
        <Link
          href="/users"
          className="inline-flex items-center gap-1.5 text-xs text-muted-foreground hover:text-foreground"
        >
          <ArrowLeft className="h-3.5 w-3.5" />
          Back to Users
        </Link>
        <Card>
          <CardContent className="py-10 text-center text-xs text-muted-foreground">
            User not found or failed to load.
          </CardContent>
        </Card>
      </div>
    )
  }

  const { user, bio, is_published, active_sessions, bio_links, short_links } =
    data
  const isSuspended = user.status === "suspended"

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div className="space-y-2">
          <Link
            href="/users"
            className="inline-flex items-center gap-1.5 text-xs text-muted-foreground hover:text-foreground"
          >
            <ArrowLeft className="h-3.5 w-3.5" />
            Back to Users
          </Link>
          <div className="flex flex-wrap items-center gap-2">
            <h1 className="text-2xl font-bold tracking-tight">
              {user.display_name || user.username || user.email}
            </h1>
            <Badge variant={isSuspended ? "destructive" : "success"}>
              {user.status}
            </Badge>
            <Badge variant={is_published ? "default" : "muted"}>
              {is_published ? "published" : "draft"}
            </Badge>
            <Badge variant="outline" className="font-mono text-[10px] uppercase">
              {user.plan || "free"}
            </Badge>
          </div>
          <p className="text-sm text-muted-foreground">
            {user.email}
            {user.username ? ` · @${user.username}` : ""}
          </p>
          {isSuspended && user.status_reason ? (
            <p className="rounded-lg border border-destructive/30 bg-destructive/10 px-3 py-1.5 text-xs text-destructive">
              <span className="font-semibold">Status reason:</span>{" "}
              {user.status_reason}
            </p>
          ) : null}
        </div>

        <Button
          type="button"
          variant={isSuspended ? "outline" : "destructive"}
          disabled={busy}
          onClick={() =>
            isSuspended ? setReactivateOpen(true) : setSuspendOpen(true)
          }
        >
          {isSuspended ? (
            <>
              <CheckCircle2 className="h-4 w-4" />
              Reactivate user
            </>
          ) : (
            <>
              <Ban className="h-4 w-4" />
              Suspend user
            </>
          )}
        </Button>
      </div>

      <div className="grid gap-4 sm:grid-cols-4">
        <Card size="sm">
          <CardContent className="space-y-1">
            <p className="text-xs text-muted-foreground">Active Sessions</p>
            <p className="text-xl font-bold">{active_sessions}</p>
          </CardContent>
        </Card>
        <Card size="sm">
          <CardContent className="space-y-1">
            <p className="text-xs text-muted-foreground">Bio Links</p>
            <p className="text-xl font-bold">{bio_links.length}</p>
          </CardContent>
        </Card>
        <Card size="sm">
          <CardContent className="space-y-1">
            <p className="text-xs text-muted-foreground">Short Links</p>
            <p className="text-xl font-bold">{short_links.length}</p>
          </CardContent>
        </Card>
        <Card size="sm">
          <CardContent className="space-y-1">
            <p className="text-xs text-muted-foreground">Email Verified</p>
            <p className="text-sm font-semibold">
              {user.email_verified_at ? "Verified" : "Unverified"}
            </p>
          </CardContent>
        </Card>
      </div>

      <AssignPlanCard
        userId={userId}
        currentPlan={user.plan || "free"}
        currentExpiresAt={user.plan_expires_at}
        canManage={canManagePlan}
        onAssigned={() => mutate()}
      />

      {bio ? (
        <Card size="sm">
          <CardHeader className="pb-2">
            <CardTitle className="text-sm font-semibold">Bio</CardTitle>
          </CardHeader>
          <CardContent className="text-xs text-muted-foreground">
            {bio}
          </CardContent>
        </Card>
      ) : null}

      <Card>
        <CardHeader>
          <CardTitle className="text-sm font-semibold">Bio Links</CardTitle>
          <CardDescription className="text-xs">
            Links displayed on @{user.username || "creator"}&apos;s page
          </CardDescription>
        </CardHeader>
        <CardContent>
          {bio_links.length === 0 ? (
            <p className="py-6 text-center text-xs text-muted-foreground">
              No bio links created yet.
            </p>
          ) : (
            <Table>
              <TableHeader>
                <TableRow className="hover:bg-transparent">
                  <TableHead>Title</TableHead>
                  <TableHead>URL</TableHead>
                  <TableHead>Status</TableHead>
                  <TableHead className="text-right">Clicks</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {bio_links.map((link) => (
                  <TableRow key={link.id}>
                    <TableCell className="font-medium">{link.title}</TableCell>
                    <TableCell className="max-w-xs truncate">
                      <a
                        href={link.url}
                        target="_blank"
                        rel="noreferrer"
                        className="inline-flex items-center gap-1 text-muted-foreground hover:text-foreground"
                      >
                        <span className="truncate">{link.url}</span>
                        <ExternalLink className="h-3 w-3 shrink-0" />
                      </a>
                    </TableCell>
                    <TableCell>
                      <Badge
                        variant={link.is_active ? "success" : "destructive"}
                      >
                        {link.is_active ? "active" : "disabled"}
                      </Badge>
                    </TableCell>
                    <TableCell className="text-right font-mono">
                      {link.click_count.toLocaleString()}
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle className="text-sm font-semibold">Short Links</CardTitle>
        </CardHeader>
        <CardContent>
          {short_links.length === 0 ? (
            <p className="py-6 text-center text-xs text-muted-foreground">
              No short links created yet.
            </p>
          ) : (
            <Table>
              <TableHeader>
                <TableRow className="hover:bg-transparent">
                  <TableHead>Code</TableHead>
                  <TableHead>Target URL</TableHead>
                  <TableHead>Status</TableHead>
                  <TableHead className="text-right">Clicks</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {short_links.map((link) => (
                  <TableRow key={link.id}>
                    <TableCell className="font-mono font-medium">
                      /{link.code}
                    </TableCell>
                    <TableCell className="max-w-xs truncate">
                      <a
                        href={link.target_url}
                        target="_blank"
                        rel="noreferrer"
                        className="inline-flex items-center gap-1 text-muted-foreground hover:text-foreground"
                      >
                        <span className="truncate">{link.target_url}</span>
                        <ExternalLink className="h-3 w-3 shrink-0" />
                      </a>
                    </TableCell>
                    <TableCell>
                      <Badge
                        variant={link.is_active ? "success" : "destructive"}
                      >
                        {link.is_active ? "active" : "disabled"}
                      </Badge>
                    </TableCell>
                    <TableCell className="text-right font-mono">
                      {link.click_count.toLocaleString()}
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>

      <ReasonDialog
        open={suspendOpen}
        onOpenChange={setSuspendOpen}
        title="Suspend creator account"
        description={`Suspend ${user.email} and immediately revoke all active sessions.`}
        confirmLabel="Suspend user"
        submitting={busy}
        onConfirm={(reason) => void updateStatus("suspended", reason)}
      />

      <ConfirmDialog
        open={reactivateOpen}
        onOpenChange={setReactivateOpen}
        title="Reactivate creator account"
        description={`Allow ${user.email} to sign in again.`}
        confirmLabel="Reactivate user"
        loading={busy}
        onConfirm={() => updateStatus("active")}
      />
    </div>
  )
}
