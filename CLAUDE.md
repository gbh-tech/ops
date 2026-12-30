# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Overview

`ops` is a Go CLI (Cobra + Viper) that unifies DevOps/SRE workflows —
Kubernetes context setup, container registry auth, Werf deployments, secrets,
and git helpers — across multiple cloud providers (AWS and Azure).

## Common commands

```bash
# Build
go build -o ops

# Run tests
go test ./...
go test ./pkg/...           # single package
go test -run TestName ./pkg/utils   # single test

# Lint / vet
golangci-lint run
go vet ./...

# Tidy modules
go mod tidy

# Release builds (local, via goreleaser)
goreleaser build --clean --snapshot
```

Tool versions are pinned in `.tool-versions` (use `asdf install`): Go 1.23.6,
awscli 2.24.5, werf 2.26.4, goreleaser 2.7.0, Node 22.13.0 (Node is only for
changesets / commitlint tooling).

## Architecture

### Entry point and command tree
- `main.go` → `cmd.Execute()`.
- `cmd/root.go` wires all subcommands onto the root Cobra command. The
  persistent flags are `--provider`, `--deployment` and `-g/--app-config`
  (`cmd/config`). There is no global `-e/--env` flag: each command that
  takes an environment declares its own. `Version` is injected at build time
  via ldflags (`-X ops/cmd.Version=...`, see `.goreleaser.yaml`).
- Each subcommand lives in its own package under `cmd/`:
  `catalog`, `config`, `deploy`, `drift`, `ecs`, `git`, `image`,
  `kube`, `local`, `registry`, `reviewapp`, `secrets`. Subcommands are
  small — they parse flags and delegate to `pkg/`.

### Configuration (`pkg/config`)
- `config.LoadConfig()` reads `.ops/config.yaml` (or `.yml`, or `.toml`;
  YAML wins when both exist) via Viper (env prefix `OPS`,
  AutomaticEnv on). The loaded `OpsConfig` struct fans out to per-area configs
  (`AWSConfig`, `AzureConfig`, `K8sConfig`, `ECSConfig`, `WerfConfig`, `HelmConfig`,
  `RegistryConfig`, etc.).
- `LoadConfig` also seeds `AWS_PROFILE` / `AWS_REGION` defaults so downstream
  shell-outs (aws, werf, kubectl) inherit them, and runs `Check*` validators
  only for the active cloud provider.
- The repo's own `.ops/config.yaml` is checked in and doubles as the example
  config; Werf/Helm values live under `.helm/`.
- **Provider dispatch pattern**: cloud (`aws`/`azure`) and deployment
  (`ecs`/`werf`/`helm`) providers are inferred from which provider blocks
  are defined in the config (`aws:`, `azure:`, `ecs:`, `werf:`, `helm:`). The values
  `gcp` and `ansible` are accepted and have no implementation. When
  multiple blocks coexist, the active provider is chosen by the top-level
  `provider:` / `deployment:` keys in the config or by the persistent
  `--provider` / `--deployment` CLI flags. The registry kind and URL are
  derived from the active cloud provider; set `registry.url` only when
  overriding the default. ECS image repositories use
  `registry.repository`, which supports `{env}` and `{service}` and
  defaults to `{env}/{service}`. Use `cfg.CloudProvider()`,
  `cfg.DeploymentProvider()`, `cfg.RegistryType()`, `cfg.RegistryURL()`, and
  `cfg.RegistryRepository()` from call sites instead of reading the
  raw fields directly. The `ops config`
  command prints the resolved settings for the current invocation. New
  providers slot in by adding a package under `pkg/` and a block under
  `OpsConfig` plus an entry in `definedCloudBlocks` /
  `definedDeploymentBlocks` in `pkg/config/inference.go`.

- **App dispatch**: `OpsConfig.ForApp` (`pkg/config/app.go`) returns a copy of
  the config with `deployment` and the `helm` and `werf` tables of the
  `deploy/config.toml` of one app. The commands with a backend call
  `configcmd.EnterApp`, which reads `--app` and changes to the directory of a
  helm or a werf app. Without `--app`, the general config applies unchanged.
  The ecs commands load the config again, so `config.SelectDeployment` gives
  them the backend of the app.

### Cloud / platform packages (`pkg/`)
- `pkg/aws` — ECR login, EKS kubeconfig fetch (shells out to `aws`).
- `pkg/azure` — ACR login, AKS kubeconfig fetch (shells out to `az`).
- `pkg/k8s` — kubeconfig assembly and auth helpers; consumed by `cmd/kube`.
- `pkg/helm` — builds Helm CLI invocations for one release of a public chart or
  of a chart in the repository. `secrets.go` decrypts `helm.secrets_files`
  (werf or SOPS) to a temporary directory: a value never goes in an argument or
  a log. `render.go` hides the values of each Secret.
- `pkg/werf` — builds Werf CLI invocations. `values.go` selects the files of the
  environment. `envfile.go` writes `werf.env_files`, from ConfigMaps and never
  from a Secret.
- `pkg/drift` — read-only comparison of an environment with a manifest of
  image tags, behind `ops drift`. `Targets` resolves catalog units of kind
  `ecs` and `lambda` from the repository config; `Checker` reads ECS, ECR and
  Lambda through narrow interfaces and reports each unit as in sync, out of
  sync, missing or unreadable. It never deploys.
