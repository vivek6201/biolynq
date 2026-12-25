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
const MAX_THUMBNAIL_BYTES = 2 * 1024 * 1024 // 2 MB

export function ThumbnailUploader({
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
    if (file.size > MAX_THUMBNAIL_BYTES) {
      toast.error("Thumbnail must be 2 MB or smaller.")
      return
    }

    setUploading(true)
    try {
      const presigned = await api.uploads.presign({
        content_type: file.type as AllowedImageMime,
        size_bytes: file.size,
        purpose: "thumbnail",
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
      toast.success("Thumbnail uploaded!")
    } catch (err) {
      toast.error(
        err instanceof ApiError
          ? err.message
          : "Could not upload thumbnail. Make sure local storage is running.",
      )
    } finally {
      setUploading(false)
      if (inputRef.current) inputRef.current.value = ""
    }
  }

  return (
    <div className="flex items-center gap-3 rounded-xl border border-dashed border-border bg-muted/20 p-3">
      {value ? (
        // eslint-disable-next-line @next/next/no-img-element
        <img
          src={value}
          alt="Link thumbnail"
          className="h-10 w-10 shrink-0 rounded-lg object-cover ring-1 ring-border"
        />
      ) : (
        <div className="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg border border-border bg-background text-muted-foreground">
          <ImagePlus className="h-4 w-4" />
        </div>
      )}

      <div className="min-w-0 flex-1">
        <p className="text-xs font-medium text-foreground">
          Link thumbnail (optional)
        </p>
        <p className="text-[11px] text-muted-foreground">
          JPEG, PNG, or WebP · Max 2 MB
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
      <div className="flex shrink-0 items-center gap-1.5">
        <button
          type="button"
          disabled={uploading}
          onClick={() => inputRef.current?.click()}
          className="inline-flex h-8 items-center gap-1.5 rounded-lg border border-border bg-background px-2.5 text-xs font-medium shadow-xs transition hover:bg-accent disabled:opacity-60"
        >
          {uploading ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : null}
          <span>{uploading ? "Uploading…" : value ? "Change" : "Upload"}</span>
        </button>
        {value ? (
          <button
            type="button"
            onClick={() => onChange("")}
            aria-label="Remove thumbnail"
            className="inline-flex h-8 w-8 items-center justify-center rounded-lg border border-border bg-background text-muted-foreground transition hover:border-destructive/40 hover:text-destructive"
          >
            <Trash2 className="h-3.5 w-3.5" />
          </button>
        ) : null}
      </div>
    </div>
  )
}
