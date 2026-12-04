.DEFAULT_GOAL := verify
.PHONY: verify verify-factory

FACTORY_FILES := AGENTS.md Makefile factory/work-item.md contracts/README.md \
	fixtures/README.md tests/README.md .github/workflows/verify.yml

verify: verify-factory

verify-factory:
	@for path in $(FACTORY_FILES); do \
		if ! test -s "$$path"; then \
			printf 'Missing or empty factory file: %s\n' "$$path" >&2; \
			exit 1; \
		fi; \
	done
	@LC_ALL=C awk '/[[:blank:]]$$/ { \
		printf "%s:%d: trailing whitespace\n", FILENAME, FNR; failed = 1 \
	} END { exit failed }' $(FACTORY_FILES)
	@printf 'Factory scaffold checks passed.\n'
