
# Use the CLI version matching the project when possible.
GF_VERSION := $(strip $(shell go list -m -f '{{.Version}}' github.com/gogf/gf/v2 2>/dev/null))
ifeq ($(GF_VERSION),)
GF_VERSION := latest
endif

GF := $(strip $(shell command -v gf 2>/dev/null))
ifeq ($(GF),)
GF := go run github.com/gogf/gf/cmd/gf/v2@$(GF_VERSION)
endif

# Install/Update the CLI tool.
.PHONY: cli
cli:
	@go install github.com/gogf/gf/cmd/gf/v2@$(GF_VERSION)


# Check and install CLI tool.
.PHONY: cli.install
cli.install:
	@if command -v gf >/dev/null 2>&1; then exit 0; fi; \
	echo "GoFrame CLI is not installed, installing $(GF_VERSION)..."; \
	$(MAKE) cli
