import { createBioLynqClient } from "@workspace/api-client"

/**
 * Browser API client. Uses same-origin relative paths so Next.js rewrites
 * proxy /v1/*, /s/*, and /l/* to the Go backend with first-party HttpOnly cookies.
 */
export const api = createBioLynqClient({
  baseUrl: process.env.NEXT_PUBLIC_API_URL ?? "",
  credentials: "include",
})

/**
 * Server-side API client for Next.js Server Components & Route Handlers.
 */
export function createServerApi(cookieHeader?: string) {
  const baseUrl =
    process.env.API_URL ??
    process.env.NEXT_PUBLIC_API_URL ??
    "http://127.0.0.1:8080"

  return createBioLynqClient({
    baseUrl,
    credentials: "omit",
    getHeaders: () => (cookieHeader ? { cookie: cookieHeader } : {}),
  })
}

export function buildPublicShortUrl(code: string) {
  if (typeof window !== "undefined") {
    return `${window.location.origin}/s/${code}`
  }
  return `/s/${code}`
}

export function buildPublicBioUrl(username: string) {
  if (typeof window !== "undefined") {
    return `${window.location.origin}/${username}`
  }
  return `/${username}`
}
