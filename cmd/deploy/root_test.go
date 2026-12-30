package deploy

import (
	"slices"
	"testing"
)

func TestUnsupportedFlags(t *testing.T) {
	t.Parallel()

	set := map[string]bool{"app": true, "tag": true, "repo": true}
	changed := func(name string) bool { return set[name] }

	if got := unsupportedFlags(changed, ecsOnlyDeployFlags); !slices.Equal(got, []string{"--app"}) {
		t.Errorf("ecs-only flags = %v, want [--app]", got)
	}
	if got := unsupportedFlags(changed, werfOnlyDeployFlags); !slices.Equal(got, []string{"--repo"}) {
		t.Errorf("werf-only flags = %v, want [--repo]", got)
	}
	if got := unsupportedFlags(func(string) bool { return false }, ecsOnlyDeployFlags); len(got) != 0 {
		t.Errorf("no flag set: got %v, want none", got)
	}
}

func TestCheckRestartTarget(t *testing.T) {
	t.Parallel()

	if checkRestartTarget("", false) == nil || checkRestartTarget("api", true) == nil {
		t.Error("restart must need exactly one of --app and --all")
	}
	if checkRestartTarget("api", false) != nil || checkRestartTarget("", true) != nil {
		t.Error("restart must accept --app or --all")
	}
}

func TestCheckServices(t *testing.T) {
	t.Parallel()

	for _, services := range [][]string{nil, {""}, {" "}, {"api", ""}} {
		if checkServices(true, services) == nil {
			t.Errorf("--service %q must be an error", services)
		}
	}
	if checkServices(false, nil) != nil || checkServices(true, []string{"api"}) != nil {
		t.Error("no --service, or a named one, must pass")
	}
}

func TestCheckEnv(t *testing.T) {
	t.Parallel()

	for _, env := range []string{"", " ", "\t"} {
		if err := checkEnv(env); err == nil {
			t.Errorf("checkEnv(%q) returned no error", env)
		}
	}
	if err := checkEnv("stage"); err != nil {
		t.Errorf("checkEnv(stage) = %v, want no error", err)
	}
}

// Every flag in the backend lists must exist on "ops deploy", or the check
// for unsupported flags would skip it. --app-config is a persistent flag of
// the root command; the tests of the cmd package check it.
func TestDeployDeclaresBackendFlags(t *testing.T) {
	t.Parallel()

	if !slices.Contains(ecsOnlyDeployFlags, "app-config") {
		t.Error("the werf backend must reject --app-config")
	}
	for _, name := range append(slices.Clone(ecsOnlyDeployFlags), werfOnlyDeployFlags...) {
		if name == "app-config" {
			continue
		}
		if Command.Flags().Lookup(name) == nil {
			t.Errorf("ops deploy has no --%s flag", name)
		}
	}
	if Command.Flags().Lookup("env") == nil {
		t.Error("ops deploy has no --env flag")
	}
}

func TestUnusedFlags(t *testing.T) {
	t.Parallel()

	if got := unusedFlags(ecsOnlyDeployFlags, "loki"); !slices.Equal(got, []string{"skip-migrations"}) {
		t.Errorf("with an app = %v, want [skip-migrations]", got)
	}
	if got := unusedFlags(ecsOnlyDeployFlags, ""); !slices.Equal(got, ecsOnlyDeployFlags) {
		t.Errorf("without an app = %v, want all", got)
	}
}
