import { ImageResponse } from "next/og"
import { createServerApi } from "@/lib/api"

export const dynamic = "force-dynamic"

export const alt = "BioLynq creator profile"
export const size = {
  width: 1200,
  height: 630,
}
export const contentType = "image/png"

const RESERVED = new Set([
  "login",
  "register",
  "dashboard",
  "api",
  "favicon.ico",
  "robots.txt",
  "sitemap.xml",
])

interface OgPalette {
  bg: string
  glowA: string
  glowB: string
  text: string
  muted: string
  accent: string
  pillBg: string
  pillBorder: string
  pillText: string
  cardBg: string
  cardBorder: string
  linkBg: string
  linkBorder: string
  linkText: string
  avatarBg: string
  avatarText: string
  isDark: boolean
  label: string
}

const OG_PALETTES: Record<string, OgPalette> = {
  midnight: {
    bg: "#070912",
    glowA: "rgba(99, 102, 241, 0.34)",
    glowB: "rgba(217, 70, 239, 0.18)",
    text: "#FFFFFF",
    muted: "#CBD5E1",
    accent: "#818CF8",
    pillBg: "rgba(99, 102, 241, 0.18)",
    pillBorder: "rgba(129, 140, 248, 0.38)",
    pillText: "#C7D2FE",
    cardBg: "rgba(255, 255, 255, 0.05)",
    cardBorder: "rgba(255, 255, 255, 0.12)",
    linkBg: "rgba(255, 255, 255, 0.07)",
    linkBorder: "rgba(255, 255, 255, 0.14)",
    linkText: "#F8FAFC",
    avatarBg: "#312E81",
    avatarText: "#E0E7FF",
    isDark: true,
    label: "Midnight Glass",
  },
  noir: {
    bg: "#050505",
    glowA: "rgba(255, 255, 255, 0.08)",
    glowB: "rgba(113, 113, 122, 0.14)",
    text: "#FFFFFF",
    muted: "#A1A1AA",
    accent: "#E4E4E7",
    pillBg: "rgba(255, 255, 255, 0.05)",
    pillBorder: "rgba(255, 255, 255, 0.22)",
    pillText: "#E4E4E7",
    cardBg: "rgba(24, 24, 27, 0.85)",
    cardBorder: "rgba(255, 255, 255, 0.14)",
    linkBg: "rgba(9, 9, 11, 0.92)",
    linkBorder: "rgba(255, 255, 255, 0.2)",
    linkText: "#F4F4F5",
    avatarBg: "#18181B",
    avatarText: "#FAFAFA",
    isDark: true,
    label: "Editorial Noir",
  },
  neon: {
    bg: "#05070E",
    glowA: "rgba(34, 211, 238, 0.28)",
    glowB: "rgba(232, 121, 249, 0.22)",
    text: "#ECFEFF",
    muted: "#CBD5E1",
    accent: "#22D3EE",
    pillBg: "rgba(34, 211, 238, 0.14)",
    pillBorder: "rgba(34, 211, 238, 0.45)",
    pillText: "#A5F3FC",
    cardBg: "rgba(2, 6, 23, 0.72)",
    cardBorder: "rgba(34, 211, 238, 0.28)",
    linkBg: "rgba(15, 23, 42, 0.85)",
    linkBorder: "rgba(34, 211, 238, 0.38)",
    linkText: "#ECFEFF",
    avatarBg: "#164E63",
    avatarText: "#A5F3FC",
    isDark: true,
    label: "Cyber Neon",
  },
  aura: {
    bg: "#FFE6D5",
    glowA: "rgba(244, 114, 182, 0.38)",
    glowB: "rgba(167, 139, 250, 0.36)",
    text: "#18181B",
    muted: "#3F3F46",
    accent: "#E11D48",
    pillBg: "rgba(255, 255, 255, 0.68)",
    pillBorder: "rgba(255, 255, 255, 0.95)",
    pillText: "#BE123C",
    cardBg: "rgba(255, 255, 255, 0.56)",
    cardBorder: "rgba(255, 255, 255, 0.82)",
    linkBg: "rgba(255, 255, 255, 0.78)",
    linkBorder: "rgba(255, 255, 255, 0.92)",
    linkText: "#18181B",
    avatarBg: "#FCE7F3",
    avatarText: "#BE123C",
    isDark: false,
    label: "Peach Aura",
  },
  bento: {
    bg: "#F3EEFF",
    glowA: "rgba(167, 139, 250, 0.32)",
    glowB: "rgba(240, 171, 252, 0.3)",
    text: "#2E1065",
    muted: "#4C1D95",
    accent: "#7C3AED",
    pillBg: "rgba(255, 255, 255, 0.88)",
    pillBorder: "rgba(196, 181, 253, 0.9)",
    pillText: "#6D28D9",
    cardBg: "rgba(255, 255, 255, 0.78)",
    cardBorder: "rgba(196, 181, 253, 0.75)",
    linkBg: "#FFFFFF",
    linkBorder: "rgba(196, 181, 253, 0.85)",
    linkText: "#2E1065",
    avatarBg: "#EDE9FE",
    avatarText: "#6D28D9",
    isDark: false,
    label: "Lavender Bento",
  },
  sunset: {
    bg: "#2B102F",
    glowA: "rgba(251, 146, 60, 0.38)",
    glowB: "rgba(244, 63, 94, 0.35)",
    text: "#FFFFFF",
    muted: "#FFE4E6",
    accent: "#FDBA74",
    pillBg: "rgba(255, 255, 255, 0.14)",
    pillBorder: "rgba(253, 186, 116, 0.45)",
    pillText: "#FEF3C7",
    cardBg: "rgba(255, 255, 255, 0.1)",
    cardBorder: "rgba(255, 255, 255, 0.22)",
    linkBg: "rgba(255, 255, 255, 0.16)",
    linkBorder: "rgba(255, 255, 255, 0.28)",
    linkText: "#FFFFFF",
    avatarBg: "#9F1239",
    avatarText: "#FEF3C7",
    isDark: true,
    label: "Sunset Glow",
  },
  emerald: {
    bg: "#EFFAF5",
    glowA: "rgba(52, 211, 153, 0.28)",
    glowB: "rgba(45, 212, 191, 0.24)",
    text: "#022C22",
    muted: "#065F46",
    accent: "#059669",
    pillBg: "rgba(255, 255, 255, 0.82)",
    pillBorder: "rgba(16, 185, 129, 0.3)",
    pillText: "#047857",
    cardBg: "rgba(255, 255, 255, 0.78)",
    cardBorder: "rgba(6, 78, 59, 0.12)",
    linkBg: "#FFFFFF",
    linkBorder: "rgba(6, 78, 59, 0.14)",
    linkText: "#022C22",
    avatarBg: "#D1FAE5",
    avatarText: "#065F46",
    isDark: false,
    label: "Emerald Mist",
  },
  minimal: {
    bg: "#FAFAFA",
    glowA: "rgba(161, 161, 170, 0.2)",
    glowB: "rgba(212, 212, 216, 0.28)",
    text: "#09090B",
    muted: "#52525B",
    accent: "#18181B",
    pillBg: "#FFFFFF",
    pillBorder: "#E4E4E7",
    pillText: "#3F3F46",
    cardBg: "rgba(255, 255, 255, 0.92)",
    cardBorder: "#E4E4E7",
    linkBg: "#FFFFFF",
    linkBorder: "#E4E4E7",
    linkText: "#18181B",
    avatarBg: "#F4F4F5",
    avatarText: "#18181B",
    isDark: false,
    label: "Alabaster Air",
  },
  matcha: {
    bg: "#F2F0E6",
    glowA: "rgba(183, 204, 148, 0.42)",
    glowB: "rgba(220, 231, 197, 0.5)",
    text: "#28331C",
    muted: "#445136",
    accent: "#3F6212",
    pillBg: "#FBFAF5",
    pillBorder: "#28331C",
    pillText: "#28331C",
    cardBg: "#FBFAF5",
    cardBorder: "rgba(40, 51, 28, 0.28)",
    linkBg: "#D9E5C2",
    linkBorder: "#28331C",
    linkText: "#1F2915",
    avatarBg: "#D9E5C2",
    avatarText: "#28331C",
    isDark: false,
    label: "Matcha Studio",
  },
  paper: {
    bg: "#F6F1E7",
    glowA: "rgba(253, 230, 138, 0.4)",
    glowB: "rgba(254, 215, 170, 0.35)",
    text: "#1C1917",
    muted: "#44403C",
    accent: "#92400E",
    pillBg: "#FDE68A",
    pillBorder: "#1C1917",
    pillText: "#1C1917",
    cardBg: "#FFFDF8",
    cardBorder: "rgba(28, 25, 23, 0.24)",
    linkBg: "#FFFDF8",
    linkBorder: "#1C1917",
    linkText: "#1C1917",
    avatarBg: "#FDE68A",
    avatarText: "#1C1917",
    isDark: false,
    label: "Paper Ink",
  },
  onepiece: {
    bg: "#BAE6FD",
    glowA: "rgba(253, 224, 71, 0.48)",
    glowB: "rgba(239, 68, 68, 0.24)",
    text: "#7C2D12",
    muted: "#451A03",
    accent: "#DC2626",
    pillBg: "#DC2626",
    pillBorder: "#78350F",
    pillText: "#FEF9C3",
    cardBg: "rgba(255, 255, 255, 0.82)",
    cardBorder: "#78350F",
    linkBg: "#FFFBEB",
    linkBorder: "#78350F",
    linkText: "#451A03",
    avatarBg: "#FEF08A",
    avatarText: "#7C2D12",
    isDark: false,
    label: "Grand Line",
  },
  doraemon: {
    bg: "#0284C7",
    glowA: "rgba(255, 255, 255, 0.32)",
    glowB: "rgba(253, 224, 71, 0.28)",
    text: "#FFFFFF",
    muted: "#E0F2FE",
    accent: "#FDE047",
    pillBg: "#FFFFFF",
    pillBorder: "#0369A1",
    pillText: "#0369A1",
    cardBg: "rgba(255, 255, 255, 0.9)",
    cardBorder: "#0369A1",
    linkBg: "#FFFFFF",
    linkBorder: "#0369A1",
    linkText: "#0C4A6E",
    avatarBg: "#FEF08A",
    avatarText: "#78350F",
    isDark: true,
    label: "Pocket Sky",
  },
  demonslayer: {
    bg: "#08120E",
    glowA: "rgba(16, 185, 129, 0.28)",
    glowB: "rgba(239, 68, 68, 0.26)",
    text: "#ECFDF5",
    muted: "#A7F3D0",
    accent: "#10B981",
    pillBg: "rgba(0, 0, 0, 0.7)",
    pillBorder: "rgba(52, 211, 153, 0.55)",
    pillText: "#6EE7B7",
    cardBg: "rgba(0, 0, 0, 0.65)",
    cardBorder: "rgba(16, 185, 129, 0.35)",
    linkBg: "rgba(9, 9, 11, 0.88)",
    linkBorder: "rgba(52, 211, 153, 0.42)",
    linkText: "#ECFDF5",
    avatarBg: "#064E3B",
    avatarText: "#A7F3D0",
    isDark: true,
    label: "Checkered Blade",
  },
  sakura: {
    bg: "#FFF1F2",
    glowA: "rgba(244, 114, 182, 0.35)",
    glowB: "rgba(253, 186, 116, 0.38)",
    text: "#881337",
    muted: "#9F1239",
    accent: "#F43F5E",
    pillBg: "rgba(255, 255, 255, 0.86)",
    pillBorder: "rgba(251, 113, 133, 0.65)",
    pillText: "#BE123C",
    cardBg: "rgba(255, 255, 255, 0.78)",
    cardBorder: "rgba(253, 164, 175, 0.7)",
    linkBg: "rgba(255, 255, 255, 0.92)",
    linkBorder: "rgba(251, 113, 133, 0.5)",
    linkText: "#881337",
    avatarBg: "#FFE4E6",
    avatarText: "#BE123C",
    isDark: false,
    label: "Sakura Shinobi",
  },
}

