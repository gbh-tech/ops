# Changelog

## 1.28.0

### Minor Changes

- f4fe2c7: Deploy many helm and werf apps from one `.ops/config.yaml`. Each app has a
  `<app>/deploy/config.toml`, as with the ecs backend, and `--app` selects it in
  `ops plan`, `deploy`, `render`, `destroy`, `config`, `secrets encrypt` and
  `secrets decrypt`. The `helm:` and `werf:` blocks of `.ops/config.yaml` are the
  defaults, and `[global.helm]` or `[global.werf]` of the app replaces them.

  `deployment` in `[global]` selects another backend for one app, so a repository
  can have ecs, werf and helm apps. `ops catalog` lists helm and werf apps without
  a `kind` or a `Dockerfile`.

  A repository that does not use `--app` with helm or werf needs no change.

## 1.27.0

### Minor Changes

- 337ccbf: Add the `helm` deployment backend, for a public chart and for a chart in the repository that builds no image. The other backends do not change.

  - `deployment: helm` and the `helm` section select the chart, the exact version, the release, the namespace, and the values files. `k8s.context` is mandatory.
  - `ops plan`, `ops deploy`, `ops render` and `ops config` support the backend. `ops plan` needs the plugin `helm-diff` 3.15.1 or later.
  - `ops secrets encrypt` and `ops secrets decrypt` change the files of `helm.secrets_files`. `helm.secrets_format` is `werf` (default) or `sops`.

- 35a2aac: **Breaking change in a minor version:** remove the commands and flags that version 1.23.0 deprecated. Versions 1.23.0 to 1.26.0 have each old form and its replacement. Change a repository on a version before 1.23.0 to 1.23.0 first. Then, in each repository, replace each form before the change to 1.27.0 or later. `docs/upgrading.md` has the procedure.

  - `ops ecs <command>` is removed. Use the top-level command: `ops deploy`, `ops render`, `ops status`, `ops wait`, `ops rollback`, `ops db-migrate`, `ops schedule-run`, `ops run`, `ops shell`, `ops cleanup`, `ops logs`, `ops vars`, `ops port-forward`, `ops db-proxy`. `ops ecs secrets` is `ops secrets list`.
  - `ops env` is removed. `ops config` prints the environment with the other settings.
  - `ops tag-cleaner` is removed. It listed tags and deleted nothing.
  - `ops secrets --custom` is removed. It had no effect.
  - `--root` is a flag of `ops secrets encrypt` and `ops secrets decrypt`, not of the group. `ops secrets --root encrypt` stops with an error: use `ops secrets encrypt --root`.

## 1.26.0

### Minor Changes

- 5eec419: Safer werf deployments: `{env}` in the values and secrets settings selects the files of the environment, and a directory without `{env}` stops the command. The default image repository follows `--env`. `k8s.context` pins the cluster and `werf.version` the werf version. Read `docs/upgrading.md` before you upgrade a werf or Azure repository.

  New for werf: `ops plan`, `ops restart`, `ops logs`, `--service` (werf v3), `--tag`, `werf.repo`, `werf.atomic` and `werf.env_files`. `build` and `export` no longer pass `--values`, which werf rejects.

  New for Azure: `ops registry-login`, and `ops kube-config` reads the resource group, subscription and cluster name from the config.

  New `local.compose_file`: `ops local` runs a Compose file of the repository.

## 1.25.0

### Minor Changes

- d159505: New `ops local env [unit] [-- command...]`, which gives the values of the local environment to a process that runs on the machine without Docker. With a unit, the values are the `environment` of the `[global]` and `[local]` sections and the secrets of the `[local]` section; without a unit in a mono-repo, they are the secrets of all the units. Without a command it prints `export NAME='value'` lines to load with `eval "$(ops local env <unit>)"`; with a command after `--` it prints no value and runs the command with the values, and the exit code is that of the command. On an error it prints nothing on stdout and starts no command, and when stdout is a terminal it prints the variable names only. The command needs no Docker and no `Dockerfile`.

  New `secrets.personal.name` in the ops config, for a personal secret of each developer in AWS Secrets Manager. `{user}` in the name is the IAM user name of the AWS credentials, and `OPS_PERSONAL_SECRET` replaces the name, for example for an assumed role. `ops local env` adds each key of the personal secret to its output; `ops local deploy` and `ops local run` replace the value of a secret that a unit declares. A developer without a personal secret gets the values of the team. The setting needs the `aws` secret provider: with `provider: 1password` it stops the command. A config without the key has no change.

