"use client"

import * as React from "react"
import type { AdminRole } from "@workspace/api-client"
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
import { Input } from "@workspace/ui/components/input"
import { Label } from "@workspace/ui/components/label"
import { Loader2 } from "lucide-react"
import { toast } from "sonner"

import { FilterPills } from "@/components/filter-pills"
import { FormError } from "@/components/form-error"
import { PasswordInput } from "@/components/password-input"
import { api } from "@/lib/api"

const ROLE_OPTIONS = [
  { label: "Viewer", value: "viewer" },
  { label: "Moderator", value: "moderator" },
  { label: "Admin", value: "admin" },
  { label: "Super", value: "super_admin" },
] as const

export function CreateAdminDialog({
  open,
  onOpenChange,
  onCreated,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  onCreated: () => Promise<unknown>
}) {
  const [name, setName] = React.useState("")
  const [email, setEmail] = React.useState("")
  const [password, setPassword] = React.useState("")
  const [role, setRole] = React.useState<AdminRole>("moderator")
  const [submitting, setSubmitting] = React.useState(false)
  const [error, setError] = React.useState<string | null>(null)

  React.useEffect(() => {
    if (!open) {
      setName("")
      setEmail("")
      setPassword("")
      setRole("moderator")
      setError(null)
    }
  }, [open])

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault()
    setError(null)
    setSubmitting(true)
    try {
      await api.admin.createAdmin({
        name: name.trim(),
        email: email.trim(),
        password,
        role,
      })
      toast.success(`Created ${role} account for ${email.trim()}`)
      onOpenChange(false)
      await onCreated()
    } catch (err) {
      setError(
        err instanceof ApiError ? err.message : "Failed to create admin account",
      )
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>Create admin account</DialogTitle>
          <DialogDescription>
            Add a new internal operator with a scoped role.
          </DialogDescription>
        </DialogHeader>

        <form onSubmit={onSubmit} className="space-y-4 py-2">
          <div className="space-y-2">
            <Label htmlFor="new-admin-name" className="text-xs">
              Name
            </Label>
            <Input
              id="new-admin-name"
              required
              minLength={2}
              placeholder="Alex Rivera"
              value={name}
              onChange={(e) => setName(e.target.value)}
            />
          </div>

          <div className="space-y-2">
            <Label htmlFor="new-admin-email" className="text-xs">
              Email
            </Label>
            <Input
              id="new-admin-email"
              type="email"
              required
              placeholder="alex@biolynq.app"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
            />
          </div>

          <div className="space-y-2">
            <Label htmlFor="new-admin-password" className="text-xs">
              Temporary password
            </Label>
            <PasswordInput
              id="new-admin-password"
              required
              minLength={8}
              placeholder="Minimum 8 characters"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
            />
          </div>

          <div className="space-y-2">
            <Label className="text-xs">Role</Label>
            <FilterPills
              options={ROLE_OPTIONS}
              value={role}
              onChange={setRole}
            />
          </div>

          <FormError message={error} />

          <DialogFooter>
            <Button
              type="button"
              variant="outline"
              disabled={submitting}
              onClick={() => onOpenChange(false)}
            >
              Cancel
            </Button>
            <Button type="submit" disabled={submitting}>
              {submitting ? (
                <Loader2 className="h-3.5 w-3.5 animate-spin" />
              ) : null}
              Create account
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
