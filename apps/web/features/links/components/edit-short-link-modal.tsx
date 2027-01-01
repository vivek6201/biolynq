"use client"

import * as React from "react"
import { zodResolver } from "@hookform/resolvers/zod"
import {
  ApiError,
  updateShortLinkSchema,
  type ShortLink,
  type UpdateShortLinkFormValues,
  type UpdateShortLinkInput,
} from "@workspace/api-client"
import { Button } from "@workspace/ui/components/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@workspace/ui/components/dialog"
import Link from "next/link"
import { Loader2, Lock, Save } from "lucide-react"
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
import { Input, Switch } from "@/components/ui/primitives"
import {
  isPlanUpgradeError,
  toastUpgradeRequired,
  useEntitlements,
} from "@/hooks/use-entitlements"

function toLocalDatetimeInput(iso: string | null): string {
  if (!iso) return ""
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return ""
  const offsetMs = d.getTimezoneOffset() * 60_000
  return new Date(d.getTime() - offsetMs).toISOString().slice(0, 16)
}

export function EditShortLinkModal({
  link,
  onClose,
  onSave,
}: {
  link: ShortLink | null
  onClose: () => void
  onSave: (
    id: string,
    input: UpdateShortLinkInput,
  ) => Promise<ShortLink | undefined>
}) {
  const { has, loaded: entitlementsLoaded } = useEntitlements()
  const canExpireLinks = !entitlementsLoaded || has("link_expiration")

  const form = useForm<UpdateShortLinkFormValues>({
    resolver: zodResolver(updateShortLinkSchema),
    defaultValues: {
      target_url: "",
      is_active: true,
      expires_at: "",
    },
  })

  React.useEffect(() => {
    if (!link) return
    form.reset({
      target_url: link.target_url,
      is_active: link.is_active,
      expires_at: toLocalDatetimeInput(link.expires_at),
    })
  }, [link, form])

  async function onSubmit(values: UpdateShortLinkFormValues) {
    if (!link) return
    try {
      const expiresAt = values.expires_at
        ? new Date(values.expires_at).toISOString()
        : null
      await onSave(link.id, {
        target_url: values.target_url,
        is_active: values.is_active,
        expires_at: expiresAt,
      })
      onClose()
    } catch (err) {
      if (isPlanUpgradeError(err)) {
        toastUpgradeRequired(err.message)
      } else {
        toast.error(
          err instanceof ApiError ? err.message : "Could not update short link",
        )
      }
    }
  }

  return (
    <Dialog
      open={Boolean(link)}
      onOpenChange={(open) => {
        if (!open) onClose()
      }}
    >
      <DialogContent className="sm:max-w-lg">
        <DialogHeader className="pr-8">
          <DialogTitle>Edit short link</DialogTitle>
          <DialogDescription>
            {link ? (
              <>
                Updating{" "}
                <span className="font-mono font-medium text-foreground">
                  /s/{link.code}
                </span>
                . Changes take effect immediately.
              </>
            ) : null}
          </DialogDescription>
        </DialogHeader>

        <Form {...form}>
          <form
            onSubmit={form.handleSubmit(onSubmit)}
            className="mt-3 space-y-5"
          >
            <FormField
              control={form.control}
              name="target_url"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Destination URL</FormLabel>
                  <FormControl>
                    <Input
                      type="url"
                      placeholder="https://example.com"
                      {...field}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="expires_at"
              render={({ field }) => (
                <FormItem>
                  <div className="flex items-center justify-between gap-2">
                    <FormLabel>Expiration (optional)</FormLabel>
                    {!canExpireLinks ? (
                      <Link
                        href="/pricing"
                        className="inline-flex items-center gap-0.5 rounded-full bg-amber-500/15 px-1.5 py-0.5 text-[9px] font-semibold uppercase tracking-wide text-amber-700 hover:bg-amber-500/20 dark:text-amber-300"
                      >
                        <Lock className="h-2.5 w-2.5" />
                        Upgrade
                      </Link>
                    ) : null}
                  </div>
                  <FormControl>
                    <Input
                      type="datetime-local"
                      disabled={!canExpireLinks}
                      {...field}
                    />
                  </FormControl>
                  <FormDescription>
                    {canExpireLinks
                      ? "Leave empty so this short link never expires."
                      : "Upgrade your plan to set expiration dates on short links."}
                  </FormDescription>
                  <FormMessage />
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="is_active"
              render={({ field }) => (
                <div className="flex items-center justify-between gap-4 rounded-xl border border-border/70 bg-background/60 px-4 py-3">
                  <div>
                    <p className="text-xs font-medium">Active</p>
                    <p className="text-[11px] text-muted-foreground">
                      Paused links stop redirecting visitors
                    </p>
                  </div>
                  <Switch
                    checked={field.value}
                    onCheckedChange={field.onChange}
                    label="Short link active"
                  />
                </div>
              )}
            />

            <div className="flex items-center justify-end gap-2 pt-2">
              <Button
                type="button"
                variant="outline"
                onClick={onClose}
                className="h-10 rounded-xl px-4 text-xs"
              >
                Cancel
              </Button>
              <Button
                type="submit"
                disabled={form.formState.isSubmitting}
                className="h-10 rounded-xl px-5 text-xs font-semibold"
              >
                {form.formState.isSubmitting ? (
                  <Loader2 className="h-3.5 w-3.5 animate-spin" />
                ) : (
                  <Save className="h-3.5 w-3.5" />
                )}
                <span>Save changes</span>
              </Button>
            </div>
          </form>
        </Form>
      </DialogContent>
    </Dialog>
  )
}
