"use client"

import { ImagePlus, Loader2, Trash2 } from "lucide-react"

import {
  ALLOWED_IMAGE_ACCEPT,
  useImageUpload,
} from "@/hooks/use-image-upload"

const MAX_THUMBNAIL_BYTES = 2 * 1024 * 1024 // 2 MB

export function ThumbnailUploader({
  value,
  onChange,
}: {
  value: string
  onChange: (nextUrl: string) => void
}) {
  const { inputRef, uploading, handleFile, openPicker } = useImageUpload({
    purpose: "thumbnail",
    maxBytes: MAX_THUMBNAIL_BYTES,
    label: "Thumbnail",
    successMessage: "Thumbnail uploaded!",
    onUploaded: onChange,
  })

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
        accept={ALLOWED_IMAGE_ACCEPT}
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
          onClick={openPicker}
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
