# AGENTS.md — Gravitee Automation SDKs

Universal AI agent instructions for the Gravitee Automation SDKs repository.
Consumed by: Claude Code, OpenAI Codex, GitHub Copilot, Cursor, Gemini/Jules, Windsurf, Zed, Aider, and others.

---

# Agent Guide

If you are an AI agent operating in this repository:
- You MUST read this file fully before making changes.
- You MUST follow the rules defined here.
- If any instruction conflicts with other files, this file takes precedence.

## 1. Quick Reference Commands

### Prerequisites

- Go 1.26+

### Build & Test

```bash
# Install lint/dev tools (staticcheck, revive, addlicense, goimports)
make tools

# Every OAS is read through the GitHub API, so every sync and check target needs a gh login (or GH_TOKEN) with access
# to the source repos, some of them private (gravitee-access-management, the gamma modules)

# Sync AM and APIM Automation OAS (AM_OAS_BRANCH / APIM_OAS_BRANCH, default master)
make sync-oas

# Sync the AIM and AuthZ fragments from the private gravitee-gamma-module-aim (AIM_OAS_REF) and
# gravitee-gamma-module-authz (AUTHZ_OAS_REF)
make sync-aim-oas
make sync-authz-oas

# Fail if the committed AM or APIM OAS differs from its branch, or a fragment from its ref. CI runs them in CircleCI
# (.circleci/config.yml), triggered by the oas, aim-oas and authz-oas GitHub Actions jobs through
# hack/scripts/verify-oas.mjs, because only CircleCI holds (in Keeper) the token that reads the private repos
make check-oas
make verify-aim-oas
make verify-authz-oas

# Regenerate all code (overlays + oapi-codegen)
make generate

# Run all linters (vet, staticcheck, revive, license headers)
make lint

# Auto-fix lint issues and add license headers
make lint-fix

# Run all tests across all modules
make test

# Run tests for a single module
go test ./am-mock-server/server/...

# Run a single test
go test ./am-mock-server/server/... -run TestGetDomain404SDK

# Run the mock servers
go run ./am-mock-server --port 8080
go run ./apim-mock-server --port 8080

# Run the giops CLI (reads ./config.yaml, or the file given with -c; see giops/examples/config/config.yaml)
go run ./giops am get domains -c config.yaml
go run ./giops am apply domains -f giops/examples/am/domain.yaml

# Run the giops end-to-end tests against live AM/APIM servers instead of the mocks
GIOPS_LIVE_CONFIG=/path/to/config.yaml go test ./giops/test/...
```

---

## 2. Project Context

### What Is This?

Go SDK clients, mock servers and a CLI (`giops`) for the Gravitee Access Management (AM) and API Management (APIM) Automation APIs. The SDK is generated from an OpenAPI spec using `oapi-codegen`, with OpenAPI Overlay files applied to reshape the spec before generation.

### Tech Stack

| Layer | Technology |
|-------|------------|
| Language | Go 1.26 |
| Build | Go workspace (`go.work`) |
| Code generation | oapi-codegen + OpenAPI Overlay 1.1.0 |
| HTTP (mock server) | chi v5 |
| CLI (mock servers, giops) | cobra |
| Tests | stdlib `testing` + testify |

### Modules

A Go workspace with six modules:

| Module | Role |
|--------|------|
| `common` | Shared utilities: `apicontext` (auth + base URL), `response` (status helpers + generic `Payload[T]` extractor), `store` (channel-based in-memory generic store), `errors`, `refs` |
| `am-sdk` | Generated SDK clients for AM resources (domains, data planes, applications, certificates, identity providers, reporters). All resources are generated into the single `am-sdk/pkg/sdk` package |
| `am-mock-server` | Standalone mock HTTP server implementing the same OpenAPI spec with strict-server codegen. Used for integration-testing the SDK |
| `apim-sdk` | Generated SDK client for the APIM Automation API (core APIM + the AIM and AuthZ fragments) in `apim-sdk/pkg/sdk`, with hand-written `oneof.go` (polymorphic types), `identifiable.go` (resource and list item identities), `certificate.go` (client certificate `Expired`/`Scheduled`) and `apicontext.go` (`APIContext` with cloud-token resolution) |
| `apim-mock-server` | Standalone mock HTTP server for the APIM Automation API (strict-server codegen from the merged APIM spec). Mirrors real APIM where the AM mock differs: 404 on missing hrids, deterministic ids, PUT returns the State, dry run in the handlers, parent and subscription reference checks, cascades |
| `giops` | CLI over both SDKs (modules `am`, `apim`, `portal`, `aim` and `authz`): `get`, `apply` and `delete` per resource, and module actions such as `check`. Experimental (proof of concept). Released like the mock servers: release-please tags `giops/vX.Y.Z`, goreleaser attaches the binaries (version set with `-X main.version`) |

---

## 3. Code Generation Pipeline

AM code comes from the OpenAPI spec at `am-sdk/openapi/openapi.yaml`, APIM code from `apim-sdk/openapi/openapi.yaml`. The APIM spec is itself generated: `common/cmd/mergespec` merges `apim-sdk/openapi/sources/apim.yaml` (core APIM), `sources/aim.yaml` (AIM) and `sources/authz.yaml` (AuthZ) into it (`apim-sdk/openapi/generate.go`), and it is committed. Generation is driven by `//go:generate` directives in `generate.go` files and involves two steps:

