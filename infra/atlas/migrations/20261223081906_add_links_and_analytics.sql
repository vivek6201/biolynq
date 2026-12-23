-- Create "click_events" table
CREATE TABLE "click_events" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "target_type" character varying(24) NOT NULL,
  "target_id" uuid NOT NULL,
  "owner_user_id" uuid NOT NULL,
  "country" character varying(2) NOT NULL DEFAULT '',
  "city" character varying(120) NOT NULL DEFAULT '',
  "device_type" character varying(24) NOT NULL DEFAULT '',
  "os" character varying(64) NOT NULL DEFAULT '',
  "browser" character varying(64) NOT NULL DEFAULT '',
  "referrer_domain" character varying(255) NOT NULL DEFAULT '',
  "ip_hash" character varying(64) NOT NULL DEFAULT '',
  "is_bot" boolean NOT NULL DEFAULT false,
  "occurred_at" timestamptz NOT NULL,
  PRIMARY KEY ("id")
);
-- Create index "idx_click_events_is_bot" to table: "click_events"
CREATE INDEX "idx_click_events_is_bot" ON "click_events" ("is_bot");
-- Create index "idx_click_events_owner_user_id" to table: "click_events"
CREATE INDEX "idx_click_events_owner_user_id" ON "click_events" ("owner_user_id");
-- Create index "idx_click_target_time" to table: "click_events"
CREATE INDEX "idx_click_target_time" ON "click_events" ("target_type", "target_id", "occurred_at");
-- Create "daily_link_stats" table
CREATE TABLE "daily_link_stats" (
  "target_type" character varying(24) NOT NULL,
  "target_id" uuid NOT NULL,
  "stat_date" date NOT NULL,
  "owner_user_id" uuid NOT NULL,
  "total_clicks" bigint NOT NULL DEFAULT 0,
  "unique_visitors" bigint NOT NULL DEFAULT 0,
  "updated_at" timestamptz NOT NULL,
  PRIMARY KEY ("target_type", "target_id", "stat_date")
);
-- Create index "idx_daily_link_stats_owner_user_id" to table: "daily_link_stats"
CREATE INDEX "idx_daily_link_stats_owner_user_id" ON "daily_link_stats" ("owner_user_id");
-- Create "bio_links" table
CREATE TABLE "bio_links" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "profile_id" uuid NOT NULL,
  "title" character varying(160) NOT NULL,
  "url" text NOT NULL,
  "position" bigint NOT NULL DEFAULT 0,
  "is_active" boolean NOT NULL DEFAULT true,
  "deep_link_config" jsonb NOT NULL DEFAULT '{}',
  "click_count" bigint NOT NULL DEFAULT 0,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_profiles_bio_links" FOREIGN KEY ("profile_id") REFERENCES "profiles" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "idx_bio_links_is_active" to table: "bio_links"
CREATE INDEX "idx_bio_links_is_active" ON "bio_links" ("is_active");
-- Create index "idx_bio_links_position" to table: "bio_links"
CREATE INDEX "idx_bio_links_position" ON "bio_links" ("position");
-- Create index "idx_bio_links_profile_id" to table: "bio_links"
CREATE INDEX "idx_bio_links_profile_id" ON "bio_links" ("profile_id");
-- Create "short_links" table
CREATE TABLE "short_links" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "user_id" uuid NOT NULL,
  "code" character varying(32) NOT NULL,
  "target_url" text NOT NULL,
  "is_custom_alias" boolean NOT NULL DEFAULT false,
  "is_active" boolean NOT NULL DEFAULT true,
  "deep_link_config" jsonb NOT NULL DEFAULT '{}',
  "expires_at" timestamptz NULL,
  "click_count" bigint NOT NULL DEFAULT 0,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_users_short_links" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "idx_short_links_code" to table: "short_links"
CREATE UNIQUE INDEX "idx_short_links_code" ON "short_links" ("code");
-- Create index "idx_short_links_expires_at" to table: "short_links"
CREATE INDEX "idx_short_links_expires_at" ON "short_links" ("expires_at");
-- Create index "idx_short_links_is_active" to table: "short_links"
CREATE INDEX "idx_short_links_is_active" ON "short_links" ("is_active");
-- Create index "idx_short_links_user_id" to table: "short_links"
CREATE INDEX "idx_short_links_user_id" ON "short_links" ("user_id");
