MODULES := am-sdk apim-sdk common am-mock-server apim-mock-server

HAS_GO = [ -n "$$(find $$mod -name '*.go' -print -quit)" ]

# Every OAS is read through the GitHub API with the gh token, so a source repository turning private keeps working.
GH_RAW := gh api -H "Accept: application/vnd.github.raw"

AM_OAS_BRANCH ?= master
AM_OAS_URL := repos/gravitee-io/gravitee-access-management/contents/docs/automation/openapi.yaml?ref=$(AM_OAS_BRANCH)
AM_OAS_FILE := am-sdk/openapi/openapi.yaml

# The released APIM version (4.14.10) or the APIM branch (master, 4.14.x) the APIM SDK is generated from: see
# hack/scripts/sync-apim-oas.sh.
APIM_REF ?= master
APIM_OAS_DIR := apim-sdk/openapi

##@ 🧹 Lint

.PHONY: lint
lint: lint-vet lint-staticcheck lint-revive lint-licenses ## Run all linters

.PHONY: lint-vet
lint-vet: ## Run go vet
	@for mod in $(MODULES); do \
		if $(HAS_GO); then \
			echo "==> go vet $$mod ..."; \
			(cd $$mod && go vet ./...) || exit 1; \
		fi; \
	done

.PHONY: lint-staticcheck
lint-staticcheck: ## Run staticcheck
	@for mod in $(MODULES); do \
		if $(HAS_GO); then \
			echo "==> staticcheck $$mod ..."; \
			(cd $$mod && staticcheck ./...) || exit 1; \
		fi; \
	done

.PHONY: lint-revive
lint-revive: ## Run revive
	@for mod in $(MODULES); do \
		if $(HAS_GO); then \
			echo "==> revive $$mod ..."; \
			(cd $$mod && revive -config ../.revive.toml -formatter friendly -exclude "./**/*.gen.go" ./...) || exit 1; \
		fi; \
	done

.PHONY: lint-licenses
lint-licenses: ## Check license headers
	@echo "Checking license headers ..."
	@addlicense -check -f LICENSE_TEMPLATE.txt \
		-ignore "**/*.gen.go" \
		-ignore "**/*.gen.yaml" \
		-ignore "apim-sdk/openapi/sources/*.yaml" \
		-ignore "**/node_modules/**" \
		-ignore ".github/**" \
		-ignore ".idea/**" \
		.

.PHONY: lint-fix
lint-fix: ## Auto-fix linting issues and add license headers
	@for mod in $(MODULES); do \
		find $$mod -name '*.go' -not -name '*.gen.go' -exec goimports -w {} +; \
	done
	@addlicense -f LICENSE_TEMPLATE.txt \
		-ignore "**/*.gen.go" \
		-ignore "**/*.gen.yaml" \
		-ignore "apim-sdk/openapi/sources/*.yaml" \
		-ignore "**/node_modules/**" \
		-ignore ".github/**" \
		-ignore ".idea/**" \
		.

##@ 🔄 Generate

.PHONY: sync-oas
sync-oas: ## Write the AM Automation OAS at AM_OAS_BRANCH and the APIM one at APIM_REF (needs a gh login)
	$(GH_RAW) "$(AM_OAS_URL)" > $(AM_OAS_FILE)
	hack/scripts/sync-apim-oas.sh "$(APIM_REF)" $(APIM_OAS_DIR)

.PHONY: check-oas
check-oas: ## Fail if the committed AM or APIM OAS differs from AM_OAS_BRANCH / APIM_REF (needs a gh login)
	$(GH_RAW) "$(AM_OAS_URL)" > /tmp/am-openapi.yaml
	@diff -u $(AM_OAS_FILE) /tmp/am-openapi.yaml || { echo "OAS out of date. Run 'make sync-oas' and commit."; exit 1; }
	@rm -rf /tmp/apim-openapi
	hack/scripts/sync-apim-oas.sh "$(APIM_REF)" /tmp/apim-openapi
	@diff -ru $(APIM_OAS_DIR) /tmp/apim-openapi || { echo "OAS out of date. Run 'make sync-oas' and commit."; exit 1; }

.PHONY: generate
generate: ## Run go generate across all modules
	@for mod in $(MODULES); do \
		if $(HAS_GO); then \
			echo "==> generate $$mod ..."; \
			(cd $$mod && go generate ./...) || exit 1; \
		fi; \
	done

##@ 🧪 Test

.PHONY: test
test: ## Run tests
	@for mod in $(MODULES); do \
		if $(HAS_GO); then \
			echo "==> testing $$mod ..."; \
			if [ "$$mod" = "common" ]; then \
				(cd $$mod && go test -race ./...) || exit 1; \
			else \
				(cd $$mod && go test ./...) || exit 1; \
			fi; \
		fi; \
	done

##@ 🔧 Tools

.PHONY: tools
tools: ## Install development tools
	go install honnef.co/go/tools/cmd/staticcheck@v0.8.1
	go install github.com/mgechev/revive@v1.16.0
	go install github.com/google/addlicense@v1.2.0
	go install golang.org/x/tools/cmd/goimports@v0.50.0
