import { cache } from "react"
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

// Deduplicate profile fetch between generateMetadata() and PublicBioPage()
// within a single request so each visit records exactly 1 profile_view.
const getCachedPublicProfile = cache(async (username: string) => {
  return createServerApi().profile.getPublic(username)
})

export async function generateMetadata({
  params,
}: {
  params: Promise<{ username: string }>
}): Promise<Metadata> {
  const { username } = await params
  if (RESERVED.has(username.toLowerCase())) return {}

  try {
    const profile = await getCachedPublicProfile(username)
    const displayTitle = `${profile.display_name || profile.username} (@${profile.username})`
    const description =
      profile.bio ||
      `Explore ${profile.display_name || `@${profile.username}`}'s links on BioLynq.`
    const images = profile.avatar_url
      ? [{ url: profile.avatar_url, alt: displayTitle }]
      : [{ url: "/brand/logo-512.png", width: 512, height: 512, alt: "BioLynq" }]

    return {
      title: displayTitle,
      description,
      alternates: { canonical: `/${profile.username}` },
      openGraph: {
        type: "profile",
        username: profile.username,
        title: `${displayTitle} | BioLynq`,
        description,
        images,
      },
      twitter: {
        card: "summary",
        title: `${displayTitle} | BioLynq`,
        description,
        images: images.map((i) => i.url),
      },
      robots: { index: true, follow: true },
    }
  } catch {
    return {
      title: "Profile not found",
      robots: { index: false, follow: false },
    }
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
  const backgroundImage =
    typeof profile.theme_config?.background_image === "string" &&
    profile.theme_config.background_image
      ? profile.theme_config.background_image
      : undefined

  return (
    <BioPageView
      username={profile.username}
      displayName={profile.display_name}
      bio={profile.bio}
      avatarUrl={profile.avatar_url || undefined}
      backgroundImage={backgroundImage}
      themePreset={preset}
      links={profile.links.map((l) => ({
        id: l.id,
        title: l.title,
        url: l.url,
        thumbnail_url: l.thumbnail_url || undefined,
        is_pinned: l.is_pinned,
        short_code: l.short_code,
      }))}
    />
  )
}
