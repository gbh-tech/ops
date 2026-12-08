---
"@gbh-tech/ops": minor
---

ops supports one AWS account per environment. `aws.accounts` in `.ops/config.yaml` maps each environment to its account and replaces `aws.account_id`; a config sets one or the other, and an environment missing from the map stops the command instead of falling back to another account. The role and secret ARNs and the default registry URL use the account of the environment. The new `registry.account_id` names the account of a registry that every environment shares, as an alternative to `registry.url`. The ECS commands that call AWS stop when the AWS credentials belong to another account than the environment's. `ops config --env <env>` prints the settings of an environment. A repository that moves to `aws.accounts` must install this version first: an older version stops on a config without `aws.account_id`.
