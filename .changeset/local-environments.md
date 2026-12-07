---
"@gbh-tech/ops": minor
---

New `ops local` group, which runs the local environment of a repository with Docker Compose. The verbs are those of `ops reviewapp`: `deploy`, `sleep` (alias `stop`), `wake`, `destroy`, `status`, `logs`, and `run`. A unit joins the environment with a `[local]` section in its `deploy/config.toml`; the dependencies, such as a database, come from the new `local.dependencies` section of the ops config. `ops local deploy --dev` uses the bind mounts and the command of the `[local.dev]` table of each unit. ops reads the `[local.secrets]` of each unit from the secret provider and passes the values to Docker Compose in memory; the generated `.ops/local/compose.yaml` (`compose.dev.yaml` with `--dev`) has no secret value. ops publishes each port on a loopback address only. `ops catalog` now lists `local` in the environments of a unit that has the section.
