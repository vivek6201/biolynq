import type { HttpClient } from "../../core/client";
import type {
  BioLink,
  CreateBioLinkInput,
  ReorderLinksInput,
  UpdateBioLinkInput,
} from "./links.types";

export function createLinksModule(http: HttpClient) {
  return {
    list: (signal?: AbortSignal) =>
      http.get<BioLink[]>("/v1/links", { signal }),

    create: (input: CreateBioLinkInput, signal?: AbortSignal) =>
      http.post<BioLink>("/v1/links", input, { signal }),

    update: (id: string, input: UpdateBioLinkInput, signal?: AbortSignal) =>
      http.patch<BioLink>(`/v1/links/${encodeURIComponent(id)}`, input, {
        signal,
      }),

    remove: (id: string, signal?: AbortSignal) =>
      http.delete<{ deleted: boolean }>(`/v1/links/${encodeURIComponent(id)}`, {
        signal,
      }),

    reorder: (input: ReorderLinksInput, signal?: AbortSignal) =>
      http.patch<{ reordered: boolean }>("/v1/links/reorder", input, {
        signal,
      }),
  };
}
