-- Add sequence and unique invoice_number column for paid orders
CREATE SEQUENCE IF NOT EXISTS "payment_invoice_seq" START 1;

ALTER TABLE "payments"
  ADD COLUMN "invoice_number" character varying(40) NULL;

CREATE UNIQUE INDEX "idx_payments_invoice_number"
  ON "payments" ("invoice_number")
  WHERE "invoice_number" IS NOT NULL;
