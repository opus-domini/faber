# go.mod names the Go version, and the toolchain follows it.
export GOTOOLCHAIN := go$(shell sed -n 's/^go //p' go.mod)
GOCMD         ?= go
GOLANGCI_LINT ?= golangci-lint
GOVULNCHECK   ?= govulncheck
GORELEASER    ?= goreleaser
AGENT_BROWSER ?= agent-browser

APP      := faber
BIN_DIR  := bin
BIN      := $(BIN_DIR)/$(APP)
ENTRY    := ./cmd/faber
PKG_LIST := ./...

PREFIX        ?= $(HOME)/.local
BINDIR         = $(PREFIX)/bin
INSTALLED_BIN  = $(BINDIR)/$(APP)

DOCS_HOST ?= 127.0.0.1
DOCS_PORT ?= 3000

VERSION ?= dev
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null)
LDFLAGS ?= -s -w -X github.com/opus-domini/faber/pkg/faber.version=$(VERSION) -X github.com/opus-domini/faber/pkg/faber.commit=$(COMMIT)

COVERAGE_PROFILE ?= .work/tmp/coverage.out
COVERAGE_HTML    ?= .work/tmp/coverage.html
COVERAGE_PKGS    ?=
COVERAGE_MIN     ?= 75
FUZZ_TIME        ?= 15s

# The versions of the tools are written here. mise.toml repeats them for mise,
# and TestCopiesOfAVersionAgree fails when the two differ.
GOLANGCI_LINT_VERSION ?= v2.16.0
GOVULNCHECK_VERSION   ?= v1.11.0
AGENT_BROWSER_VERSION ?= 0.45.1
GOVULNCHECK_DB        ?= https://vuln.go.dev

.DEFAULT_GOAL := help

# --- Development -----------------------------------------------

.PHONY: docs-serve
docs-serve: ## Serve Docsify docs locally on loopback [blocking]
	@command -v python3 >/dev/null 2>&1 || { echo "error: python3 is not installed (required for make docs-serve)"; exit 1; }
	@echo "Serving docs at http://$(DOCS_HOST):$(DOCS_PORT) (Ctrl-C to stop)"
	python3 -m http.server --bind $(DOCS_HOST) -d docs $(DOCS_PORT)

# --- Build -----------------------------------------------------

.PHONY: build
build: check-go ## Build the faber binary into $(BIN_DIR)
	@mkdir -p "$(BIN_DIR)"
	CGO_ENABLED=0 $(GOCMD) build -trimpath -ldflags="$(LDFLAGS)" -o "$(BIN)" $(ENTRY)

# --- Quality ---------------------------------------------------

.PHONY: test
test: check-go ## Run Go tests with race detection and shuffle
	$(GOCMD) test -race -shuffle=on $(PKG_LIST)

.PHONY: test-short
test-short: check-go ## Run fast Go tests (-short) with race detection and shuffle
	$(GOCMD) test -short -race -shuffle=on $(PKG_LIST)

.PHONY: test-mermaid
test-mermaid: check-agent-browser ## Check diagram gestures against make docs-serve with agent-browser
	./scripts/test-mermaid.sh "http://$(DOCS_HOST):$(DOCS_PORT)"

.PHONY: test-adr
test-adr: check-agent-browser ## Check ADR navigation and search against make docs-serve with agent-browser
	./scripts/test-adr.sh "http://$(DOCS_HOST):$(DOCS_PORT)"

.PHONY: test-comparison
test-comparison: check-agent-browser ## Check workflow comparisons against make docs-serve with agent-browser
	./scripts/test-comparison.sh "http://$(DOCS_HOST):$(DOCS_PORT)"

.PHONY: test-portal
test-portal: check-go check-agent-browser ## Check a new portal and a customized one with agent-browser
	./scripts/test-portal.sh

.PHONY: test-preview
test-preview: build check-agent-browser ## Exercise the snapshot of a spec offline with agent-browser
	./scripts/test-preview.sh

.PHONY: test-upgrade
test-upgrade: check-go ## Verify version transitions, conflicts and team ownership
	./scripts/test-upgrade.sh

