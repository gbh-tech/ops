---
"@gbh-tech/ops": minor
---

`ops deploy` is now one command for the two backends. It reads the deployment backend from the config: with `ecs` it runs the ECS deploy (`--app`, `--env`, `--tag`, `--skip-migrations`), and with `werf` it runs `werf converge` (`--env`, `--repo`). `--env` is required, and a flag that the active backend does not use stops the command. `ops render` also runs `werf render` with the werf backend. The new `ops destroy` runs `werf dismiss`; it stops with an error on ECS. `ops ecs deploy`, `ops env` and `ops tag-cleaner` still work and print a deprecation notice on stderr. `ops deploy werf --command` stays for the other werf commands, and an unknown or empty `--command` now stops with an error; before, it did nothing.
