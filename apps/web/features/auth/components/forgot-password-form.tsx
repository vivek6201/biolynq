"use client"

import * as React from "react"
import Link from "next/link"
import { zodResolver } from "@hookform/resolvers/zod"
import {
  ApiError,
  forgotPasswordSchema,
  type ForgotPasswordFormValues,
} from "@workspace/api-client"
import { Button } from "@workspace/ui/components/button"
import { ArrowLeft, ArrowRight, Loader2, MailCheck } from "lucide-react"
import { motion } from "motion/react"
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
import { api } from "@/lib/api"

export function ForgotPasswordForm() {
  const [sentEmail, setSentEmail] = React.useState<string | null>(null)
  const [serverError, setServerError] = React.useState<string | null>(null)

  const form = useForm<ForgotPasswordFormValues>({
    resolver: zodResolver(forgotPasswordSchema),
    defaultValues: { email: "" },
  })

  async function onSubmit(values: ForgotPasswordFormValues) {
    setServerError(null)
    try {
      await api.auth.forgotPassword(values.email)
      setSentEmail(values.email)
      toast.success("If an account exists, a reset code has been sent.")
    } catch (err) {
      setServerError(
        err instanceof ApiError
          ? err.message
          : "Unable to send reset email right now.",
      )
    }
  }

  return (
    <motion.div
      initial={{ opacity: 0, y: 12 }}
      animate={{ opacity: 1, y: 0 }}
      transition={{ duration: 0.4, ease: "easeOut" }}
      className="w-full"
    >
      <div className="mb-7">
        <span className="inline-flex items-center rounded-full border border-border/80 bg-muted/50 px-2.5 py-0.5 text-[11px] font-medium text-muted-foreground">
          Account Recovery
        </span>
        <h1 className="mt-3 text-3xl font-bold tracking-tight">
          Forgot password?
        </h1>
        <p className="mt-1.5 text-sm text-muted-foreground">
          Enter your email and we&apos;ll send you a 6-digit code and reset link.
        </p>
      </div>

      {sentEmail ? (
        <div className="space-y-5 rounded-2xl border border-border/80 bg-card/80 p-5">
          <div className="flex items-start gap-3">
            <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl border border-emerald-500/20 bg-emerald-500/10 text-emerald-600 dark:text-emerald-400">
              <MailCheck className="h-5 w-5" />
            </span>
            <div className="space-y-1">
              <p className="text-sm font-semibold">Check your inbox</p>
              <p className="text-xs leading-relaxed text-muted-foreground">
                If an account exists for{" "}
                <span className="font-medium text-foreground">{sentEmail}</span>,
                we sent a 6-digit reset code that expires in 15 minutes.
              </p>
            </div>
          </div>

          <Link
            href={`/reset-password?email=${encodeURIComponent(sentEmail)}`}
            className="inline-flex h-11 w-full items-center justify-center gap-2 rounded-xl bg-zinc-950 text-sm font-medium text-white shadow-md transition hover:bg-zinc-800 dark:bg-white dark:text-zinc-950 dark:hover:bg-zinc-200"
          >
            <span>Enter reset code</span>
            <ArrowRight className="h-4 w-4" />
          </Link>
        </div>
      ) : (
        <Form {...form}>
          <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-5">
            <FormField
              control={form.control}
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
              disabled={form.formState.isSubmitting}
              className="h-11 w-full rounded-xl bg-zinc-950 text-sm font-medium text-white shadow-md hover:bg-zinc-800 dark:bg-white dark:text-zinc-950 dark:hover:bg-zinc-200"
            >
              {form.formState.isSubmitting ? (
                <Loader2 className="h-4 w-4 animate-spin" />
              ) : (
                <>
                  <span>Send reset code</span>
                  <ArrowRight className="h-4 w-4" />
                </>
              )}
            </Button>
          </form>
        </Form>
      )}

      <p className="mt-7 text-center text-xs text-muted-foreground">
        <Link
          href="/login"
          className="inline-flex items-center gap-1 font-medium text-foreground underline-offset-4 hover:underline"
        >
          <ArrowLeft className="h-3.5 w-3.5" />
          <span>Back to sign in</span>
        </Link>
      </p>
    </motion.div>
  )
}
