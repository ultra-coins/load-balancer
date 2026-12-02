-- Create "routes" table
CREATE TABLE "routes" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "domain_id" uuid NOT NULL,
  "target_group_id" uuid NOT NULL,
  "created_at" timestamptz NULL,
  "updated_at" timestamptz NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "fk_routes_domain" FOREIGN KEY ("domain_id") REFERENCES "domains" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "fk_routes_group" FOREIGN KEY ("target_group_id") REFERENCES "target_groups" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);
-- Create index "idx_routes_domain_group" to table: "routes"
CREATE UNIQUE INDEX "idx_routes_domain_group" ON "routes" ("domain_id", "target_group_id");
-- Create index "idx_routes_target_group" to table: "routes"
CREATE INDEX "idx_routes_target_group" ON "routes" ("target_group_id");
