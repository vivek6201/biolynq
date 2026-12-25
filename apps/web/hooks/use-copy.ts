"use client"

import * as React from "react"
import { toast } from "sonner"

export function useCopyToClipboard(successMessage = "Copied to clipboard") {
  const [copied, setCopied] = React.useState(false)
  const timerRef = React.useRef<ReturnType<typeof setTimeout> | null>(null)

  React.useEffect(() => {
    return () => {
      if (timerRef.current) clearTimeout(timerRef.current)
    }
  }, [])

  const copy = React.useCallback(
    async (text: string, customMessage?: string) => {
      try {
        await navigator.clipboard.writeText(text)
        setCopied(true)
        toast.success(customMessage ?? successMessage)
        if (timerRef.current) clearTimeout(timerRef.current)
        timerRef.current = setTimeout(() => setCopied(false), 1500)
      } catch {
        toast.error("Could not copy to clipboard")
      }
    },
    [successMessage],
  )

  return { copied, copy }
}
