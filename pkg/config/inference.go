package config

import (
	"slices"

	"charm.land/log/v2"
)

// supportedProviders lists the values that `provider:` and --provider accept.
// The active one is inferred from which provider block is defined in the
// config (`aws:` or `azure:`) and disambiguated by the top-level `provider:`
// key or the persistent --provider flag.
//
// `gcp` is accepted for compatibility: the config has no `gcp:` block and no
// command has a GCP implementation, so the help of --provider does not list it.
var supportedProviders = []string{
	"aws",
	"azure",
	"gcp",
}

// supportedDeployments mirrors supportedProviders for deployment tools.
// The active one is inferred from which deployment block is defined
// (`ecs:`, `werf:` or `helm:`) and disambiguated by `deployment:` / --deployment.
//
// `ansible` is accepted for compatibility: no command has an Ansible
// implementation, so the help of --deployment does not list it.
var supportedDeployments = []string{
	"ecs",
	"werf",
	"helm",
	"ansible",
}

// resolveProvider picks the active cloud provider. Precedence:
//  1. explicit `provider:` (or --provider flag, bound to the same key)
//  2. inferred from the single non-empty cloud provider block
//
// Fatals when ambiguous (multiple blocks, no explicit selection) or when
// the resolved value is not a supported provider.
func resolveProvider(c *OpsConfig) string {
	if c.Provider != "" {
		if !slices.Contains(supportedProviders, c.Provider) {
			log.Fatal(
				"provider is not a supported cloud provider",
				"value", c.Provider,
				"supported", supportedProviders,
			)
		}
		return c.Provider
	}

	defined := definedCloudBlocks(c)
	switch len(defined) {
	case 0:
		log.Fatal("No cloud provider block defined. Add an `aws:` or `azure:` section to .ops/config.yaml.")
	case 1:
		return defined[0]
	default:
		log.Fatal(
			"Multiple cloud provider blocks defined; set `provider:` in .ops/config.yaml or pass --provider.",
			"defined", defined,
		)
	}
	return ""
}

// resolveDeployment mirrors resolveProvider for deployment tools.
func resolveDeployment(c *OpsConfig) string {
	if c.Deployment != "" {
		if !slices.Contains(supportedDeployments, c.Deployment) {
			log.Fatal(
				"deployment is not a supported deployment tool",
				"value", c.Deployment,
				"supported", supportedDeployments,
			)
		}
		return c.Deployment
	}

	defined := definedDeploymentBlocks(c)
	switch len(defined) {
	case 0:
		log.Fatal("No deployment provider block defined. Add an `ecs:`, `werf:` or `helm:` section to .ops/config.yaml.")
	case 1:
		return defined[0]
	default:
		log.Fatal(
			"Multiple deployment provider blocks defined; set `deployment:` in .ops/config.yaml or pass --deployment.",
			"defined", defined,
		)
	}
	return ""
}

func definedCloudBlocks(c *OpsConfig) []string {
	out := []string{}
	if c.AWS.Region != "" || c.AWS.AccountId != "" || c.AWS.HasAccounts() {
		out = append(out, "aws")
	}
	if c.Azure.Location != "" || c.Azure.ResourceGroup != "" {
		out = append(out, "azure")
	}
	return out
}

func definedDeploymentBlocks(c *OpsConfig) []string {
	out := []string{}
	if c.ECS.Cluster != "" {
		out = append(out, "ecs")
	}
	werfConfigured := len(c.Werf.Services) > 0 ||
		len(c.Werf.ValuesPaths) > 0 || len(c.Werf.SecretsPaths) > 0 ||
		len(c.Werf.ValuesFiles) > 0 || len(c.Werf.SecretsFiles) > 0 ||
		c.Werf.Version != 0 || c.Werf.Repo != "" || c.Werf.Atomic || len(c.Werf.EnvFiles) > 0
	if werfConfigured {
		out = append(out, "werf")
	}
	if c.Helm.Chart != "" || c.Helm.Repository != "" {
		out = append(out, "helm")
	}
	return out
}
