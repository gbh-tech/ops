package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
)

func TestEnterApp(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	for path, body := range map[string]string{
		".ops/config.yaml":        "deployment: helm\nenv: shared\napps_dir: \".\"\nazure: {location: eastus, resource_group: rg}\nhelm: {namespace: tools}\n",
		"loki/deploy/config.toml": "[global.helm]\nchart = \"./chart\"\n[shared.helm]\nnamespace = \"shared-tools\"\n",
	} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	enter := func(args ...string) (release, app, dir string) {
		t.Helper()
		cmd := &cobra.Command{}
		cmd.Flags().StringP("app", "a", "", "")
		if err := cmd.ParseFlags(args); err != nil {
			t.Fatal(err)
		}
		cfg, app := EnterApp(cmd, "shared")
		dir, err := os.Getwd()
		if err != nil {
			t.Fatal(err)
		}
		return cfg.HelmFor("shared").Release, app, dir
	}

	if release, app, dir := enter(); release != "" || app != "" || dir != root {
		t.Errorf("without --app: release %q, app %q, directory %q", release, app, dir)
	}
	if release, app, dir := enter("--app", "loki"); release != "loki" || app != "loki" || dir != filepath.Join(root, "loki") {
		t.Errorf("with --app: release %q, app %q, directory %q", release, app, dir)
	}

	// Without an environment, the default one of the config selects the table.
	t.Chdir(root)
	cmd := &cobra.Command{}
	cmd.Flags().StringP("app", "a", "loki", "")
	if err := cmd.ParseFlags([]string{"--app", "loki"}); err != nil {
		t.Fatal(err)
	}
	if cfg, _, _ := LoadForApp(cmd, ""); cfg.Helm.Namespace != "shared-tools" {
		t.Errorf("default environment: namespace %q, want shared-tools", cfg.Helm.Namespace)
	}
}
