import type { HttpClient } from "../../core/client";
import type {
  PresignUploadInput,
  PresignUploadResponse,
} from "./uploads.types";

export function createUploadsModule(http: HttpClient) {
  return {
    /** Request a short-lived signed PUT URL for direct browser/mobile uploads to S3/R2/MinIO. */
    presign: (input: PresignUploadInput, signal?: AbortSignal) =>
      http.post<PresignUploadResponse>("/v1/uploads/presign", input, {
        signal,
      }),
  };
}