1. **Overlay merge** — `common/cmd/mergeoverlay` is a CLI tool that merges multiple YAML overlay files into one. Overlays rename models (strip `Automation` prefix via `x-go-type-name`), standardize operationIds (`get`, `list`, `upsert`, `delete`), and (for SDK clients) rewrite paths to bake `orgId`/`envId` into the server URL.
2. **oapi-codegen** — Generates typed Go clients or strict servers from the overlaid spec. Configs live under `<module>/gen/` so package directories only hold Go files (the SDK uses `am-sdk/gen/models.cfg.yaml` → `models.gen.go` and `am-sdk/gen/client.cfg.yaml` → `client.gen.go`; the mock server uses `am-mock-server/gen/server/cfg.yaml`). The experimental CRD package keeps its config and overlay in place. Paths inside a config are relative to the package directory, where `go generate` runs.

### Overlay Chains

The overlay chain differs between SDK and mock server:

| Target | Overlays merged (from `am-sdk/overlays/` or `apim-sdk/overlays/`, into a git-ignored `overlay.gen.yaml` next to the target's config under `gen/`) | What is generated |
|--------|----------------|-------------------|
| SDK (`am-sdk/pkg/sdk/`) | `models.yaml` + `operations.yaml` + `paths.yaml` (bakes org/env into the server URL and strips them from paths) | Client + models (all tags), with `WithDefaults()` from `common/templates/typedef.tmpl` |
| Mock server (`am-mock-server/server/`) | `models.yaml` + `operations.yaml` | chi strict-server + models (all tags, original paths kept) |
| CRD models (`am-sdk/pkg/crd/domain/`) | `models.yaml` + `operations.yaml` + its own `overlay.yaml` (experimental) | Models only |
| APIM SDK (`apim-sdk/pkg/sdk/`) | `models.yaml` + `oneof.yaml` (polymorphic types → hand-written `OneOf*`) + `drift.yaml` (GKO drift tags) + `operations.yaml` + `paths.yaml` | Client + models, with `WithDefaults()` and `Spec()` |
| APIM mock server (`apim-mock-server/server/`) | `models.yaml` + `oneof.yaml` + the mock's own `gen/server/oneof.yaml` (polymorphic types → `unstructured.Unstructured`, so the server does not depend on the SDK's hand-written types) + `operations.yaml` | chi strict-server + models (original paths kept, no drift tags) |

`common/templates/typedef.tmpl` (`WithDefaults()`) is shared by every target. It fills unset pointers, nil slices and maps with their defaults, and recurses into named nested types. It never sets non-pointer scalars (zero is indistinguishable from unset) and never recurses into anonymous structs.
It also gives each `<Name>State` struct whose `<Name>` struct exists a `Spec()` returning that PUT type (the APIM SDK and mock: a GET's State → the payload a PUT sends). It copies every `<Name>` field from the State, converting the ones whose type differs (such as the Application status enums); a State missing one of them fails to compile. It then calls `clearReadOnly()` on the result where the package defines one for `*<Name>` (hand-written in `apim-sdk/pkg/sdk/readonly.go`): that drops the nested read-only fields the platform refuses on PUT, copying what it clears so the State keeps them. `readonly_test.go` fails when a spec sync adds a read-only property to a PUT body: clear it there if the platform refuses it, and list it in `readOnlyInPutBodies` either way.

In `apim-sdk/pkg/sdk`, `oneof.go` must have one `OneOf<Name>` struct per `x-go-type: OneOf<Name>` in `oneof.yaml`, with a field per variant (`oneof:"<TYPE>"` tag). A new upstream variant needs a new field: unmarshal fails on an unknown `type`. `TestOneOf_EveryDiscriminatorValueHasAVariant` (`oneof_test.go`) fails on a discriminator value with no field, and a new `OneOf<Name>` type must be added to its table.

**Files ending in `.gen.go` are generated — do not edit them.**

---

## 4. Key Patterns

- **`store.Identifiable` interface** — Any type stored in `store.Store[T]` must implement `Identity() string`. The mock server's `identifiers.go` wires generated types to this interface.
- **`response.Payload[T]`** — Generic extractor that pulls `JSON200` from oapi-codegen response structs via reflection. Used in tests and intended for SDK consumers.
- **giops resources** — Each resource is a `resources.Command` registered in its module's file under `giops/cmd/` (`am.go`, `apim.go`, …): a `Kind` (the type a file decodes into, optionally with parents such as an identity provider's domain, given in the file or as a flag), and `Get`/`List`, `Put`/`DryRun` and `Delete` functions in `giops/pkg/modules/am/` or `giops/pkg/modules/apim/` (which holds `portal`, `aim` and `authz`). Flags are `core.Option` values; a resource adds its own apply flags through `AdditionalOptions`, which `Put` and `DryRun` receive.
- **giops examples** — `giops/examples/config/config.yaml` documents every config key and env var; `giops/examples/<module>/` holds one complete file per resource. `giops/test/examples_test.go` loads the config and applies every resource example on the mocks: keep them valid.
- **giops tests** — `giops/test/` runs the CLI in process against the mock servers, through a proxy that records requests. With `GIOPS_LIVE_CONFIG` set, they run against the servers that config names, skip the mock-only tests, and delete the `giops-*` resources they create before and after each test.
- **Test helpers** — `am-mock-server/server/helpers_test.go` contains reusable assertion functions (`assertSDKOK`, `assertGet404`, etc.) used across all resource test files. Each resource's tests exercise both raw HTTP and SDK client paths.

---

## 5. Conventions

- Search for similar implementations first before writing new code.
- Prefer existing patterns over inventing new ones.
- Keep changes small and reviewable; avoid unrelated refactors or reformatting.
- Never merge `main` into a branch: release-please does not accept it, and the repository disables merge commits. Rebase on `main` and push with `--force-with-lease`.
