package secrets

import (
	"errors"
	"reflect"
	"testing"

	pkgapp "ops/pkg/app"
)

func TestCollectSecretValues(t *testing.T) {
	t.Parallel()

	specs := []pkgapp.EnvSecretSpec{
		{Name: "API_TOKEN", SecretID: "app/local", JSONKey: "token"},
		{Name: "DATABASE_URL", SecretID: "app/local", JSONKey: "DATABASE_URL"},
		{Name: "EXTERNAL", SecretID: "other/secret", JSONKey: "VALUE"},
	}
	store := map[string]map[string]string{
		"app/local":    {"token": "t0", "DATABASE_URL": "db"},
		"other/secret": {"VALUE": "ext"},
	}

	calls := []string{}
	got, err := collectSecretValues(specs, func(secretID string, keys []string) (map[string]string, error) {
		calls = append(calls, secretID)
		out := map[string]string{}
		for _, key := range keys {
			out[key] = store[secretID][key]
		}
		return out, nil
	})
	if err != nil {
		t.Fatalf("collectSecretValues returned an error: %v", err)
	}

	want := map[string]string{"API_TOKEN": "t0", "DATABASE_URL": "db", "EXTERNAL": "ext"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("collectSecretValues = %v, want %v", got, want)
	}
	if wantCalls := []string{"app/local", "other/secret"}; !reflect.DeepEqual(calls, wantCalls) {
		t.Errorf("fetch calls = %v, want %v (one call per secret)", calls, wantCalls)
	}
}

func TestCollectSecretValuesReturnsNoValuesOnError(t *testing.T) {
	t.Parallel()

	specs := []pkgapp.EnvSecretSpec{
		{Name: "A", SecretID: "first", JSONKey: "A"},
		{Name: "B", SecretID: "second", JSONKey: "B"},
	}
	failure := errors.New("access denied")

	got, err := collectSecretValues(specs, func(secretID string, keys []string) (map[string]string, error) {
		if secretID == "second" {
			return nil, failure
		}
		return map[string]string{"A": "a"}, nil
	})
	if !errors.Is(err, failure) {
		t.Errorf("error = %v, want %v", err, failure)
	}
	if got != nil {
		t.Errorf("collectSecretValues returned values %v with an error", got)
	}
}

func TestCollectSecretValuesMissingKey(t *testing.T) {
	t.Parallel()

	specs := []pkgapp.EnvSecretSpec{{Name: "A", SecretID: "first", JSONKey: "A"}}

	got, err := collectSecretValues(specs, func(string, []string) (map[string]string, error) {
		return map[string]string{}, nil
	})
	if err == nil {
		t.Error("collectSecretValues returned no error for a missing key")
	}
	if got != nil {
		t.Errorf("collectSecretValues returned values %v with an error", got)
	}
}

func TestSecretsGroupLayout(t *testing.T) {
	t.Parallel()

	if !Command.HasAlias("secret") {
		t.Error("ops secrets has no \"secret\" alias")
	}

	subcommands := map[string]bool{}
	for _, sub := range Command.Commands() {
		subcommands[sub.Name()] = true
	}
	for _, name := range []string{"list", "export", "encrypt", "decrypt"} {
		if !subcommands[name] {
			t.Errorf("ops secrets %s is not registered", name)
		}
	}

	// Existing calls put --root before the subcommand, so the flag stays a
	// persistent flag of the group until a major release.
	for _, argv := range [][]string{
		{"--root", "encrypt"},
		{"-r", "decrypt"},
		{"-e", "stage", "--root", "encrypt"},
		{"encrypt", "--root"},
	} {
		c, rest, err := Command.Find(argv)
		if err != nil {
			t.Errorf("ops secrets %v: %v", argv, err)
			continue
		}
		if err := c.ParseFlags(rest); err != nil {
			t.Errorf("ops secrets %v: %v", argv, err)
		}
	}
}
