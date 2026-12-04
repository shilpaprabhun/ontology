.DEFAULT_GOAL := verify
.PHONY: verify verify-factory verify-go

FACTORY_FILES := AGENTS.md Makefile factory/README.md factory/work-item.md \
	factory/railway-release.md contracts/README.md fixtures/README.md tests/README.md \
	.github/workflows/verify.yml

GO_OFFLINE := GOTOOLCHAIN=local GOWORK=off GOPROXY=off GONOPROXY=none GOSUMDB=off

verify: verify-factory $(if $(wildcard go.mod),verify-go)

verify-factory:
	@for factory_file in $(FACTORY_FILES); do \
		if ! test -s "$$factory_file"; then \
			printf 'Missing or empty factory file: %s\n' "$$factory_file" >&2; \
			exit 1; \
		fi; \
	done
	@LC_ALL=C awk '/[[:blank:]]$$/ { \
		printf "%s:%d: trailing whitespace\n", FILENAME, FNR; failed = 1 \
	} END { exit failed }' $(FACTORY_FILES)
	@printf 'Factory scaffold checks passed.\n'

verify-go: go.mod
	@unformatted=$$(find . \( -type d \( -name .git -o -name vendor -o -name node_modules \) -prune \) \
		-o -type f -name '*.go' -exec gofmt -l '{}' +) || exit $$?; \
	if test -n "$$unformatted"; then \
		printf 'Run gofmt on these files:\n%s\n' "$$unformatted" >&2; \
		exit 1; \
	fi
	$(GO_OFFLINE) go vet -mod=readonly ./...
	$(GO_OFFLINE) go test -mod=readonly -count=1 ./...
	$(GO_OFFLINE) go build -mod=readonly ./...