const SUPPORTED_IMAGE_TYPES = new Set([
  "image/png",
  "image/jpeg",
  "image/jpg",
  "image/gif",
])

function truncate(str: string, max: number) {
  const clean = str.trim().replace(/\s+/g, " ")
  if (clean.length <= max) return clean
  return `${clean.slice(0, max - 1).trimEnd()}…`
}

const MAX_AVATAR_BYTES = 2 * 1024 * 1024

function isSafeAvatarUrl(raw: string): boolean {
  try {
    const parsed = new URL(raw)
    if (parsed.protocol !== "https:" && parsed.protocol !== "http:") {
      return false
    }
    const host = parsed.hostname.toLowerCase()
    if (
      host === "localhost" ||
      host === "127.0.0.1" ||
      host === "0.0.0.0" ||
      host === "::1" ||
      host.startsWith("10.") ||
      host.startsWith("192.168.") ||
      host.startsWith("169.254.") ||
      /^172\.(1[6-9]|2\d|3[01])\./.test(host)
    ) {
      return false
    }
    return true
  } catch {
    return false
  }
}

async function fetchAvatarDataUri(url?: string | null): Promise<string | null> {
  if (!url || !isSafeAvatarUrl(url)) return null
  const controller = new AbortController()
  const timer = setTimeout(() => controller.abort(), 2500)
  try {
    const res = await fetch(url, { signal: controller.signal })
    if (!res.ok) return null

    const rawType = res.headers.get("content-type")?.split(";")[0]?.trim()
    if (!rawType || !SUPPORTED_IMAGE_TYPES.has(rawType)) return null

    const contentLength = Number(res.headers.get("content-length") ?? "0")
    if (contentLength > MAX_AVATAR_BYTES) return null

    const buffer = await res.arrayBuffer()
    if (buffer.byteLength === 0 || buffer.byteLength > MAX_AVATAR_BYTES) {
      return null
    }
    const base64 = Buffer.from(buffer).toString("base64")
    return `data:${rawType};base64,${base64}`
  } catch {
    return null
  } finally {
    clearTimeout(timer)
  }
}

