-- Create "coupons" table (handles both checkout discounts and direct plan vouchers)
CREATE TABLE "coupons" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "code" character varying(40) NOT NULL,
  "description" character varying(300) NOT NULL DEFAULT '',
  "kind" character varying(16) NOT NULL,
  "discount_type" character varying(16) NULL,
  "discount_value" integer NOT NULL DEFAULT 0,
  "max_discount_inr" integer NULL,
  "min_order_inr" integer NOT NULL DEFAULT 0,
  "grant_plan_slug" character varying(64) NULL,
  "grant_duration_months" integer NULL,
  "applicable_plans" jsonb NOT NULL DEFAULT '[]'::jsonb,
  "applicable_durations" jsonb NOT NULL DEFAULT '[]'::jsonb,
  "max_redemptions" integer NULL,
  "used_count" integer NOT NULL DEFAULT 0,
  "per_user_limit" integer NOT NULL DEFAULT 1,
  "first_purchase_only" boolean NOT NULL DEFAULT false,
  "starts_at" timestamptz NULL,
  "expires_at" timestamptz NULL,
  "is_active" boolean NOT NULL DEFAULT true,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  "updated_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("id")
);
CREATE UNIQUE INDEX "idx_coupons_code" ON "coupons" ("code");
CREATE INDEX "idx_coupons_kind" ON "coupons" ("kind");
CREATE INDEX "idx_coupons_is_active" ON "coupons" ("is_active");

-- Create "coupon_redemptions" immutable ledger table
CREATE TABLE "coupon_redemptions" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "coupon_id" uuid NOT NULL,
  "user_id" uuid NOT NULL,
  "payment_id" uuid NULL,
  "discount_paise" integer NOT NULL DEFAULT 0,
  "redeemed_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_coupon_redemptions_coupon" FOREIGN KEY ("coupon_id") REFERENCES "coupons" ("id") ON DELETE RESTRICT,
  CONSTRAINT "fk_coupon_redemptions_user" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON DELETE RESTRICT,
  CONSTRAINT "fk_coupon_redemptions_payment" FOREIGN KEY ("payment_id") REFERENCES "payments" ("id") ON DELETE SET NULL
);
CREATE INDEX "idx_coupon_redemptions_coupon_user" ON "coupon_redemptions" ("coupon_id", "user_id");
CREATE INDEX "idx_coupon_redemptions_user_redeemed" ON "coupon_redemptions" ("user_id", "redeemed_at" DESC);

-- Track applied coupon & discount on "payments"
ALTER TABLE "payments"
  ADD COLUMN "coupon_code" character varying(40) NULL,
  ADD COLUMN "discount_paise" integer NOT NULL DEFAULT 0;
