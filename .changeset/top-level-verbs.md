---
"@gbh-tech/ops": minor
---

The ECS operation commands are now at the top level: `ops render`, `ops status`, `ops wait`, `ops rollback`, `ops db-migrate`, `ops schedule-run`, `ops run` (alias `ops shell`), `ops cleanup`, `ops logs`, `ops vars`, `ops port-forward` and `ops db-proxy`. Each one has the same flags and behaviour as its `ops ecs` form. The `ops ecs <command>` form still works and prints a deprecation notice on stderr; stdout does not change. `ops ecs deploy` and `ops ecs secrets` do not change. `ops --help` now lists the commands under headings (Deploy, Operate, Inspect, Images and access, Secrets, Review apps).
