"use client"

import * as React from "react"
import { useRouter } from "next/navigation"
import { ApiError } from "@workspace/api-client"
import { Button } from "@workspace/ui/components/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@workspace/ui/components/dialog"
import { AlertTriangle, Loader2, Trash2 } from "lucide-react"
import { toast } from "sonner"

import { Textarea } from "@workspace/ui/components/textarea"
import { Input } from "@/components/ui/primitives"
import { useAuthStore } from "@/features/auth/store/auth-store"
import { api } from "@/lib/api"

export function DeleteAccountCard() {
  const router = useRouter()
  const setUser = useAuthStore((s) => s.setUser)
  const [open, setOpen] = React.useState(false)
  const [confirmation, setConfirmation] = React.useState("")
  const [reason, setReason] = React.useState("")
  const [submitting, setSubmitting] = React.useState(false)
  const [error, setError] = React.useState<string | null>(null)

  const canDelete =
    confirmation.trim() === "DELETE" &&
    reason.trim().length >= 3 &&
    !submitting

  function handleOpenChange(next: boolean) {
    if (submitting) return
    setOpen(next)
    if (!next) {
      setConfirmation("")
      setReason("")
      setError(null)
    }
  }

  async function handleDelete(e: React.FormEvent) {
    e.preventDefault()
    if (confirmation.trim() !== "DELETE") {
      setError("Please type DELETE to confirm.")
      return
    }
    if (reason.trim().length < 3) {
      setError("Please provide a short reason (at least 3 characters).")
      return
    }
    setSubmitting(true)
    setError(null)
    try {
      await api.auth.deleteAccount({
        confirmation: confirmation.trim(),
        reason: reason.trim(),
      })
      setUser(null)
      toast.success("Your account has been deleted.")
      router.replace("/")
    } catch (err) {
      setError(
        err instanceof ApiError
          ? err.message
          : "Unable to delete account right now.",
      )
      setSubmitting(false)
    }
  }

  return (
    <>
      <div className="rounded-2xl border border-destructive/30 bg-card/80 p-5 shadow-xs backdrop-blur-md sm:p-6">
        <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
          <div className="space-y-1">
            <div className="flex items-center gap-2 text-sm font-semibold text-destructive">
              <AlertTriangle className="h-4 w-4 shrink-0" />
              <span>Danger Zone — Delete account</span>
            </div>
            <p className="max-w-xl text-xs leading-relaxed text-muted-foreground">
              Permanently deactivate and soft-delete your account, public bio
              page, bio links, and short links.{" "}
              <span className="font-semibold text-destructive">
                This action is irreversible.
              </span>{" "}
              All active sessions will be signed out immediately, and your
              confirmation will be recorded.
            </p>
          </div>
          <Button
            type="button"
            variant="destructive"
            onClick={() => setOpen(true)}
            className="w-full shrink-0 sm:w-auto"
          >
            <Trash2 className="mr-1.5 h-4 w-4" />
            <span>Delete account</span>
          </Button>
        </div>
      </div>

      <Dialog open={open} onOpenChange={handleOpenChange}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <div className="flex items-center gap-2.5">
              <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-destructive/10 text-destructive">
                <AlertTriangle className="h-4.5 w-4.5" />
              </div>
              <DialogTitle>Delete your BioLynq account?</DialogTitle>
            </div>
            <DialogDescription className="pt-1 text-xs leading-relaxed">
              Your public profile, bio links, and short links will immediately
              go offline, and all devices will be signed out. Your username and
              email remain reserved.
            </DialogDescription>
          </DialogHeader>

          <div className="rounded-xl border border-destructive/25 bg-destructive/10 px-3 py-2 text-xs font-medium text-destructive">
            Warning: This step is irreversible. Once confirmed, you cannot undo
            this action yourself.
          </div>

          <form onSubmit={handleDelete} className="space-y-4">
            <div className="space-y-1.5">
              <label
                htmlFor="delete-confirm-input"
                className="text-xs font-medium text-foreground"
              >
                Type <span className="font-mono font-bold">DELETE</span> to
                confirm
              </label>
              <Input
                id="delete-confirm-input"
                value={confirmation}
                onChange={(e) => {
                  setConfirmation(e.target.value)
                  if (error) setError(null)
                }}
                placeholder="DELETE"
                autoComplete="off"
                autoFocus
                className="h-10 rounded-xl font-mono"
              />
            </div>

            <div className="space-y-1.5">
              <label
                htmlFor="delete-reason-input"
                className="text-xs font-medium text-foreground"
              >
                Reason for deleting <span className="text-destructive">*</span>
              </label>
              <Textarea
                id="delete-reason-input"
                value={reason}
                onChange={(e) => {
                  setReason(e.target.value)
                  if (error) setError(null)
                }}
                minLength={3}
                maxLength={500}
                rows={3}
                required
                placeholder="Tell us why you're leaving (min 3 characters)"
                className="resize-none rounded-xl"
              />
            </div>

            {error ? (
              <p className="rounded-xl border border-destructive/25 bg-destructive/10 px-3 py-2 text-xs text-destructive">
                {error}
              </p>
            ) : null}

            <DialogFooter className="gap-2 sm:gap-2">
              <Button
                type="button"
                variant="outline"
                onClick={() => handleOpenChange(false)}
                disabled={submitting}
              >
                Cancel
              </Button>
              <Button type="submit" variant="destructive" disabled={!canDelete}>
                {submitting ? (
                  <Loader2 className="mr-1.5 h-4 w-4 animate-spin" />
                ) : (
                  <Trash2 className="mr-1.5 h-4 w-4" />
                )}
                <span>Confirm delete</span>
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>
    </>
  )
}
