package app

import (
	"strings"
	"testing"
)

// defaultSecretPath returns the secret path of an app without secrets_path.
func defaultSecretPath(t *testing.T, service string) SecretPath {
	t.Helper()
	path, err := NewSecretPath("", service)
	if err != nil {
		t.Fatalf("NewSecretPath returned an error: %v", err)
	}
	return path
}

func TestNewSecretPath(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name       string
		template   string
		service    string
		wantEnv    string
		wantShared string
	}{
		{name: "default", service: "example-app", wantEnv: "example-app/stage", wantShared: "example-app/shared"},
		{name: "environment first", template: "{env}/example", service: "example-app", wantEnv: "stage/example", wantShared: "shared/example"},
		{name: "service placeholder", template: "{env}/{service}", service: "example-app", wantEnv: "stage/example-app", wantShared: "shared/example-app"},
		{name: "fixed name", template: "local/example", service: "example-app", wantEnv: "local/example", wantShared: "local/example"},
	}
	for _, tc := range cases {
		path, err := NewSecretPath(tc.template, tc.service)
		if err != nil {
			t.Errorf("%s: NewSecretPath returned an error: %v", tc.name, err)
			continue
		}
		if got := path.Env("stage"); got != tc.wantEnv {
			t.Errorf("%s: Env = %q, want %q", tc.name, got, tc.wantEnv)
		}
		if got := path.Shared(); got != tc.wantShared {
			t.Errorf("%s: Shared = %q, want %q", tc.name, got, tc.wantShared)
		}
	}
}

func TestNewSecretPathErrors(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		template string
		service  string
		want     string
	}{
		{name: "unknown placeholder", template: "{environment}/example", service: "a", want: "unknown placeholder {environment}"},
		{name: "open brace", template: "{env/example", service: "a", want: "brace"},
		{name: "close brace", template: "env}/example", service: "a", want: "brace"},
		{name: "ARN", template: "arn:aws:secretsmanager:us-east-1:111111111111:secret:x", service: "a", want: "is an ARN"},
		{name: "service without a name", template: "{env}/{service}", want: "has no name"},
		{name: "no template and no name", want: "needs the name"},
	}
	for _, tc := range cases {
		path, err := NewSecretPath(tc.template, tc.service)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error = %v, want one that contains %q", tc.name, err, tc.want)
		}
		if !path.IsZero() {
			t.Errorf("%s: NewSecretPath returned the path %+v with an error", tc.name, path)
		}
	}
}

func TestAppSecretPath(t *testing.T) {
	t.Parallel()

	appCfg := AppConfig{
		"global": {SecretsPath: "{env}/example"},
		"local":  {SecretsPath: "developer/example"},
		"stage":  {},
	}
	cases := []struct {
		env  string
		want string
	}{
		{env: "stage", want: "stage/example"},
		{env: "local", want: "developer/example"},
		{env: "missing", want: "missing/example"},
		{env: "", want: "/example"},
	}
	for _, tc := range cases {
		path, err := AppSecretPath(appCfg, tc.env, "example-app")
		if err != nil {
			t.Fatalf("AppSecretPath(%q) returned an error: %v", tc.env, err)
		}
		if got := path.Env(tc.env); got != tc.want {
			t.Errorf("AppSecretPath(%q).Env = %q, want %q", tc.env, got, tc.want)
		}
	}

	path, err := AppSecretPath(AppConfig{"global": {}}, "stage", "example-app")
	if err != nil {
		t.Fatalf("AppSecretPath returned an error: %v", err)
	}
	if got := path.Env("stage"); got != "example-app/stage" {
		t.Errorf("default Env = %q, want %q", got, "example-app/stage")
	}
}

// TestSecretPathInEveryResolver sends one path through the resolvers of this
// package and expects the same secret from each.
func TestSecretPathInEveryResolver(t *testing.T) {
	t.Parallel()

	appCfg := AppConfig{
		"global": {
			SecretsPath:  "{env}/example",
			BuildSecrets: []interface{}{"SHARED_TOKEN"},
		},
		"stage": {
			Secrets:      []interface{}{"DATABASE_URL"},
			BuildSecrets: []interface{}{"NPM_TOKEN"},
		},
	}
	path, err := AppSecretPath(appCfg, "stage", "example-app")
	if err != nil {
		t.Fatalf("AppSecretPath returned an error: %v", err)
	}

	envSpecs, err := ResolveEnvSecretSpecs(appCfg, "stage", path, testArnPrefix)
	if err != nil {
		t.Fatalf("ResolveEnvSecretSpecs returned an error: %v", err)
	}
	if len(envSpecs) != 1 || envSpecs[0].SecretID != testArnPrefix+":stage/example" {
		t.Errorf("ResolveEnvSecretSpecs = %+v, want the secret stage/example", envSpecs)
	}

	buildSpecs, err := ResolveBuildSecretSpecs(appCfg, "stage", path, testArnPrefix)
	if err != nil {
		t.Fatalf("ResolveBuildSecretSpecs returned an error: %v", err)
	}
	got := map[string]string{}
	for _, spec := range buildSpecs {
		got[spec.ID] = spec.ARN
	}
	if got["NPM_TOKEN"] != testArnPrefix+":stage/example" {
		t.Errorf("NPM_TOKEN ARN = %q, want the secret stage/example", got["NPM_TOKEN"])
	}
	if got["SHARED_TOKEN"] != testArnPrefix+":shared/example" {
		t.Errorf("SHARED_TOKEN ARN = %q, want the secret shared/example", got["SHARED_TOKEN"])
	}
}

func TestResolversRejectAnEmptySecretPath(t *testing.T) {
	t.Parallel()

	appCfg := AppConfig{"stage": {Secrets: []interface{}{"A"}, BuildSecrets: []interface{}{"B"}}}
	if _, err := ResolveEnvSecretSpecs(appCfg, "stage", SecretPath{}, testArnPrefix); err == nil {
		t.Error("ResolveEnvSecretSpecs accepted an empty secret path")
	}
	if _, err := ResolveBuildSecretSpecs(appCfg, "stage", SecretPath{}, testArnPrefix); err == nil {
		t.Error("ResolveBuildSecretSpecs accepted an empty secret path")
	}

	noBuildSecrets := AppConfig{"stage": {Secrets: []interface{}{"A"}}}
	specs, err := ResolveBuildSecretSpecs(noBuildSecrets, "stage", SecretPath{}, testArnPrefix)
	if err != nil || len(specs) != 0 {
		t.Errorf("ResolveBuildSecretSpecs without build secrets = %v, %v; want no specs and no error", specs, err)
	}
}
