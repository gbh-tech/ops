package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"charm.land/log/v2"
	"github.com/spf13/viper"
)

type OpsConfig struct {
	Company string `mapstructure:"company"`
	Project string `mapstructure:"project"`
	Env     string `mapstructure:"env"`

	// Provider is the active cloud provider tie-breaker. Optional; only
	// required when more than one cloud provider block is defined. Can also
	// be supplied via the persistent --provider flag.
	Provider string `mapstructure:"provider"`

	// Deployment is the active deployment tool tie-breaker. Optional; only
	// required when more than one deployment block is defined. Can also
	// be supplied via the persistent --deployment flag.
	Deployment string `mapstructure:"deployment"`

	// RepoMode controls how app config file paths are resolved across all providers.
	// "mono" (default): apps/{app}/deploy/config.<ext>
	// "single":         deploy/config.<ext>
	RepoMode string `mapstructure:"repo_mode"`

	// AppsDir is the root directory containing per-app subdirectories.
	// Only relevant in mono-repo mode. Falls back to ecs.apps_dir, then "apps".
	AppsDir string `mapstructure:"apps_dir"`
	// AppDirs lists every root that contains per-app subdirectories. It replaces
	// apps_dir for catalog discovery while apps_dir remains supported by existing
	// single-app commands.
	AppDirs []string `mapstructure:"app_dirs"`

	Git GitConfig `mapstructure:"git"`
	K8s K8sConfig `mapstructure:"k8s"`

	// Cloud provider blocks. Defining a block implies that provider is
	// available; `provider:` (or --provider) selects the active one when
	// multiple are present.
	AWS   AWSConfig   `mapstructure:"aws"`
	Azure AzureConfig `mapstructure:"azure"`

	// Deployment provider blocks. `deployment:` (or --deployment) selects the
	// active one when multiple are present.
	ECS  ECSConfig  `mapstructure:"ecs"`
	Werf WerfConfig `mapstructure:"werf"`

	// Lambda holds the settings for units of kind "lambda". It is not a
	// deployment provider: defining it does not change the active one.
	Lambda LambdaConfig `mapstructure:"lambda"`

	// Registry holds optional overrides; the registry kind and URL are
	// otherwise derived from the active cloud provider.
	Registry RegistryConfig `mapstructure:"registry"`

	// ReviewApps configures ops reviewapp (RFC 0004).
	ReviewApps ReviewAppsConfig `mapstructure:"reviewapps"`

	// Secrets selects the provider that "ops secrets export" and "ops local"
	// read the secret values from.
	Secrets SecretsConfig `mapstructure:"secrets"`

	// Local configures ops local.
	Local LocalConfig `mapstructure:"local"`
}

var config OpsConfig

// ConfigFiles are the ops config files under .ops/, in lookup order. YAML
// comes first so a repository that has both keeps its current behavior.
var ConfigFiles = []string{"config.yaml", "config.yml", "config.toml"}

// FindConfig returns the path of the ops config under dir/.ops, or "" when
// the directory has none.
func FindConfig(dir string) string {
	for _, name := range ConfigFiles {
		p := filepath.Join(dir, ".ops", name)
		if info, err := os.Stat(p); err == nil && info.Mode().IsRegular() {
			return p
		}
	}
	return ""
}

// readConfig reads one ops config file, YAML or TOML by its extension.
func readConfig(v *viper.Viper, path string, out *OpsConfig) error {
	v.SetConfigFile(path)
	if err := v.ReadInConfig(); err != nil {
		return err
	}
	return v.Unmarshal(out)
}

