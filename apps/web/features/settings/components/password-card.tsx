"use client"

import { zodResolver } from "@hookform/resolvers/zod"
import {
  ApiError,
  changePasswordSchema,
  type ChangePasswordFormValues,
} from "@workspace/api-client"
import { Button } from "@workspace/ui/components/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@workspace/ui/components/card"
import { Loader2, ShieldCheck } from "lucide-react"
import { useForm } from "react-hook-form"
import { toast } from "sonner"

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
import { api } from "@/lib/api"

export function PasswordCard() {
  const form = useForm<ChangePasswordFormValues>({
    resolver: zodResolver(changePasswordSchema),
    defaultValues: {
      current_password: "",
      new_password: "",
      confirm_password: "",
    },
  })

  async function onSubmit(values: ChangePasswordFormValues) {
    try {
      const res = await api.auth.changePassword({
        current_password: values.current_password,
        new_password: values.new_password,
      })
      form.reset()
      toast.success(
        res.revoked_other_sessions > 0
          ? `Password updated! Signed out ${res.revoked_other_sessions} other device(s).`
          : "Password updated successfully!",
      )
    } catch (err) {
      toast.error(
        err instanceof ApiError ? err.message : "Failed to update password",
      )
    }
  }

  return (
    <Card>
      <CardHeader className="flex flex-row items-start gap-3 space-y-0 sm:items-center">
        <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl border border-border/70 bg-background text-foreground shadow-xs">
          <ShieldCheck className="h-4.5 w-4.5" />
        </span>
        <div className="min-w-0 space-y-0.5">
          <CardTitle className="text-sm font-semibold">Change Password</CardTitle>
          <CardDescription className="text-xs">
            Updating your password will sign out all other active devices.
          </CardDescription>
        </div>
      </CardHeader>

      <CardContent>
        <Form {...form}>
          <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-4">
            <FormField
              control={form.control}
              name="current_password"
              render={({ field }) => (
                <FormItem className="max-w-md">
                  <FormLabel>Current password</FormLabel>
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

            <div className="grid max-w-2xl gap-4 sm:grid-cols-2">
              <FormField
                control={form.control}
                name="new_password"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>New password</FormLabel>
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

              <FormField
                control={form.control}
                name="confirm_password"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>Confirm new password</FormLabel>
                    <FormControl>
                      <PasswordInput
                        autoComplete="new-password"
                        placeholder="••••••••"
                        className="h-11 rounded-xl"
                        {...field}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>

            <div className="pt-1">
              <Button
                type="submit"
                disabled={form.formState.isSubmitting}
                className="h-10 w-full rounded-xl px-5 text-xs font-semibold sm:w-auto"
              >
                {form.formState.isSubmitting ? (
                  <Loader2 className="h-3.5 w-3.5 animate-spin" />
                ) : null}
                <span>Update password</span>
              </Button>
            </div>
          </form>
        </Form>
      </CardContent>
    </Card>
  )
}
