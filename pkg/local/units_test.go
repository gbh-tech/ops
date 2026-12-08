package local

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"ops/pkg/config"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestDiscoverMonoRepo(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	apps := filepath.Join(root, "apps")
	writeFile(t, filepath.Join(apps, "api", "Dockerfile"), "FROM scratch\n")
	writeFile(t, filepath.Join(apps, "api", "deploy", "config.toml"), `
[global]
name = "public-api"
port = 8080
secrets = ["SHARED_KEY"]

[global.environment]
LOG_LEVEL = "info"

[local]
secrets = ["DATABASE_URL", "API_TOKEN"]

[local.environment]
LOG_LEVEL = "debug"

[local.dev]
command = ["npm", "run", "dev"]
mounts = [".:/app"]
`)
	// A unit without the local section is not part of the environment.
	writeFile(t, filepath.Join(apps, "billing", "Dockerfile"), "FROM scratch\n")
	writeFile(t, filepath.Join(apps, "billing", "deploy", "config.toml"), `
[global]
name = "billing"

[stage]
replicas = 1
`)

	cfg := &config.OpsConfig{AppsDir: apps}
	units, err := Discover(cfg, "local")
	if err != nil {
		t.Fatalf("Discover returned an error: %v", err)
	}
	if len(units) != 1 {
		t.Fatalf("Discover returned %d units, want 1: %+v", len(units), units)
	}

	u := units[0]
	if u.ID != "public-api" || u.Root != filepath.Join(apps, "api") || u.SecretPath.Env("local") != "public-api/local" {
		t.Errorf("unit = ID %q, Root %q, secret %q", u.ID, u.Root, u.SecretPath.Env("local"))
	}
	if u.Section.Port != 8080 || u.Section.Environment["LOG_LEVEL"] != "debug" {
		t.Errorf("merged section = port %d, environment %v", u.Section.Port, u.Section.Environment)
	}
	// The secrets of [global] belong to the deployed environments only.
	if want := []string{"API_TOKEN", "DATABASE_URL"}; !reflect.DeepEqual(u.Secrets, want) {
		t.Errorf("Secrets = %v, want %v", u.Secrets, want)
	}
	if u.Dev == nil || strings.Join(u.Dev.Command, " ") != "npm run dev" || len(u.Dev.Mounts) != 1 {
		t.Errorf("Dev = %+v", u.Dev)
	}
}

func TestDiscoverRequiresDockerfile(t *testing.T) {
	t.Parallel()

	apps := filepath.Join(t.TempDir(), "apps")
	writeFile(t, filepath.Join(apps, "api", "deploy", "config.toml"), "[global]\nname = \"api\"\n\n[local]\nport = 8080\n")

	_, err := Discover(&config.OpsConfig{AppsDir: apps}, "local")
	if err == nil || !strings.Contains(err.Error(), "no Dockerfile") {
		t.Errorf("error = %v, want one about the Dockerfile", err)
	}
}

func TestDiscoverWithoutLocalSection(t *testing.T) {
	t.Parallel()

	apps := filepath.Join(t.TempDir(), "apps")
	writeFile(t, filepath.Join(apps, "api", "deploy", "config.toml"), "[global]\nname = \"api\"\n")

	units, err := Discover(&config.OpsConfig{AppsDir: apps}, "local")
	if err != nil || len(units) != 0 {
		t.Errorf("Discover = %+v, %v; want no units and no error", units, err)
	}
}
