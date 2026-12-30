# Use ops in a repository: guide for an agent

This guide is for an AI agent, or a person, that works in a repository that
uses ops. The [README](../README.md) is the reference of the commands and the
config sections. `ops <command> --help` is the authority for a flag.

## Before you act

1. Find the ops version. Run `ops --version`. Then find the version that the
   repository installs in CI: search for `OPS_VERSION` and `ops.gbh.tech/install`.
2. Read the docs of that version, not the docs of `main`. See
   [llms.txt](../llms.txt) for the URL of a file at a release tag.
3. Read `.ops/config.yaml`. The keys `deployment` (`ecs`, `werf` or `helm`), `provider`,
   and `repo_mode` (`mono` or `single`) select how each command operates.
4. Run `ops config`. It prints the resolved settings and changes nothing.

## Files

| File | Content |
| ---- | ------- |
| `.ops/config.yaml` | The settings of the repository: cloud provider, deployment backend, registry, `ecs`, `werf`, `helm`, `secrets`, `local`, `reviewapps` |
| `deploy/config.toml` | The config of the app in a single-repo (`repo_mode: single`) |
| `apps/<app>/deploy/config.toml` | The config of one app in a mono-repo. `apps_dir` in the ops config can name other directories. `deployment` in `[global]` selects the backend of the app, and `[global.helm]` and `[global.werf]` have its settings |
| `.ops/local/` | Files that `ops local` generates. Do not edit them and do not commit them |

A `deploy/config.toml` has the `[global]` section and one section for each
environment, for example `[stage]`. ops stops on a key that it does not know,
so a new key needs an ops version that has it. See the
[upgrade guide](upgrading.md).

## Flags

- `--env` (`-e`) names the environment. Each command that takes an environment
  declares the flag; there is no global `--env`.
- `--app` (`-a`) names the app. It is mandatory on the ecs backend in a
  mono-repo. On the werf and the helm backends, it selects an app that has a
  `deploy/config.toml`; without it, ops uses the one release of the ops config.
  `ops logs` and `ops restart` take the name of a Kubernetes Deployment there.
- `--service` (`-s`) names an image of `werf.yaml` on the werf backend.
- The helm backend uses `--env`, `--app` and `--app-config` only. The config has
  the chart and its version.
- `--app-config` (`-g`) selects another config file of the app, for example
  for a worker.

## Commands that change nothing

Use these commands to inspect a repository or an environment.

| Task | Command |
| ---- | ------- |
| Print the resolved settings | `ops config`, or `ops config --app <app>` for one app |
| List the apps and their environments | `ops catalog --format json` |
| Print what a deployment applies (ecs) | `ops render --app <app> --env <env>` |
| Print what a deployment applies (werf, helm) | `ops render --env <env>`, with `--app <app>` for one app |
| Compare the chart with the cluster (helm) | `ops plan --env <env>`, with `--app <app>` for one app |
| Print the variables of an app | `ops vars --app <app> --env <env>` |
| Print the secret references of an app (ecs) | `ops secrets list --app <app> --env <env>` |
| Show the service of an app (ecs) | `ops status --app <app> --env <env>` |
| Print the logs of an app or a Deployment | `ops logs --app <app> --env <env>` |
| Compare an environment with a manifest (ecs) | `ops drift --env <env> --manifest <file>` |
| Show the local environment | `ops local status`, `ops local logs` |
| Show the review apps | `ops reviewapp list`, `ops reviewapp status --pr <number>` |

`ops render` needs no cloud credentials on the ecs backend. Run it before and
after a change to a `deploy/config.toml`, and compare the two outputs.

`ops vars --format dotenv` is not in this table: it writes a `.env` file and
replaces the file that exists. Add `--output -` to print on stdout.

## Commands that change state

Do not run these commands unless the user asks for that action on that
environment. Tell the user the command and the environment first. A command
that is not in the table above is a command that changes state, also when
this table does not list it.

