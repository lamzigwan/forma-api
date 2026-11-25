.PHONY: check fmt

check:
	@set -e; files="$$(gofmt -l .)"; \
	if [ -n "$$files" ]; then \
		printf 'Run make fmt for these files\n%s\n' "$$files"; \
		exit 1; \
	fi
	go vet ./...

fmt:
	gofmt -w .
