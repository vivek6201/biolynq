-- Modify "users" table
ALTER TABLE "users"
  ADD COLUMN "plan" character varying(64) NOT NULL DEFAULT 'free',
  ADD COLUMN "plan_expires_at" timestamptz NULL;
CREATE INDEX "idx_users_plan" ON "users" ("plan");

-- Create "features" catalog table (powers admin dropdown)
CREATE TABLE "features" (
  "key" character varying(64) NOT NULL,
  "name" character varying(120) NOT NULL,
  "description" character varying(300) NOT NULL DEFAULT '',
  "value_type" character varying(16) NOT NULL DEFAULT 'boolean',
  "category" character varying(40) NOT NULL DEFAULT 'general',
  "is_available" boolean NOT NULL DEFAULT true,
  "sort_order" integer NOT NULL DEFAULT 0,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  "updated_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("key")
);
CREATE INDEX "idx_features_category" ON "features" ("category");

-- Create "plans" table (public and custom/enterprise plans)
CREATE TABLE "plans" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "slug" character varying(64) NOT NULL,
  "name" character varying(120) NOT NULL,
  "description" character varying(500) NOT NULL DEFAULT '',
  "badge" character varying(40) NOT NULL DEFAULT '',
  "price_monthly_usd" integer NOT NULL DEFAULT 0,
  "price_annual_usd" integer NOT NULL DEFAULT 0,
  "price_monthly_inr" integer NOT NULL DEFAULT 0,
  "price_annual_inr" integer NOT NULL DEFAULT 0,
  "is_public" boolean NOT NULL DEFAULT true,
  "is_default" boolean NOT NULL DEFAULT false,
  "is_active" boolean NOT NULL DEFAULT true,
  "sort_order" integer NOT NULL DEFAULT 0,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  "updated_at" timestamptz NOT NULL DEFAULT now(),
  "deleted_at" timestamptz NULL,
  PRIMARY KEY ("id")
);
CREATE UNIQUE INDEX "idx_plans_slug" ON "plans" ("slug");
CREATE INDEX "idx_plans_is_public" ON "plans" ("is_public");
CREATE INDEX "idx_plans_is_active" ON "plans" ("is_active");
CREATE INDEX "idx_plans_deleted_at" ON "plans" ("deleted_at");

-- Create "plan_features" join table
CREATE TABLE "plan_features" (
  "plan_id" uuid NOT NULL,
  "feature_key" character varying(64) NOT NULL,
  "enabled" boolean NOT NULL DEFAULT true,
  "limit_value" integer NULL,
  PRIMARY KEY ("plan_id", "feature_key"),
  CONSTRAINT "fk_plan_features_plan" FOREIGN KEY ("plan_id") REFERENCES "plans" ("id") ON DELETE CASCADE,
  CONSTRAINT "fk_plan_features_feature" FOREIGN KEY ("feature_key") REFERENCES "features" ("key") ON DELETE CASCADE
);

-- Seed platform feature catalog (idempotent)
INSERT INTO "features" ("key", "name", "description", "value_type", "category", "is_available", "sort_order") VALUES
  ('max_short_links',  'Active short links limit',      'Maximum active short links (-1 = unlimited)',            'limit',   'links',      true,  1),
  ('custom_aliases',   'Custom short aliases',          'Allow custom /s/your-alias URLs',                         'boolean', 'links',      true,  2),
  ('link_expiration',  'Short-link expiration dates',   'Allow setting expiry timestamps on short links',          'boolean', 'links',      true,  3),
  ('all_themes',       'All 14 themes (incl. anime)',   'Unlock all designer and anime-inspired bio themes',       'boolean', 'themes',     true,  4),
  ('custom_bg',        'Custom backgrounds & GIFs',     'Upload custom background images or animated GIFs',        'boolean', 'themes',     true,  5),
  ('max_analytics_days','Analytics retention (days)',   'Number of days of analytics history accessible',          'limit',   'analytics',  true,  6),
  ('full_breakdowns',  '9-dimension breakdowns',        'Unlock full UTM, city, device, OS, browser, referrer',    'boolean', 'analytics',  true,  7),
  ('bot_filter',       'Bot filter toggle',             'Filter known bots from analytics reports',                'boolean', 'analytics',  true,  8),
  ('hide_branding',    'Hide BioLynq footer badge',     'Remove the Join BioLynq badge from public bio pages',     'boolean', 'branding',   true,  9),
  ('link_scheduling',  'Link scheduling',               'Schedule bio links with starts_at and ends_at',           'boolean', 'links',      false, 10),
  ('max_bio_forms',    'Custom Bio Forms limit',        'Number of email/contact forms (-1 = unlimited)',          'limit',   'forms',      false, 11),
  ('password_links',   'Password-protected short links','Protect /s/ links with an Argon2id passcode',             'boolean', 'links',      false, 12),
  ('smart_routing',    'Smart device & geo routing',    'Route visitors by device OS or country',                  'boolean', 'links',      false, 13),
  ('csv_export',       'Analytics CSV export',          'Export analytics data as CSV downloads',                  'boolean', 'analytics',  false, 14),
  ('custom_domain',    'Custom domain',                 'Connect a branded domain (links.yourbrand.com)',          'boolean', 'branding',   false, 15)
