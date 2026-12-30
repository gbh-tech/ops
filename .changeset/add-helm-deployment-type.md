---
"@gbh-tech/ops": minor
---

Add the `helm` deployment backend, for a public chart and for a chart in the repository that builds no image. The other backends do not change.

- `deployment: helm` and the `helm` section select the chart, the exact version, the release, the namespace, and the values files. `k8s.context` is mandatory.
- `ops plan`, `ops deploy`, `ops render` and `ops config` support the backend. `ops plan` needs the plugin `helm-diff` 3.15.1 or later.
- `ops secrets encrypt` and `ops secrets decrypt` change the files of `helm.secrets_files`. `helm.secrets_format` is `werf` (default) or `sops`.
