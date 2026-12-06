.PHONY: build certs admin xds proto proto-check test migrate-diff migrate-check hosts-add hosts-remove

HOSTS_MARK = \# load-balancer

# Build the binaries of cmd/ into bin/ to run them directly: make bin/lbctl
BINARIES = admin xds lbctl

build: $(addprefix bin/,$(BINARIES))

bin/%: FORCE
	cd backend && go build -o ../$@ ./cmd/$*

FORCE:

# Write the certificates of the xDS mTLS to certs/ unless they exist.
certs:
	scripts/gen-dev-certs.sh

# Rebuild and restart only the admin service.
admin:
	docker compose build admin
	docker compose down admin
	docker compose up -d admin

# Rebuild and restart only the xds service.
xds: certs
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
migrate-check:
	@cd backend && atlas migrate diff migrate_check --env $(ATLAS_ENV) && \
	if [ -n "$$(git status --porcelain -- migrations)" ]; then \
		echo "migrations are behind the GORM models; run make migrate-diff NAME=<name> and commit the result" >&2; \
		git status --porcelain -- migrations >&2; \
		git ls-files --others --exclude-standard -- migrations | xargs cat >&2; \
		exit 1; \
	fi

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

# Make "dex" resolve to this machine. Needs sudo; safe to run twice.
hosts-add:
	@if grep -q '$(HOSTS_MARK)$$' /etc/hosts; then \
		echo "already in /etc/hosts"; \
	else \
		echo "127.0.0.1 dex $(HOSTS_MARK)" | sudo tee -a /etc/hosts >/dev/null && echo "added to /etc/hosts"; \
	fi

# Undo hosts-add.
hosts-remove:
	sudo sed -i '' '/$(HOSTS_MARK)$$/d' /etc/hosts
