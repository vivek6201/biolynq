"use client"

import * as React from "react"
import dynamic from "next/dynamic"
import { zodResolver } from "@hookform/resolvers/zod"
import {
  ApiError,
  profileSchema,
  type ProfileFormValues,
} from "@workspace/api-client"
import { Button } from "@workspace/ui/components/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@workspace/ui/components/card"
import {
  Tabs,
  TabsContent,
  TabsList,
  TabsTrigger,
} from "@workspace/ui/components/tabs"
import Link from "next/link"
import { EyeOff, Globe, Loader2, Lock, Palette, Save, User } from "lucide-react"
import { useForm, useWatch } from "react-hook-form"
import { toast } from "sonner"

import { BioPageView } from "@/features/bio/components/bio-page-view"
import { AvatarUploader } from "@/features/profile/components/avatar-uploader"
import { BlurFade } from "@/components/motion/primitives"

const ThemePicker = dynamic(
  () =>
    import("@/features/profile/components/theme-picker").then(
      (m) => m.ThemePicker,
    ),
  {
    loading: () => <Skeleton className="h-64 w-full rounded-2xl" />,
  },
)

const BackgroundUploader = dynamic(
  () =>
    import("@/features/profile/components/background-uploader").then(
      (m) => m.BackgroundUploader,
    ),
  {
    loading: () => <Skeleton className="h-22 w-full rounded-2xl" />,
  },
)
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
import {
  isPlanUpgradeError,
  toastUpgradeRequired,
  useEntitlements,
} from "@/hooks/use-entitlements"
import { api } from "@/lib/api"
import { resolveBioTheme } from "@/features/bio/themes"
import { useAuthStore } from "@/features/auth/store/auth-store"

