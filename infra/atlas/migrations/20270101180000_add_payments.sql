-- Create "payments" table for pluggable INR plan purchases
CREATE TABLE "payments" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "user_id" uuid NOT NULL,
  "plan_id" uuid NOT NULL,
  "plan_slug" character varying(64) NOT NULL,
  "duration_months" integer NOT NULL,
  "amount_paise" integer NOT NULL,
  "currency" character varying(3) NOT NULL DEFAULT 'INR',
  "status" character varying(24) NOT NULL DEFAULT 'pending',
  "provider" character varying(32) NOT NULL,
  "provider_order_id" character varying(128) NULL,
  "provider_payment_id" character varying(128) NULL,
  "provider_event_id" character varying(128) NULL,
  "failure_reason" character varying(300) NOT NULL DEFAULT '',
  "paid_at" timestamptz NULL,
  "plan_expires_at" timestamptz NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  "updated_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_payments_user" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON DELETE RESTRICT,
  CONSTRAINT "fk_payments_plan" FOREIGN KEY ("plan_id") REFERENCES "plans" ("id") ON DELETE RESTRICT
);

CREATE UNIQUE INDEX "idx_payments_provider_order"
  ON "payments" ("provider", "provider_order_id")
  WHERE "provider_order_id" IS NOT NULL;
CREATE INDEX "idx_payments_user_created" ON "payments" ("user_id", "created_at" DESC);
CREATE INDEX "idx_payments_status" ON "payments" ("status");
