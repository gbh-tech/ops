package secretstore

import (
	"context"
	"fmt"
	"strings"

	pkgapp "ops/pkg/app"
	"ops/pkg/config"
	"ops/pkg/shellenv"
)

// PersonalSecretEnvVar is the environment variable that names the personal
// secret of the developer. It replaces the name that secrets.personal.name
// gives, for example for AWS credentials that do not belong to an IAM user.
// It has an effect only when the config sets secrets.personal.name.
const PersonalSecretEnvVar = "OPS_PERSONAL_SECRET"

// Identity returns the name that replaces the {user} placeholder. ok is false
// when the credentials have no such name.
type Identity func(ctx context.Context) (user string, ok bool, err error)

// ObjectFetcher returns each key of one secret. found is false, with no
// error, when the secret does not exist.
type ObjectFetcher func(ctx context.Context, secretID string) (values map[string]string, found bool, err error)

// Personal is the result of a read of the personal secret of the developer.
type Personal struct {
	// Name is the name of the secret that the store looked for. It is empty
	// when the store made no read.
	Name string
	// Values maps each variable name to its value. It is nil when the
	// developer has no personal secret.
	Values map[string]string
	// Skipped says why the store made no read. It is empty when the store
	// made a read, and when the config sets no personal secret.
	Skipped string
}

// personalSource holds what the store needs to read the personal secret.
type personalSource struct {
	// template is secrets.personal.name. Empty turns the personal secret off.
	template string
	// override is the value of PersonalSecretEnvVar.
	override  string
	arnPrefix string
	identity  Identity
	fetch     ObjectFetcher
}

// HasPersonal reports whether the config sets a personal secret.
func (s *Store) HasPersonal() bool {
	return s.personal.template != ""
}

// Personal reads the personal secret of the developer. A developer without a
// personal secret is not an error: the result has no values. The store makes
// no call to the provider when the config sets no personal secret.
func (s *Store) Personal(ctx context.Context) (Personal, error) {
	return s.personal.read(ctx)
}

func (p personalSource) read(ctx context.Context) (Personal, error) {
	if p.template == "" {
		return Personal{}, nil
	}

	name := p.override
	if name == "" {
		name = p.template
		if strings.Contains(name, config.PersonalUserPlaceholder) {
			user, ok, err := p.identity(ctx)
			if err != nil {
				return Personal{}, err
			}
			if !ok {
				return Personal{Skipped: fmt.Sprintf(
					"the AWS credentials do not belong to an IAM user; set %s to the name of your personal secret",
					PersonalSecretEnvVar,
				)}, nil
			}
			name = strings.ReplaceAll(name, config.PersonalUserPlaceholder, user)
		}
	}

	values, found, err := p.fetch(ctx, pkgapp.SecretID(p.arnPrefix, name))
	if err != nil {
		return Personal{}, fmt.Errorf("reading the personal secret %s: %w", name, err)
	}
	if !found {
		return Personal{Name: name}, nil
	}
	for key := range values {
		if !shellenv.ValidName(key) {
			return Personal{}, fmt.Errorf("the personal secret %s has the key %q, which is not a variable name", name, key)
		}
	}
	return Personal{Name: name, Values: values}, nil
}