export function ProfileEditor() {
  const { data: profile, isLoading, mutate } = useMyProfile()
  const { data: links = [] } = useBioLinks()
  const hydrateAuth = useAuthStore((s) => s.hydrate)
  const { has, loaded: entitlementsLoaded } = useEntitlements()
  const canUseAllThemes = !entitlementsLoaded || has("all_themes")
  const canUseCustomBG = !entitlementsLoaded || has("custom_bg")
  const canHideBranding = !entitlementsLoaded || has("hide_branding")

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
      hide_branding: false,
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
      hide_branding: Boolean(profile.theme_config?.hide_branding),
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
          hide_branding: Boolean(data.hide_branding),
        },
      })
      await mutate(updated, { revalidate: false })
      await hydrateAuth()
      toast.success("Profile & theme saved!")
    } catch (err) {
      if (isPlanUpgradeError(err)) {
        toastUpgradeRequired(err.message)
      } else {
        toast.error(
          err instanceof ApiError ? err.message : "Failed to save profile",
        )
      }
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
            <Tabs defaultValue="profile" className="space-y-5">
              <TabsList className="w-full sm:w-fit">
                <TabsTrigger value="profile" className="sm:flex-initial sm:px-4">
                  <User />
                  <span>Profile</span>
                </TabsTrigger>
                <TabsTrigger
                  value="appearance"
                  className="sm:flex-initial sm:px-4"
                >
                  <Palette />
                  <span>Appearance</span>
                </TabsTrigger>
              </TabsList>

              <TabsContent value="profile" className="space-y-5">
                <Card>
                  <CardHeader>
                    <CardTitle className="text-sm font-semibold">
                      Identity
                    </CardTitle>
                    <CardDescription className="text-xs">
                      How visitors see you at the top of your BioLynq page.
                    </CardDescription>
                  </CardHeader>

                  <CardContent className="space-y-6">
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

                    <div className="border-t border-border/60 pt-6">
                      <div className="grid gap-5 sm:grid-cols-2">
                        <FormField
                          control={form.control}
                          name="display_name"
                          render={({ field }) => (
                            <FormItem>
                              <FormLabel>Display name</FormLabel>
                              <FormControl>
                                <Input
                                  placeholder="Your name"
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
                              <div className="flex items-center justify-between">
                                <FormLabel>Username</FormLabel>
                                <span className="font-mono text-[11px] text-muted-foreground">
                                  /{values.username}
                                </span>
                              </div>
                              <FormControl>
                                <Input
                                  placeholder="yourhandle"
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
                              rows={3}
                              maxLength={500}
                              placeholder="Tell visitors what you create..."
                              {...field}
                            />
                          </FormControl>
                          <FormMessage />
                        </FormItem>
                      )}
                    />
                  </CardContent>
                </Card>

                <Card>
                  <CardContent className="flex items-center justify-between gap-4">
                    <div className="flex items-start gap-3">
                      <span className="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl border border-border/70 bg-muted/40 text-foreground">
                        <Globe className="h-4 w-4" />
                      </span>
                      <div className="space-y-0.5">
                        <p className="text-sm font-semibold leading-none">
                          Public Page Visibility
                        </p>
                        <p className="text-xs text-muted-foreground">
                          {values.is_published
                            ? "Your bio page is live and visible to everyone."
                            : "Hidden from visitors while you edit."}
                        </p>
                      </div>
                    </div>
                    <FormField
                      control={form.control}
                      name="is_published"
                      render={({ field }) => (
                        <Switch
                          checked={field.value}
                          onCheckedChange={field.onChange}
                          label="Publish profile"
                        />
                      )}
                    />
                  </CardContent>
                </Card>
              </TabsContent>

              <TabsContent value="appearance" className="space-y-5">
                <Card>
                  <CardHeader>
                    <CardTitle className="text-sm font-semibold">
                      Theme
                    </CardTitle>
                    <CardDescription className="text-xs">
                      Applied instantly to your live preview on the right.
                    </CardDescription>
                  </CardHeader>
                  <CardContent>
                    <FormField
                      control={form.control}
                      name="preset"
                      render={({ field }) => (
                        <ThemePicker
                          value={field.value}
                          onChange={field.onChange}
                          canUseAllThemes={canUseAllThemes}
                        />
                      )}
                    />
                  </CardContent>
                </Card>

                <Card>
                  <CardHeader>
                    <CardTitle className="text-sm font-semibold">
                      Custom Background
                    </CardTitle>
                    <CardDescription className="text-xs">
                      Optional image that overrides the selected theme backdrop.
                    </CardDescription>
                  </CardHeader>
                  <CardContent>
                    <FormField
                      control={form.control}
                      name="background_image"
                      render={({ field }) => (
                        <FormItem>
                          <FormControl>
                            <BackgroundUploader
                              value={field.value ?? ""}
                              onChange={field.onChange}
                              locked={!canUseCustomBG}
                            />
                          </FormControl>
                          <FormMessage />
                        </FormItem>
                      )}
                    />
                  </CardContent>
                </Card>

                <Card>
                  <CardContent className="flex items-center justify-between gap-4">
                    <div className="flex items-start gap-3">
                      <span className="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl border border-border/70 bg-muted/40 text-foreground">
                        <EyeOff className="h-4 w-4" />
                      </span>
                      <div className="space-y-0.5">
                        <div className="flex items-center gap-2">
                          <p className="text-sm font-semibold leading-none">
                            Hide BioLynq branding
                          </p>
                          {!canHideBranding ? (
                            <span className="inline-flex items-center gap-0.5 rounded-full bg-amber-500/15 px-1.5 py-0.5 text-[9px] font-semibold uppercase tracking-wide text-amber-700 dark:text-amber-300">
                              <Lock className="h-2.5 w-2.5" />
                              Upgrade
                            </span>
                          ) : null}
                        </div>
                        <p className="text-xs text-muted-foreground">
                          {canHideBranding
                            ? "Remove the Join BioLynq footer badge from your public page."
                            : (
                              <>
                                Requires an upgraded plan.{" "}
                                <Link
                                  href="/pricing"
                                  className="underline underline-offset-2 hover:text-foreground"
                                >
                                  View plans
                                </Link>
                              </>
                            )}
                        </p>
                      </div>
                    </div>
                    <FormField
                      control={form.control}
                      name="hide_branding"
                      render={({ field }) => (
                        <Switch
                          checked={Boolean(field.value)}
                          disabled={!canHideBranding && !field.value}
                          onCheckedChange={field.onChange}
                          label="Hide BioLynq branding"
                        />
                      )}
                    />
                  </CardContent>
                </Card>
              </TabsContent>
            </Tabs>

            <div className="flex flex-wrap items-center justify-between gap-3 border-t border-border/60 pt-5">
              <p className="text-xs text-muted-foreground">
                Changes preview live on the right before you save.
              </p>
              <Button
                type="submit"
                disabled={form.formState.isSubmitting}
                className="h-10 w-full rounded-xl bg-linear-to-r from-indigo-600 to-violet-600 px-6 text-sm font-medium text-white shadow-md shadow-indigo-500/20 hover:opacity-95 sm:w-auto"
              >
                {form.formState.isSubmitting ? (
                  <Loader2 className="h-4 w-4 animate-spin" />
                ) : (
                  <Save className="h-4 w-4" />
                )}
                Save changes
              </Button>
            </div>
          </form>
        </Form>
      </BlurFade>

      <BlurFade delay={0.1} className="mx-auto w-full max-w-sm lg:sticky lg:top-24 lg:col-span-5 lg:max-w-none">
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
          hideBranding={Boolean(values.hide_branding)}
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
