# recipes use bash for pipefail support (ubuntu's default sh is dash)
SHELL := /bin/bash
# a bare make formats and builds; without this it runs the first rule, which builds a lint tool
.DEFAULT_GOAL := default

GIT_COMMIT=$(shell git describe --always --long --dirty)
# falls back to dev when there is no tag yet (the || must wrap git, not sed, or it never fires)
GIT_VERSION=$(shell (git describe --tags --dirty 2>/dev/null || echo dev) | sed 's/-\([0-9]*\)-g/+\1@g/')
TEST_TIMEOUT?=15m
empty:=
space:=$(empty) $(empty)

# dev tool binaries are built into .tools/bin (gitignored) from the versions pinned in
# .tools/go.mod - the single source of truth for make and CI; dependabot keeps them updated.
# overridable because binaries cannot execute from a noexec mount (e.g. an smb checkout):
# make TOOLS_BIN=~/.cache/sonarr-mcp/bin lint
TOOLS_BIN?=.tools/bin
ACTIONLINT=$(TOOLS_BIN)/actionlint
GOFUMPT=$(TOOLS_BIN)/gofumpt
GOLANGCI_LINT=$(TOOLS_BIN)/golangci-lint

# non-Go tools also live in .tools/bin at pinned versions, but the pins are here (dependabot
# cannot bump them): shellcheck, lychee, typos and zizmor are static binaries downloaded from their
# github releases, yamllint is pip installed into a repo-local venv and markdownlint-cli2 is npm
# installed into a repo-local prefix. all rebuild when this makefile changes.
LYCHEE_VERSION=v0.24.2
MARKDOWNLINT_CLI2_VERSION=0.24.2
SHELLCHECK_VERSION=v0.12.0
TYPOS_VERSION=v1.53.0
YAMLLINT_VERSION=1.38.0
ZIZMOR_VERSION=v1.33.1
LYCHEE=$(TOOLS_BIN)/lychee
MARKDOWNLINT=$(TOOLS_BIN)/markdownlint-cli2
SHELLCHECK=$(TOOLS_BIN)/shellcheck
TYPOS=$(TOOLS_BIN)/typos
YAMLLINT=$(TOOLS_BIN)/yamllint
ZIZMOR=$(TOOLS_BIN)/zizmor

# golangci-lint with the azproviderlint and deadcode module plugins compiled in (.tools/.custom-gcl.yml);
# lint runs use this binary, the plain go.mod one exists to bootstrap `golangci-lint custom`
GOLANGCI_LINT_MODULES=$(TOOLS_BIN)/golangci-with-modules

# one rule builds any Go tool: the import path comes from the tool directives in .tools/go.mod
# (via go list tool), so the makefile never repeats it - add a tool there and a variable above
$(TOOLS_BIN)/%: .tools/go.mod .tools/go.sum
	@echo "==> building $* (version pinned in .tools/go.mod)..."
	@mkdir -p $(TOOLS_BIN)
	@cd .tools && go build -o $(abspath $@) $$(go list tool | grep "/$*$$")

# explicit rules take precedence over the pattern rule above for the non-Go tools.
# `golangci-lint custom` always writes to .tools/bin (destination in .custom-gcl.yml), so move
# the result when TOOLS_BIN points elsewhere (e.g. a local dir because the checkout is noexec)
$(GOLANGCI_LINT_MODULES): .tools/.custom-gcl.yml $(GOLANGCI_LINT)
	@echo "==> building golangci-lint with plugins (versions pinned in .tools/.custom-gcl.yml)..."
	@cd .tools && mkdir -p bin && $(abspath $(GOLANGCI_LINT)) custom
	@if [ "$(abspath $(TOOLS_BIN))" != "$(abspath .tools/bin)" ]; then mv .tools/bin/golangci-with-modules $@; fi

