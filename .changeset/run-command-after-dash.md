---
"@gbh-tech/ops": minor
---

`ops run` takes the command after `--`: `ops run --app <app> --env <env> -- ls -la /app`. ops joins the arguments into one string for ECS Exec and puts an argument that has white space in single quotes. The `--command` flag stays, and a command line with the two forms stops with an error. `ops shell` stops on a command after `--`.
