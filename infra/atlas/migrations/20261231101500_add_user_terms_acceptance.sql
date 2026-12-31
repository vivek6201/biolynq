-- Modify "users" table
ALTER TABLE "users"
  ADD COLUMN "terms_accepted_at" timestamptz NULL,
  ADD COLUMN "terms_version" character varying(32) NOT NULL DEFAULT '';