function renderFallback(label: string) {
  return new ImageResponse(
    (
      <div
        style={{
          width: "100%",
          height: "100%",
          display: "flex",
          flexDirection: "column",
          justifyContent: "space-between",
          backgroundColor: "#09090B",
          backgroundImage:
            "radial-gradient(circle at 80% 25%, rgba(124, 58, 237, 0.32) 0%, rgba(9, 9, 11, 0) 50%)",
          color: "#FFFFFF",
          padding: "64px 72px",
          fontFamily: "sans-serif",
        }}
      >
        <div style={{ display: "flex", alignItems: "center", gap: 16 }}>
          <svg
            width="48"
            height="48"
            viewBox="0 0 512 512"
            fill="none"
            xmlns="http://www.w3.org/2000/svg"
          >
            <rect
              x="8"
              y="8"
              width="496"
              height="496"
              rx="112"
              fill="#FFFFFF"
            />
            <g transform="translate(116 140)">
              <rect x="0" y="0" width="48" height="232" rx="4" fill="#0A0A0A" />
              <path
                d="M68 0 H148 C184 0 212 24 212 54 C212 84 184 106 148 106 H68 V0 Z"
                fill="#0A0A0A"
              />
              <path
                d="M68 126 H214 C250 126 278 149 278 179 C278 209 250 232 214 232 H68 V126 Z"
                fill="#0A0A0A"
              />
              <circle cx="250" cy="52" r="24" fill="#7C3AED" />
            </g>
          </svg>
          <div style={{ fontSize: 32, fontWeight: 700, letterSpacing: "-0.03em" }}>
            BioLynq
          </div>
        </div>
        <div style={{ display: "flex", flexDirection: "column", gap: 16 }}>
          <div style={{ fontSize: 64, fontWeight: 700, letterSpacing: "-0.04em" }}>
            {label}
          </div>
          <div style={{ fontSize: 26, color: "#A1A1AA" }}>
            One stunning link for everything you share.
          </div>
        </div>
        <div style={{ fontSize: 20, color: "#71717A" }}>biolynq.in</div>
      </div>
    ),
    { ...size },
  )
}