.PHONY: test-coverage
test-coverage: check-go ## Run Go tests with race detection and coverage gate
	@mkdir -p "$(dir $(COVERAGE_PROFILE))"
	@pkgs="$(COVERAGE_PKGS)"; \
	if [ -z "$$pkgs" ]; then \
	  pkgs="$$($(GOCMD) list $(PKG_LIST) | grep -v '/cmd/' | paste -sd, - || true)"; \
	fi; \
	test -n "$$pkgs" || { echo "error: coverage package set is empty"; exit 1; }; \
	$(GOCMD) test -race -shuffle=on -covermode=atomic -coverpkg="$$pkgs" -coverprofile="$(COVERAGE_PROFILE)" $(PKG_LIST)
	@total=$$($(GOCMD) tool cover -func="$(COVERAGE_PROFILE)" | awk '/^total:/ {sub(/%/,"",$$3); print $$3}'); \
	awk -v t="$$total" -v min="$(COVERAGE_MIN)" 'BEGIN { \
	  if (t+0 < min+0) { printf "coverage %.1f%% is below the %s%% minimum\n", t, min; exit 1 } \
	  printf "coverage %.1f%% meets the %s%% minimum\n", t, min }'

.PHONY: coverage-html
coverage-html: check-go ## Generate HTML coverage report in $(COVERAGE_HTML)
	@test -f "$(COVERAGE_PROFILE)" || $(MAKE) test-coverage
	@mkdir -p "$(dir $(COVERAGE_HTML))"
	$(GOCMD) tool cover -html="$(COVERAGE_PROFILE)" -o "$(COVERAGE_HTML)"
	@abs="$$(cd "$(dir $(COVERAGE_HTML))" && pwd)/$$(basename "$(COVERAGE_HTML)")"; \
	echo "Coverage report: file://$$abs"

.PHONY: fuzz
fuzz: check-go ## Run Go Fuzz* targets (FUZZ_TIME=$(FUZZ_TIME) per target)
	@found=0; \
	for pkg in $$($(GOCMD) list $(PKG_LIST)); do \
	  for target in $$($(GOCMD) test -list '^Fuzz' "$$pkg" 2>/dev/null | grep '^Fuzz' || true); do \
	    found=1; \
	    echo "==> fuzz $$pkg :: $$target ($(FUZZ_TIME))"; \
	    $(GOCMD) test -run='^$$' -fuzz="^$${target}$$" -fuzztime="$(FUZZ_TIME)" "$$pkg" || exit 1; \
	  done; \
	done; \
	if [ "$$found" -eq 0 ]; then \
	  echo "No Fuzz* targets found."; \
	fi

.PHONY: fmt
fmt: check-go check-lint ## Format Go code via golangci-lint fmt
	$(GOLANGCI_LINT) fmt

.PHONY: fmt-check
fmt-check: check-go check-lint ## Verify Go files are formatted cleanly
	@diff="$$($(GOLANGCI_LINT) fmt --diff)" || exit 1; \
	if [ -n "$$diff" ]; then \
	  echo "These files are not formatted cleanly (run 'make fmt'):"; \
	  echo "$$diff"; \
	  exit 1; \
	fi

.PHONY: vet
vet: check-go ## Run go vet
	$(GOCMD) vet $(PKG_LIST)

.PHONY: lint
lint: check-go check-lint ## Run golangci-lint (including depguard boundaries)
	$(GOLANGCI_LINT) run $(PKG_LIST)

.PHONY: install-golangci-lint
install-golangci-lint: check-go ## Install golangci-lint at the pinned version
	$(GOCMD) install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

.PHONY: install-govulncheck
install-govulncheck: check-go ## Install govulncheck at the pinned version
	$(GOCMD) install golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION)

.PHONY: install-agent-browser
install-agent-browser: ## Install agent-browser at the pinned version (needs npm)
	@command -v npm >/dev/null 2>&1 || { echo "error: npm is not installed (required for make install-agent-browser)"; exit 1; }
	@# The package needs no install script: its launcher finds the native binary on the first run.
	npm install --global --ignore-scripts agent-browser@$(AGENT_BROWSER_VERSION)

