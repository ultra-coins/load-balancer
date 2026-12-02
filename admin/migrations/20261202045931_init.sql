-- Create "users" table
CREATE TABLE "users" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "issuer" text NOT NULL,
  "subject" text NOT NULL,
  "email" text NOT NULL,
  "created_at" timestamptz NULL,
  PRIMARY KEY ("id")
);
-- Create index "idx_users_identity" to table: "users"
CREATE UNIQUE INDEX "idx_users_identity" ON "users" ("issuer", "subject");
-- Create "sessions" table
CREATE TABLE "sessions" (
  "id" text NOT NULL,
  "user_id" uuid NULL,
  "client_ip" text NULL,
  "client_user_agent" text NULL,
  "expires_at" timestamptz NULL,
  "created_at" timestamptz NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_sessions_user" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "idx_sessions_expires_at" to table: "sessions"
CREATE INDEX "idx_sessions_expires_at" ON "sessions" ("expires_at");
-- Create "pending_auths" table
CREATE TABLE "pending_auths" (
  "state" text NOT NULL,
  "session_id" text NULL,
  "nonce" text NULL,
  "code_verifier" text NULL,
  "created_at" timestamptz NULL,
  PRIMARY KEY ("state"),
  CONSTRAINT "fk_pending_auths_session" FOREIGN KEY ("session_id") REFERENCES "sessions" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "idx_pending_auths_session_id" to table: "pending_auths"
CREATE INDEX "idx_pending_auths_session_id" ON "pending_auths" ("session_id");
