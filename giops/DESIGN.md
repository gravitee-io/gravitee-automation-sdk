# giops design

How giops works inside, and why. For its commands, options and configuration, see the [README](README.md).

## Goals

- **One behaviour for every resource.** `get`, `apply` and `delete` act the same on an AM domain and on an
  AuthZ policy. A resource only says how to call its API.
- **A thin layer over the SDKs.** The generated AM and APIM clients make the HTTP calls. giops has no model
  of its own: files use the API's field names, and decode into the SDK's types.
- **Safe by default.** `apply` validates on the server, then asks. Skipping that takes an explicit `--yes`.
- **No state.** giops remembers nothing between two runs: no local state file, no drift detection, no
  ordering between resources. One command acts on one resource.

## Overview

```mermaid
flowchart TD
    main["main.go"] --> cmd["cmd/<br/>registers the modules and their resources"]
    cmd --> core["pkg/core, pkg/core/resources, pkg/core/actions<br/>the engine: commands, flags, dry run, prompt, output"]
    cmd --> modules["pkg/modules/am, pkg/modules/apim<br/>API calls and table columns of each resource"]
    modules --> core
    core --> config["pkg/config<br/>file and env vars"]
    modules --> sdk["am-sdk, apim-sdk<br/>generated clients"]
    config --> sdk
```

| Package | Role |
|---------|------|
| `cmd` | Wiring only: one file per module, listing its resources and the functions that serve them |
| `pkg/config` | Loads and validates the configuration; also decodes resource files (`FileToStruct`) |
| `pkg/core` | `Module` (client creation), `Option` (flags), `Confirm` (prompt), errors and dry run results |
| `pkg/core/resources` | The `get`, `apply` and `delete` commands of every resource |
| `pkg/core/actions` | Commands on a module rather than on a resource, such as `check` |
| `pkg/modules/am` | AM resources |
| `pkg/modules/apim` | APIM resources; `portal`, `aim` and `authz` below it, since they share the APIM client |

The engine never names a resource. A resource never prints, and only sees its own options, not the common ones:
that split is what keeps the behaviour the same everywhere. An action, on the other hand, prints its own output.

## Concepts

### Module

A `core.Module` is a name on the command line and a `ClientFactory`, which builds an SDK client from the
configuration. Modules follow the product areas users know, not the servers: `apim`, `portal`, `aim` and
`authz` are four modules over the same `APIMClient` and the same `gamma` section.

The client is created in the module command's `PersistentPreRunE`, so `--help` needs no configuration, and a
command only needs the section of its own module. It travels in the command's context; module functions read
it with `internal.Client(ctx)`.

### Resource

A `resources.Command` describes a resource. It has no logic, only a type and functions:

| Part | Holds | When it is nil |
|------|-------|----------------|
| `Kind` | The resource name, the type its file decodes into, its parents | Required |
| `Getter` | `Get`, `List`, `Columns` | No `List`: `get` without an id fails, saying so |
| `Applier` | `Put`, `DryRun`, `AdditionalOptions` | No `DryRun`: apply says so, then asks |
| `Deleter` | `Delete`, `DryRunDelete` | No `DryRunDelete`: delete asks at once |

Optional functions follow the API: giops claims no dry run or list the server does not have.

### Kind, identity and parents

The type of a `Kind` must implement `store.Identifiable`, as every SDK resource does. `Identity()` gives the
id whatever the API calls it: `key` or `id` in AM, `hrid` in APIM.

Some resources live under others, and the API takes the parent in the URL rather than in the body. giops
wraps those SDK types to add the parent to the file:

```go
type Reporter struct {
	Domain string `json:"domain"`
	sdk.Reporter
}
```

Only the embedded `sdk.Reporter` is sent. `WithParent(extractor, "domain")` declares the parent: it adds the
`--domain` flag, and reads the field when the flag is not set. `GetParent` returns the parents one at a time,
in the order they were declared, from the closest to the root. It uses up the `Kind`'s list as it goes, which
is why `Kind` is passed by value: every call starts from a full list.

### Option

A `core.Option` is a flag whose type comes from its default value (string, bool or int). The engine declares
the common ones. A resource adds its own apply flags through `AdditionalOptions`, which both `Put` and
`DryRun` receive, so that the dry run checks exactly what the apply sends. The flags of `--ignore-groups` and
`--ignore-members` work this way.

## What happens in a command

### Configuration

`config.Load` runs in this order:

1. Read the file. An error is kept, not returned: env vars may be enough.
2. Load `.env` from the current directory, without replacing variables already set in the shell.
3. Apply the env vars over the file. They can create a section the file lacks.
4. Drop the empty sections, then validate. When this fails, the error of step 1 is added to the message.

### apply

```mermaid
sequenceDiagram
    actor User
    participant giops
    participant API
    User->>giops: apply domains -f domain.yaml
    giops->>giops: decode the file into the SDK type
    giops->>API: PUT ?dryRun=true
    API-->>giops: the resource, with errors and warnings
    alt errors, or the request failed
        giops-->>User: the findings, exit 1
    else no error
        giops-->>User: the warnings, then "Apply? [y/N]"
        User->>giops: y
        giops->>API: PUT ?dryRun=false
        giops-->>User: domains example-domain applied successfully
    end
```

