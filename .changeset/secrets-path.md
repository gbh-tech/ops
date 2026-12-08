---
"@gbh-tech/ops": minor
---

`secrets_path` in `deploy/config.toml` sets the name of the default secret of an app as a template, for a repository whose secrets do not have the name `<name>/<env>`. The placeholders are `{env}` and `{service}` (`secrets_name`, or `name`), and the default is `{service}/{env}`, so a config without the key resolves the same secrets as before. `[global]` secrets read the path with `shared` as `{env}`, and an environment section can set its own path. A deploy, `ops secrets list`, `ops secrets export`, `ops local` and the `build_secrets` of `ops build` use the same path. An unknown placeholder or an ARN in `secrets_path` stops the command. A repository that adds `secrets_path` must install this version first: an older version stops on the unknown key.
