"use client"

import * as React from "react"
import { ApiError, type AllowedImageMime } from "@workspace/api-client"
import { ImagePlus, Loader2, Trash2 } from "lucide-react"
import { toast } from "sonner"

import { api } from "@/lib/api"

const ALLOWED_TYPES: AllowedImageMime[] = [
  "image/jpeg",
  "image/png",
  "image/webp",
]
const MAX_BG_BYTES = 5 * 1024 * 1024 // 5 MB

export function BackgroundUploader({
  value,
  onChange,
}: {
  value: string
  onChange: (nextUrl: string) => void
}) {
  const inputRef = React.useRef<HTMLInputElement>(null)
  const [uploading, setUploading] = React.useState(false)

  async function handleFile(file: File) {
    if (!ALLOWED_TYPES.includes(file.type as AllowedImageMime)) {
      toast.error("Please choose a JPEG, PNG, or WebP image.")
      return
    }
    if (file.size > MAX_BG_BYTES) {
      toast.error("Background image must be 5 MB or smaller.")
      return
    }

    setUploading(true)
    try {
      const presigned = await api.uploads.presign({
        content_type: file.type as AllowedImageMime,
        size_bytes: file.size,
        purpose: "background",
      })

      const putRes = await fetch(presigned.upload_url, {
        method: "PUT",
        headers: { "Content-Type": presigned.content_type },
        body: file,
      })

      if (!putRes.ok) {
        throw new Error(`Upload failed (${putRes.status})`)
      }

      onChange(presigned.public_url)
      toast.success("Background uploaded! Click Save changes to apply.")
    } catch (err) {
      toast.error(
        err instanceof ApiError
          ? err.message
          : "Could not upload background. Make sure local storage is running.",
      )
    } finally {
      setUploading(false)
      if (inputRef.current) inputRef.current.value = ""
    }
  }

  return (
    <div className="flex flex-wrap items-center gap-3 rounded-2xl border border-dashed border-border bg-muted/20 p-4">
      {value ? (
        // eslint-disable-next-line @next/next/no-img-element
        <img
          src={value}
          alt="Custom background preview"
          className="h-14 w-24 shrink-0 rounded-xl object-cover ring-1 ring-border"
        />
      ) : (
        <div className="flex h-14 w-24 shrink-0 items-center justify-center rounded-xl border border-border bg-background text-muted-foreground">
          <ImagePlus className="h-5 w-5" />
        </div>
      )}

      <div className="min-w-0 flex-1">
        <p className="text-xs font-semibold text-foreground">
          Custom background image (optional)
        </p>
        <p className="text-[11px] text-muted-foreground">
          Overrides the theme backdrop · JPEG, PNG, or WebP · Max 5 MB
        </p>
      </div>

      <input
        ref={inputRef}
        type="file"
        accept={ALLOWED_TYPES.join(",")}
        className="hidden"
        onChange={(e) => {
          const file = e.target.files?.[0]
          if (file) void handleFile(file)
        }}
      />
      <div className="flex shrink-0 items-center gap-2">
        <button
          type="button"
          disabled={uploading}
          onClick={() => inputRef.current?.click()}
          className="inline-flex h-8 items-center gap-1.5 rounded-lg border border-border bg-background px-3 text-xs font-medium shadow-xs transition hover:bg-accent disabled:opacity-60"
        >
          {uploading ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : null}
          <span>{uploading ? "Uploading…" : value ? "Change" : "Upload"}</span>
        </button>
        {value ? (
          <button
            type="button"
            onClick={() => onChange("")}
            aria-label="Remove custom background"
            className="inline-flex h-8 w-8 items-center justify-center rounded-lg border border-border bg-background text-muted-foreground transition hover:border-destructive/40 hover:text-destructive"
          >
            <Trash2 className="h-3.5 w-3.5" />
          </button>
        ) : null}
      </div>
    </div>
  )
}
