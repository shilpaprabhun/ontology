.DEFAULT_GOAL := verify
.PHONY: verify verify-factory verify-go verify-schema verify-integration seed-railway

FACTORY_FILES := AGENTS.md Makefile factory/README.md factory/work-item.md \
	factory/railway-release.md contracts/README.md fixtures/README.md tests/README.md \
	.github/workflows/verify.yml

GO_OFFLINE := GOTOOLCHAIN=local GOWORK=off GOPROXY=off GONOPROXY=none GOSUMDB=off

verify: verify-factory $(if $(wildcard go.mod),verify-go verify-schema)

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

verify-schema:
	@set -e; \
		review_dir=$$(mktemp -d "$${TMPDIR:-/tmp}/parcel-schema.XXXXXX"); \
		trap 'rm -rf "$$review_dir"' EXIT; \
		mkdir -p "$$review_dir/contracts" "$$review_dir/internal"; \
		cp go.mod go.sum gqlgen.yml "$$review_dir/"; \
		cp contracts/schema.graphqls "$$review_dir/contracts/"; \
		cp -R internal/graph internal/shop "$$review_dir/internal/"; \
		cp -R fixtures "$$review_dir/"; \
		(cd "$$review_dir" && $(GO_OFFLINE) go tool gqlgen generate); \
		diff -u internal/graph/generated.go "$$review_dir/internal/graph/generated.go"; \
		diff -u internal/graph/model/models_gen.go "$$review_dir/internal/graph/model/models_gen.go"; \
		diff -u internal/graph/schema.resolvers.go "$$review_dir/internal/graph/schema.resolvers.go"

verify-integration:
	$(GO_OFFLINE) go test -mod=readonly -tags integration -count=1 -v ./tests

seed-railway:
	./scripts/reseed.sh railway
	PARCEL_TEST_URL=https://api-production-34be3a5a.up.railway.app $(MAKE) verify-integration
