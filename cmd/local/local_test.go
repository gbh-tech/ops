package local

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	pkglocal "ops/pkg/local"
)

func TestFileArgs(t *testing.T) {
	t.Parallel()

	got := fileArgs("example", "/repo", "/repo/.ops/local/compose.yaml", "up", "--detach")
	want := []string{
		"compose", "--project-name", "example", "--project-directory", "/repo",
		"--file", "/repo/.ops/local/compose.yaml", "up", "--detach",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("fileArgs = %v, want %v", got, want)
	}
}

func TestProjectArgs(t *testing.T) {
	t.Parallel()

	got := projectArgs("example", "down", "--remove-orphans")
	want := []string{"compose", "--project-name", "example", "down", "--remove-orphans"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("projectArgs = %v, want %v", got, want)
	}
}

func TestSecretEnviron(t *testing.T) {
	t.Parallel()

	vars := []pkglocal.SecretVar{
		{Unit: "api", Name: "DATABASE_URL", Var: "OPS_SECRET_API__DATABASE_URL"},
		{Unit: "api", Name: "API_TOKEN", Var: "OPS_SECRET_API__API_TOKEN"},
		{Unit: "worker", Name: "DATABASE_URL", Var: "OPS_SECRET_WORKER__DATABASE_URL"},
	}
	values := map[string]map[string]string{
		"api": {"DATABASE_URL": "postgres://a=b", "API_TOKEN": "t"},
	}

	got := secretEnviron(vars, values)
	want := []string{
		"OPS_SECRET_API__DATABASE_URL=postgres://a=b",
		"OPS_SECRET_API__API_TOKEN=t",
		// The worker was not selected: its variable is set and empty.
		"OPS_SECRET_WORKER__DATABASE_URL=",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("secretEnviron = %v, want %v", got, want)
	}
}

func TestIsSelected(t *testing.T) {
	t.Parallel()

	if !isSelected(nil, "api") {
		t.Error("an empty selection must select all the units")
	}
	if !isSelected([]string{"api"}, "api") || isSelected([]string{"api"}, "worker") {
		t.Error("a selection must select the named units only")
	}
}

func TestWriteComposeFile(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	rendered := &pkglocal.Rendered{Compose: pkglocal.Compose{
		Name:     "example",
		Services: map[string]pkglocal.Service{"api": {Image: "example"}},
	}}
	// Each mode has its own file, so two commands in different modes do
	// not read the file of the other.
	if composeFilePath(false) == composeFilePath(true) {
		t.Fatal("the dev mode and the normal mode use the same Compose file")
	}
	for _, dev := range []bool{false, true} {
		path := filepath.Join(root, composeFilePath(dev))
		if err := writeComposeFile(path, rendered); err != nil {
			t.Fatalf("writeComposeFile returned an error: %v", err)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), "name: example") {
			t.Errorf("Compose file = %s", data)
		}
	}
	// No temporary file stays in the directory.
	entries, err := os.ReadDir(filepath.Join(root, ".ops", "local"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 3 {
		t.Errorf("the directory has %d entries, want the two Compose files and .gitignore", len(entries))
	}
	ignore, err := os.ReadFile(filepath.Join(root, ".ops", "local", ".gitignore"))
	if err != nil || string(ignore) != "*\n" {
		t.Errorf(".gitignore = %q, %v; want \"*\\n\"", ignore, err)
	}
}

func TestLocalVerbs(t *testing.T) {
	t.Parallel()

	want := map[string][]string{
		"deploy":  nil,
		"sleep":   {"stop", "pause"},
		"wake":    {"start", "unpause"},
		"destroy": nil,
		"status":  nil,
		"logs":    nil,
		"run":     nil,
	}
	for name, aliases := range want {
		c, _, err := Command.Find([]string{name})
		if err != nil || c.Name() != name {
			t.Errorf("ops local %s is not registered", name)
			continue
		}
		if !reflect.DeepEqual(c.Aliases, aliases) {
			t.Errorf("ops local %s aliases = %v, want %v", name, c.Aliases, aliases)
		}
	}
}
