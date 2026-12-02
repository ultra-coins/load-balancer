.PHONY: admin xds proto proto-check test migrate-diff migrate-check migrate-listed hosts-add hosts-remove

HOSTS_MARK = \# load-balancer

# Rebuild and restart only the admin service.
admin:
	docker compose build admin
	docker compose down admin
	docker compose up -d admin

# Rebuild and restart only the xds service.
xds:
	docker compose build xds
	docker compose down xds
	docker compose up -d xds

# The Atlas env of admin/atlas.hcl: gorm on hosts with docker, devcontainer in
# the devcontainer, ci in CI.
ATLAS_ENV ?= gorm

# Write a migration for the changes of the GORM models: make migrate-diff NAME=add_foo
migrate-diff:
	cd backend && atlas migrate diff $(NAME) --env $(ATLAS_ENV)

# Fail if the GORM models have changes that no migration covers. The migration
# that would cover them is left in backend/migrations.
migrate-check: migrate-listed
	@cd backend && atlas migrate diff migrate_check --env $(ATLAS_ENV) && \
	if [ -n "$$(git status --porcelain -- migrations)" ]; then \
		echo "migrations are behind the GORM models; run make migrate-diff NAME=<name> and commit the result" >&2; \
		git status --porcelain -- migrations >&2; \
		git ls-files --others --exclude-standard -- migrations | xargs cat >&2; \
		exit 1; \
	fi

# Fail if a migration is missing from the ConfigMap that is deployed.
migrate-listed:
	@cd backend/migrations && for f in *.sql; do \
		grep -qxF "      - $$f" kustomization.yaml || { echo "add $$f to backend/migrations/kustomization.yaml" >&2; exit 1; }; \
	done

# Regenerate backend/gen from proto/.
proto:
	cd backend && go tool buf lint .. && go tool buf generate .. --template ../buf.gen.yaml

# Fail if backend/gen is behind proto/.
proto-check: proto
	@if [ -n "$$(git status --porcelain -- backend/gen)" ]; then \
		echo "backend/gen is behind proto/; run make proto and commit the result" >&2; \
		git status --porcelain -- backend/gen >&2; \
		exit 1; \
	fi

# Run the backend tests. The ones that use postgres need TEST_DB_DSN; without it
# they are skipped, and this says so. Apply the migrations to that database
# first: atlas migrate apply --dir file://backend/migrations --url <TEST_DB_DSN as URL>
test:
	@[ -n "$$TEST_DB_DSN" ] || echo "WARNING: TEST_DB_DSN is not set; the tests that use postgres are skipped" >&2
	cd backend && go test ./...

# Make "dex" resolve to this machine, so the browser reaches dex under the same
# name as the admin container does. Needs sudo; safe to run twice.
hosts-add:
	@if grep -q '$(HOSTS_MARK)$$' /etc/hosts; then \
		echo "already in /etc/hosts"; \
	else \
		echo "127.0.0.1 dex $(HOSTS_MARK)" | sudo tee -a /etc/hosts >/dev/null && echo "added to /etc/hosts"; \
	fi

# Undo hosts-add.
hosts-remove:
	sudo sed -i '' '/$(HOSTS_MARK)$$/d' /etc/hosts
