package config

import "strings"

type K8sConfig struct {
	ClusterNamePrefix string `mapstructure:"cluster_name_prefix"`
	// ClusterName replaces ClusterNamePrefix. It accepts {env}.
	ClusterName string `mapstructure:"cluster_name"`
	// Context accepts {env}.
	Context string `mapstructure:"context"`
}

func (c K8sConfig) ClusterFor(env string) string {
	if c.ClusterName != "" {
		return strings.ReplaceAll(c.ClusterName, "{env}", env)
	}
	return c.ClusterNamePrefix + env
}

func (c K8sConfig) ContextFor(env string) string {
	return strings.ReplaceAll(c.Context, "{env}", env)
}
