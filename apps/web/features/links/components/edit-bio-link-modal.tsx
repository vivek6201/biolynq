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
import { Loader2, Pin, Save } from "lucide-react"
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
import { Input, Switch } from "@/components/ui/primitives"
import { ThumbnailUploader } from "@/features/links/components/thumbnail-uploader"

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
      is_pinned: false,
    },
  })

  React.useEffect(() => {
    if (!link) return
    form.reset({
      title: link.title,
      url: link.url,
      thumbnail_url: link.thumbnail_url ?? "",
      is_pinned: link.is_pinned,
    })
  }, [link, form])

  async function onSubmit(values: UpdateBioLinkFormValues) {
    if (!link) return
    try {
      await onSave(link.id, {
        title: values.title,
        url: values.url,
        thumbnail_url: values.thumbnail_url,
        is_pinned: values.is_pinned,
      })
      onClose()
    } catch (err) {
      toast.error(
        err instanceof ApiError ? err.message : "Could not update link",
      )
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
            className="mt-2 space-y-4"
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
