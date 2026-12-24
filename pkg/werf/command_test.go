package werf

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"ops/pkg/config"
)

func chart(t *testing.T, files ...string) {
	t.Helper()
	t.Chdir(t.TempDir())
	for _, file := range files {
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte("a: b\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestArgs(t *testing.T) {
	chart(t, "values/production.yaml", "values/stage.yaml", "common.yaml", "secrets/production.yaml")
	cfg := config.WerfConfig{
		ValuesFiles:  []string{"values/{env}.yaml", "common.yaml"},
		SecretsFiles: []string{"secrets/{env}.yaml"},
		Atomic:       true,
	}
	values := " --values values/production.yaml --values common.yaml --secret-values secrets/production.yaml"

	for command, want := range map[string]string{
		"converge": "converge api worker --env production --dev --repo r --add-custom-tag %image%-v1 --kube-context ctx --atomic" + values,
		"plan":     "plan api worker --env production --dev --repo r --add-custom-tag %image%-v1 --kube-context ctx" + values,
		"build":    "build api worker --env production --dev --repo r --add-custom-tag %image%-v1",
	} {
		got, err := Args(cfg, Options{
			Command: command, Env: "production", Repo: "r", Context: "ctx", Tag: "v1", Services: []string{"api", "worker"},
		})
		if err != nil || strings.Join(got, " ") != want {
			t.Errorf("%s:\n got %v (%v)\nwant %s", command, got, err, want)
		}
	}
	for command, want := range map[string]string{
		"render":  "render --env production --dev" + values,
		"dismiss": "dismiss --env production --dev --kube-context ctx",
		"export":  "export --env production --dev --repo r",
	} {
		got, err := Args(cfg, Options{Command: command, Env: "production", Repo: "r", Context: "ctx"})
		if err != nil || strings.Join(got, " ") != want {
			t.Errorf("%s:\n got %v (%v)\nwant %s", command, got, err, want)
		}
	}

	for name, o := range map[string]Options{
		"unknown command":          {Command: "secrets", Env: "production"},
		"no repo":                  {Command: "converge", Env: "production"},
		"service on dismiss":       {Command: "dismiss", Env: "production", Services: []string{"api"}},
		"environment has no files": {Command: "render", Env: "stag"},
	} {
		if got, err := Args(cfg, o); err == nil {
			t.Errorf("%s: got %v, want an error", name, got)
		}
	}
}

func TestResolveFilesOfAPath(t *testing.T) {
	chart(t,
		"flat/stage.yaml", "flat/production.yaml",
		"dirs/stage/app.yaml", "dirs/stage/.keep", "dirs/production/app.yaml",
		"mixed/stage/app.yaml", "mixed/stage/production.yaml", "mixed/production/app.yaml",
		"nested/stage/production/app.yaml", "nested/production/app.yaml",
		"one/common.yaml",
		"secret/stage/qa.yaml", ".helm/secrets/qa.yaml",
	)

	for _, tt := range []struct {
		path string
		want []string
	}{
		{"flat/{env}.yaml", []string{"flat/stage.yaml"}},
		{"dirs/{env}", []string{"dirs/stage/.keep", "dirs/stage/app.yaml"}},
		{"one/common.yaml", []string{"one/common.yaml"}},
		{"absent", []string{}},
	} {
		if got, err := resolveFiles(nil, []string{tt.path}, "stage"); err != nil || !slices.Equal(got, tt.want) {
			t.Errorf("%s = %v (%v), want %v", tt.path, got, err, tt.want)
		}
	}
	for _, tt := range []struct{ path, env string }{
		{"flat", "stage"},
		{"dirs", "stage"},
		{"one", "stage"},
		{"mixed/{env}", "stage"},
		{"nested/{env}", "stage"},
		{"secret/{env}", "stage"},
		{"flat/{env}.yaml", "typo"},
		{"dirs/{env}", "typo"},
	} {
		if got, err := resolveFiles(nil, []string{tt.path}, tt.env); err == nil {
			t.Errorf("%s for %s = %v, want an error", tt.path, tt.env, got)
		}
	}
}

func TestVersion(t *testing.T) {
	t.Parallel()

	for out, want := range map[string]int{"v3.15.0\n": 3, "v2.87.0": 2} {
		if got, err := parseMajor(out); err != nil || got != want {
			t.Errorf("parseMajor(%q) = %d, %v", out, got, err)
		}
	}
	if _, err := parseMajor("dev"); err == nil {
		t.Error("parseMajor must reject an unknown version")
	}
	if versionError(3, 2, false) == nil || versionError(0, 2, true) == nil {
		t.Error("werf v2 must not run with version 3 or with a service")
	}
	if versionError(3, 3, true) != nil || versionError(0, 2, false) != nil {
		t.Error("a correct version must pass")
	}
}

func TestConfigMapToDotenv(t *testing.T) {
	t.Parallel()

	manifests := []byte(`---
kind: Secret
metadata: {name: web}
stringData: {PASSWORD: x}
---
kind: ConfigMap
metadata: {name: web}
data:
  URL: "https://example.com/?a=b"
  API: "1"
`)
	data, err := configMapData(manifests, "web")
	if err != nil {
		t.Fatal(err)
	}
	got, err := dotenv(data)
	if want := "API='1'\nURL='https://example.com/?a=b'\n"; err != nil || string(got) != want {
		t.Errorf("dotenv = %q (%v), want %q", got, err, want)
	}
	if _, err := configMapData(manifests, "absent"); err == nil {
		t.Error("an absent ConfigMap must be an error")
	}
	if _, err := dotenv(map[string]string{"A": "it's"}); err == nil {
		t.Error("a quote must be an error")
	}
}
