import type { HttpClient } from "../../core/client";
import type {
  AliasAvailability,
  CreateShortLinkInput,
  ShortLink,
  UpdateShortLinkInput,
} from "./shortener.types";

export function createShortenerModule(http: HttpClient) {
  return {
    checkAlias: (code: string, signal?: AbortSignal) =>
      http.get<AliasAvailability>("/v1/s/check-alias", {
        query: { code },
        signal,
      }),

    list: (signal?: AbortSignal) => http.get<ShortLink[]>("/v1/s", { signal }),

    create: (input: CreateShortLinkInput, signal?: AbortSignal) =>
      http.post<ShortLink>("/v1/s", input, { signal }),

    update: (id: string, input: UpdateShortLinkInput, signal?: AbortSignal) =>
      http.patch<ShortLink>(`/v1/s/${encodeURIComponent(id)}`, input, {
        signal,
      }),

    remove: (id: string, signal?: AbortSignal) =>
      http.delete<{ deleted: boolean }>(`/v1/s/${encodeURIComponent(id)}`, {
        signal,
      }),
  };
}
