-- Create "account_deletion_events" table
CREATE TABLE "account_deletion_events" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "user_id" uuid NOT NULL,
  "confirmation_method" character varying(32) NOT NULL DEFAULT 'typed_delete',
  "reason" character varying(500) NOT NULL DEFAULT '',
  "ip_address" character varying(45) NOT NULL DEFAULT '',
  "user_agent" text NOT NULL DEFAULT '',
  "confirmed_at" timestamptz NOT NULL,
  PRIMARY KEY ("id")
);
-- Create index "idx_account_deletion_events_user_id" to table: "account_deletion_events"
CREATE INDEX "idx_account_deletion_events_user_id" ON "account_deletion_events" ("user_id");
