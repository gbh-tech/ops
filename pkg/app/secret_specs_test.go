package app

import (
	"reflect"
	"strings"
	"testing"
)

const testArnPrefix = "arn:aws:secretsmanager:us-east-1:111111111111:secret"

func TestResolveEnvSecretSpecs(t *testing.T) {
	t.Parallel()

	appCfg := AppConfig{
		"global": {Secrets: []interface{}{"SHARED_KEY"}},
		"local": {Secrets: map[string]interface{}{
			"DATABASE_URL": "DATABASE_URL",
			"API_TOKEN":    "token",
			"EXTERNAL":     map[string]interface{}{"secret": "other/secret", "key": "VALUE"},
			"FULL_ARN":     map[string]interface{}{"secret": testArnPrefix + ":third-AbCdEf"},
		}},
	}

	got, err := ResolveEnvSecretSpecs(appCfg, "local", defaultSecretPath(t, "example-app"), testArnPrefix)
	if err != nil {
		t.Fatalf("ResolveEnvSecretSpecs returned an error: %v", err)
	}
	want := []EnvSecretSpec{
		{Name: "API_TOKEN", SecretID: testArnPrefix + ":example-app/local", JSONKey: "token"},
		{Name: "DATABASE_URL", SecretID: testArnPrefix + ":example-app/local", JSONKey: "DATABASE_URL"},
		{Name: "EXTERNAL", SecretID: testArnPrefix + ":other/secret", JSONKey: "VALUE"},
		{Name: "FULL_ARN", SecretID: testArnPrefix + ":third-AbCdEf", JSONKey: "FULL_ARN"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ResolveEnvSecretSpecs =\n%+v\nwant\n%+v", got, want)
	}
}

func TestResolveEnvSecretSpecsWithoutArnPrefix(t *testing.T) {
	t.Parallel()

	appCfg := AppConfig{
		"local": {Secrets: map[string]interface{}{
			"A": "A",
			"B": map[string]interface{}{"secret": "other/secret"},
		}},
	}

	got, err := ResolveEnvSecretSpecs(appCfg, "local", defaultSecretPath(t, "example-app"), "")
	if err != nil {
		t.Fatalf("ResolveEnvSecretSpecs returned an error: %v", err)
	}
	want := []EnvSecretSpec{
		{Name: "A", SecretID: "example-app/local", JSONKey: "A"},
		{Name: "B", SecretID: "other/secret", JSONKey: "B"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ResolveEnvSecretSpecs =\n%+v\nwant\n%+v", got, want)
	}
}

func TestResolveEnvSecretSpecsErrors(t *testing.T) {
	t.Parallel()

	appCfg := AppConfig{
		"global":  {Secrets: []interface{}{"SHARED_KEY"}},
		"stage":   {},
		"invalid": {Secrets: []interface{}{1}},
	}

	cases := []struct {
		env  string
		want string
	}{
		{env: "", want: "environment name is required"},
		{env: "global", want: "environment name is required"},
		{env: "local", want: "no [local] section"},
		{env: "stage", want: "declares no secrets"},
		{env: "invalid", want: "invalid.secrets"},
	}
	for _, tc := range cases {
		specs, err := ResolveEnvSecretSpecs(appCfg, tc.env, defaultSecretPath(t, "example-app"), testArnPrefix)
		if err == nil {
			t.Errorf("env %q: no error, got %+v", tc.env, specs)
			continue
		}
		if !strings.Contains(err.Error(), tc.want) {
			t.Errorf("env %q: error %q does not contain %q", tc.env, err, tc.want)
		}
	}
}

// A partial ARN cannot identify a name that ends in a hyphen and six
// characters: Secrets Manager reads that ending as the random suffix of a
// complete ARN. Such a name goes to the API as a name.
func TestResolveEnvSecretSpecsRandomSuffixName(t *testing.T) {
	t.Parallel()

	secrets := map[string]interface{}{
		"A": "A",
		"B": map[string]interface{}{"secret": "shared/db-config"},
		"C": map[string]interface{}{"secret": "shared/db-abc123"},
		"D": map[string]interface{}{"secret": testArnPrefix + ":other-AbCdEf"},
	}
	appCfg := AppConfig{"pre-stable": {Secrets: secrets}, "stage": {Secrets: secrets}}

	got, err := ResolveEnvSecretSpecs(appCfg, "pre-stable", defaultSecretPath(t, "example-app"), testArnPrefix)
	if err != nil {
		t.Fatalf("ResolveEnvSecretSpecs returned an error: %v", err)
	}
	want := []EnvSecretSpec{
		// "example-app/pre-stable" ends in "-stable": the name alone.
		{Name: "A", SecretID: "example-app/pre-stable", JSONKey: "A"},
		// "-config" also has six characters after the hyphen.
		{Name: "B", SecretID: "shared/db-config", JSONKey: "B"},
		{Name: "C", SecretID: "shared/db-abc123", JSONKey: "C"},
		// A full ARN stays as it is.
		{Name: "D", SecretID: testArnPrefix + ":other-AbCdEf", JSONKey: "D"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ResolveEnvSecretSpecs =\n%+v\nwant\n%+v", got, want)
	}

	// "example-app/stage" has no such ending: the partial ARN.
	got, err = ResolveEnvSecretSpecs(appCfg, "stage", defaultSecretPath(t, "example-app"), testArnPrefix)
	if err != nil {
		t.Fatalf("ResolveEnvSecretSpecs returned an error: %v", err)
	}
	if got[0].SecretID != testArnPrefix+":example-app/stage" {
		t.Errorf("SecretID = %q, want the partial ARN", got[0].SecretID)
	}
}
