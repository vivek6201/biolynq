-- Create "admins" table
CREATE TABLE "admins" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "email" character varying(255) NOT NULL,
  "name" character varying(120) NOT NULL,
  "password_hash" text NOT NULL,
  "role" character varying(20) NOT NULL DEFAULT 'admin',
  "status" character varying(20) NOT NULL DEFAULT 'active',
  "last_login_at" timestamptz NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  PRIMARY KEY ("id")
);
-- Create index "idx_admins_email" to table: "admins"
CREATE UNIQUE INDEX "idx_admins_email" ON "admins" ("email");
-- Create index "idx_admins_role" to table: "admins"
CREATE INDEX "idx_admins_role" ON "admins" ("role");
-- Create index "idx_admins_status" to table: "admins"
CREATE INDEX "idx_admins_status" ON "admins" ("status");
-- Create "admin_sessions" table
CREATE TABLE "admin_sessions" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "admin_id" uuid NOT NULL,
  "token_hash" character varying(64) NOT NULL,
  "device_id" character varying(64) NOT NULL DEFAULT '',
  "device_name" character varying(120) NOT NULL DEFAULT '',
  "ip_address" character varying(45) NOT NULL DEFAULT '',
  "user_agent" text NOT NULL DEFAULT '',
  "last_login" timestamptz NOT NULL,
  "last_seen_at" timestamptz NOT NULL,
  "expires_at" timestamptz NOT NULL,
  "revoked" boolean NOT NULL DEFAULT false,
  "revoked_at" timestamptz NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_admins_sessions" FOREIGN KEY ("admin_id") REFERENCES "admins" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "idx_admin_sessions_admin_id" to table: "admin_sessions"
CREATE INDEX "idx_admin_sessions_admin_id" ON "admin_sessions" ("admin_id");
-- Create index "idx_admin_sessions_device_id" to table: "admin_sessions"
CREATE INDEX "idx_admin_sessions_device_id" ON "admin_sessions" ("device_id");
-- Create index "idx_admin_sessions_expires_at" to table: "admin_sessions"
CREATE INDEX "idx_admin_sessions_expires_at" ON "admin_sessions" ("expires_at");
-- Create index "idx_admin_sessions_revoked" to table: "admin_sessions"
CREATE INDEX "idx_admin_sessions_revoked" ON "admin_sessions" ("revoked");
-- Create index "idx_admin_sessions_token_hash" to table: "admin_sessions"
CREATE UNIQUE INDEX "idx_admin_sessions_token_hash" ON "admin_sessions" ("token_hash");
-- Create "users" table
CREATE TABLE "users" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "email" character varying(255) NOT NULL,
  "password_hash" text NOT NULL,
  "status" character varying(20) NOT NULL DEFAULT 'active',
  "email_verified_at" timestamptz NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "deleted_at" timestamptz NULL,
  PRIMARY KEY ("id")
);
-- Create index "idx_users_deleted_at" to table: "users"
CREATE INDEX "idx_users_deleted_at" ON "users" ("deleted_at");
-- Create index "idx_users_email" to table: "users"
CREATE UNIQUE INDEX "idx_users_email" ON "users" ("email");
-- Create index "idx_users_status" to table: "users"
CREATE INDEX "idx_users_status" ON "users" ("status");
-- Create "profiles" table
CREATE TABLE "profiles" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "user_id" uuid NOT NULL,
  "handle" character varying(64) NOT NULL,
  "display_name" character varying(120) NOT NULL,
  "bio" text NOT NULL DEFAULT '',
  "avatar_url" text NOT NULL DEFAULT '',
  "theme_config" jsonb NOT NULL DEFAULT '{}',
  "is_published" boolean NOT NULL DEFAULT true,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_users_profile" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "idx_profiles_handle" to table: "profiles"
CREATE UNIQUE INDEX "idx_profiles_handle" ON "profiles" ("handle");
-- Create index "idx_profiles_user_id" to table: "profiles"
CREATE UNIQUE INDEX "idx_profiles_user_id" ON "profiles" ("user_id");
-- Create "sessions" table
CREATE TABLE "sessions" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "user_id" uuid NOT NULL,
  "token_hash" character varying(64) NOT NULL,
  "device_id" character varying(64) NOT NULL DEFAULT '',
  "device_name" character varying(120) NOT NULL DEFAULT '',
  "ip_address" character varying(45) NOT NULL DEFAULT '',
  "user_agent" text NOT NULL DEFAULT '',
  "last_login" timestamptz NOT NULL,
  "last_seen_at" timestamptz NOT NULL,
  "expires_at" timestamptz NOT NULL,
  "revoked_at" timestamptz NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_users_sessions" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "idx_sessions_device_id" to table: "sessions"
CREATE INDEX "idx_sessions_device_id" ON "sessions" ("device_id");
-- Create index "idx_sessions_expires_at" to table: "sessions"
CREATE INDEX "idx_sessions_expires_at" ON "sessions" ("expires_at");
-- Create index "idx_sessions_token_hash" to table: "sessions"
CREATE UNIQUE INDEX "idx_sessions_token_hash" ON "sessions" ("token_hash");
-- Create index "idx_sessions_user_id" to table: "sessions"
CREATE INDEX "idx_sessions_user_id" ON "sessions" ("user_id");
