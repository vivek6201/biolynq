import { createBioLynqClient } from "@workspace/api-client"

/**
 * Browser-side API client. Uses same-origin requests proxied to the Go API
 * by Next.js rewrites so HttpOnly `biolynq_admin_sid` cookies work seamlessly.
 */
export const api = createBioLynqClient({
  baseUrl: "",
  credentials: "include",
})

/**
 * Server-side API client for RSCs / layouts. Forwards incoming Cookie header.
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
