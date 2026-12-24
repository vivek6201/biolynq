/**
 * Typed error thrown for any non-2xx or envelope-level failure from the BioLynq API.
 */
export class ApiError extends Error {
  readonly status: number;
  readonly code?: string;
  readonly details?: unknown;
  readonly responseId?: string;

  constructor(params: {
    status: number;
    message: string;
    code?: string;
    details?: unknown;
    responseId?: string;
  }) {
    super(params.message);
    this.name = "ApiError";
    this.status = params.status;
    this.code = params.code;
    this.details = params.details;
    this.responseId = params.responseId;
  }
}
