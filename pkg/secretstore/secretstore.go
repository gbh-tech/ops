// Package secretstore reads secret values from a secret provider for the
// commands that run on a developer machine. A deploy does not use it: an ECS
// task gets its secrets from AWS Secrets Manager.
package secretstore

import (
	"context"
	"fmt"
	"os"
	"strings"

	pkgapp "ops/pkg/app"
	pkgaws "ops/pkg/aws"
	"ops/pkg/config"

	"github.com/aws/aws-sdk-go-v2/service/sts"
)

// Fetcher returns the value of each key in keys from one secret.
type Fetcher func(ctx context.Context, secretID string, keys []string) (map[string]string, error)

// Store is the secret provider of a config, ready to resolve and fetch.
type Store struct {
	// Provider is config.SecretsProviderAWS or
	// config.SecretsProviderOnePassword.
	Provider string
	// ArnPrefix is the Secrets Manager ARN prefix. It is empty for a
	// provider that identifies a secret by its name.
	ArnPrefix string

	fetch    Fetcher
	personal personalSource
}

// ForConfig returns the store that the secrets: section of cfg selects. It
// makes no call to the provider.
func ForConfig(cfg *config.OpsConfig) (*Store, error) {
	provider, err := cfg.Secrets.ResolvedProvider()
	if err != nil {
		return nil, err
	}
	personalName, err := cfg.Secrets.ResolvedPersonalName()
	if err != nil {
		return nil, err
	}
	switch provider {
	case config.SecretsProviderOnePassword:
		return &Store{
			Provider: provider,
			fetch:    OnePassword(cfg.Secrets.OnePassword.Vault, ExecOp),
		}, nil
	default:
		arnPrefix := cfg.ECS.ResolvedSecretArnPrefix(cfg.AWS)
		// A read goes to the region of the secret: the region of its ARN, or
		// the region of the ARN prefix for a secret that a name identifies
		// (ecs.secret_arn_prefix can name another region than aws.region).
		// The reader makes each client on the first read, so a command that
		// stops before the fetch needs no AWS session.
		region := cfg.AWS.Region
		if prefixRegion := pkgaws.ArnRegion(arnPrefix); prefixRegion != "" {
			region = prefixRegion
		}
		reader := pkgaws.NewSecretReader(region, cfg.AWS.Profile)
		return &Store{
			Provider:  provider,
			ArnPrefix: arnPrefix,
			fetch:     reader.FetchKeys,
			personal: personalSource{
				template:  personalName,
				override:  os.Getenv(PersonalSecretEnvVar),
				arnPrefix: arnPrefix,
				identity:  awsIdentity(cfg.AWS.Region, cfg.AWS.Profile),
				fetch:     reader.FetchObject,
			},
		}, nil
	}
}

// Resolve returns the secrets that the [env] section of the app config
// declares, with the identifiers of the provider of the store.
func (s *Store) Resolve(appCfg pkgapp.AppConfig, env, serviceName string) ([]pkgapp.EnvSecretSpec, error) {
	specs, err := pkgapp.ResolveEnvSecretSpecs(appCfg, env, serviceName, s.ArnPrefix)
	if err != nil {
		return nil, err
	}
	if s.Provider == config.SecretsProviderAWS {
		return specs, nil
	}
	for _, spec := range specs {
		if strings.HasPrefix(spec.SecretID, "arn:") {
			return nil, fmt.Errorf(
				"%s refers to the ARN %s, which the %s provider cannot read",
				spec.Name, spec.SecretID, s.Provider,
			)
		}
	}
	return specs, nil
}

// Values fetches the value of each spec and returns a map of variable name to
// value.
func (s *Store) Values(ctx context.Context, specs []pkgapp.EnvSecretSpec) (map[string]string, error) {
	return Collect(ctx, specs, s.fetch)
}

// Collect fetches the value of each spec and returns a map of variable name
// to value. It calls fetch one time per secret, in the order of the first
// spec that uses the secret. It returns the first error, and no values.
func Collect(ctx context.Context, specs []pkgapp.EnvSecretSpec, fetch Fetcher) (map[string]string, error) {
	order := []string{}
	keysBySecret := map[string][]string{}
	for _, spec := range specs {
		if _, seen := keysBySecret[spec.SecretID]; !seen {
			order = append(order, spec.SecretID)
		}
		keysBySecret[spec.SecretID] = append(keysBySecret[spec.SecretID], spec.JSONKey)
	}

	fetched := make(map[string]map[string]string, len(order))
	for _, secretID := range order {
		values, err := fetch(ctx, secretID, keysBySecret[secretID])
		if err != nil {
			return nil, err
		}
		fetched[secretID] = values
	}

	out := make(map[string]string, len(specs))
	for _, spec := range specs {
		value, ok := fetched[spec.SecretID][spec.JSONKey]
		if !ok {
			return nil, fmt.Errorf("key %q not found in secret %s", spec.JSONKey, spec.SecretID)
		}
		out[spec.Name] = value
	}
	return out, nil
}

// awsIdentity returns the name of the IAM user of the AWS credentials. It
// makes the STS call only when the store reads a personal secret whose name
// has the {user} placeholder.
func awsIdentity(region, profile string) Identity {
	return func(ctx context.Context) (string, bool, error) {
		return pkgaws.IAMUserName(ctx, sts.NewFromConfig(pkgaws.NewAWSConfig(ctx, region, profile)))
	}
}