.PHONY: tidy
tidy: check-go ## Tidy go.mod and go.sum
	$(GOCMD) mod tidy

.PHONY: tidy-check
tidy-check: check-go ## Verify go.mod and go.sum are tidy
	$(GOCMD) mod tidy -diff

.PHONY: fix
fix: fmt tidy ## Auto-format Go code and tidy module dependencies

.PHONY: docs-check
docs-check: check-go ## Validate navigation, references, managed files, diagram variables, the worked example and pinned versions
	GOCMD="$(GOCMD)" ./scripts/go-test-nonempty.sh TestDocsSidebar -count=1 -run '^TestDocsSidebar$$' ./internal/contract
	GOCMD="$(GOCMD)" ./scripts/go-test-nonempty.sh TestDocsReferences -count=1 -run '^TestDocsReferences$$' ./internal/contract
	GOCMD="$(GOCMD)" ./scripts/go-test-nonempty.sh TestDocsNameEveryDiagramVariable -count=1 -run '^TestDocsNameEveryDiagramVariable$$' ./internal/contract
	GOCMD="$(GOCMD)" ./scripts/go-test-nonempty.sh TestDocumentedWorkflow -count=1 -run '^TestDocumentedWorkflow$$' ./internal/cli
	GOCMD="$(GOCMD)" ./scripts/go-test-nonempty.sh TestDocsNameNoPinnedVersion -count=1 -run '^TestDocsNameNoPinnedVersion$$' ./internal/versions

.PHONY: vuln
vuln: check-go check-govulncheck ## Run vulnerability scanner
	$(GOVULNCHECK) -db "$(GOVULNCHECK_DB)" $(PKG_LIST)

.PHONY: versions-check
versions-check: check-go ## Compare every pinned version with its source [network]
	$(GOCMD) run ./cmd/versions

.PHONY: self-check
self-check: build ## Audit this repository with the freshly built faber binary
	"$(BIN)" check

.PHONY: ci-fast
ci-fast: tidy-check fmt-check vet lint test-coverage docs-check build self-check ## Fast CI gate for pull requests

.PHONY: ci-full
ci-full: ci-fast test-upgrade vuln ## Full CI gate for mainline

.PHONY: ci
ci: ci-full ## Alias for ci-full

# --- Install ---------------------------------------------------

.PHONY: install
install: build ## Install faber binary to $(BINDIR)
	mkdir -p "$(BINDIR)" && install -m 755 "$(BIN)" "$(INSTALLED_BIN)"
	@echo "Installed $(APP) to $(INSTALLED_BIN)"

# --- Release ---------------------------------------------------

# Real releases go through .github/workflows/release-pr.yml and
# .github/workflows/release.yml. The default-branch push CI is the single
# ci-full gate. Publication verifies that exact SHA, pins GoReleaser,
# generates SPDX JSON SBOMs, and signs checksums with keyless cosign via
# GitHub OIDC. Use release-check/release-snapshot for local validation.
.PHONY: release
release:
	@printf '%s\n' 'Releases are published by the Release Please workflow (gated, pinned, cosign-signed).' \
		'Merge the prepared Release Please PR; use `make release-snapshot` or `make release-check` locally.'
	@exit 1

.PHONY: release-check
release-check: check-goreleaser ## Validate the GoReleaser configuration
	$(GORELEASER) check

.PHONY: release-snapshot
release-snapshot: check-goreleaser ## Build a local snapshot release (no publish, no sign)
	$(GORELEASER) release --snapshot --skip=sign --clean

# --- Maintenance -----------------------------------------------

.PHONY: skills-link
skills-link: ## Link canonical .agents/skills/* into .claude/skills/ for Claude Code
	@mkdir -p .claude/skills
	@for link in .claude/skills/*; do \
	  if [ -L "$$link" ] && [ ! -e "$$link" ]; then rm "$$link"; fi; \
	done
	@for dir in .agents/skills/*/; do \
	  [ -d "$$dir" ] || continue; \
	  name=$$(basename "$$dir"); \
	  if [ ! -e ".claude/skills/$$name" ] && [ ! -L ".claude/skills/$$name" ]; then \
	    ln -s "../../.agents/skills/$$name" ".claude/skills/$$name"; \
	  fi; \
	done

