package werf

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"ops/pkg/config"
)

func TestNoRepoArgs(t *testing.T) {
	t.Parallel()

	values := filepath.Join(t.TempDir(), "values.yaml")
	if err := os.WriteFile(values, []byte("a: b\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := config.WerfConfig{ValuesFiles: []string{values}}

	got := noRepoArgs(cfg, &CommandNoRepoOptions{Command: "render", Env: "stage"})
	want := []string{"werf", "render", "--env", "stage", "--dev", "--values", values}
	if !slices.Equal(got, want) {
		t.Errorf("render args = %v, want %v", got, want)
	}

	// "werf dismiss" does not accept --values or --secret-values.
	got = noRepoArgs(cfg, &CommandNoRepoOptions{Command: "dismiss", Env: "stage"})
	want = []string{"werf", "dismiss", "--env", "stage", "--dev"}
	if !slices.Equal(got, want) {
		t.Errorf("dismiss args = %v, want %v", got, want)
	}
}
