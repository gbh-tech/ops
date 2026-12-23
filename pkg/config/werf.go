package config

import "strings"

// WerfConfig is the werf: section of the ops config. The paths and Repo
// accept the {env} placeholder.
type WerfConfig struct {
	Services     []string `mapstructure:"services"`
	ValuesPaths  []string `mapstructure:"values"`
	ValuesFiles  []string `mapstructure:"values_files"`
	SecretsPaths []string `mapstructure:"secrets"`
	SecretsFiles []string `mapstructure:"secrets_files"`

	// Version is the major version of werf that the repository needs. With 0
	// ops accepts any version.
	Version int `mapstructure:"version"`
	// Repo is the template of the image repository. It accepts {registry},
	// {env} and {project}.
	Repo string `mapstructure:"repo"`
	// Atomic makes "werf converge" roll back a release that fails.
	Atomic bool `mapstructure:"atomic"`
	// EnvFiles are written before each command that builds images.
	EnvFiles []WerfEnvFile `mapstructure:"env_files"`
}

// WerfEnvFile is a dotenv file with the data of one ConfigMap of the chart.
type WerfEnvFile struct {
	Path      string `mapstructure:"path"`
	ConfigMap string `mapstructure:"configmap"`
}

const defaultWerfRepo = "{registry}/{env}/{project}"

// WerfRepo returns the image repository of an environment, or "" when the
// config has no registry URL.
func (c *OpsConfig) WerfRepo(env string) string {
	registry := c.RegistryURL()
	if registry == "" {
		return ""
	}
	repo := c.Werf.Repo
	if repo == "" {
		repo = defaultWerfRepo
	}
	return strings.NewReplacer("{registry}", registry, "{env}", env, "{project}", c.Project).Replace(repo)
}
