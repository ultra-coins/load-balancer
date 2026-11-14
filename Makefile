.PHONY: admin hosts-add hosts-remove

HOSTS_MARK = \# load-balancer

# Rebuild and restart only the admin service.
admin:
	docker compose down admin
	docker compose build admin
	docker compose up -d admin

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
