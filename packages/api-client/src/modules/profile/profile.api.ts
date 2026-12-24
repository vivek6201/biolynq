import type { HttpClient } from "../../core/client";
import type {
  Profile,
  PublicProfile,
  UpdateProfileInput,
} from "./profile.types";

export function createProfileModule(http: HttpClient) {
  return {
    getMe: (signal?: AbortSignal) =>
      http.get<Profile>("/v1/profile", { signal }),

    updateMe: (input: UpdateProfileInput, signal?: AbortSignal) =>
      http.patch<Profile>("/v1/profile", input, { signal }),

    getPublic: (username: string, signal?: AbortSignal) =>
      http.get<PublicProfile>(
        `/v1/public/profiles/${encodeURIComponent(username)}`,
        { signal },
      ),
  };
}