| Task | Command |
| ---- | ------- |
| Deploy an app (ecs) | `ops deploy --app <app> --env <env>` |
| Run `werf converge` (werf) | `ops deploy --env <env>` |
| Run `helm upgrade --install` (helm) | `ops deploy --env <env>` |
| Deploy some images (werf v3) | `ops deploy --env <env> --service <image>` |
| Compare the chart with the cluster (werf). It pushes images | `ops plan --env <env>` |
| Restart the pods of a Deployment (werf) | `ops restart --env <env> --app <deployment>` |
| Remove the release of an environment (werf) | `ops destroy --env <env>` |
| Go back to the previous task definition (ecs) | `ops rollback` |
| Run the database migration (ecs) | `ops db-migrate` |
| Run a scheduled task now (ecs) | `ops schedule-run` |
| Run a command in a container that runs (ecs) | `ops run` |
| Open a tunnel to a task or to a database (ecs) | `ops port-forward`, `ops db-proxy` |
| Remove old task definition revisions (ecs) | `ops cleanup` |
| Build and push an image | `ops build`, `ops push` |
| Create, change, or delete a review app | `ops reviewapp deploy`, `ops reviewapp destroy`, `ops reviewapp sleep`, `ops reviewapp wake`, `ops reviewapp run`, `ops reviewapp gc` |
| Start, stop, or remove the local environment | `ops local deploy`, `ops local run`, `ops local sleep`, `ops local wake`, `ops local destroy` |
| Encrypt or decrypt the secret files of a chart (werf, helm) | `ops secrets encrypt`, `ops secrets decrypt` |
| Change the local kube config or the registry login | `ops kube-config`, `ops registry-login` |

`ops wait` changes nothing: it stops when the service of an app is stable. Run
it after `ops deploy` on the ecs backend. For an app with `replicas = 0` it
examines nothing and its exit status is 0.

## One AWS account per environment

A repository whose environments live in different AWS accounts sets
`aws.accounts` in `.ops/config.yaml` instead of `aws.account_id`:

```yaml
aws:
  region: us-east-1
  accounts:
    stage: "222222222222"
    production: "444444444444"
registry:
  account_id: "111111111111"   # optional: the account that holds the images
```

- Every environment that a command takes with `--env` needs an entry. A missing
  one stops the command; ops never falls back to another account.
- The role and secret ARNs use the account of the environment. The registry
  URL uses `registry.account_id`, or `registry.url`, when one is set, and the
  account of the environment otherwise.
- The ECS commands that call AWS stop when the AWS credentials belong to
  another account than the environment's.
- `ops config --env <env>` prints the account, the ARNs and the registry URL of
  an environment.
- Without `registry.account_id` or `registry.url`, each environment has its
  registry in its own account: use `ops registry-login --env <env>`.

## Secrets

- `ops secrets export --app <app> --env <env>` prints the secret values of the
  `[<env>.secrets]` section as `export` lines when stdout is not a terminal.
- In a terminal, use `eval "$(ops secrets export --app <app> --env <env>)"`.
  When the export fails, ops prints the error on stderr and nothing on stdout.
- In a script, use the form below. `eval` of an empty text has the exit status
  0, so the first form hides a failure from the script.
- Do not write the output to a file, a log, or a message.

```sh
exports="$(ops secrets export --app <app> --env <env>)" && eval "$exports"
```

- `ops local deploy` and `ops local run` read the same secrets and give them to
  Docker Compose in memory.
- `ops local env <unit>` prints the environment values and the secrets of a
  unit of the local environment as `export` lines. The rules of
  `ops secrets export` apply to it.
- In an agent session, use only `ops local env <unit> -- <command>`. The
  output of a command of an agent is not a terminal, so the form without a
  command prints each secret value into the session. With a command, ops
  prints no value and starts the command only when each read passes.
- `ops local env` runs from the repository root, and the command starts
  there.
- For the variable names of a unit, use `ops vars` and `ops secrets list`.
- When the ops config sets `secrets.personal.name`, the `ops local` commands
  also read the personal secret of the developer. Do not create, change, or
  delete a personal secret.

## Rules

1. Check a command with `--help` before you write it in a workflow, a Taskfile,
   or a document.
2. Use the top-level form of a command, for example `ops status`. Version 1.27.0
   removed the `ecs` command group.
3. An ops command that prints a deprecation notice still operates. Replace it
   with the command that the notice names.
4. Do not change the ops version of a repository as a side effect of another
   task. Use the [upgrade guide](upgrading.md).

## Instructions for the agents of a repository

Add these lines to the agent instructions of a repository that uses ops
(`AGENTS.md` or `CLAUDE.md`), with the version that the repository installs:

```markdown
This repository deploys with the ops CLI, version <tag>.
Before you add or change an ops command or an ops config file, read
https://raw.githubusercontent.com/gbh-tech/ops/<tag>/llms.txt and the files
that it names. Read them at that tag.
```