$(SHELLCHECK): makefile
	@echo "==> downloading shellcheck $(SHELLCHECK_VERSION)..."
	@mkdir -p $(TOOLS_BIN)
	@os=$$(uname | tr 'A-Z' 'a-z'); arch=$$(uname -m); [ "$$arch" = "arm64" ] && arch=aarch64; \
		curl -sSfL "https://github.com/koalaman/shellcheck/releases/download/$(SHELLCHECK_VERSION)/shellcheck-$(SHELLCHECK_VERSION).$$os.$$arch.tar.xz" \
		| tar -xJ -O shellcheck-$(SHELLCHECK_VERSION)/shellcheck > $@ && chmod +x $@

$(YAMLLINT): makefile
	@command -v python3 >/dev/null || (echo "python3 is required to install yamllint (macOS: xcode CLT; Debian/Ubuntu: apt install python3-venv)" && exit 1)
	@echo "==> installing yamllint $(YAMLLINT_VERSION) into $(TOOLS_BIN)/../venv..."
	@mkdir -p $(TOOLS_BIN)
	@python3 -m venv $(TOOLS_BIN)/../venv && $(TOOLS_BIN)/../venv/bin/pip install -q yamllint==$(YAMLLINT_VERSION) && ln -sf ../venv/bin/yamllint $@

$(ZIZMOR): makefile
	@echo "==> downloading zizmor $(ZIZMOR_VERSION)..."
	@mkdir -p $(TOOLS_BIN)
	@case "$$(uname)" in Darwin) target=apple-darwin;; *) target=unknown-linux-gnu;; esac; \
		arch=$$(uname -m); [ "$$arch" = "arm64" ] && arch=aarch64; \
		curl -sSfL "https://github.com/zizmorcore/zizmor/releases/download/$(ZIZMOR_VERSION)/zizmor-$$arch-$$target.tar.gz" \
		| tar -xz -O zizmor > $@ && chmod +x $@

$(TYPOS): makefile
	@echo "==> downloading typos $(TYPOS_VERSION)..."
	@mkdir -p $(TOOLS_BIN)
	@case "$$(uname)" in Darwin) target=apple-darwin;; *) target=unknown-linux-musl;; esac; \
		arch=$$(uname -m); [ "$$arch" = "arm64" ] && arch=aarch64; \
		curl -sSfL "https://github.com/crate-ci/typos/releases/download/$(TYPOS_VERSION)/typos-$(TYPOS_VERSION)-$$arch-$$target.tar.gz" \
		| tar -xz -O ./typos > $@ && chmod +x $@

$(LYCHEE): makefile
	@echo "==> downloading lychee $(LYCHEE_VERSION)..."
	@mkdir -p $(TOOLS_BIN)
	@case "$$(uname)" in Darwin) target=apple-darwin;; *) target=unknown-linux-gnu;; esac; \
		arch=$$(uname -m); [ "$$arch" = "arm64" ] && arch=aarch64; \
		curl -sSfL "https://github.com/lycheeverse/lychee/releases/download/lychee-$(LYCHEE_VERSION)/lychee-$$arch-$$target.tar.gz" \
		| tar -xz -O --strip-components=1 "lychee-$$arch-$$target/lychee" > $@ && chmod +x $@

$(MARKDOWNLINT): makefile
	@command -v npm >/dev/null || (echo "npm is required to install markdownlint-cli2 (macOS: brew install node; Debian/Ubuntu: apt install npm)" && exit 1)
	@echo "==> installing markdownlint-cli2 $(MARKDOWNLINT_CLI2_VERSION) into $(TOOLS_BIN)/../npm..."
	@mkdir -p $(TOOLS_BIN)
	@npm install --silent --no-audit --no-fund --prefix $(TOOLS_BIN)/../npm markdownlint-cli2@$(MARKDOWNLINT_CLI2_VERSION) && ln -sf ../npm/node_modules/.bin/markdownlint-cli2 $@

default: fmt build

all: fmt build

