---
"@gbh-tech/ops": minor
---

**Breaking change in a minor version:** remove the commands and flags that version 1.23.0 deprecated. Versions 1.23.0 to 1.26.0 have each old form and its replacement. Change a repository on a version before 1.23.0 to 1.23.0 first. Then, in each repository, replace each form before the change to 1.27.0 or later. `docs/upgrading.md` has the procedure.

- `ops ecs <command>` is removed. Use the top-level command: `ops deploy`, `ops render`, `ops status`, `ops wait`, `ops rollback`, `ops db-migrate`, `ops schedule-run`, `ops run`, `ops shell`, `ops cleanup`, `ops logs`, `ops vars`, `ops port-forward`, `ops db-proxy`. `ops ecs secrets` is `ops secrets list`.
- `ops env` is removed. `ops config` prints the environment with the other settings.
- `ops tag-cleaner` is removed. It listed tags and deleted nothing.
- `ops secrets --custom` is removed. It had no effect.
- `--root` is a flag of `ops secrets encrypt` and `ops secrets decrypt`, not of the group. `ops secrets --root encrypt` stops with an error: use `ops secrets encrypt --root`.
