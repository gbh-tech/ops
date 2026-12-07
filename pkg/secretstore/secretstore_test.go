package secretstore

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	pkgapp "ops/pkg/app"
	"ops/pkg/config"
)

func TestCollect(t *testing.T) {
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
	got, err := Collect(context.Background(), specs, func(_ context.Context, secretID string, keys []string) (map[string]string, error) {
		calls = append(calls, secretID)
		out := map[string]string{}
		for _, key := range keys {
			out[key] = store[secretID][key]
		}
		return out, nil
	})
	if err != nil {
		t.Fatalf("Collect returned an error: %v", err)
	}

	want := map[string]string{"API_TOKEN": "t0", "DATABASE_URL": "db", "EXTERNAL": "ext"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Collect = %v, want %v", got, want)
	}
	if wantCalls := []string{"app/local", "other/secret"}; !reflect.DeepEqual(calls, wantCalls) {
		t.Errorf("fetch calls = %v, want %v (one call per secret)", calls, wantCalls)
	}
}

func TestCollectReturnsNoValuesOnError(t *testing.T) {
	t.Parallel()

	specs := []pkgapp.EnvSecretSpec{
		{Name: "A", SecretID: "first", JSONKey: "A"},
		{Name: "B", SecretID: "second", JSONKey: "B"},
	}
	failure := errors.New("access denied")

	got, err := Collect(context.Background(), specs, func(_ context.Context, secretID string, _ []string) (map[string]string, error) {
		if secretID == "second" {
			return nil, failure
		}
		return map[string]string{"A": "a"}, nil
	})
	if !errors.Is(err, failure) {
		t.Errorf("error = %v, want %v", err, failure)
	}
	if got != nil {
		t.Errorf("Collect returned values %v with an error", got)
	}
}

func TestCollectMissingKey(t *testing.T) {
	t.Parallel()

	specs := []pkgapp.EnvSecretSpec{{Name: "A", SecretID: "first", JSONKey: "A"}}

	got, err := Collect(context.Background(), specs, func(context.Context, string, []string) (map[string]string, error) {
		return map[string]string{}, nil
	})
	if err == nil {
		t.Error("Collect returned no error for a missing key")
	}
	if got != nil {
		t.Errorf("Collect returned values %v with an error", got)
	}
}

func testAppConfig() pkgapp.AppConfig {
	return pkgapp.AppConfig{
		"local": {Secrets: map[string]interface{}{
			"DATABASE_URL": "DATABASE_URL",
			"EXTERNAL":     map[string]interface{}{"secret": "other/secret", "key": "VALUE"},
		}},
		"witharn": {Secrets: map[string]interface{}{
			"FULL": map[string]interface{}{"secret": "arn:aws:secretsmanager:us-east-1:111111111111:secret:x-AbCdEf"},
		}},
	}
}

func TestForConfigAWS(t *testing.T) {
	t.Parallel()

	cfg := &config.OpsConfig{AWS: config.AWSConfig{Region: "us-east-1", AccountId: "111111111111"}}
	store, err := ForConfig(cfg)
	if err != nil {
		t.Fatalf("ForConfig returned an error: %v", err)
	}
	if store.Provider != config.SecretsProviderAWS {
		t.Errorf("Provider = %q, want aws", store.Provider)
	}

	specs, err := store.Resolve(testAppConfig(), "local", "example-app")
	if err != nil {
		t.Fatalf("Resolve returned an error: %v", err)
	}
	prefix := "arn:aws:secretsmanager:us-east-1:111111111111:secret:"
	want := []pkgapp.EnvSecretSpec{
		{Name: "DATABASE_URL", SecretID: prefix + "example-app/local", JSONKey: "DATABASE_URL"},
		{Name: "EXTERNAL", SecretID: prefix + "other/secret", JSONKey: "VALUE"},
	}
	if !reflect.DeepEqual(specs, want) {
		t.Errorf("Resolve =\n%+v\nwant\n%+v", specs, want)
	}

	if _, err := store.Resolve(testAppConfig(), "witharn", "example-app"); err != nil {
		t.Errorf("the aws provider must accept an ARN reference: %v", err)
	}
}

func TestForConfigOnePassword(t *testing.T) {
	t.Parallel()

	cfg := &config.OpsConfig{
		AWS: config.AWSConfig{Region: "us-east-1", AccountId: "111111111111"},
		Secrets: config.SecretsConfig{
			Provider:    config.SecretsProviderOnePassword,
			OnePassword: config.OnePasswordConfig{Vault: "Example Vault"},
		},
	}
	store, err := ForConfig(cfg)
	if err != nil {
		t.Fatalf("ForConfig returned an error: %v", err)
	}

	specs, err := store.Resolve(testAppConfig(), "local", "example-app")
	if err != nil {
		t.Fatalf("Resolve returned an error: %v", err)
	}
	want := []pkgapp.EnvSecretSpec{
		{Name: "DATABASE_URL", SecretID: "example-app/local", JSONKey: "DATABASE_URL"},
		{Name: "EXTERNAL", SecretID: "other/secret", JSONKey: "VALUE"},
	}
	if !reflect.DeepEqual(specs, want) {
		t.Errorf("Resolve =\n%+v\nwant\n%+v (item titles, no ARN prefix)", specs, want)
	}

	_, err = store.Resolve(testAppConfig(), "witharn", "example-app")
	if err == nil || !strings.Contains(err.Error(), "cannot read") {
		t.Errorf("error = %v, want one that rejects the ARN reference", err)
	}
}

func TestForConfigRejectsBadProvider(t *testing.T) {
	t.Parallel()

	for _, secrets := range []config.SecretsConfig{
		{Provider: "vault"},
		{Provider: config.SecretsProviderOnePassword},
	} {
		if _, err := ForConfig(&config.OpsConfig{Secrets: secrets}); err == nil {
			t.Errorf("ForConfig(%+v) returned no error", secrets)
		}
	}
}
