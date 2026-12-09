---
"@gbh-tech/ops": minor
---

`ops run` takes the command after `--`: `ops run --app <app> --env <env> -- ls -la /app`. ops joins the arguments into one string for ECS Exec. An argument that has white space or a character with a meaning for a shell goes in single quotes, so it arrives literal. The `--command` flag stays, and a command line with the two forms stops with an error. `ops shell` stops on a command after `--`.
