import { ApiError } from "./errors";
import type { APIResponse, ErrorDetail } from "./types";

export type BioLynqClientConfig = {
  /** Base API origin without trailing slash (e.g. "https://api.biolynq.app"). */
  baseUrl: string;
  /**
   * Credential mode for fetch. Defaults to "include" for browser HttpOnly cookies.
   * On React Native, typically set to "omit" and provide `getToken`.
   */
  credentials?: RequestCredentials;
  /** Optional token provider for Bearer auth (React Native / mobile / CLI). */
  getToken?: () =>
    | string
    | null
    | undefined
    | Promise<string | null | undefined>;
  /** Optional extra headers per request (e.g. forwarding cookies in Next.js SSR). */
  getHeaders?: () =>
    | Record<string, string | undefined>
    | Promise<Record<string, string | undefined>>;
  /** Called whenever the API responds with 401 Unauthorized. */
  onUnauthorized?: (error: ApiError) => void;
  /** Request timeout in milliseconds (default: 15000). */
  timeoutMs?: number;
  /** Custom fetch implementation for testing or non-standard runtimes. */
  fetchImpl?: typeof fetch;
};

export type RequestOptions = {
  query?: Record<string, string | number | boolean | undefined | null>;
  body?: unknown;
  headers?: Record<string, string | undefined>;
  signal?: AbortSignal;
};

export class HttpClient {
  private readonly baseUrl: string;
  private readonly credentials: RequestCredentials;
  private readonly getToken?: BioLynqClientConfig["getToken"];
  private readonly getHeaders?: BioLynqClientConfig["getHeaders"];
  private readonly onUnauthorized?: BioLynqClientConfig["onUnauthorized"];
  private readonly timeoutMs: number;
  private readonly fetchImpl: typeof fetch;

  constructor(config: BioLynqClientConfig) {
    this.baseUrl = config.baseUrl.replace(/\/+$/, "");
    this.credentials = config.credentials ?? "include";
    this.getToken = config.getToken;
    this.getHeaders = config.getHeaders;
    this.onUnauthorized = config.onUnauthorized;
    this.timeoutMs = config.timeoutMs ?? 15_000;
    this.fetchImpl = config.fetchImpl ?? ((input, init) => fetch(input, init));
  }

  async request<T>(
    method: "GET" | "POST" | "PUT" | "PATCH" | "DELETE",
    path: string,
    options: RequestOptions = {},
  ): Promise<T> {
    const url = this.buildUrl(path, options.query);
    const headers: Record<string, string> = {
      Accept: "application/json",
    };

    if (options.body !== undefined) {
      headers["Content-Type"] = "application/json";
    }

    if (this.getHeaders) {
      const extra = await this.getHeaders();
      for (const [k, v] of Object.entries(extra)) {
        if (v !== undefined) headers[k] = v;
      }
    }

    if (this.getToken) {
      const token = await this.getToken();
      if (token) {
        headers["Authorization"] = `Bearer ${token}`;
      }
    }

    if (options.headers) {
      for (const [k, v] of Object.entries(options.headers)) {
        if (v !== undefined) headers[k] = v;
      }
    }

    const controller = new AbortController();
    const timeoutId =
      this.timeoutMs > 0
        ? setTimeout(() => controller.abort(), this.timeoutMs)
        : undefined;

    if (options.signal) {
      if (options.signal.aborted) {
        controller.abort();
      } else {
        options.signal.addEventListener("abort", () => controller.abort(), {
          once: true,
        });
      }
    }

    let response: Response;
    try {
      response = await this.fetchImpl(url, {
        method,
        headers,
        credentials: this.credentials,
        body:
          options.body !== undefined ? JSON.stringify(options.body) : undefined,
        signal: controller.signal,
      });
    } catch (err) {
      const isAbort = err instanceof Error && err.name === "AbortError";
      throw new ApiError({
        status: 0,
        code: isAbort ? "TIMEOUT" : "NETWORK_ERROR",
        message: isAbort
          ? "Request timed out or was cancelled"
          : "Network request failed",
      });
    } finally {
      if (timeoutId !== undefined) clearTimeout(timeoutId);
    }

    const envelope = (await response
      .json()
      .catch(() => null)) as APIResponse<T> | null;

    if (!response.ok || !envelope || !envelope.success) {
      const errDetail: ErrorDetail | undefined =
        envelope?.error && typeof envelope.error === "object"
          ? (envelope.error as ErrorDetail)
          : undefined;

      const apiErr = new ApiError({
        status: response.status,
        code:
          errDetail?.code ?? (response.ok ? "INVALID_RESPONSE" : "HTTP_ERROR"),
        message:
          errDetail?.message ?? `Request failed with status ${response.status}`,
        details: errDetail?.details,
        responseId: envelope?.response_id,
      });

      if (response.status === 401 && this.onUnauthorized) {
        this.onUnauthorized(apiErr);
      }

      throw apiErr;
    }

    return envelope.data;
  }

  get<T>(path: string, options?: Omit<RequestOptions, "body">) {
    return this.request<T>("GET", path, options);
  }

  post<T>(path: string, body?: unknown, options?: Omit<RequestOptions, "body">) {
    return this.request<T>("POST", path, { ...options, body });
  }

  patch<T>(path: string, body?: unknown, options?: Omit<RequestOptions, "body">) {
    return this.request<T>("PATCH", path, { ...options, body });
  }

  delete<T>(path: string, options?: Omit<RequestOptions, "body">) {
    return this.request<T>("DELETE", path, options);
  }

  private buildUrl(path: string, query?: RequestOptions["query"]): string {
    const normalizedPath = path.startsWith("/") ? path : `/${path}`;
    const full = `${this.baseUrl}${normalizedPath}`;
    if (!query) return full;

    const params = new URLSearchParams();
    for (const [key, value] of Object.entries(query)) {
      if (value !== undefined && value !== null && value !== "") {
        params.set(key, String(value));
      }
    }
    const qs = params.toString();
    return qs ? `${full}?${qs}` : full;
  }
}
