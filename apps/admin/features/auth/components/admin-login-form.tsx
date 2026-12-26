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
import { Input } from "@workspace/ui/components/input"
import { Label } from "@workspace/ui/components/label"
import { ArrowRight, Loader2 } from "lucide-react"
import { toast } from "sonner"

import { BrandLogo } from "@/components/brand-logo"
import { FormError } from "@/components/form-error"
import { PasswordInput } from "@/components/password-input"
import { api } from "@/lib/api"

export function AdminLoginForm() {
  const router = useRouter()
  const [email, setEmail] = React.useState("")
  const [password, setPassword] = React.useState("")
  const [submitting, setSubmitting] = React.useState(false)
  const [error, setError] = React.useState<string | null>(null)

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault()
    setError(null)
    setSubmitting(true)
    try {
      const res = await api.adminAuth.login({ email: email.trim(), password })
      if (res.admin.must_change_password) {
        toast.info("Please update your temporary password to continue")
        router.replace("/change-password")
        router.refresh()
        return
      }
      toast.success("Signed in to BioLynq Admin")
      router.replace("/")
      router.refresh()
    } catch (err) {
      setError(
        err instanceof ApiError ? err.message : "Invalid admin credentials",
      )
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Card className="w-full max-w-sm shadow-xl">
      <CardHeader className="space-y-3 text-center">
        <div className="flex justify-center">
          <BrandLogo href="/login" size={34} />
        </div>
        <div className="space-y-1">
          <CardTitle className="text-xl font-bold tracking-tight">
            Admin Portal
          </CardTitle>
          <CardDescription className="text-xs">
            Sign in with your isolated administrator credentials.
          </CardDescription>
        </div>
      </CardHeader>

      <CardContent>
        <form onSubmit={onSubmit} className="space-y-5">
          <div className="space-y-2">
            <Label htmlFor="admin-email" className="text-xs">
              Email
            </Label>
            <Input
              id="admin-email"
              type="email"
              required
              autoComplete="email"
              placeholder="admin@biolynq.app"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
            />
          </div>

          <div className="space-y-2">
            <Label htmlFor="admin-password" className="text-xs">
              Password
            </Label>
            <PasswordInput
              id="admin-password"
              required
              autoComplete="current-password"
              placeholder="••••••••"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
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
                <span>Sign in</span>
                <ArrowRight className="h-4 w-4" />
              </>
            )}
          </Button>
        </form>
      </CardContent>
    </Card>
  )
}
