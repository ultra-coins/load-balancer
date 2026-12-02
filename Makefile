.PHONY: admin test migrate-diff hosts-add hosts-remove

HOSTS_MARK = \# load-balancer

# Rebuild and restart only the admin service.
admin:
	docker compose build admin
	docker compose down admin
	docker compose up -d admin

# Write a migration for the changes of the GORM models: make migrate-diff NAME=add_foo
migrate-diff:
	cd admin && atlas migrate diff $(NAME) --env gorm

# Run the admin tests. The ones that use postgres need TEST_DB_DSN; without it
# they are skipped, and this says so. Apply the migrations to that database
# first: atlas migrate apply --dir file://admin/migrations --url <TEST_DB_DSN as URL>
test:
	@[ -n "$$TEST_DB_DSN" ] || echo "WARNING: TEST_DB_DSN is not set; the tests that use postgres are skipped" >&2
	cd admin && go test ./...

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
