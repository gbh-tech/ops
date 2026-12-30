<!-- omit in toc -->
# :hammer_and_wrench: gbh.tech - Ops CLI

<!-- omit in toc -->
## :books: Content

- [:memo: Overview](#memo-overview)
- [:zap: Requirements](#zap-requirements)
  - [System](#system)
  - [External](#external)
  - [Development](#development)
- [:package: Installation](#package-installation)
  - [Install script (recommended)](#install-script-recommended)
  - [From Source](#from-source)
  - [Using `go install`](#using-go-install)
  - [Pre-built binaries](#pre-built-binaries)
  - [Development Setup](#development-setup)
- [:rocket: How to use](#rocket-how-to-use)
  - [Basic Usage](#basic-usage)
  - [Configuration](#configuration)
  - [Docs for AI agents](#docs-for-ai-agents)
- [:gear: Commands](#gear-commands)
  - [`kube-config`](#kube-config)
  - [`registry-login`](#registry-login)
  - [`deploy`](#deploy)
  - [`ecs`](#ecs)
  - [`drift`](#drift)
  - [`git`](#git)
  - [`secrets`](#secrets)
  - [`local`](#local)
  - [Global flags](#global-flags)
- [:test\_tube: Test](#test_tube-test)
  - [Running tests](#running-tests)
  - [Linting](#linting)
  - [Build](#build)
  - [CI/CD](#cicd)
- [:handshake: Contributing](#handshake-contributing)
- [:page\_facing\_up: License](#page_facing_up-license)
- [:speech\_balloon: Support](#speech_balloon-support)

## :memo: Overview

**Ops** is an all-purpose deployment automation tool tailored for DevOps &
SRE teams. Built in Go, it provides a unified CLI interface for managing
deployments, Kubernetes configurations, container registries, secrets, and
various DevOps operations across different cloud environments (AWS, Azure,
and more).

This tool streamlines common DevOps workflows by combining multiple operations
into a single, easy-to-use command-line interface, reducing the complexity of
managing multi-cloud deployments and infrastructure operations.

## :zap: Requirements

### System

- **Go**: 1.23.6 or later
- **Operating System**: macOS, Linux, or Windows

### External

The following tools are required for full functionality:

- **AWS CLI**: 2.24.5 or later (for AWS operations)
- **Werf**: 2.26.4 or later (for deployment operations)
- **Helm**: 3 or 4 (for the helm backend), with the plugin
  [helm-diff](https://github.com/databus23/helm-diff#install) 3.15.1 or later
  for `ops plan`
- **SOPS**: 3.9 or later (for `helm.secrets_format: sops`)
- **kubectl**: For Kubernetes operations
- **Docker**: For container operations

### Development

- **Node.js**: 22.13.0 (for development and release automation)
- **GoReleaser**: 2.7.0 (for building releases)

## :package: Installation

### Install script (recommended)

Install the latest release into `~/.ops/bin` (no sudo, adds itself to your
shell `PATH`):

```bash
curl -fsSL https://ops.gbh.tech/install | bash
```

Pin a specific version:

```bash
curl -fsSL https://ops.gbh.tech/install | bash -s -- v1.3.0
# or
OPS_VERSION=v1.3.0 curl -fsSL https://ops.gbh.tech/install | bash
```

Override the install location or opt out of the PATH edit:

```bash
OPS_INSTALL_DIR=/opt/ops OPS_NO_MODIFY_PATH=1 \
  curl -fsSL https://ops.gbh.tech/install | bash
```

Supported platforms: Darwin (arm64, x86_64) and Linux (arm64, x86_64, i386) —
matching the archives produced by [`.goreleaser.yaml`](.goreleaser.yaml). The
script downloads the release tarball from
[GitHub Releases](https://github.com/gbh-tech/ops/releases), verifies its
SHA-256 checksum, extracts the binary, and updates `~/.bashrc`, `~/.zshrc`,
`~/.bash_profile`, or `~/.config/fish/config.fish` as appropriate.

The script is served by the [`worker/`](worker) Cloudflare Worker; the
script source lives at [`install.sh`](install.sh) and can also be used via
`curl -fsSL https://raw.githubusercontent.com/gbh-tech/ops/main/install.sh | bash`
as a fallback.

### From Source

1. Clone the repository:

   ```bash
   git clone <repository-url>
   cd ops
   ```

2. Build from source:

   ```bash
   go build -o ops
   ```

3. Install globally (optional):

   ```bash
   go install
   ```

### Using `go install`

```bash
go install github.com/gbh-tech/ops@latest
```

### Pre-built binaries

Download the latest binary from the
[releases page](https://github.com/gbh-tech/ops/releases).

### Development Setup

If you're contributing to the project:

1. Install development tools:

   ```bash
   # Using asdf (recommended)
   asdf install

   # Or install tools manually according to .tool-versions
   ```

2. Install dependencies:

   ```bash
   go mod download
   ```

## :rocket: How to use

The `ops` tool is designed with a simple command structure that follows the
pattern:

```bash
ops [command] [subcommand] [flags]
```

### Basic Usage

1. Check version:

   ```bash
   ops --version
   ```

2. Get help:

   ```bash
   ops --help
   ops [command] --help
   ```

3. Set target environment:
   Most commands support the `-e` or `--env` flag to specify the target
   environment:

   ```bash
   ops [command] --env production
   ```

### Configuration

The tool uses configuration files to manage different environments and
settings. Configure your environments and cloud credentials according to your
infrastructure setup.

### Docs for AI agents

An agent that works in a repository that uses `ops` starts at
[`llms.txt`](llms.txt). It is the index of these files:

- [`docs/agent-guide.md`](docs/agent-guide.md): the config files, the command
  for each task, and the commands that change state.
- [`docs/upgrading.md`](docs/upgrading.md): the procedure to change the `ops`
  version of a repository, and the replacement of each removed command.

Read them at the tag of the version that the repository installs, for example
`https://raw.githubusercontent.com/gbh-tech/ops/<tag>/llms.txt`.

## :gear: Commands

### `kube-config`

The cluster is `k8s.cluster_name`, or `k8s.cluster_name_prefix` plus the
environment (`--env`, or `env` of the config).

```bash
# Configure kubectl context for AWS EKS
ops kube-config

# Use an explicit cluster name
ops kube-config --cluster-name gbh-production

# Configure kubectl context for Azure AKS (the config must select azure)
ops kube-config --env stage
ops kube-config --provider azure --cluster-name gbh-staging --resource-group gbh-rg
```

The AKS login needs the Azure CLI (`az`) with an active session and the `azure:`
section in `.ops/config.yaml`. It always fetches the credentials, replaces a
kube config entry with the same name, and selects it.

```yaml
azure:
  location: eastus
  resource_group: example-rg
  subscription_id: 00000000-0000-0000-0000-000000000000
```

- The resource group is `--resource-group`, then `AZURE_RESOURCE_GROUP`, then
  `azure.resource_group`.
- The subscription is `AZURE_SUBSCRIPTION_ID`, then `azure.subscription_id`. ops
  does not change the active subscription of `az`.
- The command writes the context `k8s.context`, or the cluster name.

### `registry-login`

Supports ECR and Azure Container Registry. For Azure, set `registry.url` to
`<name>.azurecr.io`.

```bash
# Login to the registry derived from the config
ops registry-login

# Login to an explicit registry URL
ops registry-login --url 123456789012.dkr.ecr.us-east-1.amazonaws.com

# Login to the registry of an environment (aws.accounts without registry.account_id)
ops registry-login --env stage
```

The login token comes from the region `aws.region` of the config. An explicit
URL must name a registry in that region, or the login fails.

### `deploy`

`ops deploy` deploys with the deployment backend that `.ops/config.yaml`
selects (`ops config` prints it). The `--env` flag is required.

```bash
# ECS: register the task definition, run migrations, update the service
ops deploy --app my-app --env production --tag v1.2.3

# werf: run "werf converge"
# helm: run "helm upgrade --install"
ops deploy --env production

# Print what a deployment would apply ("werf render" with the werf backend)
ops render --env staging

# werf only: remove the release of an environment ("werf dismiss")
ops destroy --env staging

# werf: show what a deployment would change; builds and pushes the images
# helm: show what a deployment would change
ops plan --env staging

# werf v3 only: build and roll out some images of werf.yaml
ops deploy --env staging --service api --service worker
```

`--skip-migrations` applies to the ecs backend only, and `--repo` and `--service`
to the werf backend only. `--app` and `--app-config` select an app: see
[Many apps in one repository](#many-apps-in-one-repository). The helm backend
uses no other flag than these two and `--env`. A flag that the active backend
does not use stops the command. An
empty `--env` value also stops `ops deploy`, `ops render` (werf and helm) and
`ops destroy`: these commands do not use the default environment of the config.

`ops deploy werf --command <command>` stays for the other werf commands
(`build` and `export`; `export` needs `--tag`). An unknown command stops with an
error.

#### Many apps in one repository

One `.ops/config.yaml` has the general settings, and each app has a
`<app>/deploy/config.toml` under `apps_dir`. All the commands run from the
directory of `.ops/`. The apps can use different backends.

```yaml
# .ops/config.yaml
deployment: helm           # the backend of an app that sets none
apps_dir: "."              # default: apps
azure:
  location: eastus
  resource_group: example-rg
k8s:
  context: example
helm:                      # the defaults of all the helm apps
  namespace: monitoring
  values_files: ["values/{env}.yaml"]
  atomic: true
```

```toml
# loki/deploy/config.toml
[global]
name = "loki"

[global.helm]
chart = "oci://ghcr.io/grafana-community/helm-charts/loki"
version = "22.8.0"

[stage.helm]               # wins over [global.helm] for --env stage
version = "22.9.0"
```

```toml
# gateway/deploy/config.toml
[global]
name = "gateway"
deployment = "werf"        # ecs, werf or helm; only [global] accepts it

[global.werf]
version = 3
values_files = [".helm/values/{env}.yaml"]
```

```bash
ops plan --app loki --env stage
ops deploy --app loki --env stage
ops config --app gateway --env stage   # print the settings of one app
ops catalog                            # list the apps and their backends
```

- `[global.helm]` and `[global.werf]` have the keys of the `helm:` and `werf:`
  blocks below. A key of the app replaces the general value, also for a list.
- `--deployment` wins over the app, and the app wins over the general config.
- ops runs helm and werf in the directory of the app, so the files of the two
  blocks, `werf.yaml` and `.werf_secret_key` are relative to it. A relative
  `helm.chart` of the general config is relative to the general config.
- The name of the app is the default of `helm.release`, and `{project}` of
  `werf.repo`. Set `helm.release` in the app and not in the general config.
- `plan`, `deploy`, `render`, `destroy`, `config`, `secrets encrypt` and
  `secrets decrypt` accept an app of the werf or the helm backend. With
  `deployment: werf` in the general config, `--app` of `ops logs` and
  `ops restart` is a Kubernetes Deployment and not an app.
- An app with `deployment = "ecs"` in a repository with another general backend
  works with `ops deploy`, `ops render` and the operation commands of the ecs
  backend. For `ops secrets list`, also pass `--deployment ecs`.
- A command changes one app. Without `--app`, werf and helm use the one release
  of the general config, as in a repository with one app.

#### werf backend

```yaml
project: example           # the namespace is <project>-<env>
registry:
  url: example.azurecr.io
k8s:
  cluster_name: example    # accepts {env}
  context: example         # accepts {env}; ops passes it as --kube-context
werf:
  version: 3               # stop with another major version of werf
  repo: "{registry}/{env}" # default "{registry}/{env}/{project}"
  atomic: true             # roll back a release that fails
  values_files: [".helm/values/{env}.yaml", ".helm/env-vars.yaml"]
  secrets_files: [".helm/secrets/{env}.yaml"]
  env_files:               # written before a build
    - path: apps/web/.env
      configmap: web
```

- A missing entry of `values_files` or `secrets_files` stops the command, and so
  does a missing `werf.values` or `werf.secrets` path with `{env}`. ops skips a
  missing path without `{env}`.
- Use `{env}` in at least one entry: without it, ops cannot detect a wrong `--env`.
- `werf.values` and `werf.secrets` accept a directory per environment, such as
  `.helm/values/{env}`. A directory without `{env}` stops the command.
- Without `k8s.context`, werf uses the current context of the machine.
- `--service` limits the images, and werf still applies the full chart. The chart
  must supply an image for the other services, for example the running one.
- `--tag` adds the tag `<image>-<tag>` to each image.
- ops passes `--dev` to werf, so a deployment includes uncommitted changes.

#### helm backend

Use it for a public chart, and for a chart in the repository that builds no
image. A repository that builds images uses the werf backend.

```yaml
project: grafana
deployment: helm
k8s:
  context: example         # accepts {env}; mandatory
helm:
  repository: https://grafana.github.io/helm-charts
  chart: grafana
  version: 8.10.1          # an exact version
  release: grafana         # accepts {env}; default: project
  namespace: monitoring    # accepts {env}; mandatory
  values_files: ["values/{env}.yaml"]
  secrets_files: ["secrets/{env}.yaml"]
  secrets_format: sops     # "werf" (default) or "sops"
  atomic: true             # roll back a release that fails
```

| Source of the chart | `repository` | `chart` | `version` |
| ------------------- | ------------ | ------- | --------- |
| Chart repository | `https://...` | the name | mandatory |
| OCI registry | not set | `oci://<host>/<path>/<name>` | mandatory |
| This repository | not set | `./chart` | not set: `Chart.yaml` has it |

- One `.ops/config.yaml`, or one app of a mono-repo, has one release. The cloud
  section (`aws:` or `azure:`) stays mandatory.
- `ops plan` runs `helm diff upgrade`. It shows a manual change of a field that
  the chart sets, and hides the values of each Secret.
- With Helm 4, `ops deploy` stops with a conflict when another tool changed such
  a field, for example `kubectl patch`. Set the field to the value of the chart
  again, then deploy.
- `ops render` runs `helm template` and hides the values of each Secret, so its
  output is not a manifest to apply.
- ops hides values in a Secret only. A chart that writes a secret value in
  another object, such as a ConfigMap, shows it.
- ops also hides a line of an error, or of the notes of a chart, that has a value
  of `secrets_files`. A value with fewer than 6 characters hides a line only when
  it is in quotes.
- ops does not use the values of the last release (`--reuse-values`). Before the
  first deployment of a release that exists, put its values in the files.
- A missing file stops the command. Use `{env}` in at least one file: without
  it, ops cannot detect a wrong `--env`.
- For a chart with dependencies, run `helm dependency build` first.
- `ops destroy`, `ops restart` and `ops logs` do not support the helm backend.

The files of `secrets_files` are encrypted in the repository. ops decrypts them
to a temporary directory that only the user can read, and removes it when helm
stops. `ops secrets encrypt` and `ops secrets decrypt` change the files in place.

- `werf` uses the `werf` CLI and `.werf_secret_key`.
- `sops` uses the `sops` CLI, with the keys of `.sops.yaml` (for example age,
  Azure Key Vault or AWS KMS). It does not need werf.

### `restart` and `logs`

On the werf backend, `--app` is a Kubernetes Deployment in the namespace
`<project>-<env>`. `ops logs` prints one of its pods. `ops restart` has no ecs
backend.

```bash
ops logs --env stage --app worker --since 30m
ops restart --env stage --app worker
ops restart --env stage --all
```

### `ecs`

Manages deployments, migrations, and operations for ECS-based services.
The operation commands are at the top level (`ops render`, `ops status`,
`ops wait`, `ops rollback`, `ops db-migrate`, `ops schedule-run`, `ops run`,
`ops shell`, `ops cleanup`, `ops logs`, `ops vars`, `ops port-forward`,
`ops db-proxy`). Version 1.27.0 removed the `ops ecs <command>` form: see the
[upgrade guide](docs/upgrading.md) for the replacement of each command.
The `--app` flag is optional in single-repo mode and required in mono-repo mode
(`repo_mode: mono` in `.ops/config.yaml`).
Cluster names in `.ops/config.yaml` can include `{env}` placeholders (for example
`ecs.cluster: lighthouse-platform-{env}`), which are resolved per `--env` for ECS
API calls.

```bash
# Deploy an app: register task definition, run migrations, update service
ops deploy --env production --app my-app --tag v1.2.3

# Dry-run: print the resolved task definition without deploying
ops render --env staging --app my-app --tag v1.2.3

# Show current ECS service status
ops status --env production --app my-app

# Wait for the service to reach a stable state
ops wait --env production --app my-app

# Roll back the service to the previous task definition revision
ops rollback --env production --app my-app

# Run a standalone migration, including at zero replicas; requires an existing ECS service with valid network configuration
ops db-migrate --env production --app my-app

# Run a configured scheduled task immediately
ops schedule-run daily-cleanup --env production --app my-app

# Remove old task definition revisions, keeping the latest 5 (default)
ops cleanup --env production --app my-app --keep 5

# Tail recent CloudWatch logs for a service (default: last 10 minutes)
ops logs --env production --app my-app --since 30m
```

Automatic migrations during `ops deploy` run only when the app has more
than zero replicas. The explicit `ops db-migrate` command can run for an app
with `replicas = 0`; both paths still require `database_migrations = true` and a
non-empty `migration_command`, and explicit migration requires an existing ECS
service resource that provides valid network configuration.

ECS service operations target `name` exactly from the app's `deploy/config.toml`
by default. This is a breaking change from the legacy `{name}-{env}` service
target. Set `append_environment = true` in `[global]` or an environment section
to opt in to the legacy behavior for services that still use suffixed names. For
example, `[stage] append_environment = true` lets `name = "subgraph-users"`
deploy the `subgraph-users-stage` task family to the existing
`subgraph-users-stage` ECS service, while the default deploys to
`subgraph-users`. Run `ops render --env stage --app subgraph-users` to
verify the resolved service target and append setting before deploying.

### `drift`

Compares an environment with a manifest and lists the units that do not run the
image the manifest names. It only reads; deciding what to deploy, and deploying
it, stay with the caller. A deployment pipeline can use it to roll every unit
whose image differs from the manifest, not only what one commit changed, so a
unit that a failed deployment left on the image of an older manifest tag is
picked up by the next one. The rules below say what is compared; what they
leave out, drift cannot see.

A unit is an app that `ops catalog` discovers: a directory under `app_dirs`
with a `deploy/config.toml`, whose `[global]` section sets its `name` (the unit
ID) and its `kind`.

The manifest is a JSON file whose `applications` object maps unit IDs to image
tags. The object is required and a tag cannot be empty. An `environment` field,
when present, must match `--env`. Other fields are ignored.

```json
{
  "environment": "stage",
  "applications": {
    "api": "1.4.0-0a1b2c3",
    "worker": "1.4.0-0a1b2c3"
  }
}
```

```bash
# Show every unit of an environment: ID, kind, status and reason
ops drift --env stage --manifest deploy/environments/stage.json

# The IDs that are not in sync, comma-separated (an empty line when none)
ops drift --env stage --manifest deploy/environments/stage.json --format ids

# Every unit as JSON
ops drift --env stage --manifest deploy/environments/stage.json --format json

# Exit with status 1 when a unit is not in sync, or when nothing was compared,
# for a gate
ops drift --env stage --manifest deploy/environments/stage.json --exit-code
```

Each unit of kind `ecs` or `lambda` that the manifest names gets one status:

| Status        | Meaning                                                                                                     |
| ------------- | ----------------------------------------------------------------------------------------------------------- |
| `in-sync`     | It runs the image of its manifest tag                                                                       |
| `out-of-sync` | It runs another image, or a rollout is not complete. A deployment at the manifest tag brings it in sync      |
| `missing`     | Its service, function or image repository does not exist in the environment. Provision it; a deployment fails until then |
| `unreadable`  | Its state could not be read                                                                                 |

`--format ids` lists every unit that is not `in-sync`, so a caller that deploys
the list never skips a unit it could not read. A `missing` unit is in the list
too, and its deployment fails until its infrastructure exists; read the
statuses from `--format json` to stop before deploying.

- An ECS unit is in sync when the task definition of its service names the
  image a deployment at that tag would, its rollout is complete, and every
  running task has that tag's digest. A service scaled to zero is compared by
  its task definition alone. An image outside the registry is compared by its
  reference, without a digest, and an image the unit's config pins to its own
  tag or digest is compared with that one.
- Only the service is compared. The scheduled tasks of a unit and the
  schedules that run them are not, so a deployment that updated the service and
  then failed to update the schedules still reads as in sync.
- A Lambda unit is in sync when its last update succeeded and its unpublished
  version (`$LATEST`) runs that tag's digest. ops does not deploy Lambda
  functions, so tell it how they are named with `lambda.function_name` in
  `.ops/config.yaml`, for example
  `lambda.function_name: my-platform-{service}-{env}`. Its image is looked up
  in the same registry repository a service of that name would use.
- The tag of a multi-platform image names an index. A unit that runs any image
  the index lists is in sync.
- The registry is read where `registry.url` points, which can be another
  account or region. The caller needs `ecr:DescribeImages` and
  `ecr:BatchGetImage` there.
- Units of any other kind have no running state and are left out, as are
  manifest entries that are not in the catalog and catalog units the manifest
  does not name.

### `git`

```bash
# Extract ticket ID from current branch
ops get-ticket-id
```

### `secrets`

`ops secret` is an alias of `ops secrets`.

```bash
# List the secrets of an app and their Secrets Manager references (ecs backend)
ops secrets list --app api --env stage

# Load the secrets of an environment into the current shell (ecs backend)
eval "$(ops secrets export --app api --env local)"

# Encrypt a werf secret file (werf backend)
ops secrets encrypt --env production

# Decrypt a werf secret file (werf backend)
ops secrets decrypt --env staging

# helm backend: the same commands change each file of helm.secrets_files
ops secrets encrypt --env production
```

`ops secrets export` prints one `export NAME='value'` line for each entry of
the `[<env>.secrets]` section of the app config. It fetches the values from
the secret provider (see below).

- It reads the `[<env>.secrets]` section only. It does not read
  `[global.secrets]`, which the deployed environments share.
- It stops when the app config has no `[<env>]` section, or when the section
  declares no secrets.
- On an error it prints nothing on stdout and exits with a non-zero status, so
  `eval` never loads a partial set of variables.
- When stdout is a terminal it prints the variable names only.
- The values exist in the memory of the shell only. The command writes no
  file.
- Each read goes to the region of the secret: the region of
  `ecs.secret_arn_prefix` when it is set, and `aws.region` when it is not.
- A secret name that ends in a hyphen and six characters (for example
  `api/pre-stable`) is read by its name in the account of the caller, because
  a partial ARN cannot identify it. For a secret of that form in another
  account, write its full ARN in the `secret` field of the entry.

A minimal section for a local environment, with the values in the secret
`<name>/local`:

```toml
[local]
secrets = ["DATABASE_URL", "API_TOKEN"]
```

#### Secret provider

The `secrets:` section of `.ops/config.yaml` selects where `ops secrets export`
and `ops local` read the values from. It does not change a deploy: an ECS task always gets
its secrets from AWS Secrets Manager, and `ops secrets list` always shows the
Secrets Manager references.

```yaml
secrets:
  provider: 1password      # aws (default) | 1password
  onepassword:
    vault: Example Vault   # required for 1password
```

- `aws`: the default secret is `<name>/<env>` in AWS Secrets Manager, and each
  entry is a key of its JSON value. ops uses `aws.profile` of the config when
  it is set, and the AWS session of the caller when it is not.
- `1password`: the default item has the title `<name>/<env>` in the vault, and
  each entry is the label of a field of the item. ops runs the 1Password CLI
  (`op`), which must be installed and signed in. A label that two fields of an
  item share stops the command.

These defaults apply to an entry without an override. An entry of
`[<env>.secrets]` can name another key, another secret, or the two:

```toml
[local.secrets]
DATABASE_URL = "DATABASE_URL"                              # default secret or item, same name
API_TOKEN = "token"                                        # default secret or item, key or field "token"
SHARED_KEY = { secret = "shared/example" }                 # secret or item "shared/example", key or field "SHARED_KEY"
OTHER_KEY = { secret = "shared/example", key = "other" }   # secret or item "shared/example", key or field "other"
```

With `1password`, `secret` is the title of an item in the same vault, and
`key` is the label of a field. A `secret` with a full `arn:` value stops the
command, because only AWS Secrets Manager can read it.

#### Personal secret

A developer can keep the values that differ from those of the team in a
personal secret, for example a private API key. `secrets.personal.name` turns
it on:

```yaml
secrets:
  personal:
    name: personal/{user}   # {user} is the IAM user name of the AWS credentials
```

- The `ops local` commands read the personal secret after the secrets of the
  units. No other command and no deploy reads it.
- The value of the secret is a JSON object. Each key is a variable name, and
  each value is a string.
- `ops local env` adds each key to its output, and a key replaces a value of
  the same name.
- `ops local deploy` and `ops local run` replace the value of a secret that a
  unit declares. They ignore each other key, because the Compose file has a
  variable only for a declared secret.
- The personal secret is optional: a developer without one gets the values of
  the team. Each other error of the read stops the command, for example an
  access error.
- For AWS credentials that do not belong to an IAM user, such as an assumed
  role, ops skips the personal secret and prints a warning. Set
  `OPS_PERSONAL_SECRET` to the name or the ARN of the secret. The variable
  replaces `secrets.personal.name`; it has no effect when the config does not
  set that key.
- The personal secret needs the `aws` provider. With `provider: 1password`,
  `secrets.personal` stops the command.
- ops makes no call for the personal secret when the config does not set it.
- Give each developer access to their secret only. With the name above, an
  IAM policy can use `personal/${aws:username}` in the resource, with
  `-??????` for the suffix that Secrets Manager adds to the ARN of a secret.
  If the command stops with an access error for a developer who has no
  personal secret, also allow the name without the suffix.

The two commands need the `ecs` deployment backend on AWS in the ops config,
because they read `deploy/config.toml`.

`--root` is a flag of `encrypt` and `decrypt`. Put it after the subcommand:
`ops secrets encrypt --root`.

### `local`

Runs the local environment of the repository with Docker Compose. It needs
Docker with the Compose plugin.

```bash
# Build the images and start all the units and the dependencies
ops local deploy

# Dev mode: bind mounts and the dev command of each unit that has [local.dev]
ops local deploy --dev

# Start one unit and the dependencies
ops local deploy public-api

# Stop the containers and keep the data (alias: stop), then start them again
ops local sleep
ops local wake

# Show the containers, and print the logs of a unit
ops local status
ops local logs --follow public-api

# Run a one-off command in a new container of a unit
ops local run public-api -- npm run migrate

# Without Docker: load the values of a unit into the current shell
eval "$(ops local env public-api)"

# Without Docker: run a command on this machine with the values of a unit
ops local env public-api -- npm run dev

# Remove the containers and the network; --volumes also removes the data
ops local destroy
```

A unit is part of the local environment when its `deploy/config.toml` has the
`[local]` section. The section has the same keys as each other environment
(`port`, `command`, `environment`, `secrets`), and one more table for the dev
mode:

```toml
[local]
secrets = ["DATABASE_URL"]

[local.environment]
LOG_LEVEL = "debug"

[local.dev]
command = ["npm", "run", "dev"]
mounts = [".:/app"]        # host:container; the host path starts at the app directory
```

The dependencies and the names come from the `local:` section of
`.ops/config.yaml`:

```yaml
local:
  env: local               # section of deploy/config.toml; default "local"
  project: example         # Compose project name; default: project
  dependencies:
    postgres:
      image: postgres:16
      ports: ["5432:5432"]
      environment:         # a list of NAME=value, not a map
        - POSTGRES_PASSWORD=local
      volumes: ["pgdata:/var/lib/postgresql/data"]
      health_check: ["CMD-SHELL", "pg_isready -U postgres"]
```

- A unit connects to a dependency by its name, for example the host `postgres`.
- The image build of a unit gets the `build_args` of the `[global]` and
  `[local]` sections, as `ops build` does. It does not get the
  `build_secrets`.
- A port entry with a host port range, such as `8000-8002:8000-8002`, takes
  each port of the range.
- ops publishes each port on `127.0.0.1` only. This includes a port without a
  host port, such as `"6379"`, for which Docker selects a free host port. An
  entry with an address that is not a loopback address, such as
  `0.0.0.0:5432:5432`, stops the command. Two services with the same host
  port also stop the command.
- ops reads the `[local.secrets]` of each unit from the secret provider (see
  [`secrets`](#secrets)) and passes the values to Docker Compose in memory. The
  generated file `.ops/local/compose.yaml` (`compose.dev.yaml` with `--dev`)
  has references only, and ops writes no secret value to a file. Docker keeps the environment of a container that
  it created.
- ops passes each value of the config literally: Compose does not expand a `$`.
- `deploy` and `run` read the config and the secrets. The other commands find
  the containers by the project name.
- `ops catalog` lists `local` in the environments of a unit that has the
  section. A workflow that runs a job for each environment must skip it.

#### Existing Compose file

```yaml
local:
  project: example           # keep the name in use, or Compose creates new volumes
  compose_file: compose.yml
```

`ops local` runs the file as it is. It reads no `deploy/config.toml` and no
secret, and does not accept `--dev`.

#### `local env`

`ops local env` gives the values of the local environment to a process that
runs on this machine without Docker. It needs no Docker and no `Dockerfile`,
and it writes no file.

```bash
# Print "export NAME='value'" lines, to load with eval
eval "$(ops local env public-api)"

# Run a command with the values; the exit code is that of the command
ops local env public-api -- npm run dev

# The secrets of all the units, without the environment values
eval "$(ops local env)"
```

- With a unit, the values are the `environment` of the `[global]` and
  `[local]` sections, then the secrets of the `[local]` section, then the
  [personal secret](#personal-secret). A later value replaces an earlier value
  of the same name.
- The unit is the `name` of the app or the name of its directory.
- Run the command from the repository root, as each ops command. The command
  after `--` starts in that directory.
- Without a unit, the values are the secrets of all the units and the personal
  secret. The environment values are not part of the result, because they
  differ between units. Two units that read one variable from different
  secrets stop the command. In single-repo mode the repository has one unit,
  and the command gives all its values.
- On an error the command prints nothing on stdout and starts no command, so
  `eval` never loads a partial set of variables. When stdout is a terminal the
  command prints the variable names only.
- In a script, use the form below. `eval` of an empty text has the exit status
  0, so the first form hides a failure from the script.
- The values of `[local.environment]` are those of the containers. A host name
  of a dependency, such as `postgres`, resolves in the Compose network and not
  on this machine.

```sh
exports="$(ops local env public-api)" && eval "$exports"
```

### Global flags

- `--provider string`: Active cloud provider; overrides `provider` in the config
- `--deployment string`: Active deployment tool; overrides `deployment` in the config
- `-g, --app-config string`: Override the app config file
- `-h, --help`: Show help for any command
- `--version`: Show version information

## :test_tube: Test

### Running tests

Currently, the project uses Go's built-in testing framework. To run tests:

```bash
# Run all tests
go test ./...

# Run tests with verbose output
go test -v ./...

# Run tests for a specific package
go test ./pkg/...
```

### Linting

The project uses automated linting in CI/CD. To run linting locally:

```bash
# Using golangci-lint (if installed)
golangci-lint run

# Or use go vet
go vet ./...
```

### Build

Verify the build works correctly:

```bash
# Build the project
go build

# Run built binary
./ops --version
```

### CI/CD

The project uses GitHub Actions for automated testing and building:

- **Build**: Automated builds on pull requests
- **Lint**: Code quality checks
- **Release**: Automated releases using GoReleaser

## :handshake: Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Run tests and linting
5. Submit a pull request

## :page_facing_up: License

See the [LICENSE](LICENSE) file for details.

## :speech_balloon: Support

For questions, issues, or contributions, please contact `devops@gbh.tech`.
