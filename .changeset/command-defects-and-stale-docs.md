---
"@gbh-tech/ops": patch
---

`ops kube-config` now reads `--resource-group` and passes it to the AKS login; `AZURE_RESOURCE_GROUP` stays the default. `ops tag-cleaner` declares the `--owner` flag that it reads, and its help says that it lists tags and deletes nothing. `ops secrets --custom` had no effect and is now deprecated. The README and `CLAUDE.md` document the commands and flags that the source defines (`kube-config`, `registry-login`, `get-ticket-id`, `tag-cleaner`, `deploy werf --command`).
