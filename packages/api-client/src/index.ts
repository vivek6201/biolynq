import {
  HttpClient,
  type BioLynqClientConfig,
  type RequestOptions,
} from "./core/client";
import { ApiError } from "./core/errors";
import { createAdminModule } from "./modules/admin/admin.api";
import { createAdminAuthModule } from "./modules/admin-auth/admin-auth.api";
import { createAnalyticsModule } from "./modules/analytics/analytics.api";
import { createAuthModule } from "./modules/auth/auth.api";
import { createBillingModule } from "./modules/billing/billing.api";
import { createLinksModule } from "./modules/links/links.api";
import { createPlansModule } from "./modules/plans/plans.api";
import { createProfileModule } from "./modules/profile/profile.api";
import { createShortenerModule } from "./modules/shortener/shortener.api";
import { createUploadsModule } from "./modules/uploads/uploads.api";

/**
 * Creates a platform-agnostic, type-safe BioLynq API SDK instance.
 *
 * Works in Next.js (browser & SSR), React Native (iOS/Android), Bun, and Node.
 */
export function createBioLynqClient(config: BioLynqClientConfig) {
  const http = new HttpClient(config);
  const normalizedBaseUrl = config.baseUrl.replace(/\/+$/, "");

  return {
    health: {
      live: (signal?: AbortSignal) =>
        http.get<{ status: string }>("/healthz", { signal }),
      ready: (signal?: AbortSignal) =>
        http.get<{ status: string }>("/readyz", { signal }),
    },
    auth: createAuthModule(http),
    billing: createBillingModule(http),
    admin: createAdminModule(http),
    adminAuth: createAdminAuthModule(http),
    profile: createProfileModule(http),
    links: createLinksModule(http),
    plans: createPlansModule(http),
    shortener: createShortenerModule(http),
    analytics: createAnalyticsModule(http),
    uploads: createUploadsModule(http),
    /** Build a tracked redirect URL for outbound short-link or bio-link clicks. */
    redirectUrl: {
      short: (code: string) =>
        `${normalizedBaseUrl}/s/${encodeURIComponent(code)}`,
      bioLink: (linkId: string) =>
        `${normalizedBaseUrl}/l/${encodeURIComponent(linkId)}`,
    },
    /** Escape hatch for custom or future endpoints not yet wrapped. */
    request: <T>(
      method: "GET" | "POST" | "PUT" | "PATCH" | "DELETE",
      path: string,
      options?: RequestOptions,
    ) => http.request<T>(method, path, options),
  };
}

export type BioLynqClient = ReturnType<typeof createBioLynqClient>;

export { ApiError, type BioLynqClientConfig, type RequestOptions };
export * from "./core/types";
export * from "./core/validation";
export * from "./modules/auth/auth.types";
export * from "./modules/auth/auth.schemas";
export * from "./modules/billing/billing.types";
export * from "./modules/admin/admin.types";
export * from "./modules/admin-auth/admin-auth.types";
export * from "./modules/profile/profile.types";
export * from "./modules/profile/profile.schemas";
export * from "./modules/links/links.types";
export * from "./modules/links/links.schemas";
export * from "./modules/shortener/shortener.types";
export * from "./modules/shortener/shortener.schemas";
export * from "./modules/analytics/analytics.types";
export * from "./modules/uploads/uploads.types";
