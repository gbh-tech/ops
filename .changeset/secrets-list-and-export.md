---
"@gbh-tech/ops": minor
---

`ops secrets` has two new commands for apps on the ecs backend. `ops secrets list --app <app> --env <env>` prints the secrets of an app and their Secrets Manager references; `ops ecs secrets` still works and prints a deprecation notice on stderr. `ops secrets export --app <app> --env <env>` prints the secrets of the `[<env>.secrets]` section as `export NAME='value'` lines, to load into a shell with `eval "$(ops secrets export ...)"`. It fetches the values from AWS Secrets Manager, prints nothing on stdout when an error occurs, and prints the variable names only when stdout is a terminal. `ops secret` is now an alias of `ops secrets`. The `--root` and `--custom` flags moved from the `secrets` group to `encrypt` and `decrypt`.
