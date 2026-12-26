import { cookies } from "next/headers"
import type { AdminPrincipal } from "@workspace/api-client"

import { createServerApi } from "@/lib/api"

/**
 * Validates the current admin session on the server using the incoming
 * HttpOnly `biolynq_admin_sid` cookie. Returns null if unauthenticated.
 */
export async function getServerAdminSession(): Promise<AdminPrincipal | null> {
  const cookieStore = await cookies()
  const cookieHeader = cookieStore.toString()

  if (!cookieHeader.includes("biolynq_admin_sid=")) {
    return null
  }

  try {
    const serverApi = createServerApi(cookieHeader)
    return await serverApi.adminAuth.me()
  } catch {
    return null
  }
}
