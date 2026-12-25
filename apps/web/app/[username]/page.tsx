import type { Metadata } from "next"
import { notFound } from "next/navigation"
import { ApiError } from "@workspace/api-client"

import { BioPageView } from "@/features/bio/components/bio-page-view"
import { createServerApi } from "@/lib/api"

export const dynamic = "force-dynamic"

const RESERVED = new Set([
  "login",
  "register",
  "dashboard",
  "api",
  "favicon.ico",
  "robots.txt",
  "sitemap.xml",
])

export async function generateMetadata({
  params,
}: {
  params: Promise<{ username: string }>
}): Promise<Metadata> {
  const { username } = await params
  if (RESERVED.has(username.toLowerCase())) return {}

  try {
    const profile = await createServerApi().profile.getPublic(username)
    return {
      title: `${profile.display_name || profile.username} (@${profile.username}) — BioLynq`,
      description: profile.bio || `Check out ${profile.display_name}'s links.`,
    }
  } catch {
    return { title: "Profile not found — BioLynq" }
  }
}

export default async function PublicBioPage({
  params,
}: {
  params: Promise<{ username: string }>
}) {
  const { username } = await params
  if (RESERVED.has(username.toLowerCase())) notFound()

  let profile
  try {
    profile = await createServerApi().profile.getPublic(username)
  } catch (err) {
    if (err instanceof ApiError && err.status === 404) notFound()
    throw err
  }

  const preset =
    typeof profile.theme_config?.preset === "string"
      ? profile.theme_config.preset
      : "midnight"

  return (
    <BioPageView
      username={profile.username}
      displayName={profile.display_name}
      bio={profile.bio}
      avatarUrl={profile.avatar_url || undefined}
      themePreset={preset}
      links={profile.links.map((l) => ({
        id: l.id,
        title: l.title,
        url: l.url,
        is_pinned: l.is_pinned,
        short_code: l.short_code,
      }))}
    />
  )
}
