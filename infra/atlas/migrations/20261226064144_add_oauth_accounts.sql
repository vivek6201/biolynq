-- Create "o_auth_accounts" table
CREATE TABLE "o_auth_accounts" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "user_id" uuid NOT NULL,
  "provider" character varying(32) NOT NULL,
  "provider_user_id" character varying(191) NOT NULL,
  "email" character varying(255) NOT NULL DEFAULT '',
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  PRIMARY KEY ("id")
);
-- Create index "idx_o_auth_accounts_user_id" to table: "o_auth_accounts"
CREATE INDEX "idx_o_auth_accounts_user_id" ON "o_auth_accounts" ("user_id");
-- Create index "idx_oauth_provider_uid" to table: "o_auth_accounts"
CREATE UNIQUE INDEX "idx_oauth_provider_uid" ON "o_auth_accounts" ("provider", "provider_user_id");
