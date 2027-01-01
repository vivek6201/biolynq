import type { HttpClient } from "../../core/client";
import type {
  CheckoutResult,
  CreateCheckoutInput,
  PaymentSummary,
} from "./billing.types";

export function createBillingModule(http: HttpClient) {
  return {
    createCheckout: (input: CreateCheckoutInput, signal?: AbortSignal) =>
      http.post<CheckoutResult>("/v1/billing/checkout", input, { signal }),

    getOrder: (orderId: string, signal?: AbortSignal) =>
      http.get<PaymentSummary>(
        `/v1/billing/orders/${encodeURIComponent(orderId)}`,
        { signal },
      ),

    listPayments: (limit = 25, signal?: AbortSignal) =>
      http
        .get<{ items: PaymentSummary[] }>("/v1/billing/payments", {
          query: { limit },
          signal,
        })
        .then((res) => res.items ?? []),
  };
}