// Read reads one ops config file without resolving providers or validating
// any block, for commands that only need a few settings and let flags
// override them.
func Read(path string) (*OpsConfig, error) {
	var cfg OpsConfig
	if err := readConfig(viper.New(), path, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// LoadConfig reads .ops/config.yaml (or .yml, or .toml) into the
// package-level config singleton, resolves the active cloud/deployment
// providers, and validates the active cloud block. Callers receive a pointer
// to the populated config.
func LoadConfig() *OpsConfig {
	viper.SetEnvPrefix("ops")
	viper.AutomaticEnv()

	path := FindConfig(".")
	if path == "" {
		log.Fatal("Ops config file not found", "looked_for", ".ops/"+strings.Join(ConfigFiles, ", .ops/"))
	}
	if err := readConfig(viper.GetViper(), path, &config); err != nil {
		log.Fatal("Failed to read Ops config file", "path", path, "err", err)
	}

	// Resolve the active providers before running per-block validators so
	// downstream code can rely on CloudProvider()/DeploymentProvider().
	config.Provider = resolveProvider(&config)
	config.Deployment = resolveDeployment(&config)

	// Only validate the cloud block we actually care about.
	switch config.Provider {
	case "aws":
		if config.AWS.Profile != "" {
			if err := os.Setenv("AWS_PROFILE", config.AWS.Profile); err != nil {
				log.Fatal("Failed to set AWS_PROFILE", "err", err)
			}
		}
		if config.AWS.Region != "" {
			if err := os.Setenv("AWS_REGION", config.AWS.Region); err != nil {
				log.Fatal("Failed to set AWS_REGION", "err", err)
			}
		}
		CheckAWSConfig(config.AWS)
		if err := config.Registry.Validate(); err != nil {
			log.Fatal("Invalid registry config.", "err", err)
		}
	case "azure":
		CheckAzureConfig(config.Azure)
	}

	return &config
}

// ForEnv returns the config as the environment env sees it. With aws.accounts,
// it returns a copy whose aws.account_id is the account of env, so every ARN
// and the default registry URL that ops derives point at that account. With
// aws.account_id it returns c unchanged. It returns an error when aws.accounts
// has no entry for env.
func (c *OpsConfig) ForEnv(env string) (*OpsConfig, error) {
	if !c.AWS.HasAccounts() {
		return c, nil
	}
	account, err := c.AWS.AccountFor(env)
	if err != nil {
		return nil, err
	}
	scoped := *c
	scoped.AWS.AccountId = account
	return &scoped, nil
}

// LoadConfigFor loads the config and returns it as the environment env sees it
// (see ForEnv). It stops ops when aws.accounts has no entry for env.
func LoadConfigFor(env string) *OpsConfig {
	cfg, err := LoadConfig().ForEnv(env)
	if err != nil {
		log.Fatal("No AWS account for this environment. Add it to aws.accounts in the ops config.", "env", env, "err", err)
	}
	return cfg
}

// IsMonoRepo returns true when repo_mode is "mono" or unset (default).
func (c *OpsConfig) IsMonoRepo() bool {
	return c.RepoMode == "" || c.RepoMode == "mono"
}

// AppsDirPath returns the apps directory, checking the top-level apps_dir
// first, then ecs.apps_dir, then defaulting to "apps".
func (c *OpsConfig) AppsDirPath() string {
	if c.AppsDir != "" {
		return c.AppsDir
	}
	if len(c.AppDirs) > 0 {
		return c.AppDirs[0]
	}
	if c.ECS.AppsDir != "" {
		return c.ECS.AppsDir
	}
	return "apps"
}

// AppsDirPaths returns all configured app roots in deterministic order.
func (c *OpsConfig) AppsDirPaths() []string {
	if len(c.AppDirs) > 0 {
		return append([]string(nil), c.AppDirs...)
	}
	return []string{c.AppsDirPath()}
}

// CloudProvider returns the resolved active cloud provider (e.g. "aws").
// It always reflects the value chosen during LoadConfig, so callers never
// see an empty string here.
func (c *OpsConfig) CloudProvider() string {
	return c.Provider
}

// DeploymentProvider returns the resolved active deployment provider
// (e.g. "ecs", "werf").
func (c *OpsConfig) DeploymentProvider() string {
	return c.Deployment
}

// RegistryType returns the canonical registry kind for the active cloud
// provider (e.g. "ecr" for AWS).
func (c *OpsConfig) RegistryType() string {
	return registryTypeForCloud(c.CloudProvider())
}

// RegistryURL returns the explicit `registry.url` override when set, falling
// back to the URL derived from the active cloud provider's config.
func (c *OpsConfig) RegistryURL() string {
	if c.Registry.URL != "" {
		return c.Registry.URL
	}
	return deriveRegistryURL(c.CloudProvider(), c)
}

// ResolveAppFilePath resolves a file path relative to the current app. In
// mono-repo mode, a relative override is scoped under {apps_dir}/{app}/.
// If override is empty, defaultSubpath is used (e.g. "deploy/config.toml").
func (c *OpsConfig) ResolveAppFilePath(app, override, defaultSubpath string) string {
	if override != "" {
		needsAppPrefix := c.IsMonoRepo() && app != "" && !filepath.IsAbs(override)
		if needsAppPrefix {
			appRoot := c.resolveAppRoot(app)
			if !strings.HasPrefix(override, appRoot+string(filepath.Separator)) {
				return filepath.Join(appRoot, override)
			}
		}
		return override
	}
	if c.IsMonoRepo() {
		return filepath.Join(c.resolveAppRoot(app), defaultSubpath)
	}
	return defaultSubpath
}

func (c *OpsConfig) resolveAppRoot(app string) string {
	for _, root := range c.AppsDirPaths() {
		candidate := filepath.Join(root, app)
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate
		}
	}
	return filepath.Join(c.AppsDirPath(), app)
}

// ResolveAppConfigPath resolves the path to an app config file. In
// mono-repo mode it is scoped under {apps_dir}/{app}/. If override is empty
// it returns the default deploy/config.toml. If override already has a
// supported extension it is used directly. Otherwise it is treated as a
// basename or subpath under deploy/ and the first existing file with a
// supported extension is returned. If multiple candidates exist the caller
// is asked to pick one explicitly.
func (c *OpsConfig) ResolveAppConfigPath(app, override string) (string, error) {
	if override == "" {
		return c.ResolveAppFilePath(app, "", "deploy/config.toml"), nil
	}

	if hasAppConfigExt(override) {
		return c.ResolveAppFilePath(app, override, "deploy/config.toml"), nil
	}

	override = strings.TrimSuffix(override, ".")
	found := []string{}
	for _, ext := range supportedAppConfigExts {
		candidate := c.ResolveAppFilePath(app, filepath.Join("deploy", override)+ext, "deploy/config.toml")
		if _, err := os.Stat(candidate); err == nil {
			found = append(found, candidate)
		}
	}

	switch len(found) {
	case 0:
		base := c.ResolveAppFilePath(app, filepath.Join("deploy", override), "deploy/config.toml")
		return "", fmt.Errorf("no config file found for %q (looked for %s under %s)", override, strings.Join(supportedAppConfigExts, ", "), base)
	case 1:
		return found[0], nil
	default:
		return "", fmt.Errorf("two conflicting files with different extensions exist. Pick one: %s", strings.Join(found, ", "))
	}
}

// supportedAppConfigExts lists the app config formats supported by
// LoadAppConfig. They are checked in this order when resolving a bare name.
var supportedAppConfigExts = []string{".toml", ".yaml", ".yml"}

// hasAppConfigExt reports whether path already ends with a supported
// app config extension.
func hasAppConfigExt(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	for _, e := range supportedAppConfigExts {
		if ext == e {
			return true
		}
	}
	return false
}
