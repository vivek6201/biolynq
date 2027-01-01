import type { HttpClient } from "../../core/client";
import type { PlanRecord } from "../admin/admin.types";

export function createPlansModule(http: HttpClient) {
  return {
    listPublic: (signal?: AbortSignal) =>
      http.get<PlanRecord[]>("/v1/public/plans", { signal }),
  };
}
