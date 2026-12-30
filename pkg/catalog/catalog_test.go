package catalog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ops/pkg/config"
)

func TestDiscover(t *testing.T) {
	root := t.TempDir()
	writeApp := func(dir, body, packageName string) {
		t.Helper()
		appRoot := filepath.Join(root, dir)
		if err := os.MkdirAll(filepath.Join(appRoot, "deploy"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(appRoot, "deploy", "config.toml"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(appRoot, "Dockerfile"), []byte("FROM scratch\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if packageName != "" {
			if err := os.WriteFile(filepath.Join(appRoot, "package.json"), []byte(`{"name":"`+packageName+`"}`), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	writeApp("services/policies", `[global]
name = "zeta-policies"
kind = "ecs"
port = 4001
[global.subgraph]
name = "policies"
schema = "src/schema.graphql"
[dev]
`, "@example/subgraph-policies")
	writeApp("functions/worker", `[global]
name = "worker"
kind = "lambda"
[stage]
`, "@example/worker")

	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(old); err != nil {
			t.Errorf("restore working directory: %v", err)
		}
	})

	units, err := Discover(&config.OpsConfig{AppDirs: []string{"services", "functions"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(units) != 2 {
		t.Fatalf("len = %d, want 2", len(units))
	}
	if units[0].ID != "zeta-policies" || units[0].Subgraph == nil {
		t.Fatalf("unexpected first unit: %+v", units[0])
	}
	if units[0].Subgraph.Port != 4001 || units[0].Subgraph.Schema != "services/policies/src/schema.graphql" {
		t.Fatalf("unexpected subgraph metadata: %+v", units[0].Subgraph)
	}
	if units[1].ID != "worker" || units[1].Package != "@example/worker" {
		t.Fatalf("unexpected second unit: %+v", units[1])
	}
}

func TestDiscoverChartApps(t *testing.T) {
	root := t.TempDir()
	for dir, body := range map[string]string{
		"loki":    "[global.helm]\nchart = \"x\"\n",
		"gateway": "[global]\nname = \"gateway\"\ndeployment = \"werf\"\n",
	} {
		if err := os.MkdirAll(filepath.Join(root, dir, "deploy"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, dir, "deploy", "config.toml"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	units, err := Discover(&config.OpsConfig{AppsDir: root, Deployment: "helm"})
	if err != nil {
		t.Fatal(err)
	}
	if len(units) != 2 || units[0].Kind != "werf" || units[1].Kind != "helm" || units[1].ID != "loki" || units[1].Dockerfile != "" {
		t.Errorf("units = %+v", units)
	}

	ecs := t.TempDir()
	if err := os.MkdirAll(filepath.Join(ecs, "api", "deploy"), 0o755); err != nil {
		t.Fatal(err)
	}
	for path, body := range map[string]string{"deploy/config.toml": "[global]\nname = \"api\"\n", "Dockerfile": "FROM scratch\n"} {
		if err := os.WriteFile(filepath.Join(ecs, "api", path), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Discover(&config.OpsConfig{AppsDir: ecs, Deployment: "ecs"}); err == nil || !strings.Contains(err.Error(), "global.kind") {
		t.Errorf("an ecs app without a kind: error = %v", err)
	}
}
