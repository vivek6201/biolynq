"use client"

import * as React from "react"
import { ConfirmDialog } from "@workspace/ui/components/confirm-dialog"
import { Label } from "@workspace/ui/components/label"
import { Textarea } from "@workspace/ui/components/textarea"

export function ReasonDialog({
  open,
  onOpenChange,
  title,
  description,
  confirmLabel,
  placeholder = "Optional reason logged in audit history…",
  submitting,
  onConfirm,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  title: string
  description: string
  confirmLabel: string
  placeholder?: string
  submitting: boolean
  onConfirm: (reason: string) => void
}) {
  const [reason, setReason] = React.useState("")

  React.useEffect(() => {
    if (!open) setReason("")
  }, [open])

  return (
    <ConfirmDialog
      open={open}
      onOpenChange={onOpenChange}
      title={title}
      description={description}
      confirmLabel={confirmLabel}
      variant="destructive"
      loading={submitting}
      onConfirm={() => onConfirm(reason.trim())}
    >
      <div className="space-y-2 py-2">
        <Label htmlFor="moderation-reason" className="text-xs">
          Reason (optional)
        </Label>
        <Textarea
          id="moderation-reason"
          value={reason}
          onChange={(e) => setReason(e.target.value)}
          placeholder={placeholder}
          rows={3}
          maxLength={300}
        />
        <p className="text-right text-[11px] text-muted-foreground">
          {reason.length}/300
        </p>
      </div>
    </ConfirmDialog>
  )
}
