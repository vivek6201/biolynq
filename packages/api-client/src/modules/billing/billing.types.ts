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
