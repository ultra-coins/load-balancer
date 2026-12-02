-- Drop index "idx_routes_user_domain_group" from table: "routes"
DROP INDEX "idx_routes_user_domain_group";
-- Create index "idx_routes_user_domain" to table: "routes"
CREATE UNIQUE INDEX "idx_routes_user_domain" ON "routes" ("user_id", "domain_id");
