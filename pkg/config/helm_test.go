package config

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestHelmFor(t *testing.T) {
	t.Parallel()

	cfg := OpsConfig{Project: "grafana", Helm: HelmConfig{
		Chart: "./chart", Namespace: "tools-{env}",
		ValuesFiles: []string{"values/{env}.yaml", "common.yaml"}, SecretsFiles: []string{"secrets/{env}.yaml"},
	}}
	want := HelmConfig{
		Chart: "./chart", Release: "grafana", Namespace: "tools-stage",
		ValuesFiles: []string{"values/stage.yaml", "common.yaml"}, SecretsFiles: []string{"secrets/stage.yaml"},
		SecretsFormat: "werf",
	}
	if diff := cmp.Diff(want, cfg.HelmFor("stage")); diff != "" {
		t.Errorf("HelmFor (-want +got):\n%s", diff)
	}
	if cfg.Helm.ValuesFiles[0] != "values/{env}.yaml" {
		t.Error("HelmFor must not change the config")
	}
	cfg.Helm.Release = "{env}-web"
	if got := cfg.HelmFor("stage").Release; got != "stage-web" {
		t.Errorf("release = %q, want stage-web", got)
	}
}

func TestHelmValidate(t *testing.T) {
	t.Parallel()

	const repo = "https://grafana.github.io/helm-charts"
	for _, tt := range []struct {
		name                       string
		repository, chart, version string
		wantErr                    bool
	}{
		{name: "public chart", repository: repo, chart: "grafana", version: "8.10.1"},
		{name: "pre-release", repository: repo, chart: "grafana", version: "v1.0.0-rc.1+b2"},
		{name: "oci chart", chart: "oci://ghcr.io/org/loki", version: "1.2.3"},
		{name: "local chart", chart: "./chart"},
		{name: "chart in the current directory", chart: "."},
		{name: "no chart", repository: repo, version: "8.10.1", wantErr: true},
		{name: "no version", repository: repo, chart: "grafana", wantErr: true},
		{name: "version range", repository: repo, chart: "grafana", version: "^8.10.0", wantErr: true},
		{name: "partial version", repository: repo, chart: "grafana", version: "8.10", wantErr: true},
		{name: "oci chart without a version", chart: "oci://ghcr.io/org/loki", wantErr: true},
		{name: "oci repository", repository: "oci://ghcr.io/org", chart: "loki", version: "1.2.3", wantErr: true},
		{name: "repository and a local chart", repository: repo, chart: "./chart", wantErr: true},
		{name: "name without a repository", chart: "grafana", version: "8.10.1", wantErr: true},
		{name: "version of a local chart", chart: "./chart", version: "1.0.0", wantErr: true},
	} {
		h := HelmConfig{
			Repository: tt.repository, Chart: tt.chart, Version: tt.version,
			Release: "r", Namespace: "n", SecretsFormat: "sops",
		}
		if err := h.Validate(); (err != nil) != tt.wantErr {
			t.Errorf("%s: error = %v, want an error: %v", tt.name, err, tt.wantErr)
		}
	}

	for name, h := range map[string]HelmConfig{
		"no namespace":   {Chart: "./chart", Release: "r", SecretsFormat: "werf"},
		"no release":     {Chart: "./chart", Namespace: "n", SecretsFormat: "werf"},
		"unknown format": {Chart: "./chart", Release: "r", Namespace: "n", SecretsFormat: "age"},
	} {
		if h.Validate() == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}