`--dry-run` stops before the question. `--yes` goes straight to the second PUT. They exclude each other, on
delete too. PUT is an upsert in both APIs, so giops never checks whether the resource exists.

YAML files are turned into JSON before decoding, because the SDK types only carry `json` tags. A field the
type does not know is ignored, which is what lets the output of `get` be applied back: `get` prints the State,
and the fields only the State has are dropped.

Read-only fields nested deeper are part of both types, so they would be sent. Only an MCP proxy has some the
API refuses: the `entityId` of a studio's tools. Its file therefore decodes as the State (`aim.McpProxy`), and
the SDK's `Spec()` removes them before the PUT.

### Dry run results

AM answers with a list of `dryRunErrors`, each with a severity; APIM with `errors.severe` and
`errors.warning`. The `internal` package of each module turns them into one `core.DynRunResult`, with
`Warnings` and `Errors`. It is returned as an `error`, and the engine tells three cases apart:

| `DryRun` returns | Meaning | Then |
|------------------|---------|------|
| `nil` | Nothing found | Ask |
| `DynRunResult` without errors | Warnings | Print them, ask |
| `DynRunResult` with errors, or any other error | Refused, or the dry run did not run | Stop, exit 1 |

### delete

The id comes from `--file`, else `--id`, else the argument. Then it goes as apply does, with the delete dry
run where the API has one.

### get

The SDK responses are all different generated types. `HandleResponse` and `HandleResponseSlice` take any of
them as a `response.BodyResponse` (status and raw body) and read the `JSON200` field by reflection, so a `Get`
is one line.

The table is built from `Columns`: a struct field by name, or an extractor function for a nested value. YAML
output goes through JSON, to get the API's field names and leave out the empty fields.

### check

AM can list its domains, so `am check` does. The APIM Automation API has no list and no environment endpoint,
so the SDK's `Probe` looks up a group that should not exist, as GKO does. "Group not found" proves that the
URL, credentials, organization and environment were accepted. APIM answers 401 to bad credentials, and 400 to
an unknown organization or environment.

## Errors

Commands return errors and never exit by themselves. Only `main` prints the error and exits with 1; cobra's
own error and usage output is off. An HTTP status outside 2xx becomes `HTTP <status>: <body>`
(`core.ExpectSuccess`), with the server's message as it is.

Mistakes in the wiring panic instead: a resource registered twice, a column naming an unknown field, an
unknown option. Running the command once in a test is enough to catch them.

## Adding a resource

For a resource named `things` in the `apim` module:

1. Add `pkg/modules/apim/thing.go` with `GetThing`, `PutThing`, `DryRunThing`, `DeleteThing` and
   `ThingColumns`. `dictionary.go` is the simplest to start from; `api_link.go` has a parent, `groups.go` an
   option.
2. Register it in `cmd/apim.go`.
3. Add `examples/apim/thing.yaml`, and apply it in `test/examples_test.go`.
4. Add `test/testdata/apim/thing.yaml`, and a test calling `testGammaResource` (`testDomainChild` for a child
   of an AM domain). Add the resource to `liveResources` in `test/cli_test.go`, children before parents.
5. Add its row to the README's resource table.

A new module also needs a `core.Module` in `cmd/cmd.go`.

## Tests

`test/` runs the real command tree in process against the AM and APIM mock servers, over HTTP. A proxy
records the requests, to assert what was sent (`dryRun=true`, then `dryRun=false`). Shared suites run the same
scenarios on most resources: apply, dry run, get, export and apply back, delete by id and by file, missing
and unknown parent.

With `GIOPS_LIVE_CONFIG` set to a configuration file, the same tests run against real servers, with the AM
domains on the data plane `GIOPS_LIVE_DATA_PLANE` (`default` when not set). They skip what
only a mock can do, and delete the `giops-*` resources before and after each test. The AIM `mcp-servers` tests
are among the skipped ones: AIM connects to the server a resource names, and the one in `testdata` does not
exist.

The mocks accept some payloads the platform refuses, so a green run on the mocks does not replace a live one.

## Known limits

- **One resource per file, no ordering.** Apply parents first.
- **No listing in APIM**, as its API has none.
- **No addressing by UUID.** Some APIM operations accept a UUID in place of a hrid, with the
  `hridContains…UUID` parameters: APIs and their children, groups, shared policy groups. giops never sends
  them.
- **An exported child loses its parent**: `get` prints the SDK type, without the wrapper's field. The parent
  has to be given again with its option.
- **An export never holds the secrets.** AIM leaves credentials out, AM leaves out the value of a client secret
  and masks passwords and keystores as `********`. They have to be added to the file before it is applied back.
- **Some APIM answers are surprising.** It refuses to apply twice a portal listing that has a `location`, keeps
  the documentations of a deleted portal, and still returns a deleted subscription and a deleted application.
- **No answer means no, with exit code 0.** A script that forgets `--yes` applies nothing and succeeds.
