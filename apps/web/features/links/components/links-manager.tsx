"use client"

import * as React from "react"
import dynamic from "next/dynamic"
import { zodResolver } from "@hookform/resolvers/zod"
import {
  ApiError,
  createBioLinkSchema,
  type BioLink,
  type CreateBioLinkFormValues,
} from "@workspace/api-client"
import Link from "next/link"
import { Link2, Loader2, Lock, Pin, Plus, Scissors } from "lucide-react"
import { AnimatePresence, motion } from "motion/react"
import { ConfirmDialog } from "@workspace/ui/components/confirm-dialog"
import { useForm, useWatch } from "react-hook-form"
import { toast } from "sonner"

import { BioLinkRow } from "@/features/links/components/bio-link-row"
import { ThumbnailUploader } from "@/features/links/components/thumbnail-uploader"

const EditBioLinkModal = dynamic(
  () =>
    import("@/features/links/components/edit-bio-link-modal").then(
      (m) => m.EditBioLinkModal,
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
import {
  EmptyState,
  Input,
  Skeleton,
  Switch,
} from "@/components/ui/primitives"
import { useAliasAvailability } from "@/hooks/use-availability"
import {
  isPlanUpgradeError,
  toastUpgradeRequired,
  useEntitlements,
} from "@/hooks/use-entitlements"
import { useBioLinkActions } from "@/features/links/hooks/use-link-actions"

export function LinksManager() {
  const {
    links,
    isLoading,
    createLink,
    updateLink,
    toggleActive,
    togglePinned,
    removeLink,
    moveLink,
  } = useBioLinkActions()
  const { has, loaded: entitlementsLoaded } = useEntitlements()
  const canCustomAlias = !entitlementsLoaded || has("custom_aliases")
  const [editingLink, setEditingLink] = React.useState<BioLink | null>(null)
  const [pendingDeleteId, setPendingDeleteId] = React.useState<string | null>(
    null,
  )
  const [deleting, setDeleting] = React.useState(false)

  const form = useForm<CreateBioLinkFormValues>({
    resolver: zodResolver(createBioLinkSchema),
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
  const aliasCheck = useAliasAvailability(alias, shorten)

  async function onSubmit(values: CreateBioLinkFormValues) {
    if (values.shorten && values.alias && aliasCheck.available === false) {
      form.setError("alias", {
        message: aliasCheck.reason ?? "Alias is already taken",
      })
      return
    }
    try {
      await createLink({
        title: values.title,
        url: values.url,
        thumbnail_url: values.thumbnail_url || undefined,
        shorten: values.shorten,
        alias: values.shorten && values.alias ? values.alias : undefined,
        is_pinned: values.is_pinned,
      })
      form.reset()
    } catch (err) {
      if (isPlanUpgradeError(err)) {
        toastUpgradeRequired(err.message)
      } else {
        toast.error(err instanceof ApiError ? err.message : "Could not add link")
      }
    }
  }

  return (
    <div className="space-y-8">
      <BlurFade delay={0.04}>
        <SpotlightCard className="p-6">
          <Form {...form}>
            <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-5">
              <div className="grid gap-5 sm:grid-cols-2">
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
              </div>

              <div className="grid gap-3 sm:grid-cols-2">
                <FormField
                  control={form.control}
                  name="shorten"
                  render={({ field }) => (
                    <div className="flex items-center justify-between gap-4 rounded-xl border border-border/70 bg-background/60 px-4 py-3">
                      <div className="flex items-center gap-2.5">
                        <Scissors className="h-4 w-4 text-indigo-500" />
                        <div>
                          <p className="text-xs font-medium">
                            Convert to Short Link
                          </p>
                          <p className="text-[11px] text-muted-foreground">
                            Clean /s/ alias attached automatically
                          </p>
                        </div>
                      </div>
                      <Switch
                        checked={field.value}
                        onCheckedChange={field.onChange}
                        label="Convert to short link"
                      />
                    </div>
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
              </div>

              <AnimatePresence>
                {shorten ? (
                  <motion.div
                    initial={{ opacity: 0, height: 0 }}
                    animate={{ opacity: 1, height: "auto" }}
                    exit={{ opacity: 0, height: 0 }}
                    className="overflow-hidden"
                  >
                    <FormField
                      control={form.control}
                      name="alias"
                      render={({ field }) => (
                        <FormItem>
                          <div className="flex items-center justify-between gap-2">
                            <div className="flex items-center gap-2">
                              <FormLabel>Custom alias (optional)</FormLabel>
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
                                ? "Leave blank for auto Base62 code"
                                : "Auto Base62 code on current plan"}
                            </span>
                          </div>
                          <FormControl>
                            <Input
                              placeholder={canCustomAlias ? "launch26" : "Upgrade to unlock"}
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
                  </motion.div>
                ) : null}
              </AnimatePresence>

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

              <button
                type="submit"
                disabled={form.formState.isSubmitting}
                className="inline-flex h-10 items-center gap-2 rounded-xl bg-linear-to-r from-indigo-600 to-violet-600 px-5 text-sm font-medium text-white shadow-sm transition hover:opacity-95 disabled:opacity-60"
              >
                {form.formState.isSubmitting ? (
                  <Loader2 className="h-4 w-4 animate-spin" />
                ) : (
                  <Plus className="h-4 w-4" />
                )}
                Add bio link
              </button>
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
            icon={<Link2 className="h-5 w-5" />}
            title="No bio links yet"
            description="Create your first link above and it will appear on your public page immediately."
          />
        ) : (
          <AnimatePresence>
            {links.map((link, idx) => (
              <BioLinkRow
                key={link.id}
                link={link}
                index={idx}
                total={links.length}
                onMove={moveLink}
                onEdit={setEditingLink}
                onTogglePin={togglePinned}
                onToggleActive={toggleActive}
                onDelete={setPendingDeleteId}
              />
            ))}
          </AnimatePresence>
        )}
      </div>

      {editingLink ? (
        <EditBioLinkModal
          link={editingLink}
          onClose={() => setEditingLink(null)}
          onSave={updateLink}
        />
      ) : null}

      <ConfirmDialog
        open={Boolean(pendingDeleteId)}
        onOpenChange={(open) => {
          if (!open) setPendingDeleteId(null)
        }}
        title="Delete bio link?"
        description="This link will be removed from your public BioLynq page."
        confirmLabel="Delete link"
        variant="destructive"
        loading={deleting}
        onConfirm={async () => {
          if (!pendingDeleteId) return
          setDeleting(true)
          try {
            await removeLink(pendingDeleteId)
          } finally {
            setDeleting(false)
            setPendingDeleteId(null)
          }
        }}
      />
    </div>
  )
}
