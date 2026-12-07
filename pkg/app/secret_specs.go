package app

import (
	"fmt"
	"sort"
	"strings"
)

// EnvSecretSpec describes one secret of an environment section: the variable
// name, the Secrets Manager secret that holds it, and the key in the JSON
// value of that secret.
type EnvSecretSpec struct {
	// Name is the environment variable name.
	Name string
	// SecretID is the Secrets Manager secret ARN, or the secret name when no
	// ARN prefix is available.
	SecretID string
	// JSONKey is the key to read from the JSON value of the secret.
	JSONKey string
}

// ResolveEnvSecretSpecs resolves the secrets that the [env] section of the app
// config declares. It reads that section only: the [global] secrets, which
// deployed environments share, are not part of the result. An entry without an
// explicit secret resolves to {serviceName}/{env}.
//
// It returns an error when the app config has no [env] section, or when the
// section declares no secrets, so that a mistyped environment name never
// resolves to an empty result.
//
// The returned slice is sorted by Name.
func ResolveEnvSecretSpecs(appCfg AppConfig, env, serviceName, arnPrefix string) ([]EnvSecretSpec, error) {
	if env == "" || env == "global" {
		return nil, fmt.Errorf("an environment name is required (got %q)", env)
	}
	section, ok := appCfg[env]
	if !ok {
		return nil, fmt.Errorf("the app config has no [%s] section", env)
	}
	refs, err := NormalizeSecretRefs(section.Secrets)
	if err != nil {
		return nil, fmt.Errorf("%s.secrets: %w", env, err)
	}
	if len(refs) == 0 {
		return nil, fmt.Errorf("the [%s] section of the app config declares no secrets", env)
	}

	specs := make([]EnvSecretSpec, 0, len(refs))
	for name, ref := range refs {
		specs = append(specs, EnvSecretSpec{
			Name:     name,
			SecretID: secretID(arnPrefix, serviceName+"/"+env, ref.Secret),
			JSONKey:  ref.Key,
		})
	}
	sort.Slice(specs, func(i, j int) bool { return specs[i].Name < specs[j].Name })
	return specs, nil
}

// secretID returns the identifier of a secret for the Secrets Manager API.
// external overrides implicit when it is set. A full ARN is used as it is. A
// name gets the ARN prefix; without a prefix the name alone identifies the
// secret in the account and region of the caller.
func secretID(arnPrefix, implicit, external string) string {
	name := implicit
	if external != "" {
		if strings.HasPrefix(external, "arn:") {
			return external
		}
		name = external
	}
	if arnPrefix == "" {
		return name
	}
	return arnPrefix + ":" + name
}
