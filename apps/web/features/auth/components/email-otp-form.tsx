"use client"

import * as React from "react"
import { useRouter, useSearchParams } from "next/navigation"
import { zodResolver } from "@hookform/resolvers/zod"
import {
  ApiError,
  requestOtpSchema,
  verifyOtpSchema,
  type RequestOtpFormValues,
  type VerifyOtpFormValues,
} from "@workspace/api-client"
import { Button } from "@workspace/ui/components/button"
import { ArrowLeft, ArrowRight, Loader2, RefreshCw } from "lucide-react"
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
import { resolvePostAuthRedirect } from "@/features/auth/lib/redirect"
import { useAuthStore } from "@/features/auth/store/auth-store"
import { api } from "@/lib/api"

export function EmailOtpForm() {
  const router = useRouter()
  const searchParams = useSearchParams()
  const hydrate = useAuthStore((s) => s.hydrate)
  const postAuthDest = resolvePostAuthRedirect(searchParams)
  const [step, setStep] = React.useState<"email" | "code">("email")
  const [email, setEmail] = React.useState("")
  const [cooldown, setCooldown] = React.useState(0)
  const [resending, setResending] = React.useState(false)
  const [serverError, setServerError] = React.useState<string | null>(null)

  const emailForm = useForm<RequestOtpFormValues>({
    resolver: zodResolver(requestOtpSchema),
    defaultValues: { email: "" },
  })

  const codeForm = useForm<VerifyOtpFormValues>({
    resolver: zodResolver(verifyOtpSchema),
    defaultValues: { code: "" },
  })

  React.useEffect(() => {
    if (cooldown <= 0) return
    const timer = setInterval(() => {
      setCooldown((prev) => (prev <= 1 ? 0 : prev - 1))
    }, 1000)
    return () => clearInterval(timer)
  }, [cooldown])

  async function onRequestCode(values: RequestOtpFormValues) {
    setServerError(null)
    try {
      await api.auth.requestOtp(values.email)
      setEmail(values.email)
      setCooldown(60)
      setStep("code")
      toast.success("If valid, a 6-digit code was sent to your inbox.")
    } catch (err) {
      setServerError(
        err instanceof ApiError ? err.message : "Could not send sign-in code.",
      )
    }
  }

  async function onVerifyCode(values: VerifyOtpFormValues) {
    setServerError(null)
    try {
      await api.auth.verifyOtp(email, values.code)
      await hydrate()
      toast.success("Signed in!")
      router.replace(postAuthDest)
      router.refresh()
    } catch (err) {
      setServerError(
        err instanceof ApiError ? err.message : "Invalid sign-in code.",
      )
    }
  }

  async function handleResend() {
    setResending(true)
    setServerError(null)
    try {
      await api.auth.requestOtp(email)
      setCooldown(60)
      toast.success("A new code has been sent.")
    } catch (err) {
      setServerError(
        err instanceof ApiError ? err.message : "Could not resend code.",
      )
    } finally {
      setResending(false)
    }
  }

  if (step === "email") {
    return (
      <Form {...emailForm}>
        <form
          onSubmit={emailForm.handleSubmit(onRequestCode)}
          className="space-y-5"
        >
          <FormField
            control={emailForm.control}
            name="email"
            render={({ field }) => (
              <FormItem>
                <FormLabel>Email</FormLabel>
                <FormControl>
                  <Input
                    type="email"
                    autoComplete="email"
                    placeholder="you@domain.com"
                    className="h-11 rounded-xl"
                    {...field}
                  />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />

          {serverError ? (
            <div className="rounded-xl border border-destructive/25 bg-destructive/10 px-3.5 py-2.5 text-xs text-destructive">
              {serverError}
            </div>
          ) : null}

          <Button
            type="submit"
            disabled={emailForm.formState.isSubmitting}
            className="h-11 w-full rounded-xl bg-zinc-950 text-sm font-medium text-white shadow-md hover:bg-zinc-800 dark:bg-white dark:text-zinc-950 dark:hover:bg-zinc-200"
          >
            {emailForm.formState.isSubmitting ? (
              <Loader2 className="h-4 w-4 animate-spin" />
            ) : (
              <>
                <span>Send login code</span>
                <ArrowRight className="h-4 w-4" />
              </>
            )}
          </Button>
        </form>
      </Form>
    )
  }

  return (
    <div className="space-y-5">
      <div className="rounded-xl border border-border/70 bg-muted/40 px-3.5 py-2.5 text-xs text-muted-foreground">
        We sent a 6-digit code to{" "}
        <span className="font-semibold text-foreground">{email}</span>
      </div>

      <Form {...codeForm}>
        <form
          onSubmit={codeForm.handleSubmit(onVerifyCode)}
          className="space-y-5"
        >
          <FormField
            control={codeForm.control}
            name="code"
            render={({ field }) => (
              <FormItem>
                <FormLabel>6-digit sign-in code</FormLabel>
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

          {serverError ? (
            <div className="rounded-xl border border-destructive/25 bg-destructive/10 px-3.5 py-2.5 text-xs text-destructive">
              {serverError}
            </div>
          ) : null}

          <Button
            type="submit"
            disabled={codeForm.formState.isSubmitting}
            className="h-11 w-full rounded-xl bg-zinc-950 text-sm font-medium text-white shadow-md hover:bg-zinc-800 dark:bg-white dark:text-zinc-950 dark:hover:bg-zinc-200"
          >
            {codeForm.formState.isSubmitting ? (
              <Loader2 className="h-4 w-4 animate-spin" />
            ) : (
              <>
                <span>Verify &amp; sign in</span>
                <ArrowRight className="h-4 w-4" />
              </>
            )}
          </Button>
        </form>
      </Form>

      <div className="flex items-center justify-between pt-1 text-xs">
        <button
          type="button"
          onClick={() => {
            setStep("email")
            setServerError(null)
            codeForm.reset()
          }}
          className="inline-flex items-center gap-1 font-medium text-muted-foreground transition hover:text-foreground"
        >
          <ArrowLeft className="h-3.5 w-3.5" />
          <span>Change email</span>
        </button>

        <button
          type="button"
          disabled={resending || cooldown > 0}
          onClick={handleResend}
          className="inline-flex items-center gap-1 font-medium text-muted-foreground transition hover:text-foreground disabled:opacity-50"
        >
          {resending ? (
            <Loader2 className="h-3 w-3 animate-spin" />
          ) : (
            <RefreshCw className="h-3 w-3" />
          )}
          <span>{cooldown > 0 ? `Resend (${cooldown}s)` : "Resend code"}</span>
        </button>
      </div>
    </div>
  )
}
