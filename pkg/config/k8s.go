package config

import "strings"

type K8sConfig struct {
	ClusterNamePrefix string `mapstructure:"cluster_name_prefix"`
	// ClusterName is the full cluster name, for example when all the
	// environments use one cluster. It accepts {env} and replaces
	// ClusterNamePrefix.
	ClusterName string `mapstructure:"cluster_name"`
	// Context is the kube config context of the deployments. It accepts {env}.
	Context string `mapstructure:"context"`
}

// ClusterFor returns the cluster name of an environment.
func (c K8sConfig) ClusterFor(env string) string {
	if c.ClusterName != "" {
		return strings.ReplaceAll(c.ClusterName, "{env}", env)
	}
	return c.ClusterNamePrefix + env
}

// ContextFor returns the kube config context of an environment, or "" when
// the config sets none.
func (c K8sConfig) ContextFor(env string) string {
	return strings.ReplaceAll(c.Context, "{env}", env)
}
