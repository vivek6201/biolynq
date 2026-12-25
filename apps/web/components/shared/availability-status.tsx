"use client"

import { CheckCircle2, Loader2, XCircle } from "lucide-react"

export function AvailabilityStatus({
  checking,
  available,
  reason,
  availableLabel = "Available",
  takenLabel = "Already taken",
}: {
  checking: boolean
  available?: boolean
  reason?: string
  availableLabel?: string
  takenLabel?: string
}) {
  if (checking) {
    return (
      <span className="inline-flex items-center gap-1.5 text-[11px] text-muted-foreground">
        <Loader2 className="h-3 w-3 animate-spin" />
        Checking availability...
      </span>
    )
  }

  if (available === true) {
    return (
      <span className="inline-flex items-center gap-1.5 text-[11px] font-medium text-emerald-600 dark:text-emerald-400">
        <CheckCircle2 className="h-3 w-3" />
        {availableLabel}
      </span>
    )
  }

  if (available === false) {
    return (
      <span className="inline-flex items-center gap-1.5 text-[11px] font-medium text-destructive">
        <XCircle className="h-3 w-3" />
        {reason ?? takenLabel}
      </span>
    )
  }

  return null
}
