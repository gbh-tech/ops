# Upgrade ops in a repository

This guide is for an AI agent, or a person, that changes the ops version of a
repository. It has no section for each release: the
[changelog](../CHANGELOG.md) has that. This guide has the procedure and the
changes that need an edit in a repository.

Read this file and the changelog at the tag of the version that you install.
See [llms.txt](../llms.txt) for the URL of a file at a release tag.

## Procedure

1. Find the current version. Search the repository for `OPS_VERSION`,
   `ops.gbh.tech/install`, and `gbh-tech/ops`. Look in `.github/`, the
   Taskfile, the Dockerfiles, the scripts, and `.tool-versions`.
2. Read the sections of the changelog between the current version and the new
   version.
3. Search the repository for the removed forms in
   [Removed commands](#removed-commands). Include the workflows, the
   Taskfile, the scripts, the documents, and the agent files (`AGENTS.md`,
   `CLAUDE.md`, the skills).
4. Find each use that [Changes that can stop a script](#changes-that-can-stop-a-script)
   applies to.
5. Before the version change, save what a deployment applies for each app and
   each environment. Use the command of the installed version:
   - ecs: `ops render --app <app> --env <env>`, or `ops ecs render` with the
     same flags on a version before 1.23.0, which has no `ops render`.
   - werf: `ops deploy werf --command render --env <env>`.
   - helm: `ops render --env <env>`.
   - werf or helm app of a mono-repo: `ops render --app <app> --env <env>`.
6. Change the version in each place that step 1 found. Install the new version
   on your machine.
7. Replace each removed form. Confirm each replacement with
   `ops <command> --help` of the new version.
8. Run `ops config` and `ops catalog`. Run the render command of step 5 again
   with the new version, and compare the output with step 5. Explain each
   difference to the user.
9. Add a new config key, such as `[local.dev]`, only after step 6. See
   [Order of a change](#order-of-a-change).

Do not deploy as a part of the upgrade unless the user asks for a deployment.

## Removed commands

Version 1.27.0 removed these forms, although it is a minor version. Versions
1.23.0 to 1.26.0 have each of them and its replacement. They print a
deprecation notice on stderr for each old form, except
`ops secrets --root encrypt` and `ops secrets --root decrypt`: they accept these
two without a notice, so search for them. To upgrade from a version before
1.23.0, change the version to 1.23.0 first, replace each form, and then change
the version to 1.27.0 or later.

| Removed form | Replacement |
| --------------- | ----------- |
| `ops ecs deploy` | `ops deploy` |
| `ops ecs render`, `ops ecs status`, `ops ecs wait`, `ops ecs rollback`, `ops ecs logs`, `ops ecs vars` | The same name at the top level, for example `ops status` |
| `ops ecs db-migrate`, `ops ecs schedule-run`, `ops ecs run`, `ops ecs cleanup`, `ops ecs port-forward`, `ops ecs db-proxy` | The same name at the top level, for example `ops db-migrate` |
| `ops ecs secrets` | `ops secrets list` |
| `ops env` | `ops config`. See the note below |
| `ops tag-cleaner` | None. The command lists tags and deletes nothing |
| `ops secrets --custom` | Remove the flag. It had no effect |
| `ops secrets --root encrypt`, `ops secrets --root decrypt` | `ops secrets encrypt --root`, `ops secrets decrypt --root` |

The flags of a replacement are the flags of the removed form.

`ops env` wrote one log line on stderr and nothing on stdout, so a script
could not read an environment name from it. Remove the call. `ops config`
shows `env` with the other settings.

These forms stay in version 1.27.0, and a shorter form exists on the werf backend:

| Form | Shorter form |
| ---- | ------------ |
| `ops deploy werf --command converge` | `ops deploy` |
| `ops deploy werf --command render` | `ops render` |
| `ops deploy werf --command dismiss` | `ops destroy` |

Search patterns for step 3: `ops ecs `, `ops env`, `ops tag-cleaner`,
`ops deploy werf`, `--custom`, and `secrets --root`.

## Changes that can stop a script

Examine each use of these commands in a workflow, a Taskfile, or a script.

- `ops deploy` without a subcommand runs a deployment and needs `--env`.
  Before, it printed the help.
- `ops deploy`, `ops render` (werf), and `ops destroy` stop when the value of
  `--env` is empty. A workflow that gives an empty variable to `--env` must
  set the variable. `ops deploy werf --command <command>` still uses `env` of
  the ops config when `--env` is absent.
- `ops deploy` and `ops render` stop on a flag that the active backend does not
  use: `--app`, `--skip-migrations`, and `--app-config` on werf, and `--repo`
  and `--service` on ecs. `ops render` also stops on `--tag` on werf.
- `ops deploy werf` stops when `--command` is absent or not a werf command of
  ops. Before, it did nothing and its exit status was 0.
- `werf dismiss` gets no `--values` and no `--secret-values` argument from ops.
  `werf dismiss` does not have these flags.
- A directory without `{env}` in `werf.values` or `werf.secrets` stops the
  command. Before, werf merged the files of all the environments. Use
  `.helm/values/{env}.yaml`, and list each shared file in `werf.values_files`.
- A repository with an `ecs:` section and any `werf:` key must set `deployment:`.
  Before, some werf keys did not count.
- `ops kube-config` on AWS always gets the credentials when `k8s.context` is set.
- The default image repository of werf follows `--env`, not `env` of the ops
  config. The first deployment of another environment builds the images again.
- `ops deploy werf --command secrets` stops. It never was a werf command.
- `ops kube-config` on Azure always gets the credentials and replaces the kube
  config entry that has the same name.
- `ops catalog` lists `local` in the environments of an app that has the
  `[local]` section. A workflow that runs a job for each environment of the
  catalog must skip `local`.
- `ops local` publishes a port on a loopback address only. An entry of
  `local.dependencies.<name>.ports` with another address stops the command.

## Order of a change

ops stops on a key of `deploy/config.toml` that it does not know. An older
version does not know the `[<env>.dev]` table, so it stops on a file that has
`[local.dev]`: `ops render` and `ops deploy` then fail for that app.
The same applies to `deployment`, `[<env>.helm]` and `[<env>.werf]`.

1. Change the ops version in CI and on each developer machine.
2. Then add the new key to `deploy/config.toml`.

This rule applies to each new key of `deploy/config.toml`. A new section of
`.ops/config.yaml`, such as `secrets:` or `local:`, does not stop an older
version: that version ignores it.

`aws.accounts` is an exception. It replaces `aws.account_id`, and a version
that does not know it stops on a config without `aws.account_id`. Change the
ops version first, then move from `aws.account_id` to `aws.accounts`.
