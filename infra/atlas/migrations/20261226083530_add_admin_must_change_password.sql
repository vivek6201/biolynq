-- Modify "admins" table
ALTER TABLE "admins" ADD COLUMN "must_change_password" boolean NOT NULL DEFAULT false;
