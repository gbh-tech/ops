package config

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"charm.land/log/v2"
)

var (
	awsRegionRegex    = regexp.MustCompile(`^([a-z]{2}-[a-z]+-\d{1})$`)
	awsAccountIdRegex = regexp.MustCompile(`^\d{12}$`)
)

type AWSConfig struct {
	Region    string `mapstructure:"region"`
	AccountId string `mapstructure:"account_id"`
	// Accounts maps each environment to the AWS account it deploys to, for a
	// project with one account per environment. It replaces AccountId: a
	// config sets one or the other. Use OpsConfig.ForEnv to read the account
	// of an environment.
	Accounts map[string]string `mapstructure:"accounts"`
	Profile  string            `mapstructure:"profile"` // optional; omit to use env vars, IAM role, or instance profile
}

// HasAccounts reports whether the config deploys each environment to its own
// account (aws.accounts) instead of one account for all (aws.account_id).
func (c AWSConfig) HasAccounts() bool {
	return len(c.Accounts) > 0
}

// AccountFor returns the account that env deploys to: its entry in
// aws.accounts, or aws.account_id when the config has one account for all
// environments. It returns an error when aws.accounts has no entry for env;
// there is no fallback to another account.
func (c AWSConfig) AccountFor(env string) (string, error) {
	if !c.HasAccounts() {
		return c.AccountId, nil
	}
	// Viper lowercases map keys, so an environment is looked up as written
	// and in lower case.
	account, ok := c.Accounts[env]
	if !ok {
		account, ok = c.Accounts[strings.ToLower(env)]
	}
	if !ok {
		return "", fmt.Errorf(
			"aws.accounts has no account for environment %q (known: %v)",
			env, c.environments(),
		)
	}
	return account, nil
}

// environments returns the environments in aws.accounts, sorted.
func (c AWSConfig) environments() []string {
	envs := make([]string, 0, len(c.Accounts))
	for env := range c.Accounts {
		envs = append(envs, env)
	}
	sort.Strings(envs)
	return envs
}

// Validate checks the region and the accounts. A config sets either
// aws.account_id or aws.accounts, never both, and every account ID has 12
// digits.
func (c AWSConfig) Validate() error {
	if !awsRegionRegex.MatchString(c.Region) {
		return fmt.Errorf("aws.region %q does not seem valid", c.Region)
	}
	switch {
	case c.AccountId != "" && c.HasAccounts():
		return errors.New("set aws.account_id or aws.accounts, not both")
	case c.HasAccounts():
		for _, env := range c.environments() {
			if env == "" {
				return errors.New("aws.accounts has an empty environment name")
			}
			if !awsAccountIdRegex.MatchString(c.Accounts[env]) {
				return fmt.Errorf("aws.accounts.%s %q does not seem to be a valid AWS account ID", env, c.Accounts[env])
			}
		}
	default:
		if !awsAccountIdRegex.MatchString(c.AccountId) {
			return fmt.Errorf("aws.account_id %q does not seem to be a valid AWS account ID", c.AccountId)
		}
	}
	return nil
}

func CheckAWSConfig(config AWSConfig) {
	if err := config.Validate(); err != nil {
		log.Fatal("Invalid aws config.", "err", err)
	}
}
