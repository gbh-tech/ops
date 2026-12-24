---
"@gbh-tech/ops": minor
---

Safer werf deployments: `{env}` in the values and secrets settings selects the files of the environment, and a directory with files for more than one environment stops the command. The default image repository follows `--env`. `k8s.context` pins the cluster and `werf.version` the werf version. Read `docs/upgrading.md` before you upgrade a werf or Azure repository.

New for werf: `ops plan`, `ops restart`, `ops logs`, `--service` (werf v3), `--tag`, `werf.repo`, `werf.atomic` and `werf.env_files`. `build` and `export` no longer pass `--values`, which werf rejects.

New for Azure: `ops registry-login`, and `ops kube-config` reads the resource group, subscription and cluster name from the config.

New `local.compose_file`: `ops local` runs a Compose file of the repository.
