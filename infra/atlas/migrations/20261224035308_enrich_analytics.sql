-- Drop index "idx_click_events_owner_user_id" from table: "click_events"
DROP INDEX "idx_click_events_owner_user_id";
-- Modify "click_events" table
ALTER TABLE "click_events" ADD COLUMN "region" character varying(120) NOT NULL DEFAULT '', ADD COLUMN "utm_source" character varying(120) NOT NULL DEFAULT '', ADD COLUMN "utm_medium" character varying(120) NOT NULL DEFAULT '', ADD COLUMN "utm_campaign" character varying(120) NOT NULL DEFAULT '';
-- Create index "idx_click_occurred_at" to table: "click_events"
CREATE INDEX "idx_click_occurred_at" ON "click_events" ("occurred_at");
-- Create index "idx_click_owner_time" to table: "click_events"
CREATE INDEX "idx_click_owner_time" ON "click_events" ("owner_user_id", "occurred_at");
-- Modify "daily_link_stats" table
ALTER TABLE "daily_link_stats" ADD COLUMN "bot_clicks" bigint NOT NULL DEFAULT 0;
-- Create "daily_app_stats" table
CREATE TABLE "daily_app_stats" (
  "stat_date" date NOT NULL,
  "total_profile_views" bigint NOT NULL DEFAULT 0,
  "total_bio_link_clicks" bigint NOT NULL DEFAULT 0,
  "total_short_link_clicks" bigint NOT NULL DEFAULT 0,
  "unique_visitors" bigint NOT NULL DEFAULT 0,
  "bot_clicks" bigint NOT NULL DEFAULT 0,
  "updated_at" timestamptz NOT NULL,
  PRIMARY KEY ("stat_date")
);
