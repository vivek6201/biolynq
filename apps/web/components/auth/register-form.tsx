"use client"

import * as React from "react"
import Link from "next/link"
import { useRouter, useSearchParams } from "next/navigation"
import { zodResolver } from "@hookform/resolvers/zod"
import { ApiError } from "@workspace/api-client"
import { Loader2 } from "lucide-react"
import { useForm } from "react-hook-form"
import { toast } from "sonner"

import { BlurFade, SpotlightCard } from "@/components/motion/primitives"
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
import { Input } from "@/components/ui/primitives"
import { useUsernameAvailability } from "@/hooks/use-availability"
import { api } from "@/lib/api"
import { registerSchema, type RegisterFormValues } from "@/lib/schemas"
import { useAuthStore } from "@/stores/auth-store"

export function RegisterForm() {
  const router = useRouter()
  const searchParams = useSearchParams()
  const hydrate = useAuthStore((s) => s.hydrate)
  const [serverError, setServerError] = React.useState<string | null>(null)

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
    },
  })

  const watchedUsername = form.watch("username")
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
      router.replace("/dashboard")
    } catch (err) {
      setServerError(
        err instanceof ApiError
          ? err.message
          : "Unable to create account right now.",
      )
    }
  }

  return (
    <BlurFade className="w-full max-w-md">
      <SpotlightCard className="p-7 shadow-xl sm:p-8">
        <h1 className="text-2xl font-semibold tracking-tight">
          Claim your BioLynq
        </h1>
        <p className="mt-1.5 text-sm text-muted-foreground">
          Create your bio page and start tracking clicks in seconds.
        </p>

        <Form {...form}>
          <form
            onSubmit={form.handleSubmit(onSubmit)}
            className="mt-6 space-y-4"
          >
            <FormField
              control={form.control}
              name="display_name"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Display name</FormLabel>
                  <FormControl>
                    <Input placeholder="Maya Lin" {...field} />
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
                  <div className="flex items-center justify-between">
                    <FormLabel>Username</FormLabel>
                    {watchedUsername ? (
                      <span className="text-[11px] text-muted-foreground">
                        biolynq/{watchedUsername.toLowerCase()}
                      </span>
                    ) : null}
                  </div>
                  <FormControl>
                    <Input
                      placeholder="mayalin"
                      {...field}
                      onChange={(e) =>
                        field.onChange(
                          e.target.value
                            .toLowerCase()
                            .replace(/[^a-z0-9_-]/g, ""),
                        )
                      }
                    />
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
                    <Input
                      type="password"
                      autoComplete="new-password"
                      placeholder="••••••••"
                      {...field}
                    />
                  </FormControl>
                  <FormDescription>At least 8 characters</FormDescription>
                  <FormMessage />
                </FormItem>
              )}
            />

            {serverError ? (
              <div className="rounded-xl border border-destructive/25 bg-destructive/10 px-3.5 py-2.5 text-xs text-destructive">
                {serverError}
              </div>
            ) : null}

            <button
              type="submit"
              disabled={form.formState.isSubmitting}
              className="inline-flex h-10 w-full items-center justify-center gap-2 rounded-xl bg-gradient-to-r from-indigo-600 to-violet-600 text-sm font-medium text-white shadow-md shadow-indigo-500/20 transition hover:opacity-95 disabled:opacity-60"
            >
              {form.formState.isSubmitting ? (
                <Loader2 className="h-4 w-4 animate-spin" />
              ) : null}
              Create account
            </button>
          </form>
        </Form>

        <p className="mt-6 text-center text-xs text-muted-foreground">
          Already have an account?{" "}
          <Link
            href="/login"
            className="font-medium text-foreground underline-offset-4 hover:underline"
          >
            Sign in
          </Link>
        </p>
      </SpotlightCard>
    </BlurFade>
  )
}
