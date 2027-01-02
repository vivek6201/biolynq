"use client"

import * as React from "react"
import dynamic from "next/dynamic"
import Link from "next/link"
import { useRouter, useSearchParams } from "next/navigation"
import { zodResolver } from "@hookform/resolvers/zod"
import {
  ApiError,
  loginSchema,
  type LoginFormValues,
} from "@workspace/api-client"
import {
  Tabs,
  TabsContent,
  TabsList,
  TabsTrigger,
} from "@workspace/ui/components/tabs"
import { ArrowRight, KeyRound, Loader2, Mail } from "lucide-react"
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
import { PasswordInput } from "@/components/ui/password-input"
import { Input, Skeleton } from "@/components/ui/primitives"
import { SocialAuthButtons } from "@/features/auth/components/social-auth-buttons"
import { resolvePostAuthRedirect } from "@/features/auth/lib/redirect"
import { useAuthStore } from "@/features/auth/store/auth-store"
import { api } from "@/lib/api"

const EmailOtpForm = dynamic(
  () =>
    import("@/features/auth/components/email-otp-form").then(
      (m) => m.EmailOtpForm,
    ),
  {
    loading: () => <Skeleton className="h-44 w-full rounded-2xl" />,
  },
)

const OAUTH_ERROR_MESSAGES: Record<string, string> = {
  account_suspended: "Your account has been suspended. Contact support@biolynq.in for help.",
  account_deleted: "This account has been deleted. Contact support@biolynq.in if you need help.",
  invalid_state: "Your sign-in session expired. Please try again.",
  oauth_login_failed: "Google sign-in failed. Please try again.",
  oauth_exchange_failed: "Unable to complete Google sign-in. Please try again.",
  missing_code: "Google sign-in did not return an authorization code. Please try again.",
  unsupported_provider: "This sign-in provider is not supported.",
  oauth_init_failed: "Unable to start Google sign-in. Please try again.",
  access_denied: "Google sign-in was cancelled.",
}

export function LoginForm() {
  const router = useRouter()
  const searchParams = useSearchParams()
  const hydrate = useAuthStore((s) => s.hydrate)
  const postAuthDest = resolvePostAuthRedirect(searchParams)
  const registerHref =
    postAuthDest !== "/dashboard"
      ? `/register?next=${encodeURIComponent(postAuthDest)}`
      : "/register"
  const oauthErrorCode = searchParams.get("error")
  const oauthErrorMessage = oauthErrorCode
    ? (OAUTH_ERROR_MESSAGES[oauthErrorCode] ?? "Sign-in failed. Please try again.")
    : null
  const [serverError, setServerError] = React.useState<string | null>(
    oauthErrorMessage,
  )

  React.useEffect(() => {
    if (oauthErrorMessage) {
      toast.error(oauthErrorMessage)
    }
  }, [oauthErrorMessage])

  const form = useForm<LoginFormValues>({
    resolver: zodResolver(loginSchema),
    defaultValues: { email: "", password: "" },
  })

  async function onSubmit(values: LoginFormValues) {
    setServerError(null)
    try {
      await api.auth.login(values)
      await hydrate()
      toast.success("Welcome back!")
      router.replace(postAuthDest)
    } catch (err) {
      const msg =
        err instanceof ApiError ? err.message : "Unable to sign in right now."
      setServerError(msg)
      toast.error(msg)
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
          Creator Studio
        </span>
        <h1 className="mt-3 text-3xl font-bold tracking-tight">Welcome back</h1>
        <p className="mt-1.5 text-sm text-muted-foreground">
          Sign in to manage your bio page, links, and live analytics.
        </p>
      </div>

      <Tabs defaultValue="password" className="space-y-5">
        <TabsList className="grid w-full grid-cols-2">
          <TabsTrigger value="password">
            <KeyRound />
            <span>Password</span>
          </TabsTrigger>
          <TabsTrigger value="otp">
            <Mail />
            <span>Email code</span>
          </TabsTrigger>
        </TabsList>

        <TabsContent value="password">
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

              <FormField
                control={form.control}
                name="password"
                render={({ field }) => (
                  <FormItem>
                    <div className="flex items-center justify-between">
                      <FormLabel>Password</FormLabel>
                      <Link
                        href="/forgot-password"
                        className="text-[11px] font-medium text-muted-foreground transition hover:text-foreground"
                      >
                        Forgot password?
                      </Link>
                    </div>
                    <FormControl>
                      <PasswordInput
                        autoComplete="current-password"
                        placeholder="••••••••"
                        className="h-11 rounded-xl"
                        {...field}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              {serverError ? (
                <motion.div
                  initial={{ opacity: 0, y: -4 }}
                  animate={{ opacity: 1, y: 0 }}
                  className="rounded-xl border border-destructive/25 bg-destructive/10 px-3.5 py-2.5 text-xs text-destructive"
                >
                  {serverError}
                </motion.div>
              ) : null}

              <motion.button
                type="submit"
                whileHover={{ scale: 1.01 }}
                whileTap={{ scale: 0.985 }}
                disabled={form.formState.isSubmitting}
                className="group inline-flex h-11 w-full items-center justify-center gap-2 rounded-xl bg-zinc-950 text-sm font-medium text-white shadow-md transition hover:bg-zinc-800 disabled:opacity-60 dark:bg-white dark:text-zinc-950 dark:hover:bg-zinc-200"
              >
                {form.formState.isSubmitting ? (
                  <Loader2 className="h-4 w-4 animate-spin" />
                ) : (
                  <>
                    <span>Sign in</span>
                    <ArrowRight className="h-4 w-4 transition-transform group-hover:translate-x-0.5" />
                  </>
                )}
              </motion.button>
            </form>
          </Form>
        </TabsContent>

        <TabsContent value="otp">
          <EmailOtpForm />
        </TabsContent>
      </Tabs>

      <SocialAuthButtons className="mt-5" next={postAuthDest} />

      <p className="mt-7 text-center text-xs text-muted-foreground">
        Don&apos;t have an account?{" "}
        <Link
          href={registerHref}
          className="font-semibold text-foreground underline-offset-4 hover:underline"
        >
          Create your BioLynq
        </Link>
      </p>
    </motion.div>
  )
}
