"use client"

import * as React from "react"
import { toast } from "sonner"

export function useCopyToClipboard(successMessage = "Copied to clipboard") {
  const [copied, setCopied] = React.useState(false)

  const copy = React.useCallback(
    async (text: string, customMessage?: string) => {
      try {
        await navigator.clipboard.writeText(text)
        setCopied(true)
        toast.success(customMessage ?? successMessage)
        setTimeout(() => setCopied(false), 1500)
      } catch {
        toast.error("Could not copy to clipboard")
      }
    },
    [successMessage],
  )

  return { copied, copy }
}
