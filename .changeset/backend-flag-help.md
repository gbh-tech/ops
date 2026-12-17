---
"@gbh-tech/ops": patch
---

Correct the help of the `--provider` and `--deployment` flags. The help listed `gcp` and `ansible`, which no command implements. The flags and the config still accept the two values. The message for a config with no cloud provider block does not name a `gcp:` block now, because the config has no such block.
