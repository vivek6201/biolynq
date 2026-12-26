export type UploadPurpose = "avatar" | "thumbnail" | "background";

export type AllowedImageMime =
  | "image/jpeg"
  | "image/png"
  | "image/webp"
  | "image/gif";

export interface PresignUploadInput {
  content_type: AllowedImageMime;
  size_bytes: number;
  purpose: UploadPurpose;
}

export interface PresignUploadResponse {
  upload_url: string;
  public_url: string;
  key: string;
  content_type: AllowedImageMime;
  expires_in_seconds: number;
}
