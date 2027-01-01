.PHONY: dev

# Start Postgres, rebuild the Go API and start Vite. Ctrl+C stops the API and Vite.
dev:
	@sh scripts/dev.sh
