package config

import "fmt"

// Secret providers for the commands that read secret values on a developer
// machine.
const (
	SecretsProviderAWS         = "aws"
	SecretsProviderOnePassword = "1password"
)

// SecretsConfig is the secrets: section of the ops config. It selects where
// "ops secrets export" reads the values from. It does not change a deploy:
// an ECS task always gets its secrets from AWS Secrets Manager.
type SecretsConfig struct {
	// Provider is "aws" (default) or "1password".
	Provider string `mapstructure:"provider"`
	// OnePassword holds the settings of the 1password provider.
	OnePassword OnePasswordConfig `mapstructure:"onepassword"`
}

// OnePasswordConfig is the secrets.onepassword: section.
type OnePasswordConfig struct {
	// Vault is the name or the ID of the vault that holds the items.
	Vault string `mapstructure:"vault"`
}

// ResolvedProvider returns the secret provider, "aws" when the config sets
// none. It returns an error for an unknown provider, and for the 1password
// provider without a vault.
func (c SecretsConfig) ResolvedProvider() (string, error) {
	switch c.Provider {
	case "", SecretsProviderAWS:
		return SecretsProviderAWS, nil
	case SecretsProviderOnePassword:
		if c.OnePassword.Vault == "" {
			return "", fmt.Errorf("secrets.provider is %q, but secrets.onepassword.vault is not set", c.Provider)
		}
		return SecretsProviderOnePassword, nil
	default:
		return "", fmt.Errorf(
			"secrets.provider %q is not supported (use %q or %q)",
			c.Provider, SecretsProviderAWS, SecretsProviderOnePassword,
		)
	}
}
