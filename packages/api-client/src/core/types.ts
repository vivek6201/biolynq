export type JsonValue =
  | string
  | number
  | boolean
  | null
  | JsonValue[]
  | { [key: string]: JsonValue };

export type JsonObject = { [key: string]: JsonValue };

export interface ErrorDetail {
  code?: string;
  message: string;
  details?: unknown;
}

export interface APIResponse<T> {
  success: boolean;
  data: T;
  error?: ErrorDetail | string | null;
  response_id: string;
}
