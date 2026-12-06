-- Modify "sessions" table
ALTER TABLE "sessions" ADD COLUMN "scheme" text NOT NULL DEFAULT 'cookie';