help: ## Show this help
	@awk 'BEGIN {FS = ":.*##"; printf "Usage: make \033[36m<target>\033[0m\n"} /^[a-zA-Z0-9_-]+:.*?##/ { printf "  \033[36m%-24s\033[0m%s\n", $$1, $$2 } /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) }' $(MAKEFILE_LIST)

##@ Build
build: ## Compile sonarr-mcp with version info from git
	@echo "==> building..."
	go build -ldflags "-X github.com/katbyte/go-kt/version.GitCommit=${GIT_COMMIT} -X github.com/katbyte/go-kt/version.Version=${GIT_VERSION}"

install: ## Install sonarr-mcp into GOPATH/bin with version info from git
	@echo "==> installing..."
	go install -ldflags "-X github.com/katbyte/go-kt/version.GitCommit=${GIT_COMMIT} -X github.com/katbyte/go-kt/version.Version=${GIT_VERSION}" .

docker: ## Build the sonarr-mcp container image with version info from git
	@echo "==> building docker image..."
	docker build --build-arg VERSION=${GIT_VERSION} --build-arg COMMIT=${GIT_COMMIT} -t sonarr-mcp .

tools: $(ACTIONLINT) $(GOFUMPT) $(GOLANGCI_LINT) $(GOLANGCI_LINT_MODULES) $(LYCHEE) $(MARKDOWNLINT) $(SHELLCHECK) $(TYPOS) $(YAMLLINT) $(ZIZMOR) ## Install all pinned dev tools into .tools/bin

##@ SDK generation (sdk/pandorest)
generate: pandorest-import pandorest-generate ## Import the highest-versioned spec into api-defs/sonarr-<version>/, then generate sdk/sonarr

pandorest-import: ## Import api-defs/sonarr-openapi-<version>.json (the highest version) into api-defs/sonarr-<version>/, applying the workarounds
	@echo "==> importing the OpenAPI spec into api-defs/sonarr-<version>/..."
	go run ./sdk/pandorest import

pandorest-generate: ## Generate sdk/sonarr from api-defs/sonarr-<version>/
	@echo "==> generating sdk/sonarr from api-defs/sonarr-<version>/..."
	go run ./sdk/pandorest generate

pandorest-diff: ## Report what the vendored spec changes against its checked-in definitions
	@go run ./sdk/pandorest diff -quiet

##@ Formatting
fmt: $(GOFUMPT) $(GOLANGCI_LINT) ## Fix Go formatting (gofmt, gofumpt, goimports, gci)
	@echo "==> Fixing source code with gofmt..."
	find . -name '*.go' | grep -v vendor | xargs gofmt -s -w
	@echo "==> Fixing source code with gofumpt..."
	find . -name '*.go' | grep -v vendor | xargs $(GOFUMPT) -w
	@echo "==> Fixing imports with golangci-lint (goimports, gci)..."
	$(GOLANGCI_LINT) fmt -E goimports,gci ./...

goimports: $(GOLANGCI_LINT) ## Fix imports with golangci-lint (goimports, gci)
	@echo "==> Fixing imports with golangci-lint (goimports, gci)..."
	$(GOLANGCI_LINT) fmt -E goimports,gci ./...

##@ Linting & Dependencies
# markdown checked by markdownlint and lychee: every .md the repo owns
MARKDOWN_INPUTS='*.md' 'docs/**/*.md' 'api-defs/*.md' '.github/**/*.md'

lint: $(GOLANGCI_LINT_MODULES) ## Check source code with the golangci linters (incl. azproviderlint)
	@echo "==> Checking source code against linters..."
	$(GOLANGCI_LINT_MODULES) run ./...

actionlint: $(ACTIONLINT) $(SHELLCHECK) ## Check GitHub workflows with actionlint (incl. shellcheck on run blocks)
	@echo "==> Checking workflows with actionlint..."
	@$(ACTIONLINT) -shellcheck=$(SHELLCHECK)

