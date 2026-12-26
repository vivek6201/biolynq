import { Alert, AlertDescription } from "@workspace/ui/components/alert"
import { AlertCircle } from "lucide-react"

export function FormError({
  message,
  className,
}: {
  message: string | null
  className?: string
}) {
  if (!message) return null

  return (
    <Alert variant="destructive" className={className}>
      <AlertCircle />
      <AlertDescription>{message}</AlertDescription>
    </Alert>
  )
}