- dc7a1dc: `ops run` takes the command after `--`: `ops run --app <app> --env <env> -- ls -la /app`. ops joins the arguments into one string for ECS Exec. An argument that has white space or a character with a meaning for a shell goes in single quotes, so it arrives literal. The `--command` flag stays, and a command line with the two forms stops with an error. `ops shell` stops on a command after `--`.

### Patch Changes

- 42a0f4a: Correct the help of the `--provider` and `--deployment` flags. The help listed `gcp` and `ansible`, which no command implements. The flags and the config still accept the two values. The message for a config with no cloud provider block does not name a `gcp:` block now, because the config has no such block.

## 1.24.0

### Minor Changes

- 4e54d97: ops supports one AWS account per environment. `aws.accounts` in `.ops/config.yaml` maps each environment to its account and replaces `aws.account_id`; a config sets one or the other, and an environment missing from the map stops the command instead of falling back to another account. The role and secret ARNs and the default registry URL use the account of the environment. The new `registry.account_id` names the account of a registry that every environment shares, as an alternative to `registry.url`. With `aws.accounts`, the ECS commands that call AWS stop when the AWS credentials belong to another account than the environment's; a config with `aws.account_id` gets no such check. `ops config --env <env>` prints the settings of an environment, and `ops registry-login --env <env>` logs in to the registry of an environment that has its own. `aws.accounts` applies only when AWS is the active cloud provider. A repository that moves to `aws.accounts` must install this version first: an older version stops on a config without `aws.account_id`.

## 1.23.0

### Minor Changes

- e7b49d0: `ops deploy` is now one command for the two backends. It reads the deployment backend from the config: with `ecs` it runs the ECS deploy (`--app`, `--env`, `--tag`, `--skip-migrations`), and with `werf` it runs `werf converge` (`--env`, `--repo`). `--env` is required and must not be empty, and a flag that the active backend does not use stops the command. `ops render` also runs `werf render` with the werf backend. The new `ops destroy` runs `werf dismiss`; it stops with an error on ECS. `werf dismiss` now runs without the `--values` and `--secret-values` arguments, which it does not accept; this also applies to `ops deploy werf --command dismiss`. `ops ecs deploy`, `ops env` and `ops tag-cleaner` still work and print a deprecation notice on stderr. `ops deploy werf --command` stays for the other werf commands, and an unknown or empty `--command` now stops with an error; before, it did nothing.
- d9d8fb7: New `ops local` group, which runs the local environment of a repository with Docker Compose. The verbs are those of `ops reviewapp`: `deploy`, `sleep` (alias `stop`), `wake`, `destroy`, `status`, `logs`, and `run`. A unit joins the environment with a `[local]` section in its `deploy/config.toml`; the dependencies, such as a database, come from the new `local.dependencies` section of the ops config. `ops local deploy --dev` uses the bind mounts and the command of the `[local.dev]` table of each unit. ops reads the `[local.secrets]` of each unit from the secret provider and passes the values to Docker Compose in memory; the generated `.ops/local/compose.yaml` (`compose.dev.yaml` with `--dev`) has no secret value. ops publishes each port on a loopback address only. `ops catalog` now lists `local` in the environments of a unit that has the section.
- c596c61: `ops secrets export` can read the values from 1Password. The new `secrets:` section of the ops config selects the provider: `provider: aws` (default) reads AWS Secrets Manager, and `provider: 1password` with `onepassword.vault` reads the item `<name>/<env>` of that vault through the 1Password CLI (`op`), with one field label for each entry of `[<env>.secrets]`. An entry with `{ secret = "...", key = "..." }` reads the field `key` of the item `secret` in place of these defaults. The section does not change a deploy: an ECS task still gets its secrets from AWS Secrets Manager.
- 82a93b9: `ops secrets` has two new commands for apps on the ecs backend. `ops secrets list --app <app> --env <env>` prints the secrets of an app and their Secrets Manager references; `ops ecs secrets` still works and prints a deprecation notice on stderr. `ops secrets export --app <app> --env <env>` prints the secrets of the `[<env>.secrets]` section as `export NAME='value'` lines, to load into a shell with `eval "$(ops secrets export ...)"`. It fetches the values from AWS Secrets Manager, prints nothing on stdout when an error occurs, and prints the variable names only when stdout is a terminal. `ops secret` is now an alias of `ops secrets`.
- 9284cc3: The ECS operation commands are now at the top level: `ops render`, `ops status`, `ops wait`, `ops rollback`, `ops db-migrate`, `ops schedule-run`, `ops run` (alias `ops shell`), `ops cleanup`, `ops logs`, `ops vars`, `ops port-forward` and `ops db-proxy`. Each one has the same flags and behaviour as its `ops ecs` form. The `ops ecs <command>` form still works and prints a deprecation notice on stderr; stdout does not change. `ops ecs deploy` and `ops ecs secrets` do not change. `ops --help` now lists the commands under headings (Deploy, Operate, Inspect, Images and access, Secrets, Review apps).

