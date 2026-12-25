"use client"

import * as React from "react"
import Link from "next/link"
import { useRouter } from "next/navigation"
import { zodResolver } from "@hookform/resolvers/zod"
import {
  ApiError,
  verifyEmailSchema,
  type VerifyEmailFormValues,
} from "@workspace/api-client"
import { Button } from "@workspace/ui/components/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@workspace/ui/components/card"
import { ArrowLeft, CheckCircle2, Loader2, MailCheck, RefreshCw } from "lucide-react"
import { useForm } from "react-hook-form"
import { toast } from "sonner"

import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from "@/components/ui/form"
import { Input } from "@/components/ui/primitives"
import { useAuthStore } from "@/features/auth/store/auth-store"
import { api } from "@/lib/api"

export function VerifyEmailCard({
  email,
  initialCode = "",
}: {
  email: string
  initialCode?: string
}) {
  const router = useRouter()
  const hydrate = useAuthStore((s) => s.hydrate)
  const [resending, setResending] = React.useState(false)
  const [cooldown, setCooldown] = React.useState(0)

  const form = useForm<VerifyEmailFormValues>({
    resolver: zodResolver(verifyEmailSchema),
    defaultValues: { code: initialCode.replace(/\D/g, "").slice(0, 6) },
  })

  React.useEffect(() => {
    if (cooldown <= 0) return
    const timer = setInterval(() => {
      setCooldown((prev) => (prev <= 1 ? 0 : prev - 1))
    }, 1000)
    return () => clearInterval(timer)
  }, [cooldown])

  async function onSubmit(values: VerifyEmailFormValues) {
    try {
      await api.auth.verifyEmail(values.code)
      await hydrate()
      toast.success("Email verified! Welcome to BioLynq.")
      router.replace("/dashboard")
      router.refresh()
    } catch (err) {
      toast.error(
        err instanceof ApiError ? err.message : "Invalid verification code",
      )
    }
  }

  async function handleResend() {
    setResending(true)
    try {
      await api.auth.resendVerification()
      setCooldown(60)
      toast.success("Verification code sent! Check your inbox.")
    } catch (err) {
      toast.error(
        err instanceof ApiError
          ? err.message
          : "Could not resend verification code",
      )
    } finally {
      setResending(false)
    }
  }

  return (
    <Card className="w-full max-w-md shadow-xl">
      <CardHeader className="space-y-3 text-center">
        <div className="mx-auto flex h-12 w-12 items-center justify-center rounded-2xl border border-indigo-500/20 bg-indigo-500/10 text-indigo-600 dark:text-indigo-400">
          <MailCheck className="h-6 w-6" />
        </div>
        <div className="space-y-1">
          <CardTitle className="text-xl font-bold tracking-tight">
            Verify your email
          </CardTitle>
          <CardDescription className="text-xs leading-relaxed">
            Enter the 6-digit code sent to{" "}
            <span className="font-medium text-foreground">{email}</span>
          </CardDescription>
        </div>
      </CardHeader>

      <CardContent className="space-y-5">
        <Form {...form}>
          <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-5">
            <FormField
              control={form.control}
              name="code"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>6-digit verification code</FormLabel>
                  <FormControl>
                    <Input
                      inputMode="numeric"
                      autoComplete="one-time-code"
                      maxLength={6}
                      placeholder="123456"
                      className="h-12 text-center font-mono text-xl font-bold tracking-[0.35em]"
                      {...field}
                      onChange={(e) =>
                        field.onChange(
                          e.target.value.replace(/\D/g, "").slice(0, 6),
                        )
                      }
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <Button
              type="submit"
              disabled={form.formState.isSubmitting}
              className="h-11 w-full rounded-xl bg-linear-to-r from-indigo-600 to-violet-600 text-sm font-semibold text-white shadow-md shadow-indigo-500/20 hover:opacity-95"
            >
              {form.formState.isSubmitting ? (
                <Loader2 className="h-4 w-4 animate-spin" />
              ) : (
                <CheckCircle2 className="h-4 w-4" />
              )}
              <span>Verify email</span>
            </Button>
          </form>
        </Form>

        <div className="flex flex-col items-center gap-3 border-t border-border/60 pt-4 text-xs text-muted-foreground">
          <Button
            type="button"
            variant="ghost"
            size="sm"
            disabled={resending || cooldown > 0}
            onClick={handleResend}
            className="h-8 gap-1.5 rounded-lg text-xs"
          >
            {resending ? (
              <Loader2 className="h-3.5 w-3.5 animate-spin" />
            ) : (
              <RefreshCw className="h-3.5 w-3.5" />
            )}
            <span>
              {cooldown > 0
                ? `Resend code in ${cooldown}s`
                : "Resend verification code"}
            </span>
          </Button>

          <Link
            href="/dashboard"
            className="inline-flex items-center gap-1 text-xs font-medium text-muted-foreground transition hover:text-foreground"
          >
            <ArrowLeft className="h-3.5 w-3.5" />
            <span>Back to dashboard</span>
          </Link>
        </div>
      </CardContent>
    </Card>
  )
}
