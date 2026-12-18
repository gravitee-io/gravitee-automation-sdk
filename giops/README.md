# giops

`giops` is a command line client for the Gravitee Automation APIs of Access Management (AM) and
API Management (APIM). It reads, applies and deletes resources described in YAML or JSON files.

> **Experimental.** giops is a proof of concept: commands, flags and file formats may change.

[DESIGN.md](DESIGN.md) explains how it works inside, and how to add a resource.

## Install

Download the archive for your platform from the `giops/vX.Y.Z` releases of this repository, or build it
from a clone:

```bash
go install ./giops   # into $(go env GOPATH)/bin
```

`giops --version` prints the release.

## Configuration

giops connects to one or both products through five modules: `am` for AM, and `apim`, `portal`, `aim` and
`authz` for APIM (its core, its developer portal, its AI Management and its authorization resources). The
`am` module reads the `am` section of the configuration; the four APIM modules share the `gamma` section.
Declare at least one section.

### File

giops reads `./config.yaml`, or the file given with `-c` / `--config`. YAML (`.yaml`, `.yml`) and JSON
(`.json`) are accepted.

```yaml
am:
  base_url: http://localhost:8093/automation
  org_id: DEFAULT
  env_id: DEFAULT
  auth:
    bearer_token: my-am-token

gamma:
  base_url: http://localhost:8083/automation
  auth:
    basic_auth:
      username: admin
      password: admin
```

| Key | Required | Meaning |
|-----|----------|---------|
| `base_url` | yes, except APIM with `cloud_token` | Automation API root, without organization and environment |
| `org_id` | no | Organization; `DEFAULT` when left out |
| `env_id` | no | Environment; `DEFAULT` when left out |
| `auth.bearer_token` | one of the two | Token sent as `Authorization: Bearer` |
| `auth.basic_auth.username`, `auth.basic_auth.password` | one of the two | Credentials sent as HTTP Basic |
| `cloud_token` | no, APIM only | `true` when `bearer_token` is a Gravitee Cloud token: the organization comes from the token, the environment too unless the token grants several (then set `env_id`), and an empty `base_url` becomes the token's cloud gate |

[examples/config/config.yaml](examples/config/config.yaml) is a commented example with every key.

### Environment variables

Every key can also be set with an environment variable, read from the shell or from a `.env` file in the
current directory. A variable overrides the file. Variables alone can declare a module the file leaves
out.

| Variable | Key |
|----------|-----|
| `GIOPS_AM_BASE_URL` | `am.base_url` |
| `GIOPS_AM_ORG_ID` | `am.org_id` |
| `GIOPS_AM_ENV_ID` | `am.env_id` |
| `GIOPS_AM_AUTH_BEARER_TOKEN` | `am.auth.bearer_token` |
| `GIOPS_AM_AUTH_BASIC_USERNAME` | `am.auth.basic_auth.username` |
| `GIOPS_AM_AUTH_BASIC_PASSWORD` | `am.auth.basic_auth.password` |
| `GIOPS_GAMMA_BASE_URL` | `gamma.base_url` |
| `GIOPS_GAMMA_ORG_ID` | `gamma.org_id` |
| `GIOPS_GAMMA_ENV_ID` | `gamma.env_id` |
| `GIOPS_GAMMA_AUTH_BEARER_TOKEN` | `gamma.auth.bearer_token` |
| `GIOPS_GAMMA_AUTH_BASIC_USERNAME` | `gamma.auth.basic_auth.username` |
| `GIOPS_GAMMA_AUTH_BASIC_PASSWORD` | `gamma.auth.basic_auth.password` |
| `GIOPS_GAMMA_CLOUD_TOKEN` | `gamma.cloud_token` |

For example, to keep the token out of the file:

```bash
export GIOPS_AM_AUTH_BEARER_TOKEN=my-am-token
giops am check
```

## Commands

| Command | Does |
|---------|------|
| `giops <module> check` | Tells whether the module's configuration works |
| `giops <module> get <resource> [id]` | Reads one resource, or lists them |
| `giops <module> apply <resource> -f <file>` | Creates or updates a resource |
| `giops <module> delete <resource> <id>` | Deletes a resource |
| `giops completion <shell>` | Prints the completion script of bash, zsh, fish or powershell |