export default async function ProfileOpenGraphImage({
  params,
}: {
  params: Promise<{ username: string }>
}) {
  const { username } = await params
  if (RESERVED.has(username.toLowerCase())) {
    return renderFallback("BioLynq")
  }

  let profile
  try {
    profile = await createServerApi().profile.getPublic(username)
  } catch {
    return renderFallback(`@${username}`)
  }

  const presetKey =
    typeof profile.theme_config?.preset === "string"
      ? profile.theme_config.preset
      : "midnight"
  const p = OG_PALETTES[presetKey] ?? OG_PALETTES.midnight!

  const displayName = truncate(profile.display_name || profile.username, 28)
  const bio = profile.bio
    ? truncate(profile.bio, 128)
    : `Explore ${displayName}'s links, projects, and socials on BioLynq.`
  const topLinks = (profile.links ?? []).slice(0, 3)
  const initial = (profile.display_name || profile.username || "B")
    .trim()
    .charAt(0)
    .toUpperCase()
  const avatarDataUri = await fetchAvatarDataUri(profile.avatar_url)

  const siteHost = (process.env.NEXT_PUBLIC_SITE_URL ?? "https://biolynq.in")
    .replace(/^https?:\/\//, "")
    .replace(/\/$/, "")

  return new ImageResponse(
    (
      <div
        style={{
          width: "100%",
          height: "100%",
          display: "flex",
          justifyContent: "space-between",
          alignItems: "stretch",
          backgroundColor: p.bg,
          backgroundImage: `radial-gradient(circle at 18% 20%, ${p.glowA} 0%, rgba(0,0,0,0) 48%), radial-gradient(circle at 86% 82%, ${p.glowB} 0%, rgba(0,0,0,0) 48%)`,
          color: p.text,
          padding: "54px 64px",
          fontFamily: "sans-serif",
          gap: 44,
        }}
      >
        {/* Left Column: Creator Identity */}
        <div
          style={{
            display: "flex",
            flexDirection: "column",
            justifyContent: "space-between",
            flex: 1,
            minWidth: 0,
          }}
        >
          {/* Top Brand + Theme Pill */}
          <div style={{ display: "flex", alignItems: "center", gap: 14 }}>
            <svg
              width="38"
              height="38"
              viewBox="0 0 512 512"
              fill="none"
              xmlns="http://www.w3.org/2000/svg"
            >
              <rect
                x="8"
                y="8"
                width="496"
                height="496"
                rx="112"
                fill="#FFFFFF"
                stroke={p.isDark ? "#27272A" : "#E4E4E7"}
                strokeWidth="16"
              />
              <g transform="translate(116 140)">
                <rect x="0" y="0" width="48" height="232" rx="4" fill="#0A0A0A" />
                <path
                  d="M68 0 H148 C184 0 212 24 212 54 C212 84 184 106 148 106 H68 V0 Z"
                  fill="#0A0A0A"
                />
                <path
                  d="M68 126 H214 C250 126 278 149 278 179 C278 209 250 232 214 232 H68 V126 Z"
                  fill="#0A0A0A"
                />
                <circle cx="250" cy="52" r="24" fill="#7C3AED" />
              </g>
            </svg>
            <div
              style={{
                fontSize: 24,
                fontWeight: 700,
                letterSpacing: "-0.02em",
                color: p.text,
              }}
            >
              BioLynq
            </div>
            <div
              style={{
                display: "flex",
                alignItems: "center",
                marginLeft: 8,
                padding: "5px 14px",
                borderRadius: 9999,
                backgroundColor: p.pillBg,
                border: `1.5px solid ${p.pillBorder}`,
                fontSize: 15,
                fontWeight: 600,
                color: p.pillText,
              }}
            >
              {p.label}
            </div>
          </div>

          {/* Middle Profile Block */}
          <div style={{ display: "flex", flexDirection: "column", gap: 22 }}>
            <div style={{ display: "flex", alignItems: "center", gap: 24 }}>
              {avatarDataUri ? (
                <img
                  src={avatarDataUri}
                  width={112}
                  height={112}
                  style={{
                    width: 112,
                    height: 112,
                    borderRadius: 9999,
                    objectFit: "cover",
                    border: `4px solid ${p.accent}`,
                  }}
                />
              ) : (
                <div
                  style={{
                    width: 112,
                    height: 112,
                    borderRadius: 9999,
                    backgroundColor: p.avatarBg,
                    color: p.avatarText,
                    border: `4px solid ${p.accent}`,
                    display: "flex",
                    alignItems: "center",
                    justifyContent: "center",
                    fontSize: 48,
                    fontWeight: 800,
                  }}
                >
                  {initial}
                </div>
              )}

              <div
                style={{
                  display: "flex",
                  flexDirection: "column",
                  gap: 10,
                  minWidth: 0,
                }}
              >
                <div
                  style={{
                    fontSize: 52,
                    fontWeight: 800,
                    letterSpacing: "-0.03em",
                    lineHeight: 1.08,
                    color: p.text,
                  }}
                >
                  {displayName}
                </div>
                <div style={{ display: "flex" }}>
                  <div
                    style={{
                      display: "flex",
                      padding: "6px 16px",
                      borderRadius: 9999,
                      backgroundColor: p.pillBg,
                      border: `1.5px solid ${p.pillBorder}`,
                      color: p.pillText,
                      fontSize: 21,
                      fontWeight: 600,
                    }}
                  >
                    {`@${profile.username}`}
                  </div>
                </div>
              </div>
            </div>

            <div
              style={{
                fontSize: 24,
                lineHeight: 1.42,
                color: p.muted,
                maxWidth: 640,
              }}
            >
              {bio}
            </div>
          </div>

          {/* Bottom URL */}
          <div
            style={{
              display: "flex",
              alignItems: "center",
              gap: 10,
              fontSize: 20,
              fontWeight: 600,
              color: p.muted,
            }}
          >
            <div
              style={{
                width: 9,
                height: 9,
                borderRadius: 9999,
                backgroundColor: p.accent,
              }}
            />
            <span>{`${siteHost}/${profile.username}`}</span>
          </div>
        </div>

        {/* Right Column: Mini Live Links Card */}
        <div
          style={{
            width: 372,
            display: "flex",
            flexDirection: "column",
            justifyContent: "center",
            padding: "28px 26px",
            borderRadius: 36,
            backgroundColor: p.cardBg,
            border: `2px solid ${p.cardBorder}`,
            gap: 16,
          }}
        >
          <div
            style={{
              display: "flex",
              alignItems: "center",
              justifyContent: "space-between",
              marginBottom: 4,
            }}
          >
            <div
              style={{
                fontSize: 14,
                fontWeight: 700,
                letterSpacing: "0.08em",
                textTransform: "uppercase",
                color: p.muted,
              }}
            >
              {profile.links?.length
                ? `${profile.links.length} ${profile.links.length === 1 ? "Link" : "Links"}`
                : "Bio Page"}
            </div>
            <div style={{ display: "flex", gap: 6 }}>
              <div
                style={{
                  width: 8,
                  height: 8,
                  borderRadius: 9999,
                  backgroundColor: p.accent,
                  opacity: 0.9,
                }}
              />
              <div
                style={{
                  width: 8,
                  height: 8,
                  borderRadius: 9999,
                  backgroundColor: p.accent,
                  opacity: 0.45,
                }}
              />
              <div
                style={{
                  width: 8,
                  height: 8,
                  borderRadius: 9999,
                  backgroundColor: p.accent,
                  opacity: 0.25,
                }}
              />
            </div>
          </div>

          {topLinks.length > 0 ? (
            topLinks.map((link, idx) => (
              <div
                key={link.id ?? idx}
                style={{
                  display: "flex",
                  alignItems: "center",
                  justifyContent: "space-between",
                  padding: "18px 20px",
                  borderRadius: 18,
                  backgroundColor: p.linkBg,
                  border: `1.5px solid ${p.linkBorder}`,
                  color: p.linkText,
                  fontSize: 19,
                  fontWeight: 600,
                  gap: 12,
                }}
              >
                <div
                  style={{
                    display: "flex",
                    alignItems: "center",
                    gap: 12,
                    minWidth: 0,
                  }}
                >
                  <div
                    style={{
                      width: 10,
                      height: 10,
                      borderRadius: 9999,
                      backgroundColor: p.accent,
                      flexShrink: 0,
                    }}
                  />
                  <span>{truncate(link.title || "Visit link", 22)}</span>
                </div>
                <span style={{ color: p.muted, fontSize: 18 }}>→</span>
              </div>
            ))
          ) : (
            <div
              style={{
                display: "flex",
                flexDirection: "column",
                alignItems: "center",
                justifyContent: "center",
                padding: "40px 20px",
                borderRadius: 20,
                backgroundColor: p.linkBg,
                border: `1.5px solid ${p.linkBorder}`,
                color: p.muted,
                fontSize: 18,
                fontWeight: 600,
                gap: 8,
              }}
            >
              <span>{`@${profile.username}`}</span>
              <span style={{ fontSize: 15, opacity: 0.8 }}>
                Powered by BioLynq
              </span>
            </div>
          )}

          {(profile.links?.length ?? 0) > 3 && (
            <div
              style={{
                display: "flex",
                justifyContent: "center",
                fontSize: 15,
                fontWeight: 600,
                color: p.muted,
                marginTop: 2,
              }}
            >
              {`+ ${profile.links.length - 3} more links`}
            </div>
          )}
        </div>
      </div>
    ),
    { ...size },
  )
}
