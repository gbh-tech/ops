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
	Region    string            `mapstructure:"region"`
	AccountId string            `mapstructure:"account_id"`
	Accounts  map[string]string `mapstructure:"accounts"`
	Profile   string            `mapstructure:"profile"` // optional; omit to use env vars, IAM role, or instance profile
}

func (c AWSConfig) HasAccounts() bool {
	return len(c.Accounts) > 0
}

func (c AWSConfig) AccountFor(env string) (string, error) {
	if !c.HasAccounts() {
		return c.AccountId, nil
	}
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

func (c AWSConfig) environments() []string {
	envs := make([]string, 0, len(c.Accounts))
	for env := range c.Accounts {
		envs = append(envs, env)
	}
	sort.Strings(envs)
	return envs
}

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