The modules are `am`, `apim`, `portal`, `aim` and `authz`. See [Options](#options) for the flags and
[Resources](#resources) for the resources.

```bash
giops am check
giops am apply domains -f examples/am/domain.yaml
giops am get domains
giops am get domains example-domain -o yaml
giops am delete domains example-domain
```

### check

`check` prints `module <module> is accessible` when the server is reachable and accepts the credentials,
organization and environment. Otherwise it fails with the server's answer, such as `HTTP 401` for wrong
credentials.

### get

`get <resource>` lists the resources, where the API can list them (AM only); `get <resource> <id>` reads
one. It prints a table, or YAML or JSON with `-o`.

The YAML or JSON of one resource can be applied back, with these limits:

- The API does not return the parents a resource lives in. Give them again with their options:

  ```bash
  giops am get reporters example-reporter --domain example-domain -o yaml > reporter.yaml
  giops am apply reporters -f reporter.yaml --domain example-domain
  ```
- AM `secrets` come back without their value, see [below](#am-client-secrets-write-only-value).
- AM masks the passwords and keystores of `certificates` and `identityproviders` as `********`. Put the real
  values back before applying, or AM refuses the file or may save the mask.
- AIM never returns credentials, such as the token of an `mcp-proxies` upstream. Add them to the file again,
  or the apply is refused.

### apply

The file holds one resource, in YAML or JSON, with the same field names as the API.

By default, apply first runs a dry run: the server validates the resource without saving it, and giops
prints its errors and warnings. Errors stop there. Otherwise giops asks `Apply?`; any answer other than
`y` or `yes` applies nothing. Without a terminal to answer, as in CI, use `--yes`: no answer means no, and
giops still exits with 0.

### delete

Like apply, delete asks first (`Delete?`); any answer other than `y` or `yes` deletes nothing. When the API
has a delete dry run for the resource, giops runs it before asking and prints its result; errors stop there
(a PDP gateway delete is refused while a policy or an entity targets only that gateway).

The resource is the one in `--file`, else the `--id`, else the argument.

## Options

| Option | Commands | Default | Meaning |
|--------|----------|---------|---------|
| `-c`, `--config` | all | `./config.yaml` | Configuration file |
| `-h`, `--help` | all | | Print the help of the command |
| `-v`, `--version` | `giops` alone | | Print the release |
| `-o`, `--output` | `get` | table | `yaml` or `json` instead of a table |
| `-f`, `--file` | `apply` (required), `delete` | | File of the resource. delete reads the id and the parents from it |
| `-i`, `--id` | `delete` | | Id of the resource to delete, instead of the argument |
| `-d`, `--dry-run` | `apply`, `delete` | `false` | Stop after the dry run, or before the question when there is none. Not with `--yes` |
| `-y`, `--yes` | `apply`, `delete` | `false` | Act at once, without the dry run or the question. Not with `--dry-run` |
| `--domain` | `get`, `apply`, `delete` | from the file | Parent of AM `identityproviders`, `reporters`, `certificates`, `applications` and `secrets` |
| `--application` | `get`, `apply`, `delete` | from the file | Parent of AM `secrets` |
| `--api` | `get`, `apply`, `delete` | from the file | Parent of APIM `documentations`, `links` and `subscriptions` |
| `--portal` | `get`, `apply`, `delete` | from the file | Parent of portal `documentations`, `links` and `listings` |
| `-g`, `--ignore-groups` | `apply` | `false` | APIM `apis` and `applications`: save without the `groups` |
| `-m`, `--ignore-members` | `apply` | `false` | APIM `groups`: save without the `members` |
| `-p`, `--print-result` | `am check` | `false` | Also print, as JSON, the domains the check read |

## Resources

Every resource has `get` by id, `apply` and `delete`. The columns say what differs: whether `get` can list
(the APIM Automation API has no list endpoint), whether apply and delete have a dry run, and the options
only some resources have.

| Module | Resource | Id | List | Apply dry run | Delete dry run | Parent options | Apply options | Example |
|--------|----------|----|------|---------------|----------------|----------------|---------------|---------|
| `am` | `domains` | `key` | yes | yes | no | — | — | [domain.yaml](examples/am/domain.yaml) |
| `am` | `identityproviders` | `key` | yes | yes | no | `--domain` | — | [identity-provider.yaml](examples/am/identity-provider.yaml) |
| `am` | `reporters` | `key` | yes | yes | no | `--domain` | — | [reporter.yaml](examples/am/reporter.yaml) |
| `am` | `certificates` | `key` | yes | yes | no | `--domain` | — | [certificate.yaml](examples/am/certificate.yaml) |
| `am` | `applications` | `key` | yes | yes | no | `--domain` | — | [application.yaml](examples/am/application.yaml) |
| `am` | `secrets` | `key` | yes | yes | no | `--application`, `--domain` | — | [secret.yaml](examples/am/secret.yaml) |
| `am` | `dataplanes` | `id` | yes | no | no | — | — | [dataplane.yaml](examples/am/dataplane.yaml) |
| `apim` | `groups` | `hrid` | no | yes | no | — | `-m`, `--ignore-members` | [group.yaml](examples/apim/group.yaml) |
| `apim` | `apis` | `hrid` | no | yes | no | — | `-g`, `--ignore-groups` | [api.yaml](examples/apim/api.yaml) |
| `apim` | `documentations` | `hrid` | no | yes | no | `--api` | — | [api-documentation.yaml](examples/apim/api-documentation.yaml) |
| `apim` | `links` | `hrid` | no | yes | no | `--api` | — | [api-link.yaml](examples/apim/api-link.yaml) |
| `apim` | `applications` | `hrid` | no | yes | no | — | `-g`, `--ignore-groups` | [application.yaml](examples/apim/application.yaml) |
| `apim` | `subscriptions` | `hrid` | no | no | no | `--api` | — | [subscription.yaml](examples/apim/subscription.yaml) |
| `apim` | `dictionaries` | `hrid` | no | yes | no | — | — | [dictionary.yaml](examples/apim/dictionary.yaml) |
| `apim` | `shared-policy-groups` | `hrid` | no | yes | yes | — | — | [shared-policy-group.yaml](examples/apim/shared-policy-group.yaml) |
| `portal` | `portals` | `hrid` | no | yes | no | — | — | [portal.yaml](examples/portal/portal.yaml) |
| `portal` | `themes` | `hrid` | no | yes | no | — | — | [theme.yaml](examples/portal/theme.yaml) |
| `portal` | `documentations` | `hrid` | no | yes | no | `--portal` | — | [documentation.yaml](examples/portal/documentation.yaml) |
| `portal` | `links` | `hrid` | no | yes | no | `--portal` | — | [link.yaml](examples/portal/link.yaml) |
| `portal` | `listings` | `hrid` | no | yes | no | `--portal` | — | [listing.yaml](examples/portal/listing.yaml) |
| `aim` | `mcp-proxies` | `hrid` | no | yes | no | — | — | [mcp-proxy.yaml](examples/aim/mcp-proxy.yaml) |
| `aim` | `mcp-servers` | `hrid` | no | yes | no | — | — | [mcp-server.yaml](examples/aim/mcp-server.yaml) |
| `authz` | `pdps` | `hrid` | no | yes | yes | — | — | [pdp.yaml](examples/authz/pdp.yaml) |
| `authz` | `schemas` | `hrid` | no | yes | no | — | — | [schema.yaml](examples/authz/schema.yaml) |
| `authz` | `entities` | `hrid` | no | yes | yes | — | — | [entity.yaml](examples/authz/entity.yaml) |
| `authz` | `policies` | `hrid` | no | yes | yes | — | — | [policy.yaml](examples/authz/policy.yaml) |

### Parents

A child resource lives in its parents: an AM identity provider, reporter, certificate or application in a
security domain; an AM client secret in an application of a domain; an APIM API documentation, link or
subscription in an API; a portal documentation, link or listing in a portal. Name each parent's id with a
field in the file (`domain`, `application`, `api`, `portal`), or with the option of the same name on `get`,
`apply` and `delete`. The option wins over the file.

```bash
giops am apply identityproviders -f examples/am/identity-provider.yaml
giops am get identityproviders --domain example-domain
giops am apply secrets -f examples/am/secret.yaml --application other-app   # into other-app, not the file's
giops am get secrets example-secret --domain example-domain --application example-app
giops apim delete subscriptions example-subscription --api example-api
```

AuthZ entities also have `parents`, but those are links between entities in the authorization graph, sent
in the body: entities are not giops children.

### APIM apis and applications: `--ignore-groups`

`apply apis -g` / `--ignore-groups`, and the same on `applications`, saves the resource without its
`groups`: the groups already in APIM are left as they are. It applies to the dry run too.

```bash
giops apim apply apis -f examples/apim/api.yaml --ignore-groups
```

### APIM groups: `--ignore-members`

`apply groups -m` / `--ignore-members` saves the group without its `members`: the members already in APIM
are left as they are. It applies to the dry run too.

```bash
giops apim apply groups -f examples/apim/group.yaml --ignore-members
```

### APIM subscriptions and AM data planes: no apply dry run

Their API has no dry run. `apply` prints "Dry run is not configured", then asks before applying;
`--dry-run` stops there and saves nothing, `--yes` applies at once.

### AM client secrets: write-only value

The API never returns a secret's `value`, and needs it on every apply: re-applying the stored value does
nothing, another value is refused. So `get secrets -o yaml` cannot be applied back. A secret is immutable:
to rotate it, apply a secret with a new key, then delete the old one.