### Patch Changes

- 18d1fdd: New docs for an AI agent that works in a repository that uses `ops`: `llms.txt` is the index, `docs/agent-guide.md` has the config files, the command for each task and the commands that change state, and `docs/upgrading.md` has the procedure to change the `ops` version of a repository, the replacement of each deprecated command, and the changes that can stop a script. Read them at the tag of the installed version, for example `https://raw.githubusercontent.com/gbh-tech/ops/<tag>/llms.txt`. A test fails when one of these files names a command that does not exist.
- d86298e: `ops kube-config` now reads `--resource-group` and passes it to the AKS login; `AZURE_RESOURCE_GROUP` stays the default. With `--resource-group` the command always fetches the credentials and replaces a kube config entry with the same cluster name. `ops tag-cleaner` declares the `--owner` flag that it reads, needs `GITHUB_OWNER` and `GITHUB_REPO` only for a value that no flag supplies, and its help says that it lists tags and deletes nothing. `ops secrets --custom` had no effect and is now deprecated. The README and `CLAUDE.md` document the commands and flags that the source defines (`kube-config`, `registry-login`, `get-ticket-id`, `tag-cleaner`, `deploy werf --command`).

## 1.22.3

### Patch Changes

- 8cab795: `ops reviewapp` creates every service of a new review app before it starts any task, and starts each one with a new deployment. A Service Connect task only resolves the services that existed when it was placed, so a router that started before its coprocessor or subgraphs could not reach them and returned 500 on every request. A task only gets the Service Connect endpoints that existed when its deployment was created, so starting a service needs a new deployment, not only a higher desired count.

## 1.22.2

### Patch Changes

- ac40f66: `ops reviewapp` sets `S3_KEY_PREFIX` to `pr-<n>` instead of `pr-<n>/`. Apps join the prefix and the key with `/` themselves, and a client that checks the prefix refused the trailing slash, so units that use S3 failed to start.

## 1.22.1

### Patch Changes

- 7e3ff54: `ops reviewapp` fixes from the first end-to-end deploy: the client prints every line of the controller's logs exactly once, including the first lines and the final error of a failed run; a failed deploy comments on the PR which step failed, with the error and the workflow run; a deploy that succeeds after a failed create comments that the review app is ready instead of updated; and controller messages say sleep, wake and asleep instead of pause and unpause.

## 1.22.0

### Minor Changes

