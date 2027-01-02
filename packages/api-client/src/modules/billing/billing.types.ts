export type PaymentStatus =
  | "pending"
  | "paid"
  | "failed"
  | "refunded"
  | "expired";

export type BillingDurationMonths = 1 | 6 | 12;

export interface CreateCheckoutInput {
  plan_slug: string;
  duration_months: BillingDurationMonths;
}

export interface CheckoutResult {
  order_id: string;
  provider: string;
  provider_order_id: string;
  plan_slug: string;
  duration_months: BillingDurationMonths;
  amount_paise: number;
  currency: string;
  status: PaymentStatus;
  client_payload: Record<string, unknown>;
}

export interface PaymentSummary {
  id: string;
  plan_slug: string;
  duration_months: number;
  amount_paise: number;
  currency: string;
  status: PaymentStatus;
  provider: string;
  provider_order_id?: string;
  provider_payment_id?: string;
  invoice_number?: string;
  failure_reason?: string;
  paid_at?: string;
  plan_expires_at?: string;
  created_at: string;
}

export interface AdminPaymentItem extends PaymentSummary {
  user_id: string;
  user_email: string;
}

export interface AdminPaymentStats {
  total_revenue_paise: number;
  paid_count: number;
  pending_count: number;
  failed_count: number;
  refunded_count: number;
}

export interface AdminPaymentsFilter {
  status?: string;
  provider?: string;
  search?: string;
  page?: number;
  page_size?: number;
}

export interface AdminPaymentsResponse {
  items: AdminPaymentItem[];
  total: number;
  page: number;
  page_size: number;
  stats: AdminPaymentStats;
}
