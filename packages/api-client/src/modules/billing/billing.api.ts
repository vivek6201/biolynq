import type { HttpClient } from "../../core/client";
import type {
  AdminCouponsResponse,
  AdminPaymentItem,
  AdminPaymentsFilter,
  AdminPaymentsResponse,
  CheckoutResult,
  CouponRecord,
  CouponRedemptionRow,
  CouponValidationResult,
  CreateCheckoutInput,
  CreateCouponInput,
  MyVoucherRedemption,
  PaymentSummary,
  RedeemVoucherResult,
  UpdateCouponInput,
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

    validateCoupon: (
      input: { code: string; plan_slug: string; duration_months: 1 | 6 | 12 },
      signal?: AbortSignal,
    ) =>
      http.post<CouponValidationResult>("/v1/billing/coupons/validate", input, {
        signal,
      }),

    redeemVoucher: (code: string, signal?: AbortSignal) =>
      http.post<RedeemVoucherResult>(
        "/v1/billing/vouchers/redeem",
        { code },
        { signal },
      ),

    listMyVouchers: (limit = 25, signal?: AbortSignal) =>
      http
        .get<{ items: MyVoucherRedemption[] }>("/v1/billing/vouchers", {
          query: { limit },
          signal,
        })
        .then((res) => res.items ?? []),

    adminListCoupons: (
      filter: { kind?: string; status?: string; search?: string; page?: number; page_size?: number } = {},
      signal?: AbortSignal,
    ) =>
      http.get<AdminCouponsResponse>("/v1/admin/coupons", {
        query: filter,
        signal,
      }),

    adminCreateCoupon: (input: CreateCouponInput, signal?: AbortSignal) =>
      http.post<CouponRecord>("/v1/admin/coupons", input, { signal }),

    adminUpdateCoupon: (
      couponId: string,
      input: UpdateCouponInput,
      signal?: AbortSignal,
    ) =>
      http.patch<CouponRecord>(
        `/v1/admin/coupons/${encodeURIComponent(couponId)}`,
        input,
        { signal },
      ),

    adminSetCouponStatus: (
      couponId: string,
      isActive: boolean,
      signal?: AbortSignal,
    ) =>
      http.patch<CouponRecord>(
        `/v1/admin/coupons/${encodeURIComponent(couponId)}/status`,
        { is_active: isActive },
        { signal },
      ),

    adminListCouponRedemptions: (couponId: string, signal?: AbortSignal) =>
      http
        .get<{ items: CouponRedemptionRow[] }>(
          `/v1/admin/coupons/${encodeURIComponent(couponId)}/redemptions`,
          { signal },
        )
        .then((res) => res.items ?? []),
  };
}
