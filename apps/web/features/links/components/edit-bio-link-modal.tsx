"use client"

import * as React from "react"
import { zodResolver } from "@hookform/resolvers/zod"
import {
  ApiError,
  updateBioLinkSchema,
  type BioLink,
  type UpdateBioLinkFormValues,
  type UpdateBioLinkInput,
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
import { Loader2, Lock, Pin, Save, Scissors } from "lucide-react"
import { useForm, useWatch } from "react-hook-form"
import { toast } from "sonner"

import { AvailabilityStatus } from "@/components/shared/availability-status"
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from "@/components/ui/form"
import { Badge, Input, Switch } from "@/components/ui/primitives"
import { ThumbnailUploader } from "@/features/links/components/thumbnail-uploader"
import { useAliasAvailability } from "@/hooks/use-availability"
import {
  isPlanUpgradeError,
  toastUpgradeRequired,
  useEntitlements,
} from "@/hooks/use-entitlements"

export function EditBioLinkModal({
  link,
  onClose,
  onSave,
}: {
  link: BioLink | null
  onClose: () => void
  onSave: (id: string, input: UpdateBioLinkInput) => Promise<BioLink | undefined>
}) {
  const form = useForm<UpdateBioLinkFormValues>({
    resolver: zodResolver(updateBioLinkSchema),
    defaultValues: {
      title: "",
      url: "",
      thumbnail_url: "",
      shorten: false,
      alias: "",
      is_pinned: false,
    },
  })

  const shorten = useWatch({ control: form.control, name: "shorten" })
  const alias = useWatch({ control: form.control, name: "alias" })
  const hasShortLink = Boolean(link?.short_link_id || link?.short_link)
  const { has, loaded: entitlementsLoaded } = useEntitlements()
  const canCustomAlias = !entitlementsLoaded || has("custom_aliases")
  const aliasCheck = useAliasAvailability(
    alias,
    !hasShortLink && canCustomAlias && shorten && alias.trim().length > 0,
  )

  React.useEffect(() => {
    if (!link) return
    form.reset({
      title: link.title,
      url: link.url,
      thumbnail_url: link.thumbnail_url ?? "",
      shorten: false,
      alias: "",
      is_pinned: link.is_pinned,
    })
  }, [link, form])

  async function onSubmit(values: UpdateBioLinkFormValues) {
    if (!link) return
    if (!hasShortLink && values.shorten && values.alias && aliasCheck.available === false) {
      form.setError("alias", {
        message: aliasCheck.reason ?? "Alias is already taken",
      })
      return
    }
    try {
      await onSave(link.id, {
        title: values.title,
        url: values.url,
        thumbnail_url: values.thumbnail_url,
        is_pinned: values.is_pinned,
        ...(!hasShortLink && values.shorten
          ? {
              shorten: true,
              alias: values.alias || undefined,
            }
          : {}),
      })
      onClose()
    } catch (err) {
      if (isPlanUpgradeError(err)) {
        toastUpgradeRequired(err.message)
      } else {
        toast.error(
          err instanceof ApiError ? err.message : "Could not update link",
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
          <DialogTitle>Edit bio link</DialogTitle>
          <DialogDescription>
            Changes appear on your public page immediately.
          </DialogDescription>
        </DialogHeader>

        <Form {...form}>
          <form
            onSubmit={form.handleSubmit(onSubmit)}
            className="mt-3 space-y-5"
          >
            <FormField
              control={form.control}
              name="title"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Title</FormLabel>
                  <FormControl>
                    <Input placeholder="My Portfolio" {...field} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="url"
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
              name="thumbnail_url"
              render={({ field }) => (
                <FormItem>
                  <FormControl>
                    <ThumbnailUploader
                      value={field.value}
                      onChange={field.onChange}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="is_pinned"
              render={({ field }) => (
                <div className="flex items-center justify-between gap-4 rounded-xl border border-border/70 bg-background/60 px-4 py-3">
                  <div className="flex items-center gap-2.5">
                    <Pin className="h-4 w-4 text-violet-500" />
                    <div>
                      <p className="text-xs font-medium">Pin as badge</p>
                      <p className="text-[11px] text-muted-foreground">
                        Shows right below your @username
                      </p>
                    </div>
                  </div>
                  <Switch
                    checked={field.value}
                    onCheckedChange={field.onChange}
                    label="Pin link"
                  />
                </div>
              )}
            />

            {hasShortLink ? (
              <div className="flex items-center justify-between gap-3 rounded-xl border border-border/70 bg-muted/30 px-4 py-3">
                <div className="flex items-center gap-2.5">
                  <Scissors className="h-4 w-4 text-indigo-500" />
                  <div>
                    <p className="text-xs font-medium">Short link attached</p>
                    <p className="text-[11px] text-muted-foreground">
                      Manage destination or status in Short Links
                    </p>
                  </div>
                </div>
                {link?.short_link?.code ? (
                  <Badge variant="default" className="font-mono">
                    /s/{link.short_link.code}
                  </Badge>
                ) : null}
              </div>
            ) : (
              <div className="space-y-3">
                <FormField
                  control={form.control}
                  name="shorten"
                  render={({ field }) => (
                    <div className="flex items-center justify-between gap-4 rounded-xl border border-border/70 bg-background/60 px-4 py-3">
                      <div className="flex items-center gap-2.5">
                        <Scissors className="h-4 w-4 text-indigo-500" />
                        <div>
                          <p className="text-xs font-medium">
                            Create short link
                          </p>
                          <p className="text-[11px] text-muted-foreground">
                            Generate a tracked /s/code for this link
                          </p>
                        </div>
                      </div>
                      <Switch
                        checked={field.value}
                        onCheckedChange={field.onChange}
                        label="Create short link"
                      />
                    </div>
                  )}
                />

                {shorten ? (
                  <FormField
                    control={form.control}
                    name="alias"
                    render={({ field }) => (
                      <FormItem>
                        <div className="flex items-center justify-between gap-2">
                          <div className="flex items-center gap-2">
                            <FormLabel>Custom alias</FormLabel>
                            {!canCustomAlias ? (
                              <Link
                                href="/pricing"
                                className="inline-flex items-center gap-0.5 rounded-full bg-amber-500/15 px-1.5 py-0.5 text-[9px] font-semibold uppercase tracking-wide text-amber-700 hover:bg-amber-500/20 dark:text-amber-300"
                              >
                                <Lock className="h-2.5 w-2.5" />
                                Upgrade
                              </Link>
                            ) : null}
                          </div>
                          <span className="text-[11px] text-muted-foreground">
                            {canCustomAlias
                              ? "Optional — auto-generated if empty"
                              : "Auto Base62 code on current plan"}
                          </span>
                        </div>
                        <FormControl>
                          <Input
                            placeholder={canCustomAlias ? "my-portfolio" : "Upgrade to unlock"}
                            disabled={!canCustomAlias}
                            {...field}
                          />
                        </FormControl>
                        {canCustomAlias && alias.trim().length >= 3 ? (
                          <AvailabilityStatus
                            checking={aliasCheck.checking}
                            available={aliasCheck.available}
                            reason={aliasCheck.reason}
                          />
                        ) : null}
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                ) : null}
              </div>
            )}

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
