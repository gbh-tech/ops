package config

import "testing"

func TestWerfRepoUsesTheEnvironmentOfTheCommand(t *testing.T) {
	t.Parallel()

	cfg := OpsConfig{Env: "stage", Project: "app", Registry: RegistryConfig{URL: "r.example.com"}}
	if got := cfg.WerfRepo("production"); got != "r.example.com/production/app" {
		t.Errorf("default repo = %q", got)
	}
	cfg.Werf.Repo = "{registry}/{env}"
	if got := cfg.WerfRepo("production"); got != "r.example.com/production" {
		t.Errorf("repo = %q", got)
	}
	cfg = OpsConfig{Werf: WerfConfig{Repo: "r.example.com/{env}"}}
	if got := cfg.WerfRepo("production"); got != "r.example.com/production" {
		t.Errorf("repo without {registry} = %q", got)
	}
	if got := (&OpsConfig{Project: "app"}).WerfRepo("production"); got != "" {
		t.Errorf("repo without a registry = %q, want empty", got)
	}
}

func TestClusterFor(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		cfg  K8sConfig
		want string
	}{
		{K8sConfig{ClusterNamePrefix: "app-"}, "app-production"},
		{K8sConfig{ClusterNamePrefix: "app-", ClusterName: "shared"}, "shared"},
		{K8sConfig{ClusterName: "{env}-app"}, "production-app"},
	} {
		if got := tt.cfg.ClusterFor("production"); got != tt.want {
			t.Errorf("ClusterFor(%+v) = %q, want %q", tt.cfg, got, tt.want)
		}
	}
}

func TestWerfIsInferredFromEachKey(t *testing.T) {
	t.Parallel()

	for _, werf := range []WerfConfig{
		{ValuesFiles: []string{"a.yaml"}},
		{SecretsFiles: []string{"a.yaml"}},
		{Version: 3},
		{Repo: "r"},
		{Atomic: true},
		{EnvFiles: []WerfEnvFile{{Path: ".env"}}},
	} {
		if got := definedDeploymentBlocks(&OpsConfig{Werf: werf}); len(got) != 1 || got[0] != "werf" {
			t.Errorf("%+v: deployment blocks = %v, want [werf]", werf, got)
		}
	}
}
