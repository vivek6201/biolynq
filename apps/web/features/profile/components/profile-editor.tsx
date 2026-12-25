"use client"

import * as React from "react"
import { zodResolver } from "@hookform/resolvers/zod"
import {
  ApiError,
  profileSchema,
  type ProfileFormValues,
} from "@workspace/api-client"
import { Loader2, Save } from "lucide-react"
import { useForm, useWatch } from "react-hook-form"
import { toast } from "sonner"

import { BioPageView } from "@/features/bio/components/bio-page-view"
import { ThemePicker } from "@/features/profile/components/theme-picker"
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
import { Input, Skeleton, Switch, Textarea } from "@/components/ui/primitives"
import { useUsernameAvailability } from "@/hooks/use-availability"
import { useBioLinks, useMyProfile } from "@/hooks/use-biolynq-data"
import { api } from "@/lib/api"
import { resolveBioTheme } from "@/features/bio/themes"
import { useAuthStore } from "@/features/auth/store/auth-store"

export function ProfileEditor() {
  const { data: profile, isLoading, mutate } = useMyProfile()
  const { data: links = [] } = useBioLinks()
  const hydrateAuth = useAuthStore((s) => s.hydrate)

  const form = useForm<ProfileFormValues>({
    resolver: zodResolver(profileSchema),
    defaultValues: {
      display_name: "",
      username: "",
      bio: "",
      avatar_url: "",
      is_published: true,
      preset: "midnight",
    },
  })

  React.useEffect(() => {
    if (!profile) return
    form.reset({
      display_name: profile.display_name,
      username: profile.username,
      bio: profile.bio,
      avatar_url: profile.avatar_url,
      is_published: profile.is_published,
      preset: resolveBioTheme(profile.theme_config).id,
    })
  }, [profile, form])

  const values = useWatch({ control: form.control })
  const usernameCheck = useUsernameAvailability(
    values.username ?? "",
    profile?.username,
  )

  async function onSubmit(data: ProfileFormValues) {
    if (usernameCheck.available === false) {
      form.setError("username", {
        message: usernameCheck.reason ?? "Username is already taken",
      })
      return
    }
    try {
      const updated = await api.profile.updateMe({
        username: data.username,
        display_name: data.display_name,
        bio: data.bio,
        avatar_url: data.avatar_url,
        is_published: data.is_published,
        theme_config: { ...(profile?.theme_config ?? {}), preset: data.preset },
      })
      await mutate(updated, { revalidate: false })
      await hydrateAuth()
      toast.success("Profile & theme saved!")
    } catch (err) {
      toast.error(
        err instanceof ApiError ? err.message : "Failed to save profile",
      )
    }
  }

  if (isLoading) {
    return (
      <div className="grid gap-6 lg:grid-cols-12">
        <Skeleton className="h-130 lg:col-span-7" />
        <Skeleton className="h-140 lg:col-span-5" />
      </div>
    )
  }

  return (
    <div className="grid items-start gap-8 lg:grid-cols-12">
      <BlurFade delay={0.04} className="lg:col-span-7">
        <Form {...form}>
          <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-6">
            <SpotlightCard className="space-y-4 p-6">
              <div className="flex items-center justify-between">
                <h2 className="text-sm font-semibold">Profile Details</h2>
                <FormField
                  control={form.control}
                  name="is_published"
                  render={({ field }) => (
                    <div className="flex items-center gap-2.5 text-xs text-muted-foreground">
                      <span>{field.value ? "Published" : "Hidden"}</span>
                      <Switch
                        checked={field.value}
                        onCheckedChange={field.onChange}
                        label="Publish profile"
                      />
                    </div>
                  )}
                />
              </div>

              <div className="grid gap-4 sm:grid-cols-2">
                <FormField
                  control={form.control}
                  name="display_name"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>Display name</FormLabel>
                      <FormControl>
                        <Input {...field} />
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
                        <span className="text-[11px] text-muted-foreground">
                          /{values.username}
                        </span>
                      </div>
                      <FormControl>
                        <Input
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
                      {!usernameCheck.isUnchanged &&
                      (values.username ?? "").length >= 3 ? (
                        <AvailabilityStatus
                          checking={usernameCheck.checking}
                          available={usernameCheck.available}
                          reason={usernameCheck.reason}
                        />
                      ) : null}
                      <FormMessage />
                    </FormItem>
                  )}
                />
              </div>

              <FormField
                control={form.control}
                name="bio"
                render={({ field }) => (
                  <FormItem>
                    <div className="flex items-center justify-between">
                      <FormLabel>Bio</FormLabel>
                      <span className="text-[11px] text-muted-foreground">
                        {(values.bio ?? "").length}/500
                      </span>
                    </div>
                    <FormControl>
                      <Textarea
                        maxLength={500}
                        placeholder="Tell visitors what you create..."
                        {...field}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="avatar_url"
                render={({ field }) => (
                  <FormItem>
                    <div className="flex items-center justify-between">
                      <FormLabel>Avatar URL</FormLabel>
                      <span className="text-[11px] text-muted-foreground">
                        Optional
                      </span>
                    </div>
                    <FormControl>
                      <Input
                        type="url"
                        placeholder="https://..."
                        {...field}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </SpotlightCard>

            <SpotlightCard className="p-6">
              <h2 className="text-sm font-semibold">Choose a Theme</h2>
              <p className="mt-0.5 text-xs text-muted-foreground">
                Applied instantly to your live preview on the right.
              </p>

              <FormField
                control={form.control}
                name="preset"
                render={({ field }) => (
                  <div className="mt-4">
                    <ThemePicker
                      value={field.value}
                      onChange={field.onChange}
                    />
                  </div>
                )}
              />
            </SpotlightCard>

            <button
              type="submit"
              disabled={form.formState.isSubmitting}
              className="inline-flex h-10 items-center gap-2 rounded-xl bg-linear-to-r from-indigo-600 to-violet-600 px-6 text-sm font-medium text-white shadow-md shadow-indigo-500/20 transition hover:opacity-95 disabled:opacity-60"
            >
              {form.formState.isSubmitting ? (
                <Loader2 className="h-4 w-4 animate-spin" />
              ) : (
                <Save className="h-4 w-4" />
              )}
              Save changes
            </button>
          </form>
        </Form>
      </BlurFade>

      <BlurFade delay={0.1} className="lg:sticky lg:top-24 lg:col-span-5">
        <p className="mb-2 text-center text-xs font-medium text-muted-foreground">
          Live Preview
        </p>
        <BioPageView
          username={values.username || "username"}
          displayName={values.display_name ?? ""}
          bio={values.bio ?? ""}
          avatarUrl={values.avatar_url || undefined}
          themePreset={values.preset ?? "midnight"}
          compact
          interactive={false}
          links={links
            .filter((l) => l.is_active)
            .map((l) => ({
              id: l.id,
              title: l.title,
              url: l.url,
              is_pinned: l.is_pinned,
              short_code: l.short_link?.is_active ? l.short_link.code : undefined,
            }))}
        />
      </BlurFade>
    </div>
  )
}
