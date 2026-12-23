---
"@gbh-tech/ops": minor
---

Safer deployments with the werf backend:

- `{env}` in `werf.values_files`, `werf.secrets_files`, `werf.values` and `werf.secrets` selects the files of the environment. A directory with files for more than one environment now stops the command: before, werf merged the values and the secrets of all the environments into the release. Write `.helm/values/{env}.yaml` in the ops config.
- The default image repository has the environment of `--env`, and not `env` of the ops config. `werf.repo` sets another template, for example `{registry}/{env}`.
- `k8s.context` pins the kube config context. Without it, ops prints a warning.
- `werf.version` stops the command with another major version of werf.

New for the werf backend: `ops plan`, `ops restart`, `ops logs`, `--service` on `ops deploy` and `ops plan` (werf v3), `--tag` for an additional image tag, `werf.atomic`, and `werf.env_files`, which writes a dotenv file from a ConfigMap of the chart before a build. `ops deploy werf --command build` and `--command export` no longer pass `--values`, which werf rejects.

New for Azure: `ops registry-login` supports Azure Container Registry, and `ops kube-config` reads `azure.resource_group`, `azure.subscription_id` and `k8s.cluster_name`. On Azure, `ops kube-config` now always fetches the credentials.

New `local.compose_file`: `ops local` runs a Compose file of the repository as it is.
