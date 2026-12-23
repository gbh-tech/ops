package config

// DefaultLocalEnv is the section of the app config that ops local renders
// when local.env is not set.
const DefaultLocalEnv = "local"

// LocalConfig is the local: section of the ops config. It configures the
// local environment that "ops local" runs with Docker Compose.
type LocalConfig struct {
	// Env is the section of deploy/config.toml that each unit declares for
	// the local environment. Defaults to "local".
	Env string `mapstructure:"env"`
	// Project is the Compose project name. Defaults to the ops project name.
	Project string `mapstructure:"project"`
	// ComposeFile is a Compose file of the repository, relative to its root.
	// ops local runs it as it is: it renders no unit and reads no secret.
	ComposeFile string `mapstructure:"compose_file"`
	// Dependencies are the services that the units need on a developer
	// machine, such as a database or a cache. The key is the service name,
	// which is also the host name that the units connect to.
	Dependencies map[string]LocalDependency `mapstructure:"dependencies"`
}

// LocalDependency is one entry of local.dependencies.
type LocalDependency struct {
	// Image is the container image, for example "postgres:16".
	Image string `mapstructure:"image"`
	// Ports lists published ports as "host:container" or "container". ops
	// publishes each one on 127.0.0.1. An entry with an address must name a
	// loopback address.
	Ports []string `mapstructure:"ports"`
	// Environment lists variables as "NAME=value". It is a list and not a
	// map, because the config reader changes map keys to lower case.
	Environment []string `mapstructure:"environment"`
	// Volumes lists mounts as "name:/path" for a named volume, or
	// "host/path:/path" for a bind mount relative to the repository root.
	Volumes []string `mapstructure:"volumes"`
	// Command replaces the command of the image.
	Command []string `mapstructure:"command"`
	// HealthCheck is the health check command, with "CMD" or "CMD-SHELL" as
	// the first element. Units wait for a dependency that has one.
	HealthCheck []string `mapstructure:"health_check"`
}

// ResolvedEnv returns the app config section of the local environment.
func (c LocalConfig) ResolvedEnv() string {
	if c.Env != "" {
		return c.Env
	}
	return DefaultLocalEnv
}
