export function safeNextPath(
  raw: string | null | undefined,
  fallback = "/dashboard",
): string {
  if (!raw) return fallback
  const trimmed = raw.trim()
  if (
    !trimmed.startsWith("/") ||
    trimmed.startsWith("//") ||
    trimmed.includes("\\")
  ) {
    return fallback
  }
  return trimmed
}

export function resolvePostAuthRedirect(params: {
  get(key: string): string | null
}): string {
  const next = params.get("next")
  if (next) return safeNextPath(next)

  const plan = params.get("plan")?.trim().toLowerCase()
  if (plan && plan !== "free") {
    const duration = params.get("duration")
    const qs = new URLSearchParams({ plan })
    if (duration === "1" || duration === "6" || duration === "12") {
      qs.set("duration", duration)
    }
    return `/checkout?${qs.toString()}`
  }

  return "/dashboard"
}