- `pkg/reviewapp/state` — S3 registry of review apps (RFC 0004):
  `reviewapps/pr-<n>/state.json` and `manifest.json`, `archive/` after
  destroy. Writes are conditional (If-None-Match / If-Match), so a losing
  writer gets `ErrExists` or `ErrConflict` instead of overwriting.
- `pkg/reviewapp/infra` — reads the infra facts Terraform writes to SSM
  (`reviewapps.infra_ssm`, plus one parameter per unit). Never copy these
  into the repository.
- `pkg/reviewapp/client` — client mode of `ops reviewapp`: uploads the
  manifest, runs the `reviewapp-controller` task with `--in-cluster`, prints
  its logs and returns its exit code. Each log read re-reads a window behind
  the newest line and skips what it printed, because CloudWatch can expose a
  line after later ones; after the task stops it reads until the stream is
  quiet, since the last line usually holds the error. The controller has no repository, so
  the client passes the `reviewapps:` values as flags.
- `pkg/local` — renders the local environment as a Docker Compose file for
  `ops local`: one service per unit that has the `[local]` section, and one
  per entry of `local.dependencies`. `Render` is pure. It escapes each `$`
  from the config, and writes a secret as a reference to a variable
  (`OPS_SECRET_<UNIT>__<NAME>`) that `cmd/local` sets in the environment of
  `docker compose`. Never write a secret value to the file.
  `DiscoverValues` finds the same units for `ops local env`, which gives the
  values to a process on the host: it needs no `Dockerfile`, and `cmd/local`
  renders and writes nothing for it.
- `pkg/secretstore` — reads secret values on a developer machine from the
  provider that `secrets.provider` selects (AWS Secrets Manager or the `op`
  CLI of 1Password). A deploy does not use it. `Store.Personal` reads the
  personal secret of the developer (`secrets.personal.name`, AWS only) for
  the `ops local` commands. It makes no call when the config sets none, and
  the STS call only for a name with the `{user}` placeholder.
- `pkg/shellenv` — formats variables as shell `export` lines for
  `ops secrets export` and `ops local env`.
- `pkg/reviewapp/render` — renders a unit's `deploy/config.toml` for the
  review app section into the `UnitSpec` that travels in the manifest. The
  client renders; the controller never reads the repository. The helper unit
  (`reviewapp-tools`) is rendered too when its config has a review app
  section: its environment (same placeholders as any unit) and secrets go to
  the helper task, on top of the ones ops sets, which it cannot replace.
- `pkg/reviewapp/provision` — in-cluster mode: `Deploy`, `Destroy`,
  `Pause`, `Unpause`, `Run`, `GC`. `Deploy` creates the review app when it has
  no state and updates it when it does. It comments "ready" on the PR the
  first time the review app is ready (`State.WasReady`), "updated" after
  that, and on failure the step that failed. Every step is idempotent and saves
  the state, so a failed deploy resumes or destroys cleanly. Destroy also
  finds resources by the `reviewapp=pr-<n>` tag. Public routes, the DB owner
  role and the Service Connect domain come from the blueprint parameter
  (`blueprint_ssm` in the infra parameter), which Terraform writes.
  `GC` applies the lifetime rules in `state.Lifetime` (TTL 48 wall-clock
  hours; idle after `reviewapps.idle_timeout` awake hours without requests on
  the `/*` unit's target group, or on every target group when no unit has
  that route, 8 by default; one PR warning an hour before the limit reached
  first); `Pause`/`Unpause` back the
  `sleep`/`wake` commands, and wake restarts the idle clock.
- `cmd/reviewapp` — `ops reviewapp list|status|logs` and the commands that
  change a review app (client mode by default, `--in-cluster` in the
  controller). Settings come from flags first, then `.ops/config.yaml`, so
  the commands also run in the controller task, which has no repository.
  The project builds that image from a released binary; ops publishes no
  image.
- `pkg/utils` — shared helpers: `bin.go` (locate/run external binaries),
  `cobra.go` (flag plumbing), `git.go`, `env.go`, `system.go`,
  `registry.go`. Most commands rely on `utils.RunCommand`-style shell-outs
  rather than native SDKs.

### Werf / Helm layout
- `werf.yaml` + `.helm/` drive actual deployments. `werf.services` in
  `.ops/config.yaml` must match image names in `werf.yaml`.
- `.helm/values/` and `.helm/extra-values/` contain per-environment files;
  `.helm/secrets/` holds Werf-encrypted secrets (`.werf_secret_key` is the
  local key file).

### CI/CD
- `.github/workflows/build.yaml`, `lint.yml`, `release.yaml`. Releases use
  Changesets + GoReleaser (see `.changeset/config.json`); commit messages are
  validated by commitlint (`commitlint.config.json`).

### Docs for the agents of other repositories
- `llms.txt`, `docs/agent-guide.md` and `docs/upgrading.md` tell an agent in a
  repository that uses `ops` how to use it and how to change its version. An
  agent reads them at a release tag, so they must be correct in each release.
- A change that adds, renames, deprecates or removes a command, or that needs
  an edit in a repository that uses `ops` (a workflow, a Taskfile, a config
  key), updates these files in the same PR and states the edit in its
  changeset. `docs/upgrading.md` has no version in a heading: Changesets sets
  the version, and `CHANGELOG.md` has the changes of each release.
- `cmd/docs_test.go` fails when one of these files names an `ops` command that
  the command tree does not have.
