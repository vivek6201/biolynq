"use client"

import * as React from "react"
import dynamic from "next/dynamic"
import { zodResolver } from "@hookform/resolvers/zod"
import { ConfirmDialog } from "@workspace/ui/components/confirm-dialog"
import {
  ApiError,
  createShortLinkSchema,
  type CreateShortLinkFormValues,
  type ShortLink,
} from "@workspace/api-client"
import { Loader2, Plus, Scissors } from "lucide-react"
import { useForm, useWatch } from "react-hook-form"
import { toast } from "sonner"

import { ShortLinkRow } from "@/features/links/components/short-link-row"

const EditShortLinkModal = dynamic(
  () =>
    import("@/features/links/components/edit-short-link-modal").then(
      (m) => m.EditShortLinkModal,
    ),
  { ssr: false },
)
import { BlurFade, SpotlightCard } from "@/components/motion/primitives"
import { AvailabilityStatus } from "@/components/shared/availability-status"
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from "@/components/ui/form"
import { EmptyState, Input, Skeleton } from "@/components/ui/primitives"
import { useAliasAvailability } from "@/hooks/use-availability"
import { useBioLinks } from "@/hooks/use-biolynq-data"
import { useShortLinkActions } from "@/features/links/hooks/use-link-actions"

export function ShortLinksManager() {
  const {
    links,
    isLoading,
    createShortLink,
    updateShortLink,
    toggleActive,
    removeShortLink,
  } = useShortLinkActions()
  const { data: bioLinks = [] } = useBioLinks()
  const [editingLink, setEditingLink] = React.useState<ShortLink | null>(null)
  const [pendingDeleteId, setPendingDeleteId] = React.useState<string | null>(
    null,
  )
  const [deleting, setDeleting] = React.useState(false)

  const form = useForm<CreateShortLinkFormValues>({
    resolver: zodResolver(createShortLinkSchema),
    defaultValues: { target_url: "", alias: "" },
  })

  const alias = useWatch({ control: form.control, name: "alias" })
  const aliasCheck = useAliasAvailability(alias, alias.trim().length > 0)

  async function onSubmit(values: CreateShortLinkFormValues) {
    if (values.alias && aliasCheck.available === false) {
      form.setError("alias", {
        message: aliasCheck.reason ?? "Alias is already taken",
      })
      return
    }
    try {
      await createShortLink({
        target_url: values.target_url,
        alias: values.alias || undefined,
      })
      form.reset()
    } catch (err) {
      toast.error(
        err instanceof ApiError ? err.message : "Could not create short link",
      )
    }
  }

  return (
    <div className="space-y-8">
      <BlurFade delay={0.04}>
        <SpotlightCard className="p-6">
          <Form {...form}>
            <form
              onSubmit={form.handleSubmit(onSubmit)}
              className="grid items-start gap-5 sm:grid-cols-12"
            >
              <FormField
                control={form.control}
                name="target_url"
                render={({ field }) => (
                  <FormItem className="sm:col-span-6">
                    <FormLabel>Target URL</FormLabel>
                    <FormControl>
                      <Input
                        type="url"
                        placeholder="https://example.com/very-long-url"
                        {...field}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="alias"
                render={({ field }) => (
                  <FormItem className="sm:col-span-3">
                    <FormLabel>Custom alias</FormLabel>
                    <FormControl>
                      <Input placeholder="promo26" {...field} />
                    </FormControl>
                    {alias.trim().length >= 3 ? (
                      <AvailabilityStatus
                        checking={aliasCheck.checking}
                        available={aliasCheck.available}
                        reason={aliasCheck.reason}
                        availableLabel="Free"
                        takenLabel="Taken"
                      />
                    ) : null}
                    <FormMessage />
                  </FormItem>
                )}
              />

              <div className="pt-5 sm:col-span-3">
                <button
                  type="submit"
                  disabled={form.formState.isSubmitting}
                  className="inline-flex h-10 w-full items-center justify-center gap-2 rounded-xl bg-linear-to-r from-indigo-600 to-violet-600 px-4 text-sm font-medium text-white shadow-sm transition hover:opacity-95 disabled:opacity-60"
                >
                  {form.formState.isSubmitting ? (
                    <Loader2 className="h-4 w-4 animate-spin" />
                  ) : (
                    <Plus className="h-4 w-4" />
                  )}
                  Shorten
                </button>
              </div>
            </form>
          </Form>
        </SpotlightCard>
      </BlurFade>

      <div className="space-y-3">
        {isLoading ? (
          <>
            <Skeleton className="h-20 w-full" />
            <Skeleton className="h-20 w-full" />
          </>
        ) : links.length === 0 ? (
          <EmptyState
            icon={<Scissors className="h-5 w-5" />}
            title="No short links yet"
            description="Paste any URL above to generate a fast tracked short link."
          />
        ) : (
          links.map((sl) => {
            const linkedBio = bioLinks.find((bl) => bl.short_link_id === sl.id)
            return (
              <ShortLinkRow
                key={sl.id}
                link={sl}
                linkedBioLink={linkedBio}
                onEdit={setEditingLink}
                onToggleActive={toggleActive}
                onDelete={setPendingDeleteId}
              />
            )
          })
        )}
      </div>

      {editingLink ? (
        <EditShortLinkModal
          link={editingLink}
          onClose={() => setEditingLink(null)}
          onSave={updateShortLink}
        />
      ) : null}

      <ConfirmDialog
        open={Boolean(pendingDeleteId)}
        onOpenChange={(open) => {
          if (!open) setPendingDeleteId(null)
        }}
        title="Delete short link?"
        description="This short link will stop redirecting immediately."
        confirmLabel="Delete short link"
        variant="destructive"
        loading={deleting}
        onConfirm={async () => {
          if (!pendingDeleteId) return
          setDeleting(true)
          try {
            await removeShortLink(pendingDeleteId)
          } finally {
            setDeleting(false)
            setPendingDeleteId(null)
          }
        }}
      />
    </div>
  )
}