- 6956f81: Apply the review app lifetime rules of RFC 0004 in `ops reviewapp gc`: destroy a review app 48 wall-clock hours after creation, or after 8 awake hours without requests on its `/*` unit (`reviewapps.idle_timeout`, `--idle-timeout`; this replaces `idle_pause`, and idle review apps are now destroyed instead of paused). Time asleep never counts as idle, because `wake` restarts the clock. gc comments on the PR an hour before whichever limit comes first, and again when it destroys, giving the reason. `pause` and `unpause` are now `sleep` and `wake`; the old names stay as aliases.

  The infra parameter can carry a `tags` map; the controller adds those tags to every resource it creates for a review app, next to `reviewapp=pr-<n>`, so a cost allocation tag such as `Environment` also covers the per-PR services and tasks.

- a1fd44f: `ops reviewapp deploy` gives the helper task the environment and secrets of the `reviewapp-tools` unit's review app section, so a project can pass its own settings to bootstrap, migrate and teardown.

## 1.21.0

### Minor Changes

- 714ee5c: Add `ops drift`, which compares an environment with a manifest of image tags and lists the catalog units that do not run the image their entry names. It reads ECS services and Lambda functions and reports each unit as `in-sync`, `out-of-sync`, `missing` or `unreadable`; `--format ids` prints the IDs that are not in sync and `--exit-code` fails when a unit is not in sync. The new `lambda.function_name` setting tells ops how the functions of `lambda` units are named.

## 1.20.0

### Minor Changes

- 0e69fd2: Add `ops reviewapp list`, `status` and `logs`, the `reviewapps:` config section, and the client groundwork for running review app commands in the controller task (the commands that use it come next). The ops config can now also be `.ops/config.toml`.
- 515d21d: Add `ops reviewapp deploy`, `destroy`, `pause`, `unpause`, `run` and `gc`. `deploy` creates the review app the first time and updates it after that. `gc` pauses review apps after `reviewapps.idle_pause` (default 2h) without requests. Outside the cluster they run in the review app controller task; with `--in-cluster` they create and remove the per-PR namespace, database, helper tasks, task definitions, target groups, listener rules and services.

## 1.19.0

### Minor Changes

- 970717b: Add the `pkg/reviewapp/state` package: the S3 registry of review apps with conditional writes, the running limit, manifests by version, and archive on destroy.

## 1.18.0

### Minor Changes

- 1360282: Add configurable ECS registry repository paths with `{env}` and `{service}` placeholders.

## 1.17.0

### Minor Changes

- 19d50cd: Add application catalog discovery across multiple app directories.

## 1.16.1

### Patch Changes

- 0428a4e: Allow explicit ECS database migrations to run for apps configured with zero replicas.
- 0327187: Cause the command to fail when ECS migration task results are unsuccessful or indeterminate.

## 1.16.0

### Minor Changes

- 4ec9791: Allow `ecs.cluster` to include `{env}` placeholders for per-environment ECS cluster names.

## 1.15.0

### Minor Changes

- 4c27ab7: Add `gpu` to deploy config so ECS task definitions emit `resourceRequirements` type=GPU.

  GPU workloads (for example vLLM on EC2 GPU capacity providers) can now reserve GPUs from `deploy.toml` / `deploy/config.toml`:

  ```toml
  [production]
  cpu    = 4096
  memory = 14336
  gpu    = 1
  ```

  When `gpu > 0`, the container definition includes:

  ```json
  "resourceRequirements": [{ "type": "GPU", "value": "1" }]
  ```

  Omit the field or set `gpu = 0` for CPU-only tasks. Requires an EC2 GPU AMI and a GPU capacity provider; Fargate does not support this setting.

### Patch Changes

- ef3c10a: style: refactor Go codebase for consistency and clarity

## 1.14.0

### Minor Changes

- 161e7ab: Fix CLI shorthand flag conflicts that panicked at command initialization

  - Move global `--app-config` short flag from `-c` to `-g` to avoid clashes with subcommand flags.
  - Restore `-f` shorthand on `ecs vars --format`.
  - Split `ecs db-proxy` into its own subcommand instead of a `port-forward` alias.
  - Add a regression test that detects persistent/local shorthand conflicts across the command tree.

