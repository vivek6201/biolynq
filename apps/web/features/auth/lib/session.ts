import { cookies } from "next/headers"
import type { UserPrincipal } from "@workspace/api-client"

import { createServerApi } from "@/lib/api"

/**
 * Validates the current user session on the server using the incoming
 * HttpOnly `biolynq_sid` cookie. Returns null if unauthenticated.
 */
export async function getServerSession(): Promise<UserPrincipal | null> {
  const cookieStore = await cookies()
  const cookieHeader = cookieStore.toString()

  if (!cookieHeader.includes("biolynq_sid=")) {
    return null
  }

  try {
    const serverApi = createServerApi(cookieHeader)
    return await serverApi.auth.me()
  } catch {
    return null
  }
}
