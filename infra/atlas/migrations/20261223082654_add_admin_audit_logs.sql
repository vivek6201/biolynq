-- Create "admin_audit_logs" table
CREATE TABLE "admin_audit_logs" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "admin_id" uuid NOT NULL,
  "action" character varying(64) NOT NULL,
  "target_type" character varying(48) NOT NULL,
  "target_id" uuid NOT NULL,
  "reason" text NOT NULL DEFAULT '',
  "metadata" jsonb NOT NULL DEFAULT '{}',
  "ip_address" character varying(45) NOT NULL DEFAULT '',
  "user_agent" text NOT NULL DEFAULT '',
  "created_at" timestamptz NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_admins_audit_logs" FOREIGN KEY ("admin_id") REFERENCES "admins" ("id") ON UPDATE NO ACTION ON DELETE RESTRICT
);
-- Create index "idx_admin_audit_logs_action" to table: "admin_audit_logs"
CREATE INDEX "idx_admin_audit_logs_action" ON "admin_audit_logs" ("action");
-- Create index "idx_admin_audit_logs_admin_id" to table: "admin_audit_logs"
CREATE INDEX "idx_admin_audit_logs_admin_id" ON "admin_audit_logs" ("admin_id");
-- Create index "idx_admin_audit_logs_created_at" to table: "admin_audit_logs"
CREATE INDEX "idx_admin_audit_logs_created_at" ON "admin_audit_logs" ("created_at");
-- Create index "idx_audit_target" to table: "admin_audit_logs"
CREATE INDEX "idx_audit_target" ON "admin_audit_logs" ("target_type", "target_id");
