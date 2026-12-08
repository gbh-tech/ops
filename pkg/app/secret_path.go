package app

import (
	"fmt"
	"regexp"
	"strings"
)

// sharedSecretEnv is the value of {env} for the secret that the [global]
// section reads.
const sharedSecretEnv = "shared"

var secretPathPlaceholderRe = regexp.MustCompile(`\{[^{}]*\}`)

// SecretPath is the name of the default secret of an app, as a template of
// the environment. It is a struct so that a plain string, such as the name of
// the app, cannot take its place in a call.
type SecretPath struct {
	template string
}

// NewSecretPath returns the secret path of an app. template is the
// secrets_path value of the app config. It supports the placeholders {env}
// and {service}; service replaces {service} here. An empty template gives the
// default path, "<service>/{env}".
func NewSecretPath(template, service string) (SecretPath, error) {
	if template == "" {
		if service == "" {
			return SecretPath{}, fmt.Errorf("the secret path needs the name of the app")
		}
		return SecretPath{template: service + "/{env}"}, nil
	}
	if strings.HasPrefix(template, "arn:") {
		return SecretPath{}, fmt.Errorf(
			"secrets_path %q is an ARN; give a secret name, or use the \"secret\" field of one entry for an ARN",
			template,
		)
	}
	for _, placeholder := range secretPathPlaceholderRe.FindAllString(template, -1) {
		if placeholder != "{env}" && placeholder != "{service}" {
			return SecretPath{}, fmt.Errorf(
				"secrets_path %q has the unknown placeholder %s; the placeholders are {env} and {service}",
				template, placeholder,
			)
		}
	}
	if rest := secretPathPlaceholderRe.ReplaceAllString(template, ""); strings.ContainsAny(rest, "{}") {
		return SecretPath{}, fmt.Errorf("secrets_path %q has a brace that is not part of a placeholder", template)
	}
	if strings.Contains(template, "{service}") && service == "" {
		return SecretPath{}, fmt.Errorf("secrets_path %q uses {service}, but the app has no name", template)
	}
	return SecretPath{template: strings.ReplaceAll(template, "{service}", service)}, nil
}

// IsZero reports whether p is the zero value, which names no secret.
func (p SecretPath) IsZero() bool {
	return p.template == ""
}

// Env returns the name of the secret that the [env] section reads.
func (p SecretPath) Env(env string) string {
	return strings.ReplaceAll(p.template, "{env}", env)
}

// Shared returns the name of the secret that the [global] section reads: the
// path with "shared" as the environment.
func (p SecretPath) Shared() string {
	return p.Env(sharedSecretEnv)
}

// AppSecretPath returns the secret path that the app config sets for env.
// secrets_path of the [env] section wins over the one of [global]. service is
// the name that {service} and the default path use.
func AppSecretPath(appCfg AppConfig, env, service string) (SecretPath, error) {
	template := appCfg["global"].SecretsPath
	if env != "" && env != "global" {
		if envTemplate := appCfg[env].SecretsPath; envTemplate != "" {
			template = envTemplate
		}
	}
	return NewSecretPath(template, service)
}
