-- Create index "idx_domains_id_user" to table: "domains"
CREATE UNIQUE INDEX "idx_domains_id_user" ON "domains" ("id", "user_id");
-- Create index "idx_target_groups_id_user" to table: "target_groups"
CREATE UNIQUE INDEX "idx_target_groups_id_user" ON "target_groups" ("id", "user_id");
-- Create "routes" table
CREATE TABLE "routes" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "user_id" uuid NOT NULL,
  "domain_id" uuid NOT NULL,
  "target_group_id" uuid NOT NULL,
  "created_at" timestamptz NULL,
  "updated_at" timestamptz NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_routes_domain" FOREIGN KEY ("domain_id", "user_id") REFERENCES "domains" ("id", "user_id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "fk_routes_group" FOREIGN KEY ("target_group_id", "user_id") REFERENCES "target_groups" ("id", "user_id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "idx_routes_target_group" to table: "routes"
CREATE INDEX "idx_routes_target_group" ON "routes" ("target_group_id");
-- Create index "idx_routes_user_domain_group" to table: "routes"
CREATE UNIQUE INDEX "idx_routes_user_domain_group" ON "routes" ("user_id", "domain_id", "target_group_id");
