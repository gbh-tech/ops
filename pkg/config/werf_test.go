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

func TestWerfIsInferredFromFilesOnly(t *testing.T) {
	t.Parallel()

	cfg := &OpsConfig{Werf: WerfConfig{ValuesFiles: []string{"a.yaml"}}}
	if got := definedDeploymentBlocks(cfg); len(got) != 1 || got[0] != "werf" {
		t.Errorf("deployment blocks = %v, want [werf]", got)
	}
}
