-- Drop index "idx_profiles_handle" from table: "profiles"
DROP INDEX "idx_profiles_handle";
-- Rename a column from "handle" to "username"
ALTER TABLE "profiles" RENAME COLUMN "handle" TO "username";
-- Create index "idx_profiles_username" to table: "profiles"
CREATE UNIQUE INDEX "idx_profiles_username" ON "profiles" ("username");
-- Drop "admin_audit_logs" table
DROP TABLE "admin_audit_logs";
