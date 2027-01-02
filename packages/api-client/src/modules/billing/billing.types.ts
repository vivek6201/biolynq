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
  coupon_code?: string;
}

export interface CheckoutResult {
  order_id: string;
  provider: string;
  provider_order_id: string;
  plan_slug: string;
  duration_months: BillingDurationMonths;
  amount_paise: number;
  discount_paise: number;
  coupon_code?: string;
  currency: string;
  status: PaymentStatus;
  client_payload: Record<string, unknown>;
}

export interface PaymentSummary {
  id: string;
  plan_slug: string;
  duration_months: number;
  amount_paise: number;
  discount_paise: number;
  coupon_code?: string;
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

export type CouponKind = "discount" | "voucher";
export type DiscountType = "percent" | "fixed_inr";

export interface CouponRecord {
  id: string;
  code: string;
  description: string;
  kind: CouponKind;
  discount_type?: DiscountType;
  discount_value: number;
  max_discount_inr?: number;
  min_order_inr: number;
  grant_plan_slug?: string;
  grant_duration_months?: number;
  applicable_plans: string[];
  applicable_durations: number[];
  max_redemptions?: number;
  used_count: number;
  per_user_limit: number;
  first_purchase_only: boolean;
  starts_at?: string;
  expires_at?: string;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export interface CouponValidationResult {
  code: string;
  label: string;
  original_paise: number;
  discount_paise: number;
  final_paise: number;
  currency: string;
}

export interface RedeemVoucherResult {
  code: string;
  plan: string;
  plan_expires_at: string;
}

export interface MyVoucherRedemption {
  id: string;
  code: string;
  grant_plan_slug: string;
  grant_duration_months: number;
  redeemed_at: string;
}

export interface AdminCouponsResponse {
  items: CouponRecord[];
  total: number;
  page: number;
  page_size: number;
}

export interface CouponRedemptionRow {
  id: string;
  coupon_id: string;
  user_id: string;
  user_email: string;
  payment_id?: string;
  discount_paise: number;
  redeemed_at: string;
}

export interface CreateCouponInput {
  code: string;
  description?: string;
  kind: CouponKind;
  discount_type?: DiscountType;
  discount_value?: number;
  max_discount_inr?: number;
  min_order_inr?: number;
  grant_plan_slug?: string;
  grant_duration_months?: number;
  applicable_plans?: string[];
  applicable_durations?: number[];
  max_redemptions?: number;
  per_user_limit?: number;
  first_purchase_only?: boolean;
  starts_at?: string;
  expires_at?: string;
  is_active?: boolean;
}

export interface UpdateCouponInput {
  description?: string;
  discount_type?: DiscountType;
  discount_value?: number;
  max_discount_inr?: number;
  min_order_inr?: number;
  applicable_plans?: string[];
  applicable_durations?: number[];
  max_redemptions?: number;
  per_user_limit?: number;
  first_purchase_only?: boolean;
  starts_at?: string;
  expires_at?: string;
  is_active?: boolean;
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