## 1.13.0

### Minor Changes

- b6eafa4: Infer `--app-config` basenames and add `-c` short flag

  - `--app-config server` now resolves to `apps/<app>/deploy/server.toml|yaml|yml` (or `deploy/server.toml|yaml|yml` in single-repo mode).
  - Subpaths such as `--app-config worker/server` resolve inside `deploy/worker/`.
  - A clear fatal error is shown when multiple config files with different extensions exist.
  - `-c` is now accepted as a short flag for `--app-config` on `ecs`, `build`, and `push` commands.

## 1.12.0

### Minor Changes

- 46bde22: Add support for external Secrets Manager secret references in deploy config secrets.

  Per-service deploy configs can now reference a secret that lives OUTSIDE the service's implicit shared/env path using an inline-table entry:

  ```toml
  [stage.secrets]
  DATABASE_URL   = "db_url"                                                 # existing
  CLAUDE_API_KEY = { secret = "anthropic/stage", key = "CLAUDE_API_KEY" }  # new external
  ```

  The `secret` field accepts either a bare name (appended to the cluster ARN prefix) or a full `arn:...` ARN. The `key` field is the JSON key within the Secrets Manager secret and defaults to the env-var name when omitted.

  This is supported for both `[global.secrets]` and `[<env>.secrets]` (runtime ECS secrets only). Build-time secrets (`build_secrets`) are unchanged and continue to reject external references.

  The ECS execution role must be granted `secretsmanager:GetSecretValue` on the external secret ARN via Terraform for this to work at runtime.

## 1.11.2

### Patch Changes

- 45ba51e: Remove --no-interactive flag that is not supported by all AWS CLI versions; non-interactive ECS exec works without explicit flag

## 1.11.1

### Patch Changes

- 8494d6c: Fix ecs run command failing with missing Interactive parameter in AWS ECS execute-command API call

## 1.11.0

### Minor Changes

- 9382cf2: Make ECS service naming explicit: service operations now target `name` exactly by default, and `append_environment = true` opts in to the legacy `{name}-{env}` service target.

## 1.10.0

### Minor Changes

- 56082d9: `ops ecs vars -f dotenv` now writes the resolved environment variables to
  `{apps_dir}/{app}/.env` by default instead of printing to stdout.

  Use `-o -` to restore the previous stdout behavior, or `-o /path/.env` to
  write to a custom path. Output is deterministically sorted so repeated runs
  are idempotent.

## 1.9.0

### Minor Changes

- 993fd60: Add `command` field to `container_health_check` for customizable ECS health checks

  Containers that do not have `curl` installed can now specify their own health check command directly in the app config instead of relying on the hardcoded `curl` fallback.

  ```toml
  [global.container_health_check]
  command = ["CMD-SHELL", "wget -q -O /dev/null http://localhost:8080/health || exit 1"]

  # Or exec form for a binary check (no shell required)
  command = ["CMD", "/bin/healthcheck"]
  ```

  The `command` field accepts the same format as the ECS `HealthCheck.Command` API: the first element must be `"CMD-SHELL"` (shell form) or `"CMD"` (exec form). An invalid prefix is now rejected at config load time with a clear error message before any AWS call is made.

  Previously, setting a custom command on a portless container (workers, queue consumers) was silently ignored because the health check guard required both `health_check_path` and a port — conditions only needed for the curl fallback. That bug is fixed.

### Patch Changes

- e2fbe88: Add unit tests for app, config, ecs, and utils packages

  Adds test coverage for `pkg/app` (config loading, secret normalization, build args), `pkg/config` (provider/registry inference, path resolution), `pkg/ecs` (config merging, secret resolution, health check validation, port validation), and `pkg/utils` (display helpers, git ticket ID extraction, registry URL construction).

## 1.8.0

### Minor Changes

- 38b5020: Add port-forwarding feature

## 1.7.1

### Patch Changes

