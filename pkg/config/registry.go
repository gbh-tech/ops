package config

import (
	"errors"
	"fmt"
)

// RegistryConfig holds optional overrides for the container image registry.
// In normal use the registry kind and URL are derived from the active cloud
// provider (e.g. AWS → ECR with URL `{account_id}.dkr.ecr.{region}.amazonaws.com`).
// Set `registry.url` only when pulling/pushing to a registry in a different
// account or region, or `registry.account_id` when only the account differs,
// for example a shared account that holds the images of every environment.
type RegistryConfig struct {
	URL        string `mapstructure:"url"`
	AccountId  string `mapstructure:"account_id"`
	Repository string `mapstructure:"repository"`
}

// Validate checks registry.account_id. A config sets registry.url or
// registry.account_id, not both.
func (c RegistryConfig) Validate() error {
	if c.AccountId == "" {
		return nil
	}
	if c.URL != "" {
		return errors.New("set registry.url or registry.account_id, not both")
	}
	if !awsAccountIdRegex.MatchString(c.AccountId) {
		return fmt.Errorf("registry.account_id %q does not seem to be a valid AWS account ID", c.AccountId)
	}
	return nil
}

// RegistryRepository returns the ECR repository path template. The
// default preserves existing environment-specific repository names.
func (c *OpsConfig) RegistryRepository() string {
	if c.Registry.Repository != "" {
		return c.Registry.Repository
	}
	return "{env}/{service}"
}

// registryTypeForCloud returns the canonical registry kind for a cloud provider.
func registryTypeForCloud(cloud string) string {
	switch cloud {
	case "aws":
		return "ecr"
	case "azure":
		return "acr"
	case "gcp":
		return "gar"
	}
	return ""
}

// deriveRegistryURL builds the default registry URL for a given cloud provider
// from the provider's own config: for AWS, the account in registry.account_id,
// else the account in aws.account_id. With aws.accounts, aws.account_id is set
// only on the config that ForEnv returns, so the registry is then in the
// environment's own account. Returns an empty string when the required fields
// are missing; callers should validate.
func deriveRegistryURL(cloud string, config *OpsConfig) string {
	switch cloud {
	case "aws":
		account := config.Registry.AccountId
		if account == "" {
			account = config.AWS.AccountId
		}
		if account == "" || config.AWS.Region == "" {
			return ""
		}
		return fmt.Sprintf("%s.dkr.ecr.%s.amazonaws.com", account, config.AWS.Region)
	}
	return ""
}
