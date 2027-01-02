"use client"

import * as React from "react"
import Link from "next/link"
import { useRouter, useSearchParams } from "next/navigation"
import { zodResolver } from "@hookform/resolvers/zod"
import {
  ApiError,
  registerSchema,
  type RegisterFormValues,
} from "@workspace/api-client"
import { ArrowRight, Loader2 } from "lucide-react"
import { motion } from "motion/react"
import { useForm, useWatch } from "react-hook-form"
import { toast } from "sonner"

import { AvailabilityStatus } from "@/components/shared/availability-status"
import {
  Form,
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from "@/components/ui/form"
import { PasswordInput } from "@/components/ui/password-input"
import { Input } from "@/components/ui/primitives"
import { SocialAuthButtons } from "@/features/auth/components/social-auth-buttons"
import { resolvePostAuthRedirect } from "@/features/auth/lib/redirect"
import { useAuthStore } from "@/features/auth/store/auth-store"
import { useUsernameAvailability } from "@/hooks/use-availability"
import { api } from "@/lib/api"

export function RegisterForm() {
  const router = useRouter()
  const searchParams = useSearchParams()
  const hydrate = useAuthStore((s) => s.hydrate)
  const [serverError, setServerError] = React.useState<string | null>(null)
  const postAuthDest = resolvePostAuthRedirect(searchParams)
  const loginHref =
    postAuthDest !== "/dashboard"
      ? `/login?next=${encodeURIComponent(postAuthDest)}`
      : "/login"

  const initialUsername = (searchParams.get("username") ?? "")
    .toLowerCase()
    .replace(/[^a-z0-9_-]/g, "")

  const form = useForm<RegisterFormValues>({
    resolver: zodResolver(registerSchema),
    defaultValues: {
      display_name: "",
      username: initialUsername,
      email: "",
      password: "",
      accepted_terms: false,
    },
  })

  const watchedUsername = useWatch({
    control: form.control,
    name: "username",
  })
  const availability = useUsernameAvailability(watchedUsername)

  async function onSubmit(values: RegisterFormValues) {
    if (availability.available === false) {
      form.setError("username", {
        message: availability.reason ?? "Username is already taken",
      })
      return
    }
    setServerError(null)
    try {
      await api.auth.register(values)
      await hydrate()
      toast.success("Account created! Welcome to BioLynq.")
      router.replace(postAuthDest)
    } catch (err) {
      const msg =
        err instanceof ApiError
          ? err.message
          : "Unable to create account right now."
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
      <div className="mb-6">
        <span className="inline-flex items-center rounded-full border border-violet-500/25 bg-violet-500/10 px-2.5 py-0.5 text-[11px] font-medium text-violet-700 dark:text-violet-300">
          Free forever to start
        </span>
        <h1 className="mt-3 text-3xl font-bold tracking-tight">
          Claim your BioLynq
        </h1>
        <p className="mt-1.5 text-sm text-muted-foreground">
          Launch your custom bio page and track clicks in seconds.
        </p>
      </div>

      <Form {...form}>
        <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-5">
          <FormField
            control={form.control}
            name="display_name"
            render={({ field }) => (
              <FormItem>
                <FormLabel>Display name</FormLabel>
                <FormControl>
                  <Input
                    placeholder="Maya Lin"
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
            name="username"
            render={({ field }) => (
              <FormItem>
                <FormLabel>Handle</FormLabel>
                <FormControl>
                  <div className="flex h-11 items-center rounded-xl border border-input bg-background/80 shadow-xs transition focus-within:border-ring focus-within:ring-2 focus-within:ring-ring/25">
                    <span className="select-none pl-3.5 text-sm text-muted-foreground">
                      biolynq/
                    </span>
                    <input
                      {...field}
                      placeholder="mayalin"
                      onChange={(e) =>
                        field.onChange(
                          e.target.value
                            .toLowerCase()
                            .replace(/[^a-z0-9_-]/g, ""),
                        )
                      }
                      className="h-full w-full bg-transparent pr-3.5 text-sm text-foreground placeholder:text-muted-foreground/70 focus:outline-none"
                    />
                  </div>
                </FormControl>
                {watchedUsername.length >= 3 ? (
                  <AvailabilityStatus
                    checking={availability.checking}
                    available={availability.available}
                    reason={availability.reason}
                    availableLabel="Username is available!"
                    takenLabel="Username is taken"
                  />
                ) : (
                  <FormDescription>
                    3-32 lowercase letters, numbers, _ or -
                  </FormDescription>
                )}
                <FormMessage />
              </FormItem>
            )}
          />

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
                <FormLabel>Password</FormLabel>
                <FormControl>
                  <PasswordInput
                    autoComplete="new-password"
                    placeholder="••••••••"
                    className="h-11 rounded-xl"
                    {...field}
                  />
                </FormControl>
                <FormDescription>At least 8 characters</FormDescription>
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

          <FormField
            control={form.control}
            name="accepted_terms"
            render={({ field }) => (
              <FormItem className="space-y-1.5">
                <FormControl>
                  <label className="flex cursor-pointer items-start gap-2.5 text-xs leading-relaxed text-muted-foreground select-none">
                    <input
                      type="checkbox"
                      checked={field.value}
                      onChange={(e) => field.onChange(e.target.checked)}
                      className="mt-0.5 h-4 w-4 shrink-0 cursor-pointer rounded border border-input accent-zinc-950 dark:accent-white"
                    />
                    <span>
                      I agree to the{" "}
                      <Link
                        href="/terms"
                        target="_blank"
                        rel="noopener noreferrer"
                        className="font-medium text-foreground underline underline-offset-2 hover:text-violet-600 dark:hover:text-violet-400"
                      >
                        Terms of Service
                      </Link>
                      ,{" "}
                      <Link
                        href="/privacy"
                        target="_blank"
                        rel="noopener noreferrer"
                        className="font-medium text-foreground underline underline-offset-2 hover:text-violet-600 dark:hover:text-violet-400"
                      >
                        Privacy Policy
                      </Link>
                      , and{" "}
                      <Link
                        href="/abuse"
                        target="_blank"
                        rel="noopener noreferrer"
                        className="font-medium text-foreground underline underline-offset-2 hover:text-violet-600 dark:hover:text-violet-400"
                      >
                        Acceptable Use Policy
                      </Link>
                      .
                    </span>
                  </label>
                </FormControl>
                <FormMessage className="pl-6 text-[11px]" />
              </FormItem>
            )}
          />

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
                <span>Create account</span>
                <ArrowRight className="h-4 w-4 transition-transform group-hover:translate-x-0.5" />
              </>
            )}
          </motion.button>
        </form>
      </Form>

      <SocialAuthButtons className="mt-5" next={postAuthDest} />

      <p className="mt-7 text-center text-xs text-muted-foreground">
        Already have an account?{" "}
        <Link
          href={loginHref}
          className="font-semibold text-foreground underline-offset-4 hover:underline"
        >
          Sign in
        </Link>
      </p>
    </motion.div>
  )
}
