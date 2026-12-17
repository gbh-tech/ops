---
"@gbh-tech/ops": minor
---

New `ops local env [unit] [-- command...]`, which gives the values of the local environment to a process that runs on the machine without Docker. With a unit, the values are the `environment` of the `[global]` and `[local]` sections and the secrets of the `[local]` section; without a unit in a mono-repo, they are the secrets of all the units. Without a command it prints `export NAME='value'` lines to load with `eval "$(ops local env <unit>)"`; with a command after `--` it prints no value and runs the command with the values, and the exit code is that of the command. On an error it prints nothing on stdout and starts no command, and when stdout is a terminal it prints the variable names only. The command needs no Docker and no `Dockerfile`.

New `secrets.personal.name` in the ops config, for a personal secret of each developer in AWS Secrets Manager. `{user}` in the name is the IAM user name of the AWS credentials, and `OPS_PERSONAL_SECRET` replaces the name, for example for an assumed role. `ops local env` adds each key of the personal secret to its output; `ops local deploy` and `ops local run` replace the value of a secret that a unit declares. A developer without a personal secret gets the values of the team. The setting needs the `aws` secret provider: with `provider: 1password` it stops the command. A config without the key has no change.
