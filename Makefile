.PHONY: admin test hosts-add hosts-remove

HOSTS_MARK = \# load-balancer

# Rebuild and restart only the admin service.
admin:
	docker compose down admin
	docker compose build admin
	docker compose up -d admin

# Run the admin tests. The ones that use postgres need TEST_DB_DSN; without it
# they are skipped, and this says so.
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
