-- Modify "bio_links" table
ALTER TABLE "bio_links" ADD COLUMN "short_link_id" uuid NULL, ADD CONSTRAINT "fk_bio_links_short_link" FOREIGN KEY ("short_link_id") REFERENCES "short_links" ("id") ON UPDATE NO ACTION ON DELETE SET NULL;
-- Create index "idx_bio_links_short_link_id" to table: "bio_links"
CREATE UNIQUE INDEX "idx_bio_links_short_link_id" ON "bio_links" ("short_link_id");
