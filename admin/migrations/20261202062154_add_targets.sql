-- Create "target_groups" table
CREATE TABLE "target_groups" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "user_id" uuid NOT NULL,
  "name" text NOT NULL,
  "created_at" timestamptz NULL,
  "updated_at" timestamptz NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_target_groups_user" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "idx_target_groups_user_name" to table: "target_groups"
CREATE UNIQUE INDEX "idx_target_groups_user_name" ON "target_groups" ("user_id", "name");
-- Create "targets" table
CREATE TABLE "targets" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "target_group_id" uuid NOT NULL,
  "ip" inet NOT NULL,
  "port" integer NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_targets_group" FOREIGN KEY ("target_group_id") REFERENCES "target_groups" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "idx_targets_group_address" to table: "targets"
CREATE UNIQUE INDEX "idx_targets_group_address" ON "targets" ("target_group_id", "ip", "port");
