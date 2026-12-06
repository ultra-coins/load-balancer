-- Modify "sessions" table
ALTER TABLE "sessions" ADD COLUMN "kind" text NOT NULL DEFAULT 'browser';
