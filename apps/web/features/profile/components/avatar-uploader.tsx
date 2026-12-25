"use client"

import * as React from "react"
import {
  ApiError,
  type AllowedImageMime,
} from "@workspace/api-client"
import { Link2, Loader2, Trash2, UploadCloud } from "lucide-react"
import { toast } from "sonner"

import { Input } from "@/components/ui/primitives"
import { api } from "@/lib/api"
import { cn } from "@workspace/ui/lib/utils"

const ALLOWED_TYPES: AllowedImageMime[] = [
  "image/jpeg",
  "image/png",
  "image/webp",
]
const MAX_AVATAR_BYTES = 2 * 1024 * 1024 // 2 MB

export function AvatarUploader({
  value,
  initials,
  onChange,
}: {
  value: string
  initials: string
  onChange: (nextUrl: string) => void
}) {
  const inputRef = React.useRef<HTMLInputElement>(null)
  const [dragging, setDragging] = React.useState(false)
  const [uploading, setUploading] = React.useState(false)
  const [showUrlInput, setShowUrlInput] = React.useState(false)

  async function handleFile(file: File) {
    if (!ALLOWED_TYPES.includes(file.type as AllowedImageMime)) {
      toast.error("Please choose a JPEG, PNG, or WebP image.")
      return
    }
    if (file.size > MAX_AVATAR_BYTES) {
      toast.error("Image must be 2 MB or smaller.")
      return
    }

    setUploading(true)
    try {
      const presigned = await api.uploads.presign({
        content_type: file.type as AllowedImageMime,
        size_bytes: file.size,
        purpose: "avatar",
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
      toast.success("Avatar uploaded! Click Save changes to apply.")
    } catch (err) {
      toast.error(
        err instanceof ApiError
          ? err.message
          : "Could not upload image. Make sure local storage is running.",
      )
    } finally {
      setUploading(false)
      if (inputRef.current) inputRef.current.value = ""
    }
  }

  return (
    <div className="space-y-3">
      <div
        onDragOver={(e) => {
          e.preventDefault()
          setDragging(true)
        }}
        onDragLeave={() => setDragging(false)}
        onDrop={(e) => {
          e.preventDefault()
          setDragging(false)
          const file = e.dataTransfer.files?.[0]
          if (file) void handleFile(file)
        }}
        className={cn(
          "flex flex-col items-start gap-4 rounded-2xl border border-dashed p-4 transition sm:flex-row sm:items-center",
          dragging
            ? "border-violet-500 bg-violet-500/8"
            : "border-border bg-muted/25",
        )}
      >
        {/* Current Avatar Preview */}
        {value ? (
          // eslint-disable-next-line @next/next/no-img-element
          <img
            src={value}
            alt="Avatar preview"
            className="h-14 w-14 shrink-0 rounded-full object-cover ring-2 ring-border"
          />
        ) : (
          <div className="flex h-14 w-14 shrink-0 items-center justify-center rounded-full bg-linear-to-br from-indigo-500 via-violet-500 to-fuchsia-500 text-sm font-bold text-white ring-2 ring-border">
            {initials}
          </div>
        )}

        <div className="min-w-0 flex-1 space-y-1">
          <p className="text-xs font-medium text-foreground">
            Upload a photo or drag &amp; drop here
          </p>
          <p className="text-[11px] text-muted-foreground">
            JPEG, PNG, or WebP · Max 2 MB
          </p>
        </div>

        <div className="flex shrink-0 items-center gap-2">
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
          <button
            type="button"
            disabled={uploading}
            onClick={() => inputRef.current?.click()}
            className="inline-flex h-8 items-center gap-1.5 rounded-lg border border-border bg-background px-3 text-xs font-medium shadow-xs transition hover:bg-accent disabled:opacity-60"
          >
            {uploading ? (
              <Loader2 className="h-3.5 w-3.5 animate-spin" />
            ) : (
              <UploadCloud className="h-3.5 w-3.5" />
            )}
            <span>{uploading ? "Uploading…" : "Upload"}</span>
          </button>

          {value ? (
            <button
              type="button"
              onClick={() => onChange("")}
              aria-label="Remove avatar"
              className="inline-flex h-8 w-8 items-center justify-center rounded-lg border border-border bg-background text-muted-foreground transition hover:border-destructive/40 hover:text-destructive"
            >
              <Trash2 className="h-3.5 w-3.5" />
            </button>
          ) : null}
        </div>
      </div>

      {/* Optional URL fallback toggle */}
      <div>
        <button
          type="button"
          onClick={() => setShowUrlInput((prev) => !prev)}
          className="inline-flex items-center gap-1.5 text-[11px] font-medium text-muted-foreground transition hover:text-foreground"
        >
          <Link2 className="h-3 w-3" />
          <span>{showUrlInput ? "Hide URL input" : "Or paste an image URL"}</span>
        </button>
        {showUrlInput ? (
          <Input
            type="url"
            value={value}
            onChange={(e) => onChange(e.target.value)}
            placeholder="https://..."
            className="mt-2"
          />
        ) : null}
      </div>
    </div>
  )
}