.PHONY: clean
clean: ## Remove build, temp, and coverage artifacts (preserves .work/refs/ and .work/notes/)
	$(GOCMD) clean
	rm -rf "$(BIN_DIR)" dist .work/tmp coverage.txt cover.out coverage.out coverage.html test-results

.PHONY: help
help: ## Show available targets
	@if [ -t 1 ] && [ -z "$${NO_COLOR:-}" ] && [ "$${CLICOLOR:-}" != "0" ] && [ "$${TERM:-}" != "dumb" ]; then \
	  bold=$$(printf '\033[1m'); cyan=$$(printf '\033[36m'); reset=$$(printf '\033[0m'); \
	else \
	  bold=''; cyan=''; reset=''; \
	fi; \
	awk -v bold="$$bold" -v cyan="$$cyan" -v reset="$$reset" '\
		/^# --- / { printf "\n%s%s%s\n", bold, substr($$0, 7), reset } \
		/^[a-zA-Z_-]+:.*## / { \
			target = $$0; \
			sub(/:.*/, "", target); \
			desc = $$0; \
			sub(/.*## /, "", desc); \
			printf "  %s%-20s%s %s\n", cyan, target, reset, desc; \
		}' $(MAKEFILE_LIST)
	@echo

# Internal dependency checks
.PHONY: check-go check-lint check-govulncheck check-agent-browser check-goreleaser

check-go:
	@command -v $(GOCMD) >/dev/null 2>&1 || { echo "error: go is not installed"; exit 1; }

check-lint:
	@command -v $(GOLANGCI_LINT) >/dev/null 2>&1 || { echo "error: golangci-lint $(GOLANGCI_LINT_VERSION) is not installed (run 'make install-golangci-lint' or 'mise install')"; exit 1; }
	@installed="v$$($(GOLANGCI_LINT) version --short 2>/dev/null)"; \
	if [ "$$installed" != "$(GOLANGCI_LINT_VERSION)" ]; then \
	  echo "error: golangci-lint is $$installed and this repository pins $(GOLANGCI_LINT_VERSION) (run 'make install-golangci-lint' or 'mise install')"; \
	  exit 1; \
	fi

check-govulncheck:
	@command -v $(GOVULNCHECK) >/dev/null 2>&1 || { echo "error: govulncheck $(GOVULNCHECK_VERSION) is not installed (run 'make install-govulncheck' or 'mise install')"; exit 1; }
	@installed="$$($(GOVULNCHECK) -db "$(GOVULNCHECK_DB)" -version 2>/dev/null | sed -n 's/^Scanner: govulncheck@//p')"; \
	if [ "$$installed" != "$(GOVULNCHECK_VERSION)" ]; then \
	  echo "error: govulncheck is $${installed:-of a version that could not be read} and this repository pins $(GOVULNCHECK_VERSION) (run 'make install-govulncheck' or 'mise install')"; \
	  exit 1; \
	fi

check-agent-browser:
	@command -v $(AGENT_BROWSER) >/dev/null 2>&1 || { echo "error: agent-browser $(AGENT_BROWSER_VERSION) is not installed (run 'make install-agent-browser' or 'mise install')"; exit 1; }
	@installed="$$($(AGENT_BROWSER) --version 2>/dev/null | sed -n 's/^agent-browser //p')"; \
	if [ "$$installed" != "$(AGENT_BROWSER_VERSION)" ]; then \
	  echo "error: agent-browser is $${installed:-of a version that could not be read} and this repository pins $(AGENT_BROWSER_VERSION) (run 'make install-agent-browser' or 'mise install')"; \
	  exit 1; \
	fi

check-goreleaser:
	@command -v $(GORELEASER) >/dev/null 2>&1 || { echo "error: goreleaser is not installed (https://goreleaser.com/install)"; exit 1; }
