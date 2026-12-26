"use client"

import * as React from "react"
import { useRouter } from "next/navigation"
import type { AdminPrincipal } from "@workspace/api-client"
import { Badge } from "@workspace/ui/components/badge"
import { Button } from "@workspace/ui/components/button"
import { ConfirmDialog } from "@workspace/ui/components/confirm-dialog"
import { LogOut } from "lucide-react"
import { toast } from "sonner"

import { api } from "@/lib/api"

export function AdminSidebarFooter({ admin }: { admin: AdminPrincipal }) {
  const router = useRouter()
  const [confirmOpen, setConfirmOpen] = React.useState(false)
  const [signingOut, setSigningOut] = React.useState(false)

  async function handleLogout() {
    setSigningOut(true)
    try {
      await api.adminAuth.logout()
      toast.success("Signed out")
      router.replace("/login")
      router.refresh()
    } catch {
      toast.error("Failed to sign out")
    } finally {
      setSigningOut(false)
      setConfirmOpen(false)
    }
  }

  return (
    <div className="space-y-3 border-t border-border/70 pt-4">
      <div className="flex items-center justify-between gap-2 px-1">
        <div className="min-w-0">
          <div className="flex items-center gap-1.5">
            <p className="truncate text-xs font-semibold text-foreground">
              {admin.name || "Admin"}
            </p>
            <Badge variant="default" className="text-[10px]">
              {admin.role === "super_admin" ? "Super" : admin.role}
            </Badge>
          </div>
          <p className="truncate text-[11px] text-muted-foreground">
            {admin.email}
          </p>
        </div>
        <Button
          type="button"
          variant="ghost"
          size="icon-sm"
          disabled={signingOut}
          onClick={() => setConfirmOpen(true)}
          title="Sign out"
          aria-label="Sign out"
        >
          <LogOut className="h-4 w-4" />
        </Button>
      </div>

      <ConfirmDialog
        open={confirmOpen}
        onOpenChange={setConfirmOpen}
        title="Sign out of Admin Portal?"
        description="Your current administrator session will be revoked."
        confirmLabel="Sign out"
        variant="destructive"
        loading={signingOut}
        onConfirm={handleLogout}
      />
    </div>
  )
}