- 53567b2: Allow ECS deploy migrations to be skipped explicitly and improve migration log output.

## 1.7.0

### Minor Changes

- 2fa5dc9: Support multiple ECS container port mappings with the `ports` app config field and ECS entrypoint overrides with `entrypoint`.
- 2fa5dc9: Allow ECS scheduled tasks to override the default capacity provider with a per-task `capacity_provider` setting.

## 1.6.0

### Minor Changes

- d09160b: Add shell command to support interactive sessions on ECS apps

## 1.5.1

### Patch Changes

- fb522a9: Added --format flag to ops ecs vars command to export environment variables in dotenv format

## 1.5.0

### Minor Changes

- d1af8f3: Add inference to config file and current logic

### Patch Changes

- a36a4e1: Skip waiting for service stability if replicas is 0

## 1.4.2

### Patch Changes

- 7e6594e: Set polling to 10s when using ecs wait

## 1.4.1

### Patch Changes

- 11eb40e: Robust config parsing to avoid silent errors
- 5bf606b: Support scheduled tasks
- fe09a8b: Support advanced scheduled tasks workflows

## 1.4.0

### Minor Changes

- d2c3825: Support volumes in ECS task defs

### Patch Changes

- 156d5e0: Minor improvements and fixes

## 1.3.0

### Minor Changes

- 8229b99: Refactor CLI architecture

## 1.2.1

### Patch Changes

- 5161f8c: Support --no-cache and --platform in build commands

## 1.2.0

### Minor Changes

- 62f8124: Support build and push commands

## 1.1.5

### Patch Changes

- 8936e83: Migrations only run when desired_count > 0

## 1.1.4

### Patch Changes

- 6367deb: Support app-config flag for ecs render subcommand

## 1.1.3

### Patch Changes

- c3f8127: Remove mandatory AWS_PROFILE

## 1.1.2

### Patch Changes

- 3ead431: Drop support for Windows on GoReleaser workflow

## 1.1.1

### Patch Changes

- 229811e: Introduce Changesets for release management

## 1.1.0

### Minor Changes

- 61f3060: Support ECS deployment provider

### Patch Changes

- 1267497: gofmt changes

## [1.0.4](https://github.com/gbh-tech/ops/compare/v1.0.3...v1.0.4) (2025-03-05)

### Miscellaneous

