package config

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// writeAppConfig writes the deploy/config.toml of an app under dir.
func writeAppConfig(t *testing.T, dir, app, body string) {
	t.Helper()
	path := filepath.Join(dir, app, "deploy")
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, "config.toml"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func generalConfig(dir string) *OpsConfig {
	return &OpsConfig{
		Project: "cluster-tools", AppsDir: dir, Deployment: "helm",
		Helm: HelmConfig{Namespace: "monitoring", ValuesFiles: []string{"values/{env}.yaml", "common.yaml"}, Atomic: true},
		Werf: WerfConfig{Version: 3, ValuesFiles: []string{".helm/values/{env}.yaml"}},
	}
}

func TestForApp(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeAppConfig(t, dir, "loki", `[global]
name = "loki-app"
[global.helm]
chart = "oci://ghcr.io/example/loki"
version = "1.0.0"
atomic = false
values_files = ["one.yaml"]
[stage.helm]
version = "2.0.0"
`)
	writeAppConfig(t, dir, "gateway", `[global]
deployment = "werf"
[global.werf]
atomic = true
env_files = [{path = "a.env", configmap = "a"}]
`)

	general := generalConfig(dir)
	loki, root, err := general.ForApp(AppSelection{Name: "loki", Env: "stage"})
	if err != nil {
		t.Fatal(err)
	}
	want := HelmConfig{
		Chart: "oci://ghcr.io/example/loki", Version: "2.0.0", Release: "loki-app",
		Namespace: "monitoring", ValuesFiles: []string{"one.yaml"}, SecretsFiles: []string{}, SecretsFormat: "werf",
	}
	if diff := cmp.Diff(want, loki.HelmFor("stage")); diff != "" {
		t.Errorf("loki (-want +got):\n%s", diff)
	}
	if root != filepath.Join(dir, "loki") {
		t.Errorf("directory = %q", root)
	}

	gateway, _, err := general.ForApp(AppSelection{Name: "gateway", Env: "stage"})
	if err != nil {
		t.Fatal(err)
	}
	wantWerf := WerfConfig{
		Version: 3, Atomic: true, ValuesFiles: []string{".helm/values/{env}.yaml"},
		EnvFiles: []WerfEnvFile{{Path: "a.env", ConfigMap: "a"}},
	}
	if diff := cmp.Diff(wantWerf, gateway.Werf); diff != "" {
		t.Errorf("gateway (-want +got):\n%s", diff)
	}
	// Without a name, the name of the directory is the project.
	if gateway.DeploymentProvider() != "werf" || gateway.Project != "gateway" {
		t.Errorf("gateway: deployment %q, project %q", gateway.DeploymentProvider(), gateway.Project)
	}
	if diff := cmp.Diff(generalConfig(dir), general); diff != "" {
		t.Errorf("ForApp must not change the general config (-want +got):\n%s", diff)
	}
}

func TestForAppErrors(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		body    string
		change  func(*OpsConfig, *AppSelection)
		wantErr string
	}{
		"unknown key":             {body: "[global.helm]\nverison = \"1.0.0\"", wantErr: "verison"},
		"unknown deployment":      {body: "[global]\ndeployment = \"skaffold\"", wantErr: "not supported"},
		"deployment for one env":  {body: "[stage]\ndeployment = \"werf\"", wantErr: "set it in [global]"},
		"table of other backend":  {body: "[global.werf]\natomic = true", wantErr: "no effect"},
		"release for all apps":    {body: "[global]", change: func(c *OpsConfig, _ *AppSelection) { c.Helm.Release = "tools" }, wantErr: "same release"},
		"table and --deployment":  {body: "[global.helm]\nchart = \"x\"", change: func(c *OpsConfig, s *AppSelection) { c.Deployment, s.KeepDeployment = "ecs", true }, wantErr: "no effect"},
		"wrong type":              {body: "[global.helm]\nvalues_files = 3", wantErr: "values_files"},
		"unknown key for one env": {body: "[stage.helm]\ntag = \"1\"", wantErr: "[stage.helm]"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			writeAppConfig(t, dir, "app", tt.body)
			cfg, sel := generalConfig(dir), AppSelection{Name: "app", Env: "stage"}
			if tt.change != nil {
				tt.change(cfg, &sel)
			}
			_, _, err := cfg.ForApp(sel)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("error = %v, want %q", err, tt.wantErr)
			}
		})
	}
}

func TestForAppSelection(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeAppConfig(t, dir, "app", "[global]\ndeployment = \"werf\"\n")
	cfg := generalConfig(dir)
	cfg.Helm.Chart = "./charts/app"

	if _, _, err := cfg.ForApp(AppSelection{Name: "missing"}); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("missing app: error = %v, want fs.ErrNotExist", err)
	}
	got, _, err := cfg.ForApp(AppSelection{Name: "app", KeepDeployment: true})
	if err != nil {
		t.Fatal(err)
	}
	if got.DeploymentProvider() != "helm" {
		t.Errorf("--deployment must win over the app, got %q", got.DeploymentProvider())
	}
	// helm runs in the directory of the app.
	if want, _ := filepath.Abs("charts/app"); got.Helm.Chart != want {
		t.Errorf("general chart = %q, want %q", got.Helm.Chart, want)
	}
	if diff := cmp.Diff([]string{"app"}, cfg.AppNames()); diff != "" {
		t.Errorf("AppNames (-want +got):\n%s", diff)
	}
}
