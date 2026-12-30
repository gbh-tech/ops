---
"@gbh-tech/ops": minor
---

Deploy many helm and werf apps from one `.ops/config.yaml`. Each app has a
`<app>/deploy/config.toml`, as with the ecs backend, and `--app` selects it in
`ops plan`, `deploy`, `render`, `destroy`, `config`, `secrets encrypt` and
`secrets decrypt`. The `helm:` and `werf:` blocks of `.ops/config.yaml` are the
defaults, and `[global.helm]` or `[global.werf]` of the app replaces them.

`deployment` in `[global]` selects another backend for one app, so a repository
can have ecs, werf and helm apps. `ops catalog` lists helm and werf apps without
a `kind` or a `Dockerfile`.

A repository that does not use `--app` with helm or werf needs no change.