ON CONFLICT ("key") DO NOTHING;

-- Seed default public plans (idempotent)
INSERT INTO "plans" ("slug", "name", "description", "badge", "price_monthly_usd", "price_annual_usd", "price_monthly_inr", "price_annual_inr", "is_public", "is_default", "is_active", "sort_order") VALUES
  ('free',  'Free',  'Everything you need to launch your link-in-bio page.',              '',             0,   0,   0,   0, true, true,  true, 1),
  ('basic', 'Basic', 'Unlock all 14 themes, custom aliases, and deeper analytics.',       'Most popular', 400, 300, 199, 149, true, false, true, 2),
  ('pro',   'Pro',   'Remove BioLynq branding and scale without limits.',                 'Full power',   900, 700, 399, 299, true, false, true, 3)
ON CONFLICT ("slug") DO NOTHING;

-- Seed plan_features for Free
INSERT INTO "plan_features" ("plan_id", "feature_key", "enabled", "limit_value")
SELECT p.id, v.feature_key, v.enabled, v.limit_value
FROM "plans" p
CROSS JOIN (VALUES
  ('max_short_links',    true,  10),
  ('max_analytics_days', true,  7)
) AS v(feature_key, enabled, limit_value)
WHERE p.slug = 'free'
ON CONFLICT ("plan_id", "feature_key") DO NOTHING;

-- Seed plan_features for Basic
INSERT INTO "plan_features" ("plan_id", "feature_key", "enabled", "limit_value")
SELECT p.id, v.feature_key, v.enabled, v.limit_value
FROM "plans" p
CROSS JOIN (VALUES
  ('max_short_links',    true,  100),
  ('custom_aliases',     true,  NULL),
  ('link_expiration',    true,  NULL),
  ('all_themes',         true,  NULL),
  ('custom_bg',          true,  NULL),
  ('max_analytics_days', true,  30),
  ('full_breakdowns',    true,  NULL),
  ('bot_filter',         true,  NULL),
  ('link_scheduling',    true,  NULL),
  ('max_bio_forms',      true,  1)
) AS v(feature_key, enabled, limit_value)
WHERE p.slug = 'basic'
ON CONFLICT ("plan_id", "feature_key") DO NOTHING;

-- Seed plan_features for Pro
INSERT INTO "plan_features" ("plan_id", "feature_key", "enabled", "limit_value")
SELECT p.id, v.feature_key, v.enabled, v.limit_value
FROM "plans" p
CROSS JOIN (VALUES
  ('max_short_links',    true,  -1),
  ('custom_aliases',     true,  NULL),
  ('link_expiration',    true,  NULL),
  ('all_themes',         true,  NULL),
  ('custom_bg',          true,  NULL),
  ('max_analytics_days', true,  90),
  ('full_breakdowns',    true,  NULL),
  ('bot_filter',         true,  NULL),
  ('hide_branding',      true,  NULL),
  ('link_scheduling',    true,  NULL),
  ('max_bio_forms',      true,  -1),
  ('password_links',     true,  NULL),
  ('smart_routing',      true,  NULL),
  ('csv_export',         true,  NULL),
  ('custom_domain',      true,  NULL)
) AS v(feature_key, enabled, limit_value)
WHERE p.slug = 'pro'
ON CONFLICT ("plan_id", "feature_key") DO NOTHING;
