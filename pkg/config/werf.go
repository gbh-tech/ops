package config

import (
	"cmp"
	"strings"
)

// WerfConfig accepts {env} in the paths, the files and Repo.
type WerfConfig struct {
	Services     []string `mapstructure:"services"`
	ValuesPaths  []string `mapstructure:"values"`
	ValuesFiles  []string `mapstructure:"values_files"`
	SecretsPaths []string `mapstructure:"secrets"`
	SecretsFiles []string `mapstructure:"secrets_files"`

	// Version is the major version of werf. 0 accepts any.
	Version int `mapstructure:"version"`
	// Repo also accepts {registry} and {project}.
	Repo     string        `mapstructure:"repo"`
	Atomic   bool          `mapstructure:"atomic"`
	EnvFiles []WerfEnvFile `mapstructure:"env_files"`
}

// WerfEnvFile is a dotenv file with the data of one ConfigMap of the chart.
type WerfEnvFile struct {
	Path      string `mapstructure:"path"`
	ConfigMap string `mapstructure:"configmap"`
}

const defaultWerfRepo = "{registry}/{env}/{project}"

// WerfRepo returns "" when the template needs a registry URL and
// the config has none.
func (c *OpsConfig) WerfRepo(env string) string {
	registry := c.RegistryURL()
	repo := cmp.Or(c.Werf.Repo, defaultWerfRepo)
	if registry == "" && strings.Contains(repo, "{registry}") {
		return ""
	}
	return strings.NewReplacer("{registry}", registry, "{env}", env, "{project}", c.Project).Replace(repo)
}
