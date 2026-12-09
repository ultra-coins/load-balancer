.PHONY: build certs admin xds proto proto-check test migrate-diff migrate-check hosts-add hosts-remove

HOSTS_MARK = \# load-balancer

# Build the binaries of cmd/ into bin/ to run them directly: make bin/lbctl
BINARIES = admin xds lbctl

build: $(addprefix bin/,$(BINARIES))

bin/lbctl: FORCE
	go build -o $@ ./clients/cmd/cli

bin/%: FORCE
	go build -o $@ ./servers/cmd/$*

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
	cd servers && atlas migrate diff $(NAME) --env $(ATLAS_ENV)

# Fail if the GORM models have changes that no migration covers. The migration
# that would cover them is left in servers/migrations.
migrate-check:
	@cd servers && atlas migrate diff migrate_check --env $(ATLAS_ENV) && \
	if [ -n "$$(git status --porcelain -- migrations)" ]; then \
		echo "migrations are behind the GORM models; run make migrate-diff NAME=<name> and commit the result" >&2; \
		git status --porcelain -- migrations >&2; \
		git ls-files --others --exclude-standard -- migrations | xargs cat >&2; \
		exit 1; \
	fi

# Regenerate gen from proto/.
proto:
	go tool buf lint && go tool buf generate

# Fail if gen is behind proto/.
proto-check: proto
	@if [ -n "$$(git status --porcelain -- gen)" ]; then \
		echo "gen is behind proto/; run make proto and commit the result" >&2; \
		git status --porcelain -- gen >&2; \
		exit 1; \
	fi

# Run the tests. The ones that use postgres need TEST_DB_DSN; without it
# they are skipped, and this says so. Apply the migrations to that database
# first: atlas migrate apply --dir file://servers/migrations --url <TEST_DB_DSN as URL>
test:
	@[ -n "$$TEST_DB_DSN" ] || echo "WARNING: TEST_DB_DSN is not set; the tests that use postgres are skipped" >&2
	go test ./...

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