- Add decrypt/encrypt functionality for werf secrets ([5986208](https://github.com/gbh-tech/ops/commit/598620834e29bfa85047589a23ce67e0e75c59a2))
- Add values and secret values files to Werf commands ([4d02a1e](https://github.com/gbh-tech/ops/commit/4d02a1ed62fed440c4ddce8aeff6a0429a678a36))
- get ticket ID should work with lowercase letters ([aa6256c](https://github.com/gbh-tech/ops/commit/aa6256c99af5b4324dfdee475b85b3ec87dfb9ea))
- Improve config && AWS commands ([ae9cbc2](https://github.com/gbh-tech/ops/commit/ae9cbc2863e0bebd70dc239dabfb7fd73d1bdbbf))
- Remove validation for existing ECR credentials (not working) ([8e4f1f1](https://github.com/gbh-tech/ops/commit/8e4f1f191a7c4f83f9a406610eaad1e1507f8275))
- Update .tool-versions ([2e4f233](https://github.com/gbh-tech/ops/commit/2e4f233e57ae449844361811f0e0fc243a0ecaa3))
- Update Ops config parameters for simplicity ([01d385b](https://github.com/gbh-tech/ops/commit/01d385b4e4e9b74eb3f7378b3a2a8fb5d78eda60))
- Update Werf get values functions ([d8144a3](https://github.com/gbh-tech/ops/commit/d8144a330687aa60f9c06a183c6a8ada1fb29859))

## [1.0.3](https://github.com/gbh-tech/ops/compare/v1.0.2...v1.0.3) (2025-01-31)

### Miscellaneous

- (DSO-2235) Fix versioning at build time ([fca4990](https://github.com/gbh-tech/ops/commit/fca4990ffdf8717a1bcb2dae5846160ca2c9630b))

## [1.0.2](https://github.com/gbh-tech/ops/compare/v1.0.1...v1.0.2) (2025-01-31)

### Miscellaneous

- (DSO-2235) Install release-it dependencies using --global flag ([ec4371f](https://github.com/gbh-tech/ops/commit/ec4371fb7ab449583ac841d5e06260bbd091604c))

## 1.0.1 (2025-01-31)

### Bug Fixes

- (DSO-2235) Fix unused variables ([94aecd9](https://github.com/gbh-tech/ops/commit/94aecd93a1464d947da7ae76f84fa55d135ba843))
- Unmarshaling mapstructure instead of yaml ([eed566f](https://github.com/gbh-tech/ops/commit/eed566f6a5e74ffd9c7e3e8cc5aee097f647d229))

### Miscellaneous

- (DSO-2235) Declare variable to avoid lint issues ([2d4662d](https://github.com/gbh-tech/ops/commit/2d4662d955b5adcda97e134aef08bac5115e2c45))
- (DSO-2235) Delete package json and separate release file ([d20dba6](https://github.com/gbh-tech/ops/commit/d20dba631418de0fc91ef1b68d46cf2d9058677c))
- (DSO-2235) Enable releases and version for ops ([9360034](https://github.com/gbh-tech/ops/commit/93600349e2e4c76985588c6842d8c9a8329b3fad))
- (DSO-2235) Fix commitlint installation ([fff4a24](https://github.com/gbh-tech/ops/commit/fff4a24e5ae9425f6c691240f21454f8cdd30949))
- (DSO-2235) Fix indentation on tools-version ([7b81cc1](https://github.com/gbh-tech/ops/commit/7b81cc11913edf140948421e208e5f99c89dc895))
- (DSO-2235) Remove commitlint from package.json ([32b9288](https://github.com/gbh-tech/ops/commit/32b92885d1ed32eb3dacba4ee957683f4c901392))
- (DSO-2235) Remove token from checkout step ([14b133e](https://github.com/gbh-tech/ops/commit/14b133e0fcb5b0c8a30f0c284c345b479e6a1cf4))
- (DSO-2235) Remove trailing spaces at EOF ([6cc1e02](https://github.com/gbh-tech/ops/commit/6cc1e02174c02f2d0fa5303ffc478852b2ea964f))
- (DSO-2235) Specify commitlint config file ([3d15f5b](https://github.com/gbh-tech/ops/commit/3d15f5b6f9aa8ff1f35d033672c68c2bf6cba4dd))
- (DSO-2235) Update release-it config ([77b63f4](https://github.com/gbh-tech/ops/commit/77b63f4eb831e2da08447cbfd64390678210f72f))
- (DSO-2235) Update version on txt file ([5272967](https://github.com/gbh-tech/ops/commit/52729672cc556e88610891908e7d21b30d36d5af))
- Add az kubeconfig initial commands ([447706d](https://github.com/gbh-tech/ops/commit/447706dd4129f700d1623f086645ed1d756b688e))
- Add ECR registry login command ([938ba42](https://github.com/gbh-tech/ops/commit/938ba4243afe953da9a797788ec5ae08a2d7af45))
- Add env command ([bd032a0](https://github.com/gbh-tech/ops/commit/bd032a0e4a89c069deb821c34c6b326d618eeae6))
- Add get values files func ([d8d88d3](https://github.com/gbh-tech/ops/commit/d8d88d3058902dcfacd0a3ada79a107603a0eca4))
- Add goreleaser ([3fea82e](https://github.com/gbh-tech/ops/commit/3fea82ee9c710950c6a738ea0ee05bed5dc5035a))
- Add kubeConfig command for aws ([49a758b](https://github.com/gbh-tech/ops/commit/49a758b4d2dd45709be891538a8b962e779a405b))
- Add more functionality to tags cleaner command ([845f28a](https://github.com/gbh-tech/ops/commit/845f28af5872b4897c4bd4d714df63fabd412d0a))
- Add ops binary to gitignore ([38fc39a](https://github.com/gbh-tech/ops/commit/38fc39ad0ff66cf56005079a7b735750533050d3))
- Add SetAccountSubscription func ([c3c7360](https://github.com/gbh-tech/ops/commit/c3c73602e36bb489039d44d2b4f3cb3b16b2bb53))
- Add validation of existing ECR credentials ([23bea5a](https://github.com/gbh-tech/ops/commit/23bea5a55b9444cdaf2dc4545aeb3ed5f5241766))
- Add werf command ([b46fb24](https://github.com/gbh-tech/ops/commit/b46fb244231db0f8eb010249badc84cdbe93367d))
- Configure registry login using config file ([f66c1e4](https://github.com/gbh-tech/ops/commit/f66c1e4e42fc83d9f86d08b3f8497c6a7643103a))
- Enable Azure login ([0a1e1bc](https://github.com/gbh-tech/ops/commit/0a1e1bc14b679bf9d55624eecf45dd2695a86458))
- Enable config file and registry-login command ([5c55cb6](https://github.com/gbh-tech/ops/commit/5c55cb6f84187997736673e08ffd6bb69625b576))
- Enable werf commands ([ea803e5](https://github.com/gbh-tech/ops/commit/ea803e510e0d1b06f16b2c614716de58aca0b7a2))
- Format pkg/utils ([f2c68d4](https://github.com/gbh-tech/ops/commit/f2c68d4f13aee25cb5ed31d7f8661db5e2303f5a))
- Initialize ops CLI with os and get-ticket-id commands ([9f18764](https://github.com/gbh-tech/ops/commit/9f187645f69df100d64ba8c04f44972b335a6253))
- Manage distinction between Werf commands w/ repo and w/o ([06fb591](https://github.com/gbh-tech/ops/commit/06fb591f5b6a3847160202f9194aa5a17278ffdb))
- Minor updates to Werf command ([8cd4ac6](https://github.com/gbh-tech/ops/commit/8cd4ac6e94788620d4b051ee51f4d2c918bb21c8))
- Reduce calls to NewConfig() ([81a03e7](https://github.com/gbh-tech/ops/commit/81a03e768e5b9adee9da84676536c6be7a8b4b98))
- Rename containerRegistry to registry ([7648fd5](https://github.com/gbh-tech/ops/commit/7648fd5beb084d5081f6398f335ceef6a343d646))
- reverse eksCredentialsRequired return logic ([6e30803](https://github.com/gbh-tech/ops/commit/6e308039a5ec5ee8a8d5fecb3b2aff2581e3ca84))
- Set default Env value for deploy werf command ([4f39a69](https://github.com/gbh-tech/ops/commit/4f39a690f302dc9a1f38acbd1c7e255eefc8a6c4))
- Set kubectl context even if auth is not needed ([e527e36](https://github.com/gbh-tech/ops/commit/e527e36343b1bea7c79bbf8dbf6fd6fd34828fa2))
- Simplify structure for commands ([9ece1c1](https://github.com/gbh-tech/ops/commit/9ece1c17504f2ae1991753c370215eeba52582d9))
- Update description for env cmd ([a2c2dba](https://github.com/gbh-tech/ops/commit/a2c2dba6cd39875f24b57d8a2c89627c96d79bd8))
- Update os command structure ([aac9883](https://github.com/gbh-tech/ops/commit/aac9883ce0132aa8a78aaff5434b43897816db0e))
- Update workflows ([b7006a7](https://github.com/gbh-tech/ops/commit/b7006a7062b5cd118ebd8890ee3be5b439ba0059))
- Use values paths defined in Config file ([2029336](https://github.com/gbh-tech/ops/commit/20293360de7cf68acb280e0f7cc915798bb789a0))
- werf command should stream output to console ([04f362a](https://github.com/gbh-tech/ops/commit/04f362a09cc82dd8db9117cb78ddef39849c19e1))
