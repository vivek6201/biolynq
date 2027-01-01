-- Modify "users" table to record a generic reason for the current account status
ALTER TABLE "users"
  ADD COLUMN "status_reason" character varying(500) NULL;
