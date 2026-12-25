-- Modify "bio_links" table
ALTER TABLE "bio_links" ADD COLUMN "is_pinned" boolean NOT NULL DEFAULT false;
-- Create index "idx_bio_links_is_pinned" to table: "bio_links"
CREATE INDEX "idx_bio_links_is_pinned" ON "bio_links" ("is_pinned");
