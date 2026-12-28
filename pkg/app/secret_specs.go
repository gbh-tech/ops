package app

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// randomSuffixRe matches a name that ends in a hyphen and six characters.
// Secrets Manager adds such a suffix to the name in a complete ARN, so it
// reads a partial ARN with a name of this form as a complete ARN, and the
// lookup fails.
var randomSuffixRe = regexp.MustCompile(`-[A-Za-z0-9]{6}$`)

// EnvSecretSpec describes one secret of an environment section: the variable
// name, the Secrets Manager secret that holds it, and the key in the JSON
// value of that secret.
type EnvSecretSpec struct {
	// Name is the environment variable name.
	Name string
	// SecretID is the Secrets Manager secret ARN, or the secret name when no
	// ARN prefix is available or when a partial ARN of the name is not safe.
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
// name gets the ARN prefix, which makes a partial ARN. The name alone
// identifies the secret, in the account of the caller, in two cases: without
// a prefix, and for a name that ends in a hyphen and six characters, which a
// partial ARN cannot identify. A secret of that form in another account needs
// a full ARN in the "secret" field.
func secretID(arnPrefix, implicit, external string) string {
	name := implicit
	if external != "" {
		if strings.HasPrefix(external, "arn:") {
			return external
		}
		name = external
	}
	if arnPrefix == "" || randomSuffixRe.MatchString(name) {
		return name
	}
	return arnPrefix + ":" + name
}

// SecretID returns the identifier for the Secrets Manager API of a secret
// that a name or a full ARN identifies. It applies the rule of the secrets of
// an app config: a full ARN is used as it is, and a name gets the ARN prefix
// unless a partial ARN cannot identify it.
func SecretID(arnPrefix, nameOrARN string) string {
	return secretID(arnPrefix, nameOrARN, nameOrARN)
}
