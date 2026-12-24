-- Modify "admins" table
ALTER TABLE "admins" ADD COLUMN "deleted_at" timestamptz NULL;
-- Create index "idx_admins_deleted_at" to table: "admins"
CREATE INDEX "idx_admins_deleted_at" ON "admins" ("deleted_at");
-- Modify "bio_links" table
ALTER TABLE "bio_links" ADD COLUMN "deleted_at" timestamptz NULL;
-- Create index "idx_bio_links_deleted_at" to table: "bio_links"
CREATE INDEX "idx_bio_links_deleted_at" ON "bio_links" ("deleted_at");
-- Modify "profiles" table
ALTER TABLE "profiles" ADD COLUMN "deleted_at" timestamptz NULL;
-- Create index "idx_profiles_deleted_at" to table: "profiles"
CREATE INDEX "idx_profiles_deleted_at" ON "profiles" ("deleted_at");
-- Modify "short_links" table
ALTER TABLE "short_links" ADD COLUMN "deleted_at" timestamptz NULL;
-- Create index "idx_short_links_deleted_at" to table: "short_links"
CREATE INDEX "idx_short_links_deleted_at" ON "short_links" ("deleted_at");