lint-fix: $(GOLANGCI_LINT_MODULES) ## Fix source code with all golangci linters
	@echo "==> Checking source code against linters (applying autofixes)..."
	$(GOLANGCI_LINT_MODULES) run --fix ./...

yamllint: $(YAMLLINT) ## Check YAML files with yamllint (config in .yamllint.yml)
	@echo "==> Checking YAML files with yamllint..."
	@$(YAMLLINT) -s .

shellcheck: $(SHELLCHECK) ## Check shell scripts with shellcheck
	@echo "==> Checking shell scripts with shellcheck..."
	@$(SHELLCHECK) .scripts/*.sh

zizmor: $(ZIZMOR) ## Audit GitHub workflows for security issues with zizmor
	@echo "==> Auditing workflows with zizmor..."
	@$(ZIZMOR) .

typos: $(TYPOS) ## Check spelling in code and docs with typos (config in .typos.toml)
	@echo "==> Checking spelling with typos..."
	@$(TYPOS) || \
		(echo; echo "Spelling errors found. Fix them with 'make typos-fix', or add false positives (names, API words) to .typos.toml."; exit 1)

typos-fix: $(TYPOS) ## Fix spelling errors found by typos
	@$(TYPOS) --write-changes

markdownlint: $(MARKDOWNLINT) ## Check the repo's markdown with markdownlint (config in .markdownlint.yml)
	@echo "==> Checking markdown with markdownlint..."
	@$(MARKDOWNLINT) $(MARKDOWN_INPUTS)

linkcheck: linkcheck-local linkcheck-external ## Check all doc links, internal and external

linkcheck-local: $(LYCHEE) ## Check internal doc links and anchors with lychee (offline, run on PRs)
	@echo "==> Checking internal doc links with lychee..."
	@$(LYCHEE) --config .github/lychee.toml --offline --include-fragments --no-progress --root-dir $(CURDIR) $(MARKDOWN_INPUTS)

linkcheck-external: $(LYCHEE) ## Check external doc links with lychee (network access)
	@echo "==> Checking external doc links with lychee..."
	@$(LYCHEE) --config .github/lychee.toml --no-progress --scheme https --scheme http --root-dir $(CURDIR) $(MARKDOWN_INPUTS)

gencheck: generate ## Check that the definitions and generated SDK match the spec (regenerate, then diff)
	@test -z "$$(git status --porcelain -- api-defs sdk/sonarr)" || \
		(git status --short -- api-defs sdk/sonarr; echo; \
		echo "api-defs/ or sdk/sonarr is stale. Run 'make generate' and commit."; exit 1)

apicheck: ## Check that the definitions match the spec and every operation has a method in sdk/sonarr
	@echo "==> Checking API coverage of sdk/sonarr..."
	@go run ./sdk/pandorest check -quiet

depscheck: ## Check that go.mod/go.sum and vendor/ are in sync
	@echo "==> Checking source code with go mod tidy..."
	@go mod tidy
	@git diff --exit-code -- go.mod go.sum || \
		(echo; echo "Unexpected difference in go.mod/go.sum files. Run 'go mod tidy' command or revert any go.mod/go.sum changes and commit."; exit 1)
	@echo "==> Checking source code with go mod vendor..."
	@go mod vendor
	@git diff --compact-summary --exit-code -- vendor || \
		(echo; echo "Unexpected difference in vendor/ directory. Run 'go mod vendor' command or revert any go.mod/go.sum/vendor changes and commit."; exit 1)
	@echo "==> Checking .tools/go.mod with go mod tidy..."
	@cd .tools && go mod tidy
	@git diff --exit-code -- .tools/go.mod .tools/go.sum || \
		(echo; echo "Unexpected difference in .tools/go.mod/go.sum. Run 'cd .tools && go mod tidy' and commit."; exit 1)
	@echo "==> Checking .tools/.custom-gcl.yml golangci-lint version matches .tools/go.mod..."
	@modv=$$(cd .tools && go list -m -f '{{.Version}}' github.com/golangci/golangci-lint/v2); \
		gclv=$$(grep '^version:' .tools/.custom-gcl.yml | awk '{print $$2}'); \
		[ "$$modv" = "$$gclv" ] || \
		(echo; echo "golangci-lint version mismatch: .tools/go.mod has $$modv but .tools/.custom-gcl.yml has $$gclv - update .custom-gcl.yml to match."; exit 1)

##@ Testing
test: build ## Run the unit tests
	go test ./... -timeout ${TEST_TIMEOUT}

test-sdk: ## Run the SDK tests (acceptance/sonarr) against an already-running Sonarr
	@[ -n "${SONARR_SERVER}" ] && [ -n "${SONARR_TOKEN}" ] && [ -n "${SONARR_TEST_CONTAINER}" ] || \
		(echo 'SONARR_SERVER, SONARR_TOKEN and SONARR_TEST_CONTAINER must be set: eval "$$(.scripts/testenv.sh up)"; or use "make testacc"'; exit 1)
	go test -tags acceptance -count=1 ./acceptance/sonarr/ -timeout ${TEST_TIMEOUT} -v

test-tools: ## Run the tool tests (acceptance/tools: reads, writes, audits) against an already-running Sonarr
	@[ -n "${SONARR_SERVER}" ] && [ -n "${SONARR_TOKEN}" ] && [ -n "${SONARR_TEST_CONTAINER}" ] || \
		(echo 'SONARR_SERVER, SONARR_TOKEN and SONARR_TEST_CONTAINER must be set: eval "$$(.scripts/testenv.sh up)"; or use "make testacc"'; exit 1)
	go test -tags acceptance -count=1 ./acceptance/tools/ -timeout ${TEST_TIMEOUT} -v

# every suite under acceptance/ runs against a real Sonarr, and each gets its own container: the
# SDK tests add and delete series, profiles and providers of their own, which would trample the
# tool suite's library. The SDK suite's container and fakes sit on ports of their own, so the two
# can run side by side.
# SUITEDIR is the folder of a suite under acceptance/: the SDK's is named for the SDK
SUITEDIR=$(if $(filter sdk,$(1)),sonarr,$(1))
# live SUITE [EXTRA ENV] [TEST ARGS] - create a container, run one suite (sdk or tools), tear it down
define live
	@echo "==> $(1)..."
	@set -e; \
		env=".testenv-$(1).sh"; \
		export SONARR_TEST_CONTAINER=sonarr-mcp-$(1) SONARR_TEST_DATA=$${HOME}/.cache/sonarr-mcp/testenv/$(1) $(2); \
		[ "$(1)" = "sdk" ] && export SONARR_TEST_PORT=19089 SONARR_TEST_PROXY_PORT=18180 \
			SONARR_TEST_INDEXER_PORT=18181 SONARR_TEST_SAB_PORT=18182 || true; \
		.scripts/testenv.sh up | grep '^export' > "$$env"; \
		trap 'st=$$?; [ $$st -eq 0 ] || .scripts/testenv.sh logs || true; \
			.scripts/testenv.sh down; rm -f '"$$env"'; exit $$st' EXIT; \
		. ./"$$env"; \
		go test -tags acceptance -count=1 ./acceptance/$(call SUITEDIR,$(1))/ -timeout ${TEST_TIMEOUT} -v $(3)
endef

testacc-sdk: ## SDK tests in a throwaway container
	$(call live,sdk)

testacc-tools: ## Tool tests in a throwaway container
	$(call live,tools)

testacc: testacc-sdk testacc-tools ## Run both live suites, each in its own container

# Coverage has to span all three suites or it lies: the unit tests alone report
# a fraction for tools/, because almost everything real happens in the live
# suites behind the acceptance tag. Each writes binary coverage into its own
# directory and covdata merges them, which is stdlib tooling rather than a
# third-party merger.
COVERDIR?=.coverage
COVERPKG=./tools/...,./sdk/...,./lib/...,./cli/...,./internal/...
SDK=/sdk/sonarr/
COVERDIRS=$(COVERDIR)/unit,$(COVERDIR)/sdk,$(COVERDIR)/tools

cover: ## Run every suite with coverage and report the total
	@rm -rf $(COVERDIR)
	@mkdir -p $(COVERDIR)/unit $(COVERDIR)/sdk $(COVERDIR)/tools
	@echo "==> unit..."
	@go test -count=1 -coverpkg=$(COVERPKG) ./tools/ ./cli/ ./sdk/... ./lib/... ./internal/... \
		-args -test.gocoverdir=$(CURDIR)/$(COVERDIR)/unit >/dev/null
	@$(MAKE) --no-print-directory cover-sdk
	@$(MAKE) --no-print-directory cover-tools
	@go tool covdata textfmt -i=$(COVERDIRS) -o=$(COVERDIR)/coverage.all
	@# sdk/sonarr is generated, one mechanical method per operation (239 of them);
	@# what proves it is the client suite calling them, so the total is for the
	@# hand-written code and the SDK gets a line of its own (the per-package
	@# figures below include it)
	@grep -v '$(SDK)' $(COVERDIR)/coverage.all > $(COVERDIR)/coverage.out
	@(head -1 $(COVERDIR)/coverage.all; grep '$(SDK)' $(COVERDIR)/coverage.all) > $(COVERDIR)/coverage-sdk.out
	@echo
	@go tool cover -func=$(COVERDIR)/coverage.out | tail -1
	@printf 'generated SDK:\t\t\t\t\t\t(statements)\t%s\n' "$$(go tool cover -func=$(COVERDIR)/coverage-sdk.out | tail -1 | awk '{print $$NF}')"
	@echo "==> per package"
	@go tool covdata percent -i=$(COVERDIRS)

cover-sdk:
	$(call live,sdk,,-coverpkg=$(COVERPKG) -args -test.gocoverdir=$(CURDIR)/$(COVERDIR)/sdk)

cover-tools:
	$(call live,tools,,-coverpkg=$(COVERPKG) -args -test.gocoverdir=$(CURDIR)/$(COVERDIR)/tools)

cover-html: cover ## Run every suite with coverage and open the HTML report
	@go tool cover -html=$(COVERDIR)/coverage.out

record: ## Re-record the provider cassettes against the real SkyHook and services.sonarr.tv
	@echo "==> recording against the real providers (this hits the network)..."
	@# a recording only adds what a cassette lacks, so start from none: a
	@# re-record should hold what the providers answer now, nothing older
	rm -f acceptance/tools/testdata/cassettes/*.json acceptance/sonarr/testdata/cassettes/*.json
	$(call live,tools,SONARR_TEST_RECORD=1)
	$(call live,sdk,SONARR_TEST_RECORD=1)

record-check: ## Check the provider cassettes still match the real APIs, without rewriting them
	@echo "==> verifying cassettes against the real providers (this hits the network)..."
	$(call live,tools,SONARR_TEST_VERIFY=1)

testenv-up: ## Create a throwaway Sonarr and its library (eval "$$(make -s testenv-up)")
	@.scripts/testenv.sh up

testenv-down: ## Remove the throwaway Sonarr and its library
	@.scripts/testenv.sh down

check-all: build test testacc lint actionlint yamllint shellcheck typos markdownlint linkcheck-local depscheck gencheck apicheck ## Run build + tests (incl. live) + all linters + depscheck

.PHONY: default all help fmt goimports build docker generate pandorest-import pandorest-generate pandorest-diff lint lint-fix actionlint yamllint shellcheck zizmor typos typos-fix markdownlint linkcheck linkcheck-local linkcheck-external gencheck apicheck depscheck check-all install tools test test-sdk test-tools testacc testacc-sdk testacc-tools cover cover-html cover-sdk cover-tools record record-check testenv-up testenv-down
