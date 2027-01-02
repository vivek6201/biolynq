import type { HttpClient } from "../../core/client";
import type {
  AdminPaymentItem,
  AdminPaymentsFilter,
  AdminPaymentsResponse,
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

    adminListPayments: (
      filter: AdminPaymentsFilter = {},
      signal?: AbortSignal,
    ) =>
      http.get<AdminPaymentsResponse>("/v1/admin/payments", {
        query: {
          status: filter.status,
          provider: filter.provider,
          search: filter.search,
          page: filter.page,
          page_size: filter.page_size,
        },
        signal,
      }),

    adminReconcilePayment: (paymentId: string, signal?: AbortSignal) =>
      http.post<AdminPaymentItem>(
        `/v1/admin/payments/${encodeURIComponent(paymentId)}/reconcile`,
        undefined,
        { signal },
      ),

    adminMarkRefunded: (
      paymentId: string,
      input: { reason: string; revert_to_free: boolean },
      signal?: AbortSignal,
    ) =>
      http.post<PaymentSummary>(
        `/v1/admin/payments/${encodeURIComponent(paymentId)}/mark-refunded`,
        input,
        { signal },
      ),
  };
}
