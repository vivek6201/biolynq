"use client"

import Link from "next/link"
import { ImagePlus, Loader2, Lock, Trash2 } from "lucide-react"

import {
  ALLOWED_BG_IMAGE_ACCEPT,
  ALLOWED_BG_IMAGE_TYPES,
  useImageUpload,
} from "@/hooks/use-image-upload"

const MAX_BG_BYTES = 10 * 1024 * 1024 // 10 MB (allows animated GIFs)

export function BackgroundUploader({
  value,
  onChange,
  locked = false,
}: {
  value: string
  onChange: (nextUrl: string) => void
  locked?: boolean
}) {
  const { inputRef, uploading, handleFile, openPicker } = useImageUpload({
    purpose: "background",
    maxBytes: MAX_BG_BYTES,
    label: "Background image",
    successMessage: "Background uploaded! Click Save changes to apply.",
    allowedTypes: ALLOWED_BG_IMAGE_TYPES,
    onUploaded: onChange,
  })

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
          Supports live animated GIFs · JPEG, PNG, WebP, or GIF · Max 10 MB
        </p>
      </div>

      <input
        ref={inputRef}
        type="file"
        accept={ALLOWED_BG_IMAGE_ACCEPT}
        className="hidden"
        onChange={(e) => {
          const file = e.target.files?.[0]
          if (file) void handleFile(file)
        }}
      />
      <div className="flex shrink-0 items-center gap-2">
        {locked && !value ? (
          <Link
            href="/pricing"
            className="inline-flex h-8 items-center gap-1.5 rounded-lg border border-amber-500/40 bg-amber-500/10 px-3 text-xs font-medium text-amber-700 transition hover:bg-amber-500/15 dark:text-amber-300"
          >
            <Lock className="h-3.5 w-3.5" />
            <span>Upgrade</span>
          </Link>
        ) : (
          <button
            type="button"
            disabled={uploading || locked}
            onClick={openPicker}
            className="inline-flex h-8 items-center gap-1.5 rounded-lg border border-border bg-background px-3 text-xs font-medium shadow-xs transition hover:bg-accent disabled:opacity-60"
          >
            {uploading ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : null}
            <span>{uploading ? "Uploading…" : value ? "Change" : "Upload"}</span>
          </button>
        )}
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
