---
"@gbh-tech/ops": minor
---

`ops secrets export` can read the values from 1Password. The new `secrets:` section of the ops config selects the provider: `provider: aws` (default) reads AWS Secrets Manager, and `provider: 1password` with `onepassword.vault` reads the item `<name>/<env>` of that vault through the 1Password CLI (`op`), with one field label for each entry of `[<env>.secrets]`. An entry with `{ secret = "...", key = "..." }` reads the field `key` of the item `secret` in place of these defaults. The section does not change a deploy: an ECS task still gets its secrets from AWS Secrets Manager.
