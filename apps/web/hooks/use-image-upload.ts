"use client"

import * as React from "react"
import {
  ApiError,
  type AllowedImageMime,
  type UploadPurpose,
} from "@workspace/api-client"
import { toast } from "sonner"

import { api } from "@/lib/api"

export const ALLOWED_IMAGE_TYPES: AllowedImageMime[] = [
  "image/jpeg",
  "image/png",
  "image/webp",
]

export const ALLOWED_BG_IMAGE_TYPES: AllowedImageMime[] = [
  ...ALLOWED_IMAGE_TYPES,
  "image/gif",
]

export const ALLOWED_IMAGE_ACCEPT = ALLOWED_IMAGE_TYPES.join(",")
export const ALLOWED_BG_IMAGE_ACCEPT = ALLOWED_BG_IMAGE_TYPES.join(",")

interface UseImageUploadOptions {
  purpose: UploadPurpose
  maxBytes: number
  label: string
  successMessage: string
  allowedTypes?: AllowedImageMime[]
  onUploaded: (publicUrl: string) => void
}

/**
 * Shared presigned S3/R2 image upload flow:
 * validates MIME type & size, requests a presigned PUT URL, uploads the file,
 * resets the file input, and reports status via toast.
 */
export function useImageUpload({
  purpose,
  maxBytes,
  label,
  successMessage,
  allowedTypes = ALLOWED_IMAGE_TYPES,
  onUploaded,
}: UseImageUploadOptions) {
  const inputRef = React.useRef<HTMLInputElement>(null)
  const [uploading, setUploading] = React.useState(false)

  const handleFile = React.useCallback(
    async (file: File) => {
      if (!allowedTypes.includes(file.type as AllowedImageMime)) {
        const supportsGif = allowedTypes.includes("image/gif")
        toast.error(
          supportsGif
            ? "Please choose a JPEG, PNG, WebP, or GIF image."
            : "Please choose a JPEG, PNG, or WebP image.",
        )
        return
      }
      if (file.size > maxBytes) {
        const maxMb = Math.round(maxBytes / (1024 * 1024))
        toast.error(`${label} must be ${maxMb} MB or smaller.`)
        return
      }

      setUploading(true)
      try {
        const presigned = await api.uploads.presign({
          content_type: file.type as AllowedImageMime,
          size_bytes: file.size,
          purpose,
        })

        const putRes = await fetch(presigned.upload_url, {
          method: "PUT",
          headers: { "Content-Type": presigned.content_type },
          body: file,
        })

        if (!putRes.ok) {
          throw new Error(`Upload failed (${putRes.status})`)
        }

        onUploaded(presigned.public_url)
        toast.success(successMessage)
      } catch (err) {
        toast.error(
          err instanceof ApiError
            ? err.message
            : "Could not upload image. Please try again.",
        )
      } finally {
        setUploading(false)
        if (inputRef.current) inputRef.current.value = ""
      }
    },
    [purpose, maxBytes, label, successMessage, allowedTypes, onUploaded],
  )

  const openPicker = React.useCallback(() => {
    inputRef.current?.click()
  }, [])

  return { inputRef, uploading, handleFile, openPicker }
}
