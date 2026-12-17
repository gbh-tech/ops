package config

import (
	"fmt"
	"regexp"
)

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
	// Personal holds the settings of the personal secret of a developer.
	Personal PersonalSecretConfig `mapstructure:"personal"`
}

// PersonalUserPlaceholder is the placeholder of secrets.personal.name that
// ops replaces with the name of the IAM user of the AWS credentials.
const PersonalUserPlaceholder = "{user}"

// PersonalSecretConfig is the secrets.personal: section. A developer keeps
// the values that differ from those of the team in a personal secret. The
// local environment is the only one that reads it.
type PersonalSecretConfig struct {
	// Name is the name of the personal secret, for example
	// "personal/{user}". An empty name turns the personal secret off.
	Name string `mapstructure:"name"`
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

var placeholderRe = regexp.MustCompile(`\{[^}]*\}`)

// ResolvedPersonalName returns the name template of the personal secret, ""
// when the config sets none. It returns an error for a placeholder that ops
// does not know, and for a provider that has no personal secret.
func (c SecretsConfig) ResolvedPersonalName() (string, error) {
	name := c.Personal.Name
	if name == "" {
		return "", nil
	}
	provider, err := c.ResolvedProvider()
	if err != nil {
		return "", err
	}
	if provider != SecretsProviderAWS {
		return "", fmt.Errorf(
			"secrets.personal works with the %q provider only, and secrets.provider is %q",
			SecretsProviderAWS, provider,
		)
	}
	for _, placeholder := range placeholderRe.FindAllString(name, -1) {
		if placeholder != PersonalUserPlaceholder {
			return "", fmt.Errorf(
				"secrets.personal.name has the placeholder %s; the only placeholder is %s",
				placeholder, PersonalUserPlaceholder,
			)
		}
	}
	return name, nil
}
