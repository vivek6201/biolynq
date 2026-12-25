"use client"

import * as React from "react"
import { zodResolver } from "@hookform/resolvers/zod"
import {
  ApiError,
  profileSchema,
  type ProfileFormValues,
} from "@workspace/api-client"
import { Loader2, Palette, Save, User } from "lucide-react"
import { AnimatePresence, motion } from "motion/react"
import { useForm, useWatch } from "react-hook-form"
import { toast } from "sonner"

import { cn } from "@workspace/ui/lib/utils"

import { BioPageView } from "@/features/bio/components/bio-page-view"
import { AvatarUploader } from "@/features/profile/components/avatar-uploader"
import { BackgroundUploader } from "@/features/profile/components/background-uploader"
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

type EditorTab = "profile" | "appearance"

export function ProfileEditor() {
  const { data: profile, isLoading, mutate } = useMyProfile()
  const { data: links = [] } = useBioLinks()
  const hydrateAuth = useAuthStore((s) => s.hydrate)
  const [activeTab, setActiveTab] = React.useState<EditorTab>("profile")

  const form = useForm<ProfileFormValues>({
    resolver: zodResolver(profileSchema),
    defaultValues: {
      display_name: "",
      username: "",
      bio: "",
      avatar_url: "",
      is_published: true,
      preset: "midnight",
      background_image: "",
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
      background_image:
        typeof profile.theme_config?.background_image === "string"
          ? profile.theme_config.background_image
          : "",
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
        theme_config: {
          ...(profile?.theme_config ?? {}),
          preset: data.preset,
          background_image: data.background_image || "",
        },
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
          <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-5">
            {/* Segmented Tab Switcher */}
            <div className="inline-flex rounded-2xl border border-border/70 bg-muted/40 p-1">
              {(
                [
                  { id: "profile", label: "Profile", icon: User },
                  { id: "appearance", label: "Appearance", icon: Palette },
                ] as const
              ).map(({ id, label, icon: Icon }) => {
                const isActive = activeTab === id
                return (
                  <button
                    key={id}
                    type="button"
                    onClick={() => setActiveTab(id)}
                    className={cn(
                      "relative inline-flex items-center gap-2 rounded-xl px-4 py-2 text-xs font-medium transition-colors",
                      isActive
                        ? "text-foreground"
                        : "text-muted-foreground hover:text-foreground",
                    )}
                  >
                    {isActive ? (
                      <motion.span
                        layoutId="profile-editor-tab"
                        className="absolute inset-0 rounded-xl border border-border/80 bg-background shadow-xs"
                        transition={{
                          type: "spring",
                          stiffness: 360,
                          damping: 30,
                        }}
                      />
                    ) : null}
                    <Icon className="relative z-10 h-3.5 w-3.5" />
                    <span className="relative z-10">{label}</span>
                  </button>
                )
              })}
            </div>

            <AnimatePresence mode="wait">
              {activeTab === "profile" ? (
                <motion.div
                  key="tab-profile"
                  initial={{ opacity: 0, y: 8 }}
                  animate={{ opacity: 1, y: 0 }}
                  exit={{ opacity: 0, y: -6 }}
                  transition={{ duration: 0.2 }}
                >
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
                          <FormLabel>Profile Photo</FormLabel>
                          <FormControl>
                            <AvatarUploader
                              value={field.value}
                              initials={(
                                values.display_name ||
                                values.username ||
                                "BL"
                              )
                                .split(" ")
                                .map((s) => s[0])
                                .join("")
                                .slice(0, 2)
                                .toUpperCase()}
                              onChange={field.onChange}
                            />
                          </FormControl>
                          <FormMessage />
                        </FormItem>
                      )}
                    />
                  </SpotlightCard>
                </motion.div>
              ) : (
                <motion.div
                  key="tab-appearance"
                  initial={{ opacity: 0, y: 8 }}
                  animate={{ opacity: 1, y: 0 }}
                  exit={{ opacity: 0, y: -6 }}
                  transition={{ duration: 0.2 }}
                >
                  <SpotlightCard className="space-y-5 p-6">
                    <div>
                      <h2 className="text-sm font-semibold">Choose a Theme</h2>
                      <p className="mt-0.5 text-xs text-muted-foreground">
                        Applied instantly to your live preview on the right.
                      </p>
                    </div>

                    <FormField
                      control={form.control}
                      name="preset"
                      render={({ field }) => (
                        <ThemePicker
                          value={field.value}
                          onChange={field.onChange}
                        />
                      )}
                    />

                    <FormField
                      control={form.control}
                      name="background_image"
                      render={({ field }) => (
                        <FormItem>
                          <FormControl>
                            <BackgroundUploader
                              value={field.value ?? ""}
                              onChange={field.onChange}
                            />
                          </FormControl>
                          <FormMessage />
                        </FormItem>
                      )}
                    />
                  </SpotlightCard>
                </motion.div>
              )}
            </AnimatePresence>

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
          backgroundImage={values.background_image || undefined}
          themePreset={values.preset ?? "midnight"}
          compact
          interactive={false}
          links={links
            .filter((l) => l.is_active)
            .map((l) => ({
              id: l.id,
              title: l.title,
              url: l.url,
              thumbnail_url: l.thumbnail_url || undefined,
              is_pinned: l.is_pinned,
              short_code: l.short_link?.is_active ? l.short_link.code : undefined,
            }))}
        />
      </BlurFade>
    </div>
  )
}
