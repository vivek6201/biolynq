"use client"

import * as React from "react"
import { useRouter } from "next/navigation"
import useSWR from "swr"
import { ApiError, type UserSession } from "@workspace/api-client"
import { Button } from "@workspace/ui/components/button"
import { ConfirmDialog } from "@workspace/ui/components/confirm-dialog"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@workspace/ui/components/card"
import {
  Laptop,
  Loader2,
  LogOut,
  Smartphone,
  Trash2,
} from "lucide-react"
import { toast } from "sonner"

import { Badge, Skeleton } from "@/components/ui/primitives"
import { useAuthStore } from "@/features/auth/store/auth-store"
import { api } from "@/lib/api"

function describeUserAgent(ua: string) {
  if (!ua) return { label: "Unknown device", isMobile: false }
  const isMobile = /mobile|android|iphone|ipad/i.test(ua)
  const browser = /edg/i.test(ua)
    ? "Edge"
    : /chrome|crios/i.test(ua)
      ? "Chrome"
      : /firefox|fxios/i.test(ua)
        ? "Firefox"
        : /safari/i.test(ua)
          ? "Safari"
          : "Browser"
  const os = /macintosh|mac os/i.test(ua)
    ? "macOS"
    : /windows/i.test(ua)
      ? "Windows"
      : /iphone|ipad/i.test(ua)
        ? "iOS"
        : /android/i.test(ua)
          ? "Android"
          : /linux/i.test(ua)
            ? "Linux"
            : "Device"
  return { label: `${browser} on ${os}`, isMobile }
}

function formatRelative(iso: string) {
  const ts = new Date(iso).getTime()
  const diffMin = Math.max(0, Math.floor((Date.now() - ts) / 60000))
  if (diffMin < 1) return "Just now"
  if (diffMin < 60) return `${diffMin}m ago`
  const diffHr = Math.floor(diffMin / 60)
  if (diffHr < 24) return `${diffHr}h ago`
  return `${Math.floor(diffHr / 24)}d ago`
}

export function SessionsCard() {
  const router = useRouter()
  const setUser = useAuthStore((s) => s.setUser)
  const {
    data: sessions = [],
    isLoading,
    mutate,
  } = useSWR("auth-sessions", () => api.auth.listSessions(), {
    revalidateOnFocus: true,
  })
  const [revokingId, setRevokingId] = React.useState<string | null>(null)
  const [loggingOutAll, setLoggingOutAll] = React.useState(false)
  const [pendingRevoke, setPendingRevoke] = React.useState<UserSession | null>(
    null,
  )
  const [logoutAllOpen, setLogoutAllOpen] = React.useState(false)

  async function handleRevoke(session: UserSession) {
    setRevokingId(session.id)
    try {
      await api.auth.revokeSession(session.id)
      if (session.is_current) {
        setUser(null)
        router.replace("/login")
        router.refresh()
        return
      }
      await mutate(
        sessions.filter((s) => s.id !== session.id),
        { revalidate: false },
      )
      setPendingRevoke(null)
      toast.success("Session revoked")
    } catch (err) {
      toast.error(
        err instanceof ApiError ? err.message : "Failed to revoke session",
      )
    } finally {
      setRevokingId(null)
    }
  }

  async function handleLogoutAll() {
    setLoggingOutAll(true)
    try {
      await api.auth.logoutAll()
      setUser(null)
      toast.success("Signed out of all devices")
      router.replace("/login")
      router.refresh()
    } catch (err) {
      toast.error(
        err instanceof ApiError ? err.message : "Failed to sign out everywhere",
      )
    } finally {
      setLoggingOutAll(false)
      setLogoutAllOpen(false)
    }
  }

  return (
    <Card>
      <CardHeader className="flex flex-wrap items-center justify-between gap-3 sm:flex-row">
        <div className="space-y-0.5">
          <CardTitle className="text-sm font-semibold">
            Active Device Sessions
          </CardTitle>
          <CardDescription className="text-xs">
            Devices currently signed in to your BioLynq account.
          </CardDescription>
        </div>
        <Button
          type="button"
          variant="destructive"
          disabled={loggingOutAll || sessions.length === 0}
          onClick={() => setLogoutAllOpen(true)}
          className="h-9 rounded-xl px-3.5 text-xs"
        >
          {loggingOutAll ? (
            <Loader2 className="h-3.5 w-3.5 animate-spin" />
          ) : (
            <LogOut className="h-3.5 w-3.5" />
          )}
          <span>Sign out all devices</span>
        </Button>
      </CardHeader>

      <CardContent className="space-y-3">
        {isLoading ? (
          <>
            <Skeleton className="h-18 w-full" />
            <Skeleton className="h-18 w-full" />
          </>
        ) : sessions.length === 0 ? (
          <p className="py-6 text-center text-xs text-muted-foreground">
            No active sessions found.
          </p>
        ) : (
          sessions.map((session) => {
            const info = describeUserAgent(session.user_agent)
            const Icon = info.isMobile ? Smartphone : Laptop
            return (
              <div
                key={session.id}
                className="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-border/70 bg-background/60 p-4"
              >
                <div className="flex min-w-0 items-center gap-3">
                  <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl border border-border bg-muted/40 text-foreground">
                    <Icon className="h-4.5 w-4.5" />
                  </span>
                  <div className="min-w-0">
                    <div className="flex flex-wrap items-center gap-2">
                      <p className="truncate text-sm font-semibold">
                        {session.device_name || info.label}
                      </p>
                      {session.is_current ? (
                        <Badge variant="success">Current device</Badge>
                      ) : null}
                    </div>
                    <p className="mt-0.5 text-xs text-muted-foreground">
                      {session.ip_address || "Unknown IP"} · Active{" "}
                      {formatRelative(session.last_seen_at)}
                    </p>
                  </div>
                </div>

                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  disabled={revokingId === session.id}
                  onClick={() => setPendingRevoke(session)}
                  className="h-8 rounded-lg px-3 text-xs text-muted-foreground hover:border-destructive/40 hover:bg-destructive/10 hover:text-destructive"
                >
                  {revokingId === session.id ? (
                    <Loader2 className="h-3.5 w-3.5 animate-spin" />
                  ) : (
                    <Trash2 className="h-3.5 w-3.5" />
                  )}
                  <span>{session.is_current ? "Sign out" : "Revoke"}</span>
                </Button>
              </div>
            )
          })
        )}
      </CardContent>

      <ConfirmDialog
        open={Boolean(pendingRevoke)}
        onOpenChange={(open) => {
          if (!open) setPendingRevoke(null)
        }}
        title={
          pendingRevoke?.is_current ? "Sign out of this device?" : "Revoke device session?"
        }
        description={
          pendingRevoke
            ? `This will immediately sign out ${pendingRevoke.device_name || describeUserAgent(pendingRevoke.user_agent).label}.`
            : ""
        }
        confirmLabel={pendingRevoke?.is_current ? "Sign out" : "Revoke session"}
        variant="destructive"
        loading={pendingRevoke ? revokingId === pendingRevoke.id : false}
        onConfirm={() => {
          if (pendingRevoke) return handleRevoke(pendingRevoke)
        }}
      />

      <ConfirmDialog
        open={logoutAllOpen}
        onOpenChange={setLogoutAllOpen}
        title="Sign out of all devices?"
        description="Every active session (including this device) will be revoked immediately."
        confirmLabel="Sign out everywhere"
        variant="destructive"
        loading={loggingOutAll}
        onConfirm={handleLogoutAll}
      />
    </Card>
  )
}
