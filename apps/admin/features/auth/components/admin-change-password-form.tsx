"use client"

import * as React from "react"
import { useRouter } from "next/navigation"
import { ApiError } from "@workspace/api-client"
import { Button } from "@workspace/ui/components/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@workspace/ui/components/card"
import { Label } from "@workspace/ui/components/label"
import { Loader2, ShieldCheck } from "lucide-react"
import { toast } from "sonner"

import { BrandLogo } from "@/components/brand-logo"
import { FormError } from "@/components/form-error"
import { PasswordInput } from "@/components/password-input"
import { api } from "@/lib/api"

export function AdminChangePasswordForm({ email }: { email: string }) {
  const router = useRouter()
  const [currentPassword, setCurrentPassword] = React.useState("")
  const [newPassword, setNewPassword] = React.useState("")
  const [confirmPassword, setConfirmPassword] = React.useState("")
  const [submitting, setSubmitting] = React.useState(false)
  const [error, setError] = React.useState<string | null>(null)

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault()
    setError(null)

    if (newPassword.length < 8) {
      setError("New password must be at least 8 characters.")
      return
    }
    if (newPassword !== confirmPassword) {
      setError("New passwords do not match.")
      return
    }
    if (newPassword === currentPassword) {
      setError("New password must be different from your temporary password.")
      return
    }

    setSubmitting(true)
    try {
      await api.adminAuth.changePassword({
        current_password: currentPassword,
        new_password: newPassword,
      })
      toast.success("Password updated successfully")
      router.replace("/")
      router.refresh()
    } catch (err) {
      setError(
        err instanceof ApiError ? err.message : "Failed to update password",
      )
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Card className="w-full max-w-sm shadow-xl">
      <CardHeader className="space-y-3 text-center">
        <div className="flex justify-center">
          <BrandLogo href="/change-password" size={34} />
        </div>
        <div className="space-y-1">
          <CardTitle className="text-xl font-bold tracking-tight">
            Update Password
          </CardTitle>
          <CardDescription className="text-xs">
            First-time sign-in for <span className="font-medium">{email}</span>.
            Replace your temporary password to continue.
          </CardDescription>
        </div>
      </CardHeader>

      <CardContent>
        <form onSubmit={onSubmit} className="space-y-4">
          <div className="space-y-2">
            <Label htmlFor="admin-current-password" className="text-xs">
              Temporary password
            </Label>
            <PasswordInput
              id="admin-current-password"
              required
              autoComplete="current-password"
              placeholder="••••••••"
              value={currentPassword}
              onChange={(e) => setCurrentPassword(e.target.value)}
            />
          </div>

          <div className="space-y-2">
            <Label htmlFor="admin-new-password" className="text-xs">
              New password
            </Label>
            <PasswordInput
              id="admin-new-password"
              required
              minLength={8}
              autoComplete="new-password"
              placeholder="Minimum 8 characters"
              value={newPassword}
              onChange={(e) => setNewPassword(e.target.value)}
            />
          </div>

          <div className="space-y-2">
            <Label htmlFor="admin-confirm-password" className="text-xs">
              Confirm new password
            </Label>
            <PasswordInput
              id="admin-confirm-password"
              required
              minLength={8}
              autoComplete="new-password"
              placeholder="Repeat new password"
              value={confirmPassword}
              onChange={(e) => setConfirmPassword(e.target.value)}
            />
          </div>

          <FormError message={error} />

          <Button
            type="submit"
            disabled={submitting}
            className="h-10 w-full rounded-xl bg-linear-to-r from-indigo-600 to-violet-600 text-sm font-semibold text-white hover:opacity-95"
          >
            {submitting ? (
              <Loader2 className="h-4 w-4 animate-spin" />
            ) : (
              <>
                <ShieldCheck className="h-4 w-4" />
                <span>Set password & continue</span>
              </>
            )}
          </Button>
        </form>
      </CardContent>
    </Card>
  )
}
