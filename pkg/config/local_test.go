package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// TestLocalConfigFromFile reads the section from a real YAML file. The config
// reader changes map keys to lower case, so the variable names of a
// dependency must keep their case in a list.
func TestLocalConfigFromFile(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "config.yaml")
	content := `
local:
  env: dev
  project: example
  dependencies:
    postgres:
      image: postgres:16
      ports: ["5432:5432"]
      environment:
        - POSTGRES_PASSWORD=local
        - POSTGRES_DB=Example
      volumes: ["pgdata:/var/lib/postgresql/data"]
      health_check: ["CMD-SHELL", "pg_isready -U postgres"]
    redis:
      image: redis:7
      ports: [6379]
      command: ["redis-server", "--save", ""]
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Read(path)
	if err != nil {
		t.Fatalf("Read returned an error: %v", err)
	}

	want := LocalConfig{
		Env:     "dev",
		Project: "example",
		Dependencies: map[string]LocalDependency{
			"postgres": {
				Image:       "postgres:16",
				Ports:       []string{"5432:5432"},
				Environment: []string{"POSTGRES_PASSWORD=local", "POSTGRES_DB=Example"},
				Volumes:     []string{"pgdata:/var/lib/postgresql/data"},
				HealthCheck: []string{"CMD-SHELL", "pg_isready -U postgres"},
			},
			"redis": {
				Image:   "redis:7",
				Ports:   []string{"6379"},
				Command: []string{"redis-server", "--save", ""},
			},
		},
	}
	if !reflect.DeepEqual(cfg.Local, want) {
		t.Errorf("local section =\n%+v\nwant\n%+v", cfg.Local, want)
	}
}

func TestLocalResolvedEnv(t *testing.T) {
	t.Parallel()

	if got := (LocalConfig{}).ResolvedEnv(); got != "local" {
		t.Errorf("ResolvedEnv() = %q, want local", got)
	}
	if got := (LocalConfig{Env: "dev"}).ResolvedEnv(); got != "dev" {
		t.Errorf("ResolvedEnv() = %q, want dev", got)
	}
}
